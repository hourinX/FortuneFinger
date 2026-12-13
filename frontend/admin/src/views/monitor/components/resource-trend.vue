<template>
	<section class="resource-trend">
		<header>
			<div><strong>资源趋势</strong><span>最近 30 次采样</span></div>
			<a-segmented v-model:value="metric" size="small" :options="options" />
		</header>
		<div class="resource-trend__values">
			<div v-for="item in activeSeries" :key="item.key"><i :style="{ background: item.color }"></i><span>{{ item.label }}</span><strong>{{ item.values.at(-1) }}{{ item.unit }}</strong></div>
		</div>
		<div class="resource-trend__canvas">
			<div class="resource-trend__axis"><span>100</span><span>75</span><span>50</span><span>25</span><span>0</span></div>
			<svg viewBox="0 0 900 230" preserveAspectRatio="none" aria-label="服务器资源趋势">
				<defs>
					<linearGradient id="trend-primary" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#ef4b46" stop-opacity=".16" /><stop offset="1" stop-color="#ef4b46" stop-opacity="0" /></linearGradient>
					<linearGradient id="trend-secondary" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#527ed1" stop-opacity=".12" /><stop offset="1" stop-color="#527ed1" stop-opacity="0" /></linearGradient>
				</defs>
				<g class="grid"><line v-for="y in [10, 62.5, 115, 167.5, 220]" :key="y" x1="0" :y1="y" x2="900" :y2="y" /></g>
				<path v-for="(item, index) in activeSeries.slice(0, 2)" :key="`${item.key}-area`" :d="areaPath(item.values)" :fill="index ? 'url(#trend-secondary)' : 'url(#trend-primary)'" />
				<path v-for="item in activeSeries" :key="item.key" :d="linePath(item.values)" fill="none" :stroke="item.color" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke" />
			</svg>
			<div class="resource-trend__labels"><span v-for="label in data.labels" :key="label">{{ label }}</span></div>
		</div>
	</section>
</template>

<script setup>
import { computed, ref } from 'vue'
const props = defineProps({ data: { type: Object, required: true } })
const metric = ref('resource')
const options = [
	{ label: 'CPU / 内存', value: 'resource' },
	{ label: '网络', value: 'network' },
	{ label: '磁盘 I/O', value: 'disk' },
]
const activeSeries = computed(() => {
	if (metric.value === 'network') return [
		{ key: 'networkIn', label: '接收', color: '#ef4b46', values: props.data.networkIn, unit: ' KB/s' },
		{ key: 'networkOut', label: '发送', color: '#527ed1', values: props.data.networkOut, unit: ' KB/s' },
	]
	if (metric.value === 'disk') return [
		{ key: 'diskRead', label: '读取', color: '#ef4b46', values: props.data.diskRead, unit: ' MiB/s' },
		{ key: 'diskWrite', label: '写入', color: '#527ed1', values: props.data.diskWrite, unit: ' MiB/s' },
	]
	return [
		{ key: 'cpu', label: 'CPU', color: '#ef4b46', values: props.data.cpu, unit: '%' },
		{ key: 'memory', label: '内存', color: '#527ed1', values: props.data.memory, unit: '%' },
		{ key: 'load', label: '系统负载', color: '#35a177', values: props.data.load, unit: '%' },
	]
})

function points(values) {
	const last = Math.max(values.length - 1, 1)
	return values.map((value, index) => `${(index / last) * 900},${220 - value * 2.1}`)
}
function linePath(values) {
	return `M ${points(values).join(' L ')}`
}
function areaPath(values) {
	const line = points(values)
	return `M ${line[0]} L ${line.slice(1).join(' L ')} L 900,220 L 0,220 Z`
}
</script>

<style scoped lang="less">
	.resource-trend {
		height: 100%;
		padding: 18px 20px;
		border: 1px solid #eee;
		border-radius: 8px;

		> header {
			display: flex;
			align-items: flex-start;
			justify-content: space-between;
			gap: 16px;

			> div { display: flex; align-items: baseline; gap: 10px; }
			strong { color: #292929; font-size: 14px; }
			span { color: #aaa; font-size: 10px; }
		}

		&__values {
			display: flex;
			align-items: center;
			gap: 24px;
			margin: 16px 0 4px 37px;

			> div { display: flex; align-items: center; gap: 6px; }
			i { width: 7px; height: 7px; border-radius: 50%; }
			span { color: #888; font-size: 11px; }
			strong { color: #333; font-size: 12px; }
		}

		&__canvas {
			position: relative;
			height: 230px;
			padding: 0 0 24px 36px;

			svg { display: block; width: 100%; height: 100%; overflow: visible; }
			.grid line { stroke: #f0f0f0; stroke-width: 1; vector-effect: non-scaling-stroke; }
		}

		&__axis {
			position: absolute;
			inset: 0 auto 25px 0;
			display: flex;
			flex-direction: column;
			justify-content: space-between;
			color: #bbb;
			font-size: 10px;
		}

		&__labels {
			position: absolute;
			right: 0;
			bottom: 0;
			left: 36px;
			display: flex;
			justify-content: space-between;
			color: #aaa;
			font-size: 10px;
		}
	}
</style>
