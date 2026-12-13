<template>
	<section class="dependency-monitor">
		<header>
			<div class="dependency-monitor__title">
				<database-outlined />
				<div><strong>MySQL</strong><span>数据库连接池与查询状态</span></div>
			</div>
			<div class="dependency-monitor__state" :class="{ 'dependency-monitor__state--error': data.status !== 'healthy' }"><i></i>{{ data.status === 'healthy' ? '连接正常' : '连接异常' }} · {{ data.latency }}</div>
		</header>

		<div class="dependency-monitor__body">
			<div class="dependency-monitor__rings">
				<div>
					<a-progress type="circle" :percent="poolUsage" :width="78" :stroke-width="8" stroke-color="#4f7fd2" />
					<span>连接池占用</span>
				</div>
				<div>
					<a-progress type="circle" :percent="data.bufferPoolHitRate" :width="78" :stroke-width="8" stroke-color="#37a675" />
					<span>Buffer Pool 命中</span>
				</div>
			</div>

			<div class="dependency-monitor__metrics">
				<div class="metric-cell metric-cell--primary"><span>查询速率</span><strong>{{ data.queriesPerSecond }} <small>q/s</small></strong><em>当前采样速率</em></div>
				<div class="metric-cell" :class="{ 'metric-cell--warning': data.slowQueries > 0 }"><span>慢查询</span><strong>{{ data.slowQueries }} <small>条</small></strong><em>MySQL 启动后累计</em></div>
				<div class="metric-cell"><span>打开 / 上限</span><strong>{{ data.pool.open }} / {{ data.pool.max }}</strong></div>
				<div class="metric-cell"><span>使用中 / 空闲</span><strong>{{ data.pool.inUse }} / {{ data.pool.idle }}</strong></div>
				<div class="metric-cell"><span>连接池等待</span><strong>{{ data.pool.wait }} 次 · {{ data.pool.waitDuration }}</strong></div>
				<div class="metric-cell"><span>锁等待 / 拒绝连接</span><strong>{{ data.lockWaits }} / {{ data.connectionsRejected }}</strong></div>
			</div>
		</div>
	</section>
</template>

<script setup>
import { computed } from 'vue'
import { DatabaseOutlined } from '@ant-design/icons-vue'

const props = defineProps({ data: { type: Object, required: true } })
const poolUsage = computed(() => {
	if (!props.data.pool.max) return 0
	return Number(((props.data.pool.open / props.data.pool.max) * 100).toFixed(1))
})
</script>

<style scoped lang="less">
	.dependency-monitor {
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

	.metric-cell {
		span { display: block; color: #aaa; font-size: 9px; }
		strong { display: block; margin-top: 5px; color: #3d3d3d; font-size: 13px; font-weight: 550; font-variant-numeric: tabular-nums; }
		small { font-size: 9px; font-weight: 500; }
		em { display: block; margin-top: 2px; color: #aaa; font-size: 8px; font-style: normal; }

		&--primary strong { font-size: 18px; }
		&--warning strong { color: #c47b2d; }
	}

	@media (max-width: 620px) {
		.dependency-monitor__body { grid-template-columns: 1fr; }
		.dependency-monitor__rings { border-right: 0; border-bottom: 1px solid #f0f0f0; }
	}
</style>
