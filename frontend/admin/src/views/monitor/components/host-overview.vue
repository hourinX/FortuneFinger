<template>
	<section class="host-overview">
		<header>
			<div><strong>主机与进程</strong><span>系统概览与资源热点</span></div>
			<a-tag>{{ data.osTag || data.os }}</a-tag>
		</header>

		<div class="host-overview__body">
			<div class="host-overview__identity">
				<div>
					<span>当前主机</span>
					<strong>{{ data.hostname }}</strong>
					<small>{{ data.os }} · {{ data.kernel }}</small>
				</div>
				<div class="host-overview__summary">
					<div><strong>{{ data.uptime }}</strong><span>持续运行</span></div>
					<div><strong>{{ data.processes }}</strong><span>进程数量</span></div>
				</div>
			</div>

			<div class="host-overview__details">
				<div class="host-overview__facts">
					<div><span>应用版本</span><strong>{{ data.applicationVersion }}</strong></div>
					<div><span>启动时间</span><strong>{{ data.startedAt }}</strong></div>
					<div><span>系统时区</span><strong>{{ data.timezone }}</strong></div>
					<div>
						<span>文件描述符</span>
						<strong>{{ data.fileDescriptors }}{{ data.fileDescriptorLimit ? ` / ${data.fileDescriptorLimit}` : '' }}</strong>
					</div>
				</div>

				<div class="host-overview__processes">
					<div class="host-overview__process-head">
						<strong>进程占用</strong>
					</div>
					<div class="host-overview__process-columns">
						<span>进程</span>
						<span>CPU</span>
						<span>内存</span>
					</div>
					<div v-for="process in data.topProcesses" :key="process.name" class="process-row">
						<strong>{{ process.name }}</strong>
						<span>{{ process.cpu }}%</span>
						<span>{{ process.memory }}%</span>
					</div>
				</div>
			</div>
		</div>
	</section>
</template>

<script setup>
defineProps({ data: { type: Object, required: true } })
</script>

<style scoped lang="less">
	.host-overview {
		display: flex;
		flex-direction: column;
		height: 100%;
		border: 1px solid #eee;
		border-radius: 8px;

		> header {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: 16px;
			padding: 15px 18px;
			border-bottom: 1px solid #f0f0f0;

			> div { display: flex; align-items: baseline; gap: 10px; }
			strong { color: #333; font-size: 14px; }
			span { color: #aaa; font-size: 10px; }
		}

		&__body {
			display: flex;
			flex: 1;
			flex-direction: column;
			min-height: 0;
			padding: 17px 18px;
		}

		&__identity {
			display: flex;
			align-items: center;
			justify-content: space-between;
			gap: 20px;
			padding-bottom: 15px;
			border-bottom: 1px solid #f1f1f1;

			> div:first-child { min-width: 0; }
			span { display: block; color: #aaa; font-size: 9px; }
			> div:first-child > strong { display: block; margin-top: 3px; overflow: hidden; color: #303030; font-size: 15px; text-overflow: ellipsis; white-space: nowrap; }
			small { display: block; margin-top: 4px; overflow: hidden; color: #929292; font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
		}

		&__summary {
			display: flex;
			flex: none;
			gap: 22px;
			text-align: right;

			strong { display: block; color: #444; font-size: 11px; font-weight: 600; white-space: nowrap; }
			span { margin-top: 3px; }
		}

		&__facts {
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));

			> div { min-width: 0; padding: 10px 0; border-bottom: 1px solid #f1f1f1; }
			> div:nth-child(2n) { border-right: 0; }
			> div:nth-child(odd) { padding-right: 16px; }
			> div:nth-child(even) { padding-left: 16px; border-left: 1px solid #f1f1f1; }
			> div:nth-last-child(-n + 2) { padding-bottom: 0; border-bottom: 0; }
			span { display: block; color: #aaa; font-size: 9px; }
			strong { display: block; margin-top: 3px; overflow: hidden; color: #414141; font-size: 10px; font-weight: 550; text-overflow: ellipsis; white-space: nowrap; }
		}

		&__details {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(190px, 0.8fr);
			gap: 20px;
			margin-top: 10px;
		}

		&__processes {
			padding-left: 18px;
			border-left: 1px solid #f0f0f0;
		}

		&__process-head {
			display: flex;
			align-items: center;
			justify-content: space-between;
			margin-bottom: 7px;

			strong { color: #555; font-size: 11px; }
			span { color: #aaa; font-size: 9px; }
		}

		&__process-columns {
			display: grid;
			grid-template-columns: minmax(0, 1fr) 48px 48px;
			padding-bottom: 5px;
			border-bottom: 1px solid #ececec;

			span { color: #aaa; font-size: 9px; }
			span:not(:first-child) { text-align: right; }
		}
	}

	.process-row {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 48px 48px;
		align-items: center;
		min-height: 30px;
		border-bottom: 1px solid #f4f4f4;

		&:last-child { border-bottom: 0; }
		> span { color: #555; font-size: 10px; font-variant-numeric: tabular-nums; text-align: right; }
		> strong { overflow: hidden; color: #4b4b4b; font-size: 10px; font-weight: 550; text-overflow: ellipsis; white-space: nowrap; }
	}

	@media (max-width: 620px) {
		.host-overview__identity { align-items: flex-start; flex-direction: column; }
		.host-overview__summary { width: 100%; justify-content: space-between; text-align: left; }
		.host-overview__details { grid-template-columns: 1fr; }
		.host-overview__processes { padding-top: 12px; padding-left: 0; border-top: 1px solid #f0f0f0; border-left: 0; }
		.host-overview__facts { grid-template-columns: 1fr; }
		.host-overview__facts > div { padding-right: 0; padding-left: 0; border-right: 0; border-bottom: 1px solid #f1f1f1; border-left: 0; }
		.host-overview__facts > div:last-child { border-bottom: 0; }
	}
</style>
