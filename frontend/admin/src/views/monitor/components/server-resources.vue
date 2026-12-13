<template>
	<section class="server-resources">
		<header class="server-resources__title">
			<div><strong>服务器资源</strong><span>当前主机实时快照</span></div>
			<span>实时采集</span>
		</header>

		<div class="server-resources__grid">
			<article class="resource-card">
				<header><div><dashboard-outlined /><strong>CPU</strong></div><span>{{ data.cpu.cores }} 核 · {{ data.cpu.frequency }}</span></header>
				<div class="resource-card__main">
					<div class="resource-card__ring"><a-progress type="circle" :percent="data.cpu.usage" :width="82" :stroke-width="8" :stroke-color="progressColor(data.cpu.usage)" /></div>
					<div class="resource-card__primary"><span>系统负载 1 / 5 / 15 min</span><strong>{{ data.cpu.load.join(' / ') }}</strong><small>{{ cpuStatus }}</small></div>
				</div>
				<div class="resource-card__metrics resource-card__metrics--four">
					<div><span>用户态</span><strong>{{ data.cpu.user }}%</strong></div>
					<div><span>内核态</span><strong>{{ data.cpu.system }}%</strong></div>
					<div><span>I/O Wait</span><strong>{{ data.cpu.iowait }}%</strong></div>
					<div><span>Steal</span><strong>{{ data.cpu.steal }}%</strong></div>
				</div>
			</article>

			<article class="resource-card">
				<header><div><cloud-server-outlined /><strong>内存</strong></div><span>总计 {{ data.memory.total }}</span></header>
				<div class="resource-card__main">
					<div class="resource-card__ring"><a-progress type="circle" :percent="data.memory.usage" :width="82" :stroke-width="8" :stroke-color="progressColor(data.memory.usage)" /></div>
					<div class="resource-card__primary resource-card__primary--available"><span>实际可用 Available</span><strong>{{ data.memory.available }}</strong><small>缓存 {{ data.memory.cache }} · 已用 {{ data.memory.used }}</small></div>
				</div>
				<div class="resource-card__metrics resource-card__metrics--four">
					<div><span>Swap</span><strong>{{ data.memory.swapUsed }} / {{ data.memory.swapTotal }}</strong></div>
					<div><span>Swap In</span><strong>{{ data.memory.swapIn }}</strong></div>
					<div><span>Swap Out</span><strong>{{ data.memory.swapOut }}</strong></div>
					<div><span>OOM</span><strong :class="{ danger: data.memory.oom > 0 }">{{ data.memory.oom }} 次</strong></div>
				</div>
			</article>

			<article class="resource-card">
				<header><div><hdd-outlined /><strong>磁盘</strong></div><span>挂载点 {{ data.disk.mount }}</span></header>
				<div class="resource-card__main">
					<div class="resource-card__ring"><a-progress type="circle" :percent="data.disk.usage" :width="82" :stroke-width="8" :stroke-color="progressColor(data.disk.usage)" /></div>
					<div class="resource-card__primary"><span>容量 {{ data.disk.used }} / {{ data.disk.total }}</span><strong>{{ data.disk.available }} 可用</strong><small>Inode 使用率 {{ data.disk.inodeUsage }}%</small></div>
				</div>
				<div class="resource-card__metrics resource-card__metrics--five">
					<div><span>读取</span><strong>{{ data.disk.read }}</strong></div>
					<div><span>写入</span><strong>{{ data.disk.write }}</strong></div>
					<div><span>IOPS</span><strong>{{ data.disk.iops }}</strong></div>
					<div><span>延迟</span><strong>{{ data.disk.latency }}</strong></div>
					<div><span>I/O 利用率</span><strong>{{ data.disk.utilization }}%</strong></div>
				</div>
			</article>

			<article class="resource-card resource-card--network">
				<header><div><global-outlined /><strong>网络</strong></div><span>当前实时速率</span></header>
				<div class="network-flow">
					<div><arrow-down-outlined /><span>接收</span><strong>{{ data.network.download }}</strong><small>累计 {{ data.network.downloadTotal }}</small></div>
					<div><arrow-up-outlined /><span>发送</span><strong>{{ data.network.upload }}</strong><small>累计 {{ data.network.uploadTotal }}</small></div>
				</div>
				<div class="resource-card__metrics resource-card__metrics--four">
					<div><span>TCP 活跃</span><strong>{{ data.network.tcpActive }}</strong></div>
					<div><span>重传率</span><strong>{{ data.network.retransmission }}%</strong></div>
					<div><span>网卡错误</span><strong>{{ data.network.errors }}</strong></div>
					<div><span>HTTP RPS</span><strong>{{ data.network.httpRps }}</strong></div>
				</div>
			</article>
		</div>
	</section>
</template>

<script setup>
import { computed } from 'vue'
import {
	ArrowDownOutlined,
	ArrowUpOutlined,
	CloudServerOutlined,
	DashboardOutlined,
	GlobalOutlined,
	HddOutlined,
} from '@ant-design/icons-vue'

const props = defineProps({ data: { type: Object, required: true } })
const cpuStatus = computed(() => {
	if (props.data.cpu.usage >= 90) return 'CPU 资源压力较高'
	if (props.data.cpu.usage >= 75) return '计算资源负载偏高'
	return '当前计算资源充足'
})

function progressColor(value) {
	if (value >= 90) return '#e34b46'
	if (value >= 75) return '#dfa03e'
	if (value >= 60) return '#4f7fd2'
	return '#37a675'
}
</script>

<style scoped lang="less">
	.server-resources {
		&__title {
			display: flex;
			align-items: center;
			justify-content: space-between;
			margin: 0 2px 12px;

			> div { display: flex; align-items: baseline; gap: 10px; }
			strong { color: #292929; font-size: 15px; }
			span { color: #aaa; font-size: 11px; }
			> span { padding: 3px 9px; background: #f5f5f5; border-radius: 10px; }
		}

		&__grid {
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 16px;
		}
	}

	.resource-card {
		min-width: 0;
		padding: 17px 18px 15px;
		border: 1px solid #eee;
		border-radius: 8px;

		> header {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: 12px;
			padding-bottom: 13px;
			border-bottom: 1px solid #f2f2f2;

			> div { display: flex; align-items: center; gap: 8px; color: #e24b46; }
			strong { color: #333; font-size: 14px; }
			span { color: #aaa; font-size: 10px; }
		}

		&__main {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: 36px;
			min-height: 126px;
			padding: 17px 30px;

			:deep(.ant-progress-text) { color: #333; font-size: 16px; font-weight: 600; }
		}

		&__ring {
			display: grid;
			width: 96px;
			min-width: 96px;
			place-items: center;
			flex: 0 0 96px;
		}

		&__primary {
			display: flex;
			width: auto;
			min-width: 0;
			align-items: flex-end;
			flex: none;
			flex-direction: column;
			gap: 5px;
			text-align: right;

			span { color: #999; font-size: 11px; }
			strong { color: #333; font-size: 18px; font-weight: 600; font-variant-numeric: tabular-nums; }
			small { color: #aaa; font-size: 10px; }

			&--available strong { color: #2c8b61; font-size: 22px; }
		}

		&__metrics {
			display: grid;
			border-top: 1px solid #f0f0f0;
			border-left: 1px solid #f0f0f0;

			&--four { grid-template-columns: repeat(4, minmax(0, 1fr)); }
			&--five { grid-template-columns: repeat(5, minmax(0, 1fr)); }

			> div { min-width: 0; padding: 9px 8px; border-right: 1px solid #f0f0f0; border-bottom: 1px solid #f0f0f0; }
			span { display: block; color: #aaa; font-size: 9px; white-space: nowrap; }
			strong { display: block; margin-top: 4px; overflow: hidden; color: #444; font-size: 11px; font-weight: 550; text-overflow: ellipsis; white-space: nowrap; font-variant-numeric: tabular-nums; }
			.danger { color: #df4540; }
		}
	}

	.network-flow {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 12px;
		min-height: 126px;
		padding: 17px 0;

		> div { position: relative; padding: 13px 15px 12px 43px; background: #fafafa; border-radius: 7px; }
		.anticon { position: absolute; top: 15px; left: 15px; color: #3c9a70; font-size: 17px; }
		> div:last-child .anticon { color: #dc6863; }
		span { display: block; color: #999; font-size: 10px; }
		strong { display: block; margin: 3px 0; color: #333; font-size: 17px; font-weight: 600; }
		small { color: #aaa; font-size: 9px; }
	}

	@media (max-width: 1050px) {
		.server-resources__grid { grid-template-columns: 1fr; }
	}

	@media (min-width: 2200px) {
		.server-resources__grid { grid-template-columns: repeat(4, minmax(0, 1fr)); }
	}

	@media (max-width: 620px) {
		.resource-card__main { gap: 20px; padding-inline: 12px; }
		.resource-card__primary { align-items: flex-start; flex: 1; text-align: left; }
		.resource-card__metrics--five { grid-template-columns: repeat(3, minmax(0, 1fr)); }
		.resource-card__metrics--four { grid-template-columns: repeat(2, minmax(0, 1fr)); }
	}
</style>
