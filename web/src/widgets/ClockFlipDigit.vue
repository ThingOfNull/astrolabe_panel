<script setup lang="ts">
import { computed, ref, watch } from 'vue';

const props = defineProps<{
  /** Single digit 0-9 */
  digit: string;
  /** Cell height in px */
  heightPx: number;
}>();

const safe = computed(() => (/^\d$/.test(props.digit) ? props.digit : '0'));
const prevDigit = ref(safe.value);
const flipping = ref(false);
let flipTimer: ReturnType<typeof setTimeout> | null = null;

watch(safe, (next, old) => {
  if (next === old) return;
  prevDigit.value = old;
  flipping.value = true;
  if (flipTimer) clearTimeout(flipTimer);
  flipTimer = setTimeout(() => {
    flipping.value = false;
    prevDigit.value = next;
  }, 240);
});

const boxStyle = computed((): Record<string, string> => {
  const h = Math.max(24, props.heightPx);
  const w = Math.round(h * 0.64);
  const fs = Math.round(h * 0.56);
  return {
    width: `${w}px`,
    height: `${h}px`,
    fontSize: `${fs}px`,
  };
});
</script>

<template>
  <div
    class="clock-flip-digit relative overflow-hidden rounded-lg border border-white/15 shadow-md"
    :style="boxStyle"
  >
    <!-- Static underlying digit prevents any blank frame during animation -->
    <span
      class="astro-mono-num absolute inset-0 flex items-center justify-center font-semibold leading-none text-[color:var(--astro-text-primary)]"
    >
      {{ safe }}
    </span>
    <!-- Smooth overlapping cross-slide for outgoing digit -->
    <span
      v-if="flipping"
      class="clock-flip-outgoing astro-mono-num absolute inset-0 flex items-center justify-center font-semibold leading-none text-[color:var(--astro-text-primary)]"
    >
      {{ prevDigit }}
    </span>
    <!-- Center mechanical split-flap hinge line -->
    <span
      class="pointer-events-none absolute inset-x-0 top-1/2 z-10 h-px -translate-y-1/2 bg-black/45 shadow-[0_1px_0_rgba(255,255,255,0.08)]"
    />
  </div>
</template>

<style scoped>
.clock-flip-digit {
  background: linear-gradient(
    180deg,
    rgba(255, 255, 255, 0.07) 0%,
    rgba(12, 16, 26, 0.58) 50%,
    rgba(8, 12, 20, 0.72) 100%
  );
  border-color: rgba(255, 255, 255, 0.12);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.14),
    inset 0 -1px 0 rgba(0, 0, 0, 0.35),
    0 5px 12px -4px rgba(0, 0, 0, 0.45);
}

:root[data-theme='light'] .clock-flip-digit {
  background: linear-gradient(
    180deg,
    rgba(255, 255, 255, 0.88) 0%,
    rgba(241, 247, 255, 0.72) 50%,
    rgba(232, 242, 252, 0.82) 100%
  );
  border-color: rgba(255, 255, 255, 0.92);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 1),
    0 4px 10px -3px rgba(15, 23, 42, 0.14);
}

.clock-flip-outgoing {
  background: inherit;
  animation: flipOut 230ms cubic-bezier(0.4, 0, 0.2, 1) forwards;
}

@keyframes flipOut {
  0% {
    opacity: 1;
    transform: translateY(0) scaleY(1);
  }
  100% {
    opacity: 0;
    transform: translateY(-28%) scaleY(0.7);
  }
}
</style>
