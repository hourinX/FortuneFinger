<template>
	<section class="redis-monitor">
		<header>
			<div class="redis-monitor__title">
				<thunderbolt-outlined />
				<div><strong>Redis</strong><span>缓存内存与命令状态</span></div>
			</div>
			<div class="redis-monitor__state" :class="{ 'redis-monitor__state--error': data.status !== 'healthy' }"><i></i>{{ data.status === 'healthy' ? '连接正常' : '连接异常' }} · {{ data.latency }}</div>
		</header>

		<div class="redis-monitor__body">
			<div class="redis-monitor__rings">
				<div>
					<a-progress type="circle" :percent="data.memoryUsage" :width="78" :stroke-width="8" stroke-color="#e05b56" />
					<span>内存使用</span>
				</div>
				<div>
					<a-progress type="circle" :percent="data.hitRate" :width="78" :stroke-width="8" stroke-color="#37a675" />
					<span>缓存命中率</span>
				</div>
			</div>

			<div class="redis-monitor__metrics">
				<div class="redis-metric redis-metric--primary"><span>命令执行速率</span><strong>{{ data.operationsPerSecond }} <small>ops/s</small></strong><em>当前瞬时速率</em></div>
				<div class="redis-metric" :class="{ 'redis-metric--warning': data.evictedKeys > 0 }"><span>淘汰 Key</span><strong>{{ data.evictedKeys }} <small>个</small></strong><em>Redis 启动后累计</em></div>
				<div class="redis-metric"><span>已用 / 峰值</span><strong>{{ data.memoryUsed }} / {{ data.memoryPeak }}</strong></div>
				<div class="redis-metric"><span>内存上限</span><strong>{{ data.memoryLimit }}</strong></div>
				<div class="redis-metric"><span>客户端连接</span><strong>{{ data.connectedClients }}</strong></div>
				<div class="redis-metric"><span>过期 / 拒绝连接</span><strong>{{ data.expiredKeys }} / {{ data.rejectedConnections }}</strong></div>
			</div>
		</div>
	</section>
</template>

<script setup>
import { ThunderboltOutlined } from '@ant-design/icons-vue'

defineProps({ data: { type: Object, required: true } })
</script>

<style scoped lang="less">
	.redis-monitor {
		min-width: 0;
		border: 1px solid #eee;
		border-radius: 8px;

		> header {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: 12px;
			padding: 15px 18px;
			border-bottom: 1px solid #f0f0f0;
		}

		&__title {
			display: flex;
			align-items: center;
			gap: 10px;

			.anticon { color: #e24b46; font-size: 17px; }
			> div { display: flex; flex-direction: column; gap: 2px; }
			strong { color: #333; font-size: 14px; }
			span { color: #aaa; font-size: 10px; }
		}

		&__state {
			color: #398a65;
			font-size: 10px;

			i { display: inline-block; width: 6px; height: 6px; margin-right: 6px; background: #39a970; border-radius: 50%; }

			&--error { color: #d14b46; }
			&--error i { background: #e14f49; }
		}

		&__body {
			display: grid;
			grid-template-columns: 300px minmax(0, 1fr);
			min-height: 210px;
		}

		&__rings {
			display: grid;
			grid-template-columns: repeat(2, 1fr);
			align-items: center;
			gap: 24px;
			padding: 20px 18px;
			border-right: 1px solid #f0f0f0;

			> div { display: flex; min-width: 112px; align-items: center; flex-direction: column; gap: 10px; }
			span { color: #999; font-size: 9px; text-align: center; }
			:deep(.ant-progress-text) { color: #3e3e3e; font-size: 13px; font-weight: 600; }
		}

		&__metrics {
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));

			> div { min-width: 0; padding: 14px 16px; border-right: 1px solid #f0f0f0; border-bottom: 1px solid #f0f0f0; }
			> div:nth-child(2n) { border-right: 0; }
			> div:nth-last-child(-n + 2) { border-bottom: 0; }
		}
	}

	.redis-metric {
		span { display: block; color: #aaa; font-size: 9px; }
		strong { display: block; margin-top: 5px; color: #3d3d3d; font-size: 13px; font-weight: 550; font-variant-numeric: tabular-nums; }
		small { font-size: 9px; font-weight: 500; }
		em { display: block; margin-top: 2px; color: #aaa; font-size: 8px; font-style: normal; }

		&--primary strong { font-size: 18px; }
		&--warning strong { color: #c47b2d; }
	}

	@media (max-width: 620px) {
		.redis-monitor__body { grid-template-columns: 1fr; }
		.redis-monitor__rings { border-right: 0; border-bottom: 1px solid #f0f0f0; }
	}
</style>
