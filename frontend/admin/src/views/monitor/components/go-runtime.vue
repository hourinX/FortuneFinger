<template>
	<section class="go-runtime">
		<div class="go-runtime__headline">
			<article v-for="item in headline" :key="item.label">
				<span>{{ item.label }}</span><strong :class="item.className">{{ item.value }}</strong><small>{{ item.note }}</small>
			</article>
		</div>

		<div class="go-runtime__details">
			<section>
				<header><strong>HTTP 性能</strong><span>当前一分钟窗口</span></header>
				<div class="latency-row"><span>P50<strong>{{ data.p50 }}</strong></span><span>P95<strong>{{ data.p95 }}</strong></span><span>P99<strong>{{ data.p99 }}</strong></span></div>
				<div class="error-row"><span>超时请求</span><strong>{{ data.timeouts }} 次</strong><span>5xx 错误率</span><strong :class="{ danger: data.errorRate >= 1 }">{{ data.errorRate }}%</strong></div>
			</section>
			<section>
				<header><strong>Heap 内存</strong><span>Go Runtime</span></header>
				<div class="heap-bar"><i :style="{ width: heapPercent }"></i></div>
				<div class="heap-values"><span>Alloc<strong>{{ data.heapAlloc }}</strong></span><span>Inuse<strong>{{ data.heapInuse }}</strong></span><span>Sys<strong>{{ data.heapSys }}</strong></span><span>目标<strong>{{ data.heapTarget }}</strong></span></div>
			</section>
			<section>
				<header><strong>GC 与进程</strong><span>{{ data.version }}</span></header>
				<dl><dt>GC 次数</dt><dd>{{ data.gcCount }}</dd><dt>最近暂停</dt><dd>{{ data.gcPause }}</dd><dt>上次 GC</dt><dd>{{ data.lastGc }}</dd><dt>RSS</dt><dd>{{ data.rss }}</dd><dt>线程数</dt><dd>{{ data.threads }}</dd></dl>
			</section>
		</div>
	</section>
</template>

<script setup>
import { computed } from 'vue'
const props = defineProps({ data: { type: Object, required: true } })
const headline = computed(() => [
	{ label: 'Goroutines', value: props.data.goroutines, note: '当前协程' },
	{ label: 'QPS', value: props.data.qps, note: '请求 / 秒' },
	{ label: 'P95 延迟', value: props.data.p95, note: '接口耗时' },
	{ label: '错误率', value: `${props.data.errorRate}%`, note: '5xx 响应', className: props.data.errorRate >= 1 ? 'danger' : 'healthy' },
	{ label: 'HeapAlloc', value: props.data.heapAlloc, note: '已分配堆' },
	{ label: '运行时间', value: props.data.uptime, note: props.data.version },
])
const heapPercent = computed(() => `${Math.min(100, (parseFloat(props.data.heapAlloc) / parseFloat(props.data.heapTarget)) * 100)}%`)
</script>

<style scoped lang="less">
	.go-runtime {
		border: 1px solid #eee;
		border-radius: 8px;

		&__headline {
			display: grid;
			grid-template-columns: repeat(6, minmax(0, 1fr));
			border-bottom: 1px solid #eee;

			article { min-width: 0; padding: 17px 18px; border-right: 1px solid #f0f0f0; }
			article:last-child { border-right: 0; }
			span, small { display: block; color: #aaa; font-size: 10px; }
			strong { display: block; margin: 6px 0 3px; overflow: hidden; color: #333; font-size: 22px; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; font-variant-numeric: tabular-nums; }
			.healthy { color: #2b9467; }
			.danger { color: #df4540; }
		}

		&__details {
			display: grid;
			grid-template-columns: repeat(3, minmax(0, 1fr));

			> section { min-width: 0; padding: 18px; border-right: 1px solid #f0f0f0; }
			> section:last-child { border-right: 0; }
			header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 15px; }
			header strong { color: #444; font-size: 12px; }
			header span { color: #aaa; font-size: 9px; }
		}
	}

	.latency-row {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 8px;

		span { padding: 9px 10px; color: #aaa; font-size: 9px; background: #fafafa; border-radius: 5px; }
		strong { display: block; margin-top: 3px; color: #3d3d3d; font-size: 14px; }
	}

	.error-row {
		display: grid;
		grid-template-columns: 1fr auto 1fr auto;
		gap: 8px;
		margin-top: 13px;
		color: #999;
		font-size: 10px;

		strong { color: #3d3d3d; }
		.danger { color: #df4540; }
	}

	.heap-bar {
		height: 7px;
		margin: 21px 0 17px;
		background: #f0f0f0;
		border-radius: 4px;
		overflow: hidden;

		i { display: block; height: 100%; background: linear-gradient(90deg, #ed6a65, #efaaa7); border-radius: inherit; }
	}

	.heap-values {
		display: grid;
		grid-template-columns: repeat(4, 1fr);

		span { color: #aaa; font-size: 9px; }
		strong { display: block; margin-top: 3px; color: #444; font-size: 11px; }
	}

	dl {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: 9px 12px;
		margin: 0;
		font-size: 10px;

		dt { color: #aaa; }
		dd { margin: 0; color: #444; font-weight: 550; text-align: right; }
	}

	@media (max-width: 1100px) {
		.go-runtime__headline { grid-template-columns: repeat(3, 1fr); }
		.go-runtime__details { grid-template-columns: 1fr; }
		.go-runtime__details > section { border-right: 0; border-bottom: 1px solid #f0f0f0; }
	}
</style>
