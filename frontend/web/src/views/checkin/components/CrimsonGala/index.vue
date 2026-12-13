<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch } from "vue";
import { useRoute } from "vue-router";
import gsap from "gsap";
import EventBrand from "@/components/EventBrand.vue";
import QrCodeImage from "../QrCodeImage.vue";
import Atmosphere from "./Atmosphere.vue";
import {
  createCheckinTemplateState,
  type CheckinTemplateProps,
} from "../../useCheckin";

const props = defineProps<CheckinTemplateProps>();
const {
  event,
  countdown,
  closed,
  qrActive,
  status,
  refreshSeconds,
  refreshProgress,
  refreshVersion,
  attendance,
  hasTotal,
} = createCheckinTemplateState(props);
const route = useRoute();
const preview = computed(() => route.query.preview === "1");
const root = ref<HTMLElement>();
const count = ref<HTMLElement>();
const accepting = computed(() => qrActive.value && !closed.value);
const ringColors = ["#c99a46", "#b98250", "#d6ad65"];
const lapIndex = computed(() => refreshVersion.value);
const currentRingColor = computed(
  () => ringColors[lapIndex.value % ringColors.length],
);
const baseRingColor = computed(
  () => ringColors[(lapIndex.value - 1 + ringColors.length) % ringColors.length],
);
const stateLabel = computed(() =>
  status.value === "pending"
    ? "静候开场"
    : closed.value
      ? "签到已结束"
      : "正在签到 · 欢迎入场",
);
const year = computed(() => new Date(event.deadline).getFullYear());
let context: gsap.Context | undefined;
let countTween: gsap.core.Tween | undefined;

onMounted(() => {
  if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  context = gsap.context(() => {
    gsap.from("[data-enter]", {
      opacity: 0,
      y: 24,
      duration: 1.4,
      stagger: 0.14,
      ease: "power3.out",
      clearProps: "transform,opacity",
    });
  }, root.value);
});
watch(
  () => event.checkedIn,
  (value, oldValue) => {
    if (
      value <= oldValue ||
      !count.value ||
      matchMedia("(prefers-reduced-motion: reduce)").matches
    )
      return;
    countTween?.kill();
    countTween = gsap.fromTo(
      count.value,
      { color: "#fff7de" },
      { color: "#edc990", duration: 1.5 },
    );
  },
);
onBeforeUnmount(() => {
  countTween?.kill();
  context?.revert();
});
</script>

<template>
  <main ref="root" class="crimson-gala">
    <Atmosphere />
    <header class="masthead" data-enter>
      <EventBrand />
      <span class="edition">年度盛典 · 嘉宾签到</span>
      <span class="live-state"
        ><i :class="{ active: accepting }"></i>{{ stateLabel }}</span
      >
    </header>

    <div class="stage">
      <section class="invitation">
        <div class="eyebrow" data-enter>
          <span></span>{{ year }} · 时 光 镌 刻，荣 耀 同 行
        </div>
        <h1 data-enter>
          <span class="title-shadow" aria-hidden="true">此刻相聚<br />共赴新程</span>
          <span class="title-text">此刻相聚<br /><span class="title-gold">共赴新程</span></span>
        </h1>
        <div class="dedication" data-enter>
          <span class="seal">盛会<br />有你</span>
          <div>
            <p>{{ event.title }}</p>
            <span>{{ event.description }}</span>
          </div>
        </div>

        <div class="gathering" data-enter>
          <section class="attendance">
            <p class="label">已赴此约 <span>GUESTS ARRIVED</span></p>
            <div class="count">
              <strong ref="count">{{ event.checkedIn }}</strong
              ><span
                >位<span v-if="hasTotal"> / {{ event.total }} 位</span></span
              >
            </div>
            <div
              v-if="hasTotal"
              class="attendance-line"
              role="progressbar"
              aria-label="签到进度"
              :aria-valuenow="attendance"
              aria-valuemin="0"
              aria-valuemax="100"
            >
              <i :style="{ width: `${attendance}%` }"></i>
            </div>
            <p class="caption">
              {{
                hasTotal
                  ? `${attendance}% 的伙伴已抵达现场`
                  : "每一份到来，都让今夜更完整"
              }}
            </p>
          </section>
          <section class="deadline">
            <p class="label">
              {{
                status === "pending"
                  ? "签到截止倒计时"
                  : closed
                    ? "本场签到已结束"
                    : "距离签到结束"
              }}
            </p>
            <div class="clock" aria-label="签到截止倒计时">
              <template v-for="(part, index) in countdown" :key="index">
                <i v-if="index">:</i>
                <span
                  >{{ part
                  }}<small>{{ ["时", "分", "秒"][index] }}</small></span
                >
              </template>
            </div>
            <p class="caption">
              {{ closed ? "请留步，精彩即将继续" : "留一点期待，赴一场相聚" }}
            </p>
          </section>
        </div>
      </section>

      <div class="admission-wrap" data-enter>
        <section class="admission" aria-label="扫码签到入场券">
          <div class="ticket-top">
            <span>INVITATION</span><span>入 场 凭 证</span>
          </div>
          <div class="ticket-body">
            <span class="ticket-kicker">席位已备 · 恭迎莅临</span>
            <h2>{{ closed ? "相聚仍在继续" : "扫码，入席" }}</h2>
            <div class="qr-frame">
              <svg class="qr-progress" viewBox="0 0 300 300" aria-hidden="true">
                <rect
                  class="track"
                  x="4"
                  y="4"
                  width="292"
                  height="292"
                  rx="14"
                />
                <rect
                  v-if="accepting && lapIndex > 0"
                  class="elapsed-base"
                  x="4"
                  y="4"
                  width="292"
                  height="292"
                  rx="14"
                  pathLength="100"
                  stroke-dasharray="100 100"
                  :style="{ stroke: baseRingColor }"
                />
                <rect
                  :key="lapIndex"
                  class="elapsed"
                  x="4"
                  y="4"
                  width="292"
                  height="292"
                  rx="14"
                  pathLength="100"
                  :stroke-dasharray="`${accepting ? 100 - refreshProgress : 0} 100`"
                  :style="{ stroke: currentRingColor }"
                />
              </svg>
              <div class="qr-paper">
                <QrCodeImage
                  v-if="accepting && props.qr.value"
                  :value="props.qr.value"
                />
                <div v-else class="qr-placeholder">
                  <svg
                    v-if="accepting"
                    class="qr-brackets"
                    viewBox="0 0 64 64"
                    fill="none"
                    aria-hidden="true"
                  >
                    <path
                      d="M22 8H8v14M42 8h14v14M8 42v14h14M56 42v14H42M25 25h14v14H25z"
                      stroke="currentColor"
                      stroke-width="2"
                    />
                  </svg>
                  <svg
                    v-else
                    class="qr-seal"
                    viewBox="0 0 72 72"
                    fill="none"
                    aria-hidden="true"
                  >
                    <path
                      d="M36 18c1.5 10.5 7.8 16.8 18 18-10.2 1.2-16.5 7.5-18 18-1.5-10.5-7.8-16.8-18-18 10.2-1.2 16.5-7.5 18-18Z"
                      fill="currentColor"
                      opacity="0.14"
                    />
                    <path
                      d="M36 18c1.5 10.5 7.8 16.8 18 18-10.2 1.2-16.5 7.5-18 18-1.5-10.5-7.8-16.8-18-18 10.2-1.2 16.5-7.5 18-18Z"
                      stroke="currentColor"
                      stroke-width="0.7"
                      stroke-linejoin="round"
                    />
                  </svg>
                  <strong>{{
                    status === "pending"
                      ? "签到尚未开始"
                      : closed
                        ? "已停止签到"
                        : preview
                          ? "签到二维码"
                          : "二维码加载中"
                  }}</strong>
                  <small v-if="preview && accepting">演示占位 · 不可扫描</small>
                </div>
              </div>
            </div>
            <div
              class="refresh-status"
              role="progressbar"
              aria-label="二维码刷新剩余进度"
              :aria-valuenow="accepting ? Math.round(refreshProgress) : 0"
              aria-valuemin="0"
              aria-valuemax="100"
            >
              <span>{{ accepting ? "签到码自动更新" : "签到码暂不可用" }}</span>
              <strong v-if="accepting"
                >{{ refreshSeconds }}<small> 秒</small></strong
              >
            </div>
          </div>
          <div class="ticket-stub">
            <span class="ticket-flower" aria-hidden="true">★</span>
            <div>
              <strong>{{
                closed ? "感谢每一位如约而至的你" : "打开手机扫一扫，留下此刻"
              }}</strong>
              <p>一场盛会，因你而完整</p>
            </div>
          </div>
        </section>
      </div>
    </div>

    <footer class="colophon" data-enter>
      <span>GOOD COMPANY. GREAT MOMENTS.</span>
      <span class="footer-rule"></span>
      <span>相聚有时 · 精彩无尽</span>
    </footer>
  </main>
</template>

<style scoped>
.crimson-gala {
  position: relative;
  isolation: isolate;
  display: flex;
  flex-direction: column;
  height: 100dvh;
  overflow-x: hidden;
  overflow-y: auto;
  padding: 3.8vh 5vw 3vh;
  color: #f5dfbb;
  background: #200407;
  font-family: "Sora Variable", "Microsoft YaHei", sans-serif;
}
.masthead,
.stage,
.colophon {
  position: relative;
  z-index: 1;
}
.masthead {
  display: flex;
  align-items: center;
  gap: 28px;
}
.edition {
  padding-left: 26px;
  border-left: 1px solid #d4a36a35;
  color: #c6937f;
  font-size: clamp(9px, 0.65vw, 14px);
  letter-spacing: 0.2em;
}
.live-state {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-left: auto;
  color: #dab5a2;
  font-size: clamp(11px, 0.75vw, 16px);
}
.live-state i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: #957260;
}
.live-state i.active {
  background: #f4cc82;
  box-shadow: 0 0 12px #f4cc8270;
}
.stage {
  flex: 1;
  display: grid;
  grid-template-columns: 1.55fr 1fr;
  gap: 7vw;
  align-items: center;
  padding: 6vh 5vw 12vh;
}
.eyebrow {
  display: flex;
  align-items: center;
  gap: 18px;
  font-family:
    "Source Han Serif SC", "Noto Serif SC", "思源宋体", "Songti SC", "SimSun",
    serif;
  font-size: clamp(13px, 1vw, 22px);
  font-weight: 500;
  color: #ddb887;
  letter-spacing: 0.24em;
}
.eyebrow > span {
  width: 36px;
  height: 1px;
  background: #d8ad62;
}
h1 {
  position: relative;
  width: fit-content;
  margin: 3vh 0 4vh;
  font-family: "STXingkai", "华文行楷", "KaiTi", "楷体", serif;
  font-size: clamp(68px, 7.4vw, 175px);
  line-height: 1.18;
  font-weight: 400;
  letter-spacing: 0.05em;
  color: #f3d7a0;
  text-shadow: 0 4px 24px #26000480;
}
.title-text {
  position: relative;
  z-index: 1;
  display: block;
}
.title-shadow {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 0;
  display: block;
  color: rgb(6 0 1 / 48%);
  white-space: nowrap;
  filter: blur(3px);
  transform-origin: top left;
  transform: translate(0.3em, 0.3em) scale(0.94);
  pointer-events: none;
  user-select: none;
}
.title-gold {
  background: linear-gradient(
    125deg,
    #dcab57 0%,
    #f8dc9b 30%,
    #eabf6e 58%,
    #f8e6b2 80%,
    #d7a44c 100%
  );
  background-clip: text;
  -webkit-text-fill-color: transparent;
  text-shadow: none;
}
h1 > i {
  position: absolute;
  bottom: 0.1em;
  right: -0.6em;
  font-style: normal;
  font-size: 0.65em;
  color: #cb9360;
}
.dedication {
  display: flex;
  align-items: center;
  gap: 20px;
}
.seal {
  flex-shrink: 0;
  border: 2px solid #d4a36ab3;
  padding: 8px;
  font-family:
    "方正小篆体", "FZXiaoZhuanTi", "汉仪篆书", "STKaiti", "华文楷体", "KaiTi",
    "楷体", serif;
  font-size: 19px;
  line-height: 1.05;
  letter-spacing: 0;
  color: #e5b67d;
  -webkit-text-stroke: 0.8px currentColor;
}
.dedication p {
  margin: 0 0 8px;
  font-family:
    "Source Han Serif SC", "Noto Serif SC", "思源宋体", "Songti SC", "SimSun",
    serif;
  font-size: clamp(19px, 1.45vw, 32px);
  font-weight: 600;
  letter-spacing: 0.22em;
}
.dedication div > span {
  display: block;
  max-width: 36em;
  font-size: clamp(11px, 0.75vw, 16px);
  line-height: 1.9;
  color: #c19788;
}
.gathering {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 2.5vw;
  margin-top: 5vh;
  padding-top: 3vh;
  border-top: 1px solid #e6bb792b;
}
.label {
  margin: 0 0 10px;
  font-size: clamp(12px, 0.85vw, 18px);
  color: #dfb8a0;
}
.label > span {
  margin-left: 8px;
  font-size: 8px;
  letter-spacing: 0.12em;
  opacity: 0.5;
}
.count {
  display: flex;
  align-items: baseline;
  gap: 14px;
}
.count > strong {
  color: #edc990;
  font-size: clamp(38px, 3.4vw, 80px);
  font-weight: 400;
  line-height: 1.3;
  font-variant-numeric: tabular-nums;
}
.count > span {
  font-size: 12px;
  color: #c39782;
}
.attendance-line {
  height: 2px;
  margin-top: 12px;
  background: #e4bd8720;
}
.attendance-line > i {
  display: block;
  height: 100%;
  background: linear-gradient(90deg, #a76b34, #f3d7a0);
  transition: width 0.8s ease;
}
.caption {
  margin: 12px 0 0;
  font-size: clamp(10px, 0.65vw, 14px);
  color: #b7897b;
}
.deadline {
  border-left: 1px solid #e6bb792b;
  padding-left: 2.5vw;
}
.clock {
  display: flex;
  align-items: baseline;
  gap: 9px;
  padding-top: 8px;
  font-size: clamp(22px, 2.05vw, 48px);
  font-variant-numeric: tabular-nums;
  font-weight: 300;
}
.clock i {
  font-style: normal;
  color: #af785a;
}
.clock small {
  margin-left: 4px;
  font-size: 9px;
  color: #b7897b;
}
.clock > span {
  white-space: nowrap;
}
.admission-wrap {
  position: relative;
  justify-self: center;
  width: min(100%, 380px);
  border-radius: 8px;
  perspective: 1200px;
}
.admission-wrap::after {
  content: "";
  position: absolute;
  z-index: -1;
  inset: 6% 0 2%;
  border-radius: 50%;
  background: radial-gradient(
    ellipse at 46% 48%,
    rgb(50 0 0 / 62%),
    rgb(50 0 0 / 26%) 52%,
    transparent 72%
  );
  filter: blur(26px);
  transform: translate(16px, 30px);
  pointer-events: none;
}
.admission {
  position: relative;
  overflow: hidden;
  color: #5a3e28;
  font-family: "Songti SC", "SimSun", "Times New Roman", serif;
  border: 1px solid rgb(139 107 61 / 32%);
  border-radius: 8px;
  background: #ebd6a8;
  -webkit-mask-image:
    radial-gradient(circle 14px at 0 50%, transparent 13px, #000 14px),
    radial-gradient(circle 14px at 100% 50%, transparent 13px, #000 14px);
  mask-image:
    radial-gradient(circle 14px at 0 50%, transparent 13px, #000 14px),
    radial-gradient(circle 14px at 100% 50%, transparent 13px, #000 14px);
  -webkit-mask-composite: source-in;
  mask-composite: intersect;
  transform: rotateY(12deg) rotateX(4deg) rotateZ(-2deg);
  animation: ticket-float 12s ease-in-out infinite;
}
.admission::before {
  content: "";
  position: absolute;
  z-index: 2;
  inset: 0;
  pointer-events: none;
  background:
    linear-gradient(
      90deg,
      rgb(255 255 255 / 24%) 0%,
      rgb(255 255 255 / 0%) 32%
    ),
    radial-gradient(
      ellipse 62% 38% at 28% 4%,
      rgb(255 255 255 / 22%),
      transparent 72%
    );
  mix-blend-mode: soft-light;
}
.admission::after {
  content: "";
  position: absolute;
  z-index: 2;
  inset: 0;
  pointer-events: none;
  background:
    linear-gradient(
      96deg,
      rgb(255 255 255 / 0) 0%,
      rgb(255 255 255 / 0) 42%,
      rgb(74 36 14 / 9%) 72%,
      rgb(58 26 8 / 20%) 100%
    ),
    linear-gradient(
      180deg,
      rgb(58 26 8 / 10%) 0%,
      rgb(58 26 8 / 0) 14%,
      rgb(58 26 8 / 0) 78%,
      rgb(58 26 8 / 14%) 100%
    );
  mix-blend-mode: multiply;
}
.ticket-top {
  display: flex;
  justify-content: space-between;
  padding: 18px 24px 14px;
  border-bottom: 2px dashed rgb(139 107 61 / 30%);
  color: #8b6b3d;
  font-family: "Songti SC", "SimSun", "Times New Roman", serif;
  font-size: 10px;
  letter-spacing: 0.24em;
}
.ticket-body {
  padding: 28px 34px 22px;
  text-align: center;
  background: radial-gradient(
    ellipse 78% 62% at 30% 0%,
    rgb(255 255 255 / 38%),
    transparent 72%
  );
}
.ticket-kicker {
  color: #8b6b3d;
  font-size: 11px;
  letter-spacing: 0.24em;
}
h2 {
  margin: 12px 0 26px;
  color: #5a3e28;
  font-family: "Songti SC", "SimSun", serif;
  font-size: clamp(25px, 1.8vw, 38px);
  font-weight: 400;
  letter-spacing: 0.18em;
  text-shadow: 0 1px 0 rgb(255 255 255 / 70%);
}
.qr-frame {
  position: relative;
  display: grid;
  place-items: center;
  padding: 12px;
  aspect-ratio: 1;
}
.qr-progress {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  fill: none;
  stroke-width: 2;
  stroke-linecap: round;
  pointer-events: none;
}
.track {
  stroke: #d5c29a;
}
.elapsed {
  transition: stroke-dasharray 0.25s linear;
}
.qr-paper {
  display: grid;
  place-items: center;
  width: 90%;
  aspect-ratio: 1;
  overflow: hidden;
  border-radius: 12px;
  background: #f8f5ee;
  box-shadow:
    inset 0 4px 15px rgb(0 0 0 / 8%),
    inset 0 -1px 0 rgb(255 255 255 / 55%);
}
.qr-paper :deep(.qr-code-image) {
  width: 90%;
  border-radius: 12px;
}
.qr-paper :deep(.qr-code-image__brand) {
  width: 13%;
  padding: 1.2%;
  border-radius: 24%;
  background: #faf7f2;
  box-shadow:
    0 0 0 3px rgb(250 247 242 / 96%),
    0 0 0 4px rgb(139 107 61 / 22%),
    0 3px 9px rgb(74 36 14 / 18%);
  filter: none;
}
.qr-placeholder {
  display: flex;
  align-items: center;
  flex-direction: column;
  gap: 12px;
  padding: 9%;
  color: #8c6e46;
}
.qr-brackets {
  width: 52px;
  margin-bottom: 8px;
  color: #a98a5c;
}
.qr-seal {
  width: 34px;
  margin-bottom: 10px;
  color: #b08d57;
  animation: seal-breathe 7s ease-in-out infinite;
}
.qr-placeholder strong {
  color: #8c6e46;
  font-family: "Songti SC", "SimSun", serif;
  font-size: 15px;
  font-weight: 400;
  letter-spacing: 0.24em;
}
.qr-placeholder small {
  font-size: 10px;
  letter-spacing: 0.12em;
  color: #a99a86;
}
.refresh-status {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-top: 16px;
  font-size: 11px;
  letter-spacing: 0.16em;
  color: #997957;
}
.refresh-status strong {
  color: #704527;
  font-weight: 400;
  font-size: 20px;
  font-variant-numeric: tabular-nums;
}
.refresh-status small {
  font-size: 10px;
}
.ticket-stub {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 14px;
  padding: 22px 16px;
  border-top: 2px dashed rgb(139 107 61 / 30%);
  background: linear-gradient(
    180deg,
    rgb(255 255 255 / 18%),
    rgb(196 168 120 / 22%)
  );
  color: #8c6e46;
  transform-origin: top center;
  transform: perspective(900px) rotateX(8deg);
}
.ticket-stub::before {
  content: "";
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  height: 16px;
  background: linear-gradient(180deg, rgb(58 30 8 / 24%), transparent);
  pointer-events: none;
}
.ticket-flower {
  display: inline-block;
  font-size: 20px;
  color: #b08d57;
  animation: flower-twinkle 5s ease-in-out infinite;
}
.ticket-stub strong {
  color: #5a3e28;
  font-family: "Songti SC", "SimSun", serif;
  font-size: 12px;
  font-weight: 400;
  letter-spacing: 0.18em;
}
.ticket-stub p {
  margin: 6px 0 0;
  font-size: 10px;
  letter-spacing: 0.24em;
  color: #a08a6a;
}
.colophon {
  display: flex;
  align-items: center;
  gap: 24px;
  color: #c29276;
  font-size: 10px;
  letter-spacing: 0.2em;
}
.footer-rule {
  height: 1px;
  flex: 1;
  background: #e3bc7625;
}
@keyframes ticket-float {
  0%,
  100% {
    transform: rotateY(12deg) rotateX(4deg) rotateZ(-2deg) translateY(0);
  }

  50% {
    transform: rotateY(12deg) rotateX(4deg) rotateZ(-2deg) translateY(-8px);
  }
}

@keyframes seal-breathe {
  0%,
  100% {
    opacity: 0.8;
    transform: scale(1);
  }

  50% {
    opacity: 1;
    transform: scale(1.04);
  }
}

@keyframes flower-twinkle {
  0%,
  100% {
    opacity: 0.55;
  }

  50% {
    opacity: 1;
  }
}

@media (min-width: 2000px) {
  .admission-wrap {
    width: min(100%, 20vw);
  }
}
@media (max-width: 850px) {
  .crimson-gala {
    padding: 25px 24px;
  }
  .edition {
    display: none;
  }
  .stage {
    grid-template-columns: 1fr;
    padding: 55px 0 65px;
    gap: 45px;
  }
  .invitation {
    max-width: 550px;
    margin: auto;
  }
  h1 {
    font-size: clamp(62px, 13vw, 100px);
  }
  .gathering {
    gap: 20px;
  }
  .deadline {
    padding-left: 20px;
  }
  .clock {
    gap: 5px;
    font-size: 21px;
  }
  .clock small {
    display: block;
    margin-top: 5px;
    margin-left: 0;
  }
  .label > span {
    display: none;
  }
  .admission-wrap {
    width: min(100%, 340px);
  }
  .admission {
    animation: none;
    transform: none;
  }
  .ticket-stub {
    transform: none;
  }
  .colophon {
    font-size: 8px;
    gap: 12px;
    letter-spacing: 0.08em;
  }
}

@media (prefers-reduced-motion: reduce) {
  .admission,
  .qr-seal,
  .ticket-flower {
    animation: none;
  }
}
</style>
