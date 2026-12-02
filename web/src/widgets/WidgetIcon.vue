<script setup lang="ts">
import { Icon } from '@iconify/vue';
import { computed, ref, watch } from 'vue';

const props = defineProps<{
  type: '' | 'INTERNAL' | 'REMOTE' | 'ICONIFY';
  value: string;
  size?: string;
  fallback?: string;
}>();

const imgFailed = ref(false);
watch(
  () => [props.type, props.value],
  () => {
    imgFailed.value = false;
  },
);

const isIconify = computed(() => props.type === 'ICONIFY' && Boolean(props.value));
const isImage = computed(
  () => (props.type === 'REMOTE' || props.type === 'INTERNAL') && Boolean(props.value) && !imgFailed.value,
);

const dim = computed(() => props.size ?? '28px');

const remoteSrc = computed(() => {
  if (props.type === 'INTERNAL') {
    const clean = props.value.startsWith('/uploads/')
      ? props.value
      : `/uploads/${props.value.replace(/^\/+/, '')}`;
    return clean;
  }
  return props.value;
});
</script>

<template>
  <span
    class="inline-flex items-center justify-center overflow-hidden"
    :style="{ width: dim, height: dim }"
  >
    <Icon
      v-if="isIconify"
      :icon="value"
      :width="dim"
      :height="dim"
    />
    <img
      v-else-if="isImage"
      :src="remoteSrc"
      :alt="value"
      class="h-full w-full object-contain"
      loading="lazy"
      @error="imgFailed = true"
    >
    <Icon
      v-else
      :icon="fallback ?? 'mdi:application-outline'"
      :width="dim"
      :height="dim"
    />
  </span>
</template>
