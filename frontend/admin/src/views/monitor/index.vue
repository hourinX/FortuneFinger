<template>
	<section class="monitor-page">
		<a-spin :spinning="loading">
			<template v-if="loaded">
				<ServerResources :data="serverResources" />
				<div class="monitor-page__overview">
					<ResourceTrend :data="resourceTrend" />
					<HostOverview :data="host" />
				</div>

				<div class="monitor-page__section-title">
					<div><strong>Go 应用监控</strong><span>运行时状态与 API 性能</span></div>
					<a-tag :color="goRuntime.status === 'online' ? 'success' : 'error'">
						{{ goRuntime.status === 'online' ? '服务在线' : '服务异常' }}
					</a-tag>
				</div>
				<GoRuntime :data="goRuntime" />

				<div class="monitor-page__dependencies">
					<MySQLMonitor :data="mysql" />
					<RedisMonitor :data="redis" />
				</div>
			</template>
			<a-empty v-else-if="!loading" description="监控数据加载失败" />
		</a-spin>
	</section>
</template>

<script setup>
import { onActivated, onBeforeUnmount, onDeactivated, onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import { createMonitorSocket, getMonitorSnapshot } from '@/api/monitor'
import GoRuntime from './components/go-runtime.vue'
import HostOverview from './components/host-overview.vue'
import MySQLMonitor from './components/mysql-monitor.vue'
import RedisMonitor from './components/redis-monitor.vue'
import ResourceTrend from './components/resource-trend.vue'
import ServerResources from './components/server-resources.vue'

const loading = ref(true)
const loaded = ref(false)
const serverResources = ref(null)
const resourceTrend = ref(null)
const goRuntime = ref(null)
const mysql = ref(null)
const redis = ref(null)
const host = ref(null)
let pageActive = true
let mounted = false
let initialActivation = true
let monitorSocket = null
let reconnectTimer = null

function formatBytes(value, suffix = '') {
	const bytes = Number(value) || 0
	const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']
	let size = bytes
	let index = 0
	while (size >= 1024 && index < units.length - 1) {
		size /= 1024
		index += 1
	}
	const digits = index === 0 ? 0 : 1
	return `${size.toFixed(digits)} ${units[index]}${suffix}`
}

function formatDuration(seconds) {
	const total = Math.max(0, Number(seconds) || 0)
	const days = Math.floor(total / 86400)
	const hours = Math.floor((total % 86400) / 3600)
	const minutes = Math.floor((total % 3600) / 60)
	if (days > 0) return `${days} 天 ${hours} 小时`
	if (hours > 0) return `${hours} 小时 ${minutes} 分钟`
	return `${minutes} 分钟`
}

function formatMilliseconds(value) {
	return `${Number(value || 0).toFixed(2)} ms`
}

function toKiB(values = []) {
	return values.map((value) => Number((Number(value || 0) / 1024).toFixed(2)))
}

function toMiB(values = []) {
	return values.map((value) => Number((Number(value || 0) / 1024 / 1024).toFixed(2)))
}

function applySnapshot(snapshot) {
	const server = snapshot.server
	const runtime = snapshot.runtime
	const mysqlData = snapshot.mysql
	const redisData = snapshot.redis
	const hostData = snapshot.host

	serverResources.value = {
		cpu: {
			usage: server.cpu.usage,
			cores: server.cpu.cores,
			frequency: `${(server.cpu.frequency_mhz / 1000).toFixed(2)} GHz`,
			user: server.cpu.user,
			system: server.cpu.system,
			iowait: server.cpu.iowait,
			steal: server.cpu.steal,
			load: server.cpu.load,
		},
		memory: {
			usage: server.memory.usage,
			total: formatBytes(server.memory.total),
			used: formatBytes(server.memory.used),
			available: formatBytes(server.memory.available),
			cache: formatBytes(server.memory.cache),
			swapUsed: formatBytes(server.memory.swap_used),
			swapTotal: formatBytes(server.memory.swap_total),
			swapIn: formatBytes(server.memory.swap_in, '/s'),
			swapOut: formatBytes(server.memory.swap_out, '/s'),
			oom: server.memory.oom,
		},
		disk: {
			usage: server.disk.usage,
			mount: server.disk.mount,
			total: formatBytes(server.disk.total),
			used: formatBytes(server.disk.used),
			available: formatBytes(server.disk.available),
			inodeUsage: server.disk.inode_usage,
			read: formatBytes(server.disk.read_bytes_per_second, '/s'),
			write: formatBytes(server.disk.write_bytes_per_second, '/s'),
			iops: server.disk.iops,
			latency: formatMilliseconds(server.disk.latency_ms),
			utilization: server.disk.utilization,
		},
		network: {
			download: formatBytes(server.network.download_bytes_per_second, '/s'),
			upload: formatBytes(server.network.upload_bytes_per_second, '/s'),
			downloadTotal: formatBytes(server.network.download_total),
			uploadTotal: formatBytes(server.network.upload_total),
			tcpActive: server.network.tcp_active,
			retransmission: server.network.retransmission,
			errors: server.network.errors,
			httpRps: server.network.http_rps,
		},
	}

	resourceTrend.value = {
		labels: snapshot.trends.labels,
		cpu: snapshot.trends.cpu,
		memory: snapshot.trends.memory,
		load: snapshot.trends.load,
		networkIn: toKiB(snapshot.trends.network_in),
		networkOut: toKiB(snapshot.trends.network_out),
		diskRead: toMiB(snapshot.trends.disk_read),
		diskWrite: toMiB(snapshot.trends.disk_write),
	}

	goRuntime.value = {
		status: runtime.status,
		version: runtime.version,
		uptime: formatDuration(runtime.uptime_seconds),
		goroutines: runtime.goroutines,
		qps: runtime.qps,
		p50: formatMilliseconds(runtime.p50_ms),
		p95: formatMilliseconds(runtime.p95_ms),
		p99: formatMilliseconds(runtime.p99_ms),
		errorRate: runtime.error_rate,
		timeouts: runtime.timeouts,
		heapAlloc: formatBytes(runtime.heap_alloc),
		heapInuse: formatBytes(runtime.heap_inuse),
		heapSys: formatBytes(runtime.heap_sys),
		heapTarget: formatBytes(runtime.heap_target),
		gcCount: runtime.gc_count,
		gcPause: formatMilliseconds(runtime.gc_pause_ms),
		lastGc: runtime.last_gc || '-',
		rss: formatBytes(runtime.rss),
		threads: runtime.threads,
	}

	mysql.value = {
		status: mysqlData.status,
		latency: formatMilliseconds(mysqlData.latency_ms),
		pool: {
			open: mysqlData.pool_open,
			inUse: mysqlData.pool_in_use,
			idle: mysqlData.pool_idle,
			max: mysqlData.pool_max,
			wait: mysqlData.pool_wait,
			waitDuration: formatMilliseconds(mysqlData.pool_wait_duration_ms),
		},
		queriesPerSecond: mysqlData.queries_per_second,
		slowQueries: mysqlData.slow_queries,
		lockWaits: mysqlData.lock_waits,
		bufferPoolHitRate: mysqlData.buffer_pool_hit_rate,
		connectionsRejected: mysqlData.rejected_connections,
	}

	redis.value = {
		status: redisData.status,
		latency: formatMilliseconds(redisData.latency_ms),
		memoryUsed: formatBytes(redisData.memory_used),
		memoryPeak: formatBytes(redisData.memory_peak),
		memoryLimit: redisData.memory_limit ? formatBytes(redisData.memory_limit) : '未限制',
		memoryUsage: redisData.memory_usage,
		hitRate: redisData.hit_rate,
		connectedClients: redisData.connected_clients,
		operationsPerSecond: redisData.operations_per_second,
		expiredKeys: redisData.expired_keys,
		evictedKeys: redisData.evicted_keys,
		rejectedConnections: redisData.rejected_connections,
	}

	host.value = {
		hostname: hostData.hostname,
		os: hostData.platform || hostData.os,
		osTag: hostData.os,
		kernel: `${hostData.kernel} · ${hostData.architecture}`,
		uptime: formatDuration(hostData.uptime_seconds),
		processes: hostData.processes,
		fileDescriptors: hostData.file_descriptors,
		fileDescriptorLimit: hostData.file_descriptor_limit,
		applicationVersion: hostData.application_version,
		startedAt: hostData.started_at,
		timezone: hostData.timezone,
		topProcesses: hostData.top_processes || [],
	}
}

async function fetchSnapshot() {
	loading.value = true
	try {
		const snapshot = await getMonitorSnapshot()
		applySnapshot(snapshot)
		loaded.value = true
		if (pageActive) connectMonitorSocket()
	} catch (error) {
		loaded.value = false
		message.error(error.message || '获取系统监控数据失败')
	} finally {
		loading.value = false
	}
}

function connectMonitorSocket() {
	disconnectMonitorSocket()
	if (!pageActive || !loaded.value) return
	const socket = createMonitorSocket()
	monitorSocket = socket
	socket.addEventListener('message', (event) => {
		try {
			const payload = JSON.parse(event.data)
			if (payload.key === 'monitor.snapshot' && payload.data) {
				applySnapshot(payload.data)
			}
		} catch {
			// 忽略无法识别的消息，保留最后一次有效快照。
		}
	})
	socket.addEventListener('close', () => {
		if (monitorSocket !== socket) return
		monitorSocket = null
		if (!pageActive) return
		reconnectTimer = window.setTimeout(connectMonitorSocket, 2000)
	})
}

function disconnectMonitorSocket() {
	window.clearTimeout(reconnectTimer)
	reconnectTimer = null
	const socket = monitorSocket
	monitorSocket = null
	socket?.close()
}

onMounted(() => {
	mounted = true
	pageActive = true
	void fetchSnapshot()
})

onActivated(() => {
	pageActive = true
	if (initialActivation) {
		initialActivation = false
		return
	}
	if (mounted && loaded.value) void fetchSnapshot()
})

onDeactivated(() => {
	pageActive = false
	disconnectMonitorSocket()
})

onBeforeUnmount(() => {
	mounted = false
	pageActive = false
	disconnectMonitorSocket()
})

</script>

<style scoped lang="less">
	.monitor-page {
		min-width: 0;
		min-height: 320px;
		background: #fff;

		:deep(.ant-spin-nested-loading),
		:deep(.ant-spin-container) { min-height: 320px; }

		&__section-title {
			display: flex;
			align-items: center;
			justify-content: space-between;
			margin: 22px 2px 12px;

			> div { display: flex; align-items: baseline; gap: 10px; }
			strong { color: #292929; font-size: 15px; }
			span { color: #aaa; font-size: 11px; }
		}

		&__overview {
			display: grid;
			grid-template-columns: minmax(0, 1.3fr) minmax(520px, 1fr);
			gap: 16px;
			margin-top: 16px;
		}

		&__dependencies {
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 16px;
			margin-top: 16px;
		}

		@media (max-width: 1280px) {
			&__overview { grid-template-columns: 1fr; }
		}

		@media (max-width: 900px) {
			&__dependencies { grid-template-columns: 1fr; }
		}

	}
</style>
