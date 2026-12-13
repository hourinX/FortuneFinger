package logic

import (
	"bufio"
	"context"
	"database/sql"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"fortunefinger/backend/internal/pkg/errorx"
	"fortunefinger/backend/internal/server/core/types"
	"fortunefinger/backend/internal/svc"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const (
	monitorTrendPoints        = 30
	monitorRealtimeInterval   = time.Second
	monitorDiskInterval       = 2 * time.Second
	monitorDependencyInterval = 5 * time.Second
	monitorHostInterval       = 30 * time.Second
)

type MonitorLogic interface {
	GetMonitorSnapshot(ctx context.Context) (*types.GetMonitorSnapshotResp, error)
	GetMonitorSocketSnapshot(ctx context.Context) (*types.GetMonitorSnapshotResp, error)
}

type monitorSample struct {
	at             time.Time
	diskAt         time.Time
	hasDisk        bool
	diskRead       uint64
	diskWrite      uint64
	diskOperations uint64
	diskTime       uint64
	diskWaitTime   uint64
	networkReceive uint64
	networkSend    uint64
}

type monitorLogic struct {
	svcCtx               *svc.ServiceContext
	startedAt            time.Time
	mu                   sync.Mutex
	previous             monitorSample
	mysqlSampleAt        time.Time
	mysqlQuestions       uint64
	trends               types.MonitorTrendsResp
	streamMu             sync.Mutex
	streamSnapshot       types.GetMonitorSnapshotResp
	streamInitialized    bool
	streamNextRealtime   time.Time
	streamNextDisk       time.Time
	streamNextDependency time.Time
	streamNextHost       time.Time
}

func NewMonitorLogic(svcCtx *svc.ServiceContext) MonitorLogic {
	return &monitorLogic{
		svcCtx:    svcCtx,
		startedAt: time.Now(),
		trends: types.MonitorTrendsResp{
			Labels:     make([]string, 0, monitorTrendPoints),
			CPU:        make([]float64, 0, monitorTrendPoints),
			Memory:     make([]float64, 0, monitorTrendPoints),
			Load:       make([]float64, 0, monitorTrendPoints),
			NetworkIn:  make([]float64, 0, monitorTrendPoints),
			NetworkOut: make([]float64, 0, monitorTrendPoints),
			DiskRead:   make([]float64, 0, monitorTrendPoints),
			DiskWrite:  make([]float64, 0, monitorTrendPoints),
		},
	}
}

func (l *monitorLogic) GetMonitorSnapshot(ctx context.Context) (*types.GetMonitorSnapshotResp, error) {
	now := time.Now()
	var server types.MonitorServerResp
	var serverSample monitorSample
	var runtimeResp types.MonitorRuntimeResp
	var mysqlResp types.MonitorMySQLResp
	var redisResp types.MonitorRedisResp
	var hostResp types.MonitorHostResp
	var mysqlErr error
	var redisErr error

	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error {
		var err error
		server, serverSample, err = l.collectServer(groupCtx, now, true)
		return err
	})
	group.Go(func() error {
		runtimeResp = l.collectRuntime(groupCtx, now)
		return nil
	})
	group.Go(func() error {
		mysqlResp, mysqlErr = l.collectMySQL(groupCtx, now)
		return nil
	})
	group.Go(func() error {
		redisResp, redisErr = l.collectRedis(groupCtx)
		return nil
	})
	group.Go(func() error {
		var err error
		hostResp, err = l.collectHost(groupCtx)
		return err
	})
	if err := group.Wait(); err != nil {
		l.svcCtx.Logger.Error("[Monitor] 采集监控快照失败", zap.Error(err))
		return nil, err
	}
	if mysqlErr != nil {
		mysqlResp.Status = "unavailable"
		l.svcCtx.Logger.Error("[Monitor] 采集MySQL状态失败", zap.Error(mysqlErr))
	}
	if redisErr != nil {
		redisResp.Status = "unavailable"
		l.svcCtx.Logger.Error("[Monitor] 采集Redis状态失败", zap.Error(redisErr))
	}

	server, trends := l.commitSample(now, serverSample, server)
	return &types.GetMonitorSnapshotResp{
		Server:      server,
		Runtime:     runtimeResp,
		MySQL:       mysqlResp,
		Redis:       redisResp,
		Host:        hostResp,
		Trends:      trends,
		CollectedAt: now.Format(time.DateTime),
	}, nil
}

func (l *monitorLogic) GetMonitorSocketSnapshot(ctx context.Context) (*types.GetMonitorSnapshotResp, error) {
	l.streamMu.Lock()
	defer l.streamMu.Unlock()

	now := time.Now()
	if !l.streamInitialized {
		resp, err := l.GetMonitorSnapshot(ctx)
		if err != nil {
			return nil, err
		}
		l.streamSnapshot = *resp
		l.streamInitialized = true
		l.streamNextRealtime = now.Add(monitorRealtimeInterval)
		l.streamNextDisk = now.Add(monitorDiskInterval)
		l.streamNextDependency = now.Add(monitorDependencyInterval)
		l.streamNextHost = now.Add(monitorHostInterval)
		return cloneMonitorSnapshot(l.streamSnapshot), nil
	}
	if now.Before(l.streamNextRealtime) {
		return cloneMonitorSnapshot(l.streamSnapshot), nil
	}

	refreshDisk := !now.Before(l.streamNextDisk)
	refreshDependency := !now.Before(l.streamNextDependency)
	refreshHost := !now.Before(l.streamNextHost)
	var server types.MonitorServerResp
	var sample monitorSample
	var runtimeResp types.MonitorRuntimeResp
	var mysqlResp types.MonitorMySQLResp
	var redisResp types.MonitorRedisResp
	var hostResp types.MonitorHostResp
	var mysqlErr error
	var redisErr error

	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error {
		var err error
		server, sample, err = l.collectServer(groupCtx, now, refreshDisk)
		return err
	})
	group.Go(func() error {
		runtimeResp = l.collectRuntime(groupCtx, now)
		return nil
	})
	if refreshDependency {
		group.Go(func() error {
			mysqlResp, mysqlErr = l.collectMySQL(groupCtx, now)
			return nil
		})
		group.Go(func() error {
			redisResp, redisErr = l.collectRedis(groupCtx)
			return nil
		})
	}
	if refreshHost {
		group.Go(func() error {
			var err error
			hostResp, err = l.collectHost(groupCtx)
			return err
		})
	}
	if err := group.Wait(); err != nil {
		l.svcCtx.Logger.Error("[Monitor] 采集实时监控数据失败", zap.Error(err))
		return nil, err
	}

	if !refreshDisk {
		server.Disk = l.streamSnapshot.Server.Disk
	}
	server, trends := l.commitSample(now, sample, server)
	l.streamSnapshot.Server.CPU = server.CPU
	l.streamSnapshot.Server.Memory = server.Memory
	l.streamSnapshot.Server.Network = server.Network
	l.streamSnapshot.Runtime = runtimeResp
	l.streamSnapshot.Trends = trends
	l.streamSnapshot.CollectedAt = now.Format(time.DateTime)
	l.streamNextRealtime = now.Add(monitorRealtimeInterval)
	if refreshDisk {
		l.streamSnapshot.Server.Disk = server.Disk
		l.streamNextDisk = now.Add(monitorDiskInterval)
	}
	if refreshDependency {
		if mysqlErr != nil {
			mysqlResp.Status = "unavailable"
			l.svcCtx.Logger.Error("[Monitor] 采集MySQL状态失败", zap.Error(mysqlErr))
		}
		if redisErr != nil {
			redisResp.Status = "unavailable"
			l.svcCtx.Logger.Error("[Monitor] 采集Redis状态失败", zap.Error(redisErr))
		}
		l.streamSnapshot.MySQL = mysqlResp
		l.streamSnapshot.Redis = redisResp
		l.streamNextDependency = now.Add(monitorDependencyInterval)
	}
	if refreshHost {
		l.streamSnapshot.Host = hostResp
		l.streamNextHost = now.Add(monitorHostInterval)
	}
	return cloneMonitorSnapshot(l.streamSnapshot), nil
}

func (l *monitorLogic) collectServer(
	ctx context.Context,
	now time.Time,
	includeDisk bool,
) (types.MonitorServerResp, monitorSample, error) {
	var resp types.MonitorServerResp
	var sample monitorSample
	sample.at = now

	percentages, err := cpu.PercentWithContext(ctx, 0, false)
	if err != nil {
		return resp, sample, errorx.Wrap(errorx.InternalServer, "读取CPU使用率失败", err)
	}
	if len(percentages) > 0 {
		resp.CPU.Usage = round(percentages[0], 2)
	}
	resp.CPU.Cores, _ = cpu.CountsWithContext(ctx, true)
	if infos, infoErr := cpu.InfoWithContext(ctx); infoErr == nil && len(infos) > 0 {
		resp.CPU.Frequency = round(infos[0].Mhz, 2)
	}
	if times, timesErr := cpu.TimesWithContext(ctx, false); timesErr == nil && len(times) > 0 {
		total := times[0].Total()
		if total > 0 {
			resp.CPU.User = round(times[0].User/total*100, 2)
			resp.CPU.System = round(times[0].System/total*100, 2)
			resp.CPU.IOWait = round(times[0].Iowait/total*100, 2)
			resp.CPU.Steal = round(times[0].Steal/total*100, 2)
		}
	}
	resp.CPU.Load = []float64{0, 0, 0}
	if avg, loadErr := load.AvgWithContext(ctx); loadErr == nil {
		resp.CPU.Load = []float64{round(avg.Load1, 2), round(avg.Load5, 2), round(avg.Load15, 2)}
	}

	virtualMemory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return resp, sample, errorx.Wrap(errorx.InternalServer, "读取内存状态失败", err)
	}
	resp.Memory = types.MonitorMemoryResp{
		Usage:     round(virtualMemory.UsedPercent, 2),
		Total:     virtualMemory.Total,
		Used:      virtualMemory.Used,
		Available: virtualMemory.Available,
		Cache:     virtualMemory.Cached + virtualMemory.Buffers,
	}
	if swap, swapErr := mem.SwapMemoryWithContext(ctx); swapErr == nil {
		resp.Memory.SwapUsed = swap.Used
		resp.Memory.SwapTotal = swap.Total
		resp.Memory.SwapIn = swap.Sin
		resp.Memory.SwapOut = swap.Sout
	}

	if includeDisk {
		sample.hasDisk = true
		sample.diskAt = now
		mount := monitorMountPath()
		usage, err := disk.UsageWithContext(ctx, mount)
		if err != nil {
			return resp, sample, errorx.Wrap(errorx.InternalServer, "读取磁盘容量失败", err)
		}
		resp.Disk = types.MonitorDiskResp{
			Mount:      mount,
			Usage:      round(usage.UsedPercent, 2),
			Total:      usage.Total,
			Used:       usage.Used,
			Available:  usage.Free,
			InodeUsage: round(usage.InodesUsedPercent, 2),
		}
		if counters, counterErr := disk.IOCountersWithContext(ctx); counterErr == nil {
			for _, counter := range counters {
				sample.diskRead += counter.ReadBytes
				sample.diskWrite += counter.WriteBytes
				sample.diskOperations += counter.ReadCount + counter.WriteCount
				sample.diskTime += counter.IoTime
				sample.diskWaitTime += counter.ReadTime + counter.WriteTime
			}
		}
	}

	if counters, counterErr := gnet.IOCountersWithContext(ctx, false); counterErr == nil && len(counters) > 0 {
		sample.networkReceive = counters[0].BytesRecv
		sample.networkSend = counters[0].BytesSent
		resp.Network.DownloadTotal = counters[0].BytesRecv
		resp.Network.UploadTotal = counters[0].BytesSent
		resp.Network.Errors = counters[0].Errin + counters[0].Errout + counters[0].Dropin + counters[0].Dropout
	}
	if connections, connectionErr := gnet.ConnectionsWithContext(ctx, "tcp"); connectionErr == nil {
		for _, connection := range connections {
			if connection.Status == "ESTABLISHED" {
				resp.Network.TCPActive++
			}
		}
	}

	return resp, sample, nil
}

func (l *monitorLogic) collectRuntime(ctx context.Context, now time.Time) types.MonitorRuntimeResp {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	resp := types.MonitorRuntimeResp{
		Status:     "online",
		Version:    runtime.Version(),
		Uptime:     uint64(now.Sub(l.startedAt).Seconds()),
		Goroutines: runtime.NumGoroutine(),
		HeapAlloc:  memory.HeapAlloc,
		HeapInuse:  memory.HeapInuse,
		HeapSys:    memory.HeapSys,
		HeapTarget: memory.NextGC,
		GCCount:    memory.NumGC,
	}
	if memory.NumGC > 0 {
		resp.GCPause = round(float64(memory.PauseNs[(memory.NumGC+255)%256])/float64(time.Millisecond), 3)
		resp.LastGC = time.Unix(0, int64(memory.LastGC)).Format(time.DateTime)
	}
	if current, err := process.NewProcessWithContext(ctx, int32(os.Getpid())); err == nil {
		if memoryInfo, memoryErr := current.MemoryInfoWithContext(ctx); memoryErr == nil {
			resp.RSS = memoryInfo.RSS
		}
		resp.Threads, _ = current.NumThreadsWithContext(ctx)
	}
	return resp
}

func (l *monitorLogic) collectMySQL(ctx context.Context, now time.Time) (types.MonitorMySQLResp, error) {
	var resp types.MonitorMySQLResp
	pool, err := l.svcCtx.GormDB.DB()
	if err != nil {
		return resp, errorx.Wrap(errorx.InternalServer, "获取MySQL连接池失败", err)
	}
	started := time.Now()
	if err := pool.PingContext(ctx); err != nil {
		return resp, errorx.Wrap(errorx.ServiceUnavailable, "MySQL连接不可用", err)
	}
	resp.Status = "healthy"
	resp.Latency = round(float64(time.Since(started))/float64(time.Millisecond), 2)
	stats := pool.Stats()
	resp.PoolOpen = stats.OpenConnections
	resp.PoolInUse = stats.InUse
	resp.PoolIdle = stats.Idle
	resp.PoolMax = stats.MaxOpenConnections
	resp.PoolWait = stats.WaitCount
	resp.PoolWaitDuration = round(float64(stats.WaitDuration)/float64(time.Millisecond), 2)

	status, err := queryMySQLStatus(ctx, pool)
	if err != nil {
		return resp, errorx.Wrap(errorx.InternalServer, "读取MySQL运行状态失败", err)
	}
	questions := status["Questions"]
	resp.SlowQueries = status["Slow_queries"]
	resp.LockWaits = status["Innodb_row_lock_current_waits"]
	resp.RejectedConnections = status["Aborted_connects"]
	readRequests := status["Innodb_buffer_pool_read_requests"]
	reads := status["Innodb_buffer_pool_reads"]
	if readRequests > 0 {
		resp.BufferPoolHitRate = round((1-float64(reads)/float64(readRequests))*100, 2)
	}

	l.mu.Lock()
	previousAt := l.mysqlSampleAt
	previousQuestions := l.mysqlQuestions
	l.mysqlSampleAt = now
	l.mysqlQuestions = questions
	l.mu.Unlock()
	if !previousAt.IsZero() && questions >= previousQuestions {
		seconds := now.Sub(previousAt).Seconds()
		if seconds > 0 {
			resp.QueriesPerSecond = round(float64(questions-previousQuestions)/seconds, 2)
		}
	}
	return resp, nil
}

func (l *monitorLogic) collectRedis(ctx context.Context) (types.MonitorRedisResp, error) {
	var resp types.MonitorRedisResp
	started := time.Now()
	if err := l.svcCtx.Redis.Ping(ctx); err != nil {
		return resp, errorx.Wrap(errorx.ServiceUnavailable, "Redis连接不可用", err)
	}
	resp.Status = "healthy"
	resp.Latency = round(float64(time.Since(started))/float64(time.Millisecond), 2)
	value, err := l.svcCtx.Redis.Info(ctx)
	if err != nil {
		return resp, errorx.Wrap(errorx.InternalServer, "读取Redis运行状态失败", err)
	}
	info := parseRedisInfo(value)
	resp.MemoryUsed = info["used_memory"]
	resp.MemoryPeak = info["used_memory_peak"]
	resp.MemoryLimit = info["maxmemory"]
	if resp.MemoryLimit > 0 {
		resp.MemoryUsage = round(float64(resp.MemoryUsed)/float64(resp.MemoryLimit)*100, 2)
	}
	hits := info["keyspace_hits"]
	misses := info["keyspace_misses"]
	if hits+misses > 0 {
		resp.HitRate = round(float64(hits)/float64(hits+misses)*100, 2)
	}
	resp.ConnectedClients = info["connected_clients"]
	resp.OperationsPerSecond = info["instantaneous_ops_per_sec"]
	resp.ExpiredKeys = info["expired_keys"]
	resp.EvictedKeys = info["evicted_keys"]
	resp.RejectedConnections = info["rejected_connections"]
	return resp, nil
}

func (l *monitorLogic) collectHost(ctx context.Context) (types.MonitorHostResp, error) {
	var resp types.MonitorHostResp
	info, err := host.InfoWithContext(ctx)
	if err != nil {
		return resp, errorx.Wrap(errorx.InternalServer, "读取主机信息失败", err)
	}
	resp.Hostname = info.Hostname
	resp.OS = info.OS
	resp.Platform = strings.TrimSpace(info.Platform + " " + info.PlatformVersion)
	resp.Kernel = info.KernelVersion
	resp.Architecture = info.KernelArch
	resp.Uptime = info.Uptime
	resp.Processes = info.Procs
	resp.ApplicationVersion = l.svcCtx.Config.Service.Name
	resp.StartedAt = l.startedAt.Format(time.DateTime)
	resp.Timezone = time.Now().Location().String()

	if current, processErr := process.NewProcessWithContext(ctx, int32(os.Getpid())); processErr == nil {
		if descriptors, descriptorErr := current.NumFDsWithContext(ctx); descriptorErr == nil && descriptors > 0 {
			resp.FileDescriptors = uint64(descriptors)
		}
	}
	resp.TopProcesses = topProcesses(ctx, 3)
	return resp, nil
}

func (l *monitorLogic) commitSample(
	now time.Time,
	sample monitorSample,
	server types.MonitorServerResp,
) (types.MonitorServerResp, types.MonitorTrendsResp) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.previous.at.IsZero() {
		seconds := now.Sub(l.previous.at).Seconds()
		if seconds > 0 {
			server.Network.DownloadRate = rate(sample.networkReceive, l.previous.networkReceive, seconds)
			server.Network.UploadRate = rate(sample.networkSend, l.previous.networkSend, seconds)
		}
	}
	if sample.hasDisk && !l.previous.diskAt.IsZero() {
		seconds := sample.diskAt.Sub(l.previous.diskAt).Seconds()
		if seconds > 0 {
			server.Disk.ReadBytes = rate(sample.diskRead, l.previous.diskRead, seconds)
			server.Disk.WriteBytes = rate(sample.diskWrite, l.previous.diskWrite, seconds)
			server.Disk.IOPS = rate(sample.diskOperations, l.previous.diskOperations, seconds)
			operations := sample.diskOperations - l.previous.diskOperations
			if operations > 0 && sample.diskWaitTime >= l.previous.diskWaitTime {
				server.Disk.Latency = round(
					float64(sample.diskWaitTime-l.previous.diskWaitTime)/float64(operations),
					2,
				)
			}
			server.Disk.Utilization = round(rate(sample.diskTime, l.previous.diskTime, seconds)/10, 2)
		}
	}
	l.previous.at = sample.at
	l.previous.networkReceive = sample.networkReceive
	l.previous.networkSend = sample.networkSend
	if sample.hasDisk {
		l.previous.diskAt = sample.diskAt
		l.previous.diskRead = sample.diskRead
		l.previous.diskWrite = sample.diskWrite
		l.previous.diskOperations = sample.diskOperations
		l.previous.diskTime = sample.diskTime
		l.previous.diskWaitTime = sample.diskWaitTime
	}
	l.trends.Labels = appendTrend(l.trends.Labels, now.Format("15:04:05"))
	l.trends.CPU = appendTrend(l.trends.CPU, server.CPU.Usage)
	l.trends.Memory = appendTrend(l.trends.Memory, server.Memory.Usage)
	l.trends.Load = appendTrend(l.trends.Load, server.CPU.Load[0])
	l.trends.NetworkIn = appendTrend(l.trends.NetworkIn, server.Network.DownloadRate)
	l.trends.NetworkOut = appendTrend(l.trends.NetworkOut, server.Network.UploadRate)
	l.trends.DiskRead = appendTrend(l.trends.DiskRead, server.Disk.ReadBytes)
	l.trends.DiskWrite = appendTrend(l.trends.DiskWrite, server.Disk.WriteBytes)
	return server, cloneTrends(l.trends)
}

func queryMySQLStatus(ctx context.Context, pool *sql.DB) (map[string]uint64, error) {
	rows, err := pool.QueryContext(ctx, `SHOW GLOBAL STATUS WHERE Variable_name IN (
		'Questions', 'Slow_queries', 'Aborted_connects',
		'Innodb_buffer_pool_read_requests', 'Innodb_buffer_pool_reads',
		'Innodb_row_lock_current_waits'
	)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make(map[string]uint64)
	for rows.Next() {
		var name, value string
		if err := rows.Scan(&name, &value); err != nil {
			return nil, err
		}
		values[name], _ = strconv.ParseUint(value, 10, 64)
	}
	return values, rows.Err()
}

func parseRedisInfo(value string) map[string]uint64 {
	result := make(map[string]uint64)
	scanner := bufio.NewScanner(strings.NewReader(value))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, raw, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		result[name], _ = strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	}
	return result
}

func topProcesses(ctx context.Context, limit int) []types.MonitorProcessResp {
	processes, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return []types.MonitorProcessResp{}
	}
	items := make([]types.MonitorProcessResp, 0, len(processes))
	for _, item := range processes {
		name, nameErr := item.NameWithContext(ctx)
		if nameErr != nil {
			continue
		}
		cpuPercent, _ := item.CPUPercentWithContext(ctx)
		memoryPercent, _ := item.MemoryPercentWithContext(ctx)
		items = append(items, types.MonitorProcessResp{
			Name:   name,
			CPU:    round(cpuPercent, 2),
			Memory: float32(round(float64(memoryPercent), 2)),
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CPU > items[j].CPU
	})
	if len(items) > limit {
		items = items[:limit]
	}
	return items
}

func monitorMountPath() string {
	if runtime.GOOS != "windows" {
		return "/"
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		return `C:\`
	}
	volume := filepath.VolumeName(workingDirectory)
	if volume == "" {
		return `C:\`
	}
	return volume + `\`
}

func rate(current, previous uint64, seconds float64) float64 {
	if current < previous || seconds <= 0 {
		return 0
	}
	return round(float64(current-previous)/seconds, 2)
}

func round(value float64, precision int) float64 {
	power := math.Pow10(precision)
	return math.Round(value*power) / power
}

func appendTrend[T any](values []T, value T) []T {
	values = append(values, value)
	if len(values) > monitorTrendPoints {
		values = values[len(values)-monitorTrendPoints:]
	}
	return values
}

func cloneTrends(value types.MonitorTrendsResp) types.MonitorTrendsResp {
	return types.MonitorTrendsResp{
		Labels:     append([]string(nil), value.Labels...),
		CPU:        append([]float64(nil), value.CPU...),
		Memory:     append([]float64(nil), value.Memory...),
		Load:       append([]float64(nil), value.Load...),
		NetworkIn:  append([]float64(nil), value.NetworkIn...),
		NetworkOut: append([]float64(nil), value.NetworkOut...),
		DiskRead:   append([]float64(nil), value.DiskRead...),
		DiskWrite:  append([]float64(nil), value.DiskWrite...),
	}
}

func cloneMonitorSnapshot(value types.GetMonitorSnapshotResp) *types.GetMonitorSnapshotResp {
	value.Server.CPU.Load = append([]float64(nil), value.Server.CPU.Load...)
	value.Trends = cloneTrends(value.Trends)
	value.Host.TopProcesses = append([]types.MonitorProcessResp(nil), value.Host.TopProcesses...)
	return &value
}
