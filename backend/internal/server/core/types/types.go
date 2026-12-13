package types

import "encoding/json"

//region 公共类型

type IDPath struct {
	ID uint64 `uri:"id" binding:"required"`
}

//endregion

//region 系统配置出入参

type GetConfigReq struct {
	Code string `form:"code" binding:"required,max=100"`
}

type GetConfigResp struct {
	ID     uint64          `json:"id,string"`
	Code   string          `json:"code"`
	Config json.RawMessage `json:"config"`
}

type SaveConfigReq struct {
	ID     uint64          `json:"id,string"`
	Code   string          `json:"code" binding:"required,max=100"`
	Config json.RawMessage `json:"config" binding:"required"`
}

type SaveConfigResp struct {
	ID   uint64 `json:"id,string"`
	Code string `json:"code"`
}

type SendTestMailReq struct {
	Email string `json:"email" binding:"required,email,max=254"`
}

//endregion

//region 字典管理出入参

// 获取字典类型列表
type GetDictTypeListReq struct {
	Page     int    `form:"page" binding:"omitempty,min=1"`
	PageSize int    `form:"pageSize" binding:"omitempty,min=1,max=100"`
	Name     string `form:"name" binding:"max=100"`
	Code     string `form:"code" binding:"max=100"`
	Status   uint8  `form:"status" binding:"omitempty,oneof=1 2"`
}

type GetDictTypeListResp struct {
	List  []DictTypeListItem `json:"list"`
	Total int64              `json:"total"`
}

type DictTypeListItem struct {
	ID       uint64 `json:"id,string"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	IsSystem uint8  `json:"is_system"`
	Status   uint8  `json:"status"`
}

// 获取字典类型详情
type GetDictTypeDetailResp struct {
	ID       uint64 `json:"id,string"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	IsSystem uint8  `json:"is_system"`
	Status   uint8  `json:"status"`
	Remark   string `json:"remark"`
}

// 字典类型新增和修改共用参数
type DictTypeReq struct {
	Name   string `json:"name" binding:"required,max=100"`
	Status uint8  `json:"status" binding:"required,oneof=1 2"`
	Remark string `json:"remark" binding:"max=255"`
}

type CreateDictTypeReq struct {
	DictTypeReq
	Code string `json:"code" binding:"required,max=100"`
}

type UpdateDictTypeReq struct {
	DictTypeReq
}

// 获取字典数据列表
type GetDictDataListReq struct {
	Page     int    `form:"page" binding:"omitempty,min=1"`
	PageSize int    `form:"pageSize" binding:"omitempty,min=1,max=100"`
	DictCode string `form:"dict_code" binding:"required,max=100"`
	Label    string `form:"label" binding:"max=100"`
	Status   uint8  `form:"status" binding:"omitempty,oneof=1 2"`
}

type GetDictDataListResp struct {
	List  []DictDataListItem `json:"list"`
	Total int64              `json:"total"`
}

type DictDataListItem struct {
	ID        uint64 `json:"id,string"`
	DictCode  string `json:"dict_code"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	Color     string `json:"color"`
	IsDefault uint8  `json:"is_default"`
	Sort      uint   `json:"sort"`
	Status    uint8  `json:"status"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// 获取字典数据详情
type GetDictDataDetailResp struct {
	ID        uint64 `json:"id,string"`
	DictCode  string `json:"dict_code"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	Color     string `json:"color"`
	IsDefault uint8  `json:"is_default"`
	Sort      uint   `json:"sort"`
	Status    uint8  `json:"status"`
	Remark    string `json:"remark"`
}

// 字典数据新增和修改共用参数
type DictDataReq struct {
	Label     string `json:"label" binding:"required,max=100"`
	Value     string `json:"value" binding:"required,max=255"`
	Color     string `json:"color" binding:"max=32"`
	IsDefault uint8  `json:"is_default" binding:"required,oneof=1 2"`
	Sort      uint   `json:"sort"`
	Status    uint8  `json:"status" binding:"required,oneof=1 2"`
	Remark    string `json:"remark" binding:"max=255"`
}

type CreateDictDataReq struct {
	DictDataReq
	DictCode string `json:"dict_code" binding:"required,max=100"`
}

type UpdateDictDataReq struct {
	DictDataReq
}

// 批量获取字典选项
type GetDictOptionsReq struct {
	Codes string `form:"codes" binding:"max=2000"`
}

type GetDictOptionsResp map[string][]DictOption

type DictOption struct {
	Label     string `json:"label"`
	Value     string `json:"value"`
	Color     string `json:"color"`
	IsDefault uint8  `json:"is_default"`
	Sort      uint   `json:"sort"`
}

//endregion

//region 组织管理出入参

// 获取组织列表
type GetOrgListReq struct {
	Name   string `form:"name" binding:"max=100"`
	Code   string `form:"code" binding:"max=100"`
	Types  uint8  `form:"types" binding:"omitempty,oneof=1 2 3"`
	Status uint8  `form:"status" binding:"omitempty,oneof=1 2"`
}

type GetOrgListResp struct {
	List []OrgListItem `json:"list"`
}

type OrgListItem struct {
	ID        uint64        `json:"id,string"`
	ParentID  uint64        `json:"parent_id,string"`
	Name      string        `json:"name"`
	Code      string        `json:"code"`
	Types     uint8         `json:"types"`
	Sort      uint          `json:"sort"`
	Status    uint8         `json:"status"`
	Remark    string        `json:"remark"`
	CreatedAt string        `json:"created_at"`
	UpdatedAt string        `json:"updated_at"`
	Children  []OrgListItem `json:"children,omitempty"`
}

// 获取组织详情
type GetOrgDetailResp struct {
	ID       uint64 `json:"id,string"`
	ParentID uint64 `json:"parent_id,string"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	Types    uint8  `json:"types"`
	Sort     uint   `json:"sort"`
	Status   uint8  `json:"status"`
	Remark   string `json:"remark"`
}

// 组织新增和修改共用参数
type OrgReq struct {
	ParentID uint64 `json:"parent_id,string"`
	Name     string `json:"name" binding:"required,max=100"`
	Code     string `json:"code" binding:"required,max=100"`
	Types    uint8  `json:"types" binding:"required,oneof=1 2 3"`
	Sort     uint   `json:"sort"`
	Status   uint8  `json:"status" binding:"required,oneof=1 2"`
	Remark   string `json:"remark" binding:"max=255"`
}

type CreateOrgReq struct {
	OrgReq
}

type UpdateOrgReq struct {
	OrgReq
}

// 获取组织选项
type GetOrgOptionsReq struct{}

type GetOrgOptionsResp struct {
	List []OrgOption `json:"list"`
}

type OrgOption struct {
	ID       uint64      `json:"id,string"`
	Name     string      `json:"name"`
	Children []OrgOption `json:"children,omitempty"`
}

// 获取企业选项
type GetOrgCompaniesReq struct{}

type GetOrgCompaniesResp struct {
	List []OrgCompanyOption `json:"list"`
}

type OrgCompanyOption struct {
	ID   uint64 `json:"id,string"`
	Name string `json:"name"`
}

//endregion

//region 菜单出入参

// 获取菜单列表
type GetMenuListReq struct {
	Title  string `form:"title" binding:"max=100"`
	Types  uint8  `form:"types" binding:"omitempty,oneof=1 2 3"`
	Status uint8  `form:"status" binding:"omitempty,oneof=1 2"`
}

type GetMenuListResp struct {
	List []MenuListItem `json:"list"`
}

type MenuListItem struct {
	ID        uint64         `json:"id,string"`
	PID       uint64         `json:"pid,string"`
	Types     uint8          `json:"types"`
	Title     string         `json:"title"`
	Node      string         `json:"node"`
	Route     *string        `json:"route"`
	Code      *string        `json:"code"`
	Icon      string         `json:"icon"`
	Remark    string         `json:"remark"`
	Sort      uint           `json:"sort"`
	KeepAlive uint8          `json:"keep_alive"`
	Status    uint8          `json:"status"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
	Children  []MenuListItem `json:"children,omitempty"`
}

// 获取菜单详情
type GetMenuDetailResp struct {
	ID        uint64  `json:"id,string"`
	PID       uint64  `json:"pid,string"`
	Types     uint8   `json:"types"`
	Title     string  `json:"title"`
	Node      string  `json:"node"`
	Route     *string `json:"route"`
	Code      *string `json:"code"`
	Icon      string  `json:"icon"`
	Remark    string  `json:"remark"`
	Sort      uint    `json:"sort"`
	KeepAlive uint8   `json:"keep_alive"`
	Status    uint8   `json:"status"`
}

// 菜单新增和修改共用参数
type MenuReq struct {
	PID       uint64 `json:"pid,string"`
	Types     uint8  `json:"types" binding:"required,oneof=1 2 3"`
	Title     string `json:"title" binding:"required,max=100"`
	Node      string `json:"node" binding:"required,max=255"`
	Route     string `json:"route" binding:"max=255"`
	Code      string `json:"code" binding:"max=100"`
	Icon      string `json:"icon" binding:"max=100"`
	Remark    string `json:"remark" binding:"max=255"`
	Sort      uint   `json:"sort"`
	KeepAlive uint8  `json:"keep_alive" binding:"required,oneof=1 2"`
	Status    uint8  `json:"status" binding:"required,oneof=1 2"`
}

// 新增菜单
type CreateMenuReq struct {
	MenuReq
}

// 修改菜单
type UpdateMenuReq struct {
	MenuReq
}

// 获取当前用户路由
type GetRoutersReq struct{}

type GetRoutersResp struct {
	List []RouterItem `json:"list"`
}

type RouterItem struct {
	ID        uint64       `json:"id,string"`
	Types     uint8        `json:"types"`
	Title     string       `json:"title"`
	Node      string       `json:"node"`
	Route     *string      `json:"route"`
	Icon      string       `json:"icon"`
	KeepAlive uint8        `json:"keep_alive"`
	Children  []RouterItem `json:"children,omitempty"`
}

// 获取当前用户权限码
type GetPermissionReq struct{}

type GetPermissionResp struct {
	List []string `json:"list"`
}

// 获取角色权限菜单树
type GetPermissionTreeResp struct {
	List        []PermissionTreeItem `json:"list"`
	SelectedIDs []string             `json:"selected_ids"`
}

type PermissionTreeItem struct {
	ID       uint64               `json:"id,string"`
	Name     string               `json:"name"`
	Code     string               `json:"code"`
	Children []PermissionTreeItem `json:"children,omitempty"`
}

//endregion

//region 角色出入参

// 获取角色列表
type GetRoleListReq struct {
	Name   string `form:"name" binding:"max=100"`
	Code   string `form:"code" binding:"max=100"`
	Status uint8  `form:"status" binding:"omitempty,oneof=1 2"`
}

type GetRoleListResp struct {
	List []RoleListItem `json:"list"`
}

type RoleListItem struct {
	ID        uint64         `json:"id,string"`
	ParentID  uint64         `json:"parent_id,string"`
	Name      string         `json:"name"`
	Code      string         `json:"code"`
	Status    uint8          `json:"status"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
	Children  []RoleListItem `json:"children,omitempty"`
}

// 获取角色详情
type GetRoleDetailResp struct {
	ID       uint64 `json:"id,string"`
	ParentID uint64 `json:"parent_id,string"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	Status   uint8  `json:"status"`
}

// 角色新增和修改共用参数
type RoleReq struct {
	ParentID uint64 `json:"parent_id,string"`
	Name     string `json:"name" binding:"required,max=100"`
	Status   uint8  `json:"status" binding:"required,oneof=1 2"`
}

// 新增角色
type CreateRoleReq struct {
	RoleReq
	Code string `json:"code" binding:"required,max=100"`
}

// 修改角色
type UpdateRoleReq struct {
	RoleReq
}

// 获取角色选项
type GetRoleOptionsReq struct{}

type GetRoleOptionsResp []RoleOption

type RoleOption struct {
	Key      uint64       `json:"key,string"`
	Label    string       `json:"label"`
	Code     string       `json:"code"`
	Status   uint8        `json:"status"`
	Children []RoleOption `json:"children,omitempty"`
}

// 修改角色权限
type UpdateRolePermissionReq struct {
	MenuIDs []string `json:"menu_ids" binding:"max=10000,dive,numeric"`
}

//endregion

//region 系统监控出入参

type GetMonitorSnapshotReq struct{}

type GetMonitorSnapshotResp struct {
	Server      MonitorServerResp  `json:"server"`
	Runtime     MonitorRuntimeResp `json:"runtime"`
	MySQL       MonitorMySQLResp   `json:"mysql"`
	Redis       MonitorRedisResp   `json:"redis"`
	Host        MonitorHostResp    `json:"host"`
	Trends      MonitorTrendsResp  `json:"trends"`
	CollectedAt string             `json:"collected_at"`
}

type MonitorServerResp struct {
	CPU     MonitorCPUResp     `json:"cpu"`
	Memory  MonitorMemoryResp  `json:"memory"`
	Disk    MonitorDiskResp    `json:"disk"`
	Network MonitorNetworkResp `json:"network"`
}

type MonitorCPUResp struct {
	Usage     float64   `json:"usage"`
	Cores     int       `json:"cores"`
	Frequency float64   `json:"frequency_mhz"`
	User      float64   `json:"user"`
	System    float64   `json:"system"`
	IOWait    float64   `json:"iowait"`
	Steal     float64   `json:"steal"`
	Load      []float64 `json:"load"`
}

type MonitorMemoryResp struct {
	Usage     float64 `json:"usage"`
	Total     uint64  `json:"total"`
	Used      uint64  `json:"used"`
	Available uint64  `json:"available"`
	Cache     uint64  `json:"cache"`
	SwapUsed  uint64  `json:"swap_used"`
	SwapTotal uint64  `json:"swap_total"`
	SwapIn    uint64  `json:"swap_in"`
	SwapOut   uint64  `json:"swap_out"`
	OOM       uint64  `json:"oom"`
}

type MonitorDiskResp struct {
	Mount       string  `json:"mount"`
	Usage       float64 `json:"usage"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Available   uint64  `json:"available"`
	InodeUsage  float64 `json:"inode_usage"`
	ReadBytes   float64 `json:"read_bytes_per_second"`
	WriteBytes  float64 `json:"write_bytes_per_second"`
	IOPS        float64 `json:"iops"`
	Latency     float64 `json:"latency_ms"`
	Utilization float64 `json:"utilization"`
}

type MonitorNetworkResp struct {
	DownloadRate   float64 `json:"download_bytes_per_second"`
	UploadRate     float64 `json:"upload_bytes_per_second"`
	DownloadTotal  uint64  `json:"download_total"`
	UploadTotal    uint64  `json:"upload_total"`
	TCPActive      int     `json:"tcp_active"`
	Retransmission float64 `json:"retransmission"`
	Errors         uint64  `json:"errors"`
	HTTPRPS        float64 `json:"http_rps"`
}

type MonitorRuntimeResp struct {
	Status     string  `json:"status"`
	Version    string  `json:"version"`
	Uptime     uint64  `json:"uptime_seconds"`
	Goroutines int     `json:"goroutines"`
	QPS        float64 `json:"qps"`
	P50        float64 `json:"p50_ms"`
	P95        float64 `json:"p95_ms"`
	P99        float64 `json:"p99_ms"`
	ErrorRate  float64 `json:"error_rate"`
	Timeouts   uint64  `json:"timeouts"`
	HeapAlloc  uint64  `json:"heap_alloc"`
	HeapInuse  uint64  `json:"heap_inuse"`
	HeapSys    uint64  `json:"heap_sys"`
	HeapTarget uint64  `json:"heap_target"`
	GCCount    uint32  `json:"gc_count"`
	GCPause    float64 `json:"gc_pause_ms"`
	LastGC     string  `json:"last_gc"`
	RSS        uint64  `json:"rss"`
	Threads    int32   `json:"threads"`
}

type MonitorMySQLResp struct {
	Status              string  `json:"status"`
	Latency             float64 `json:"latency_ms"`
	PoolOpen            int     `json:"pool_open"`
	PoolInUse           int     `json:"pool_in_use"`
	PoolIdle            int     `json:"pool_idle"`
	PoolMax             int     `json:"pool_max"`
	PoolWait            int64   `json:"pool_wait"`
	PoolWaitDuration    float64 `json:"pool_wait_duration_ms"`
	QueriesPerSecond    float64 `json:"queries_per_second"`
	SlowQueries         uint64  `json:"slow_queries"`
	LockWaits           uint64  `json:"lock_waits"`
	BufferPoolHitRate   float64 `json:"buffer_pool_hit_rate"`
	RejectedConnections uint64  `json:"rejected_connections"`
}

type MonitorRedisResp struct {
	Status              string  `json:"status"`
	Latency             float64 `json:"latency_ms"`
	MemoryUsed          uint64  `json:"memory_used"`
	MemoryPeak          uint64  `json:"memory_peak"`
	MemoryLimit         uint64  `json:"memory_limit"`
	MemoryUsage         float64 `json:"memory_usage"`
	HitRate             float64 `json:"hit_rate"`
	ConnectedClients    uint64  `json:"connected_clients"`
	OperationsPerSecond uint64  `json:"operations_per_second"`
	ExpiredKeys         uint64  `json:"expired_keys"`
	EvictedKeys         uint64  `json:"evicted_keys"`
	RejectedConnections uint64  `json:"rejected_connections"`
}

type MonitorHostResp struct {
	Hostname            string               `json:"hostname"`
	OS                  string               `json:"os"`
	Platform            string               `json:"platform"`
	Kernel              string               `json:"kernel"`
	Architecture        string               `json:"architecture"`
	Uptime              uint64               `json:"uptime_seconds"`
	Processes           uint64               `json:"processes"`
	FileDescriptors     uint64               `json:"file_descriptors"`
	FileDescriptorLimit uint64               `json:"file_descriptor_limit"`
	ApplicationVersion  string               `json:"application_version"`
	StartedAt           string               `json:"started_at"`
	Timezone            string               `json:"timezone"`
	TopProcesses        []MonitorProcessResp `json:"top_processes"`
}

type MonitorProcessResp struct {
	Name   string  `json:"name"`
	CPU    float64 `json:"cpu"`
	Memory float32 `json:"memory"`
}

type MonitorTrendsResp struct {
	Labels     []string  `json:"labels"`
	CPU        []float64 `json:"cpu"`
	Memory     []float64 `json:"memory"`
	Load       []float64 `json:"load"`
	NetworkIn  []float64 `json:"network_in"`
	NetworkOut []float64 `json:"network_out"`
	DiskRead   []float64 `json:"disk_read"`
	DiskWrite  []float64 `json:"disk_write"`
}

//endregion
