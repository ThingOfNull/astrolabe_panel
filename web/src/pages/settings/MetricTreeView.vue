<script setup lang="ts">
import { NInput, NTag, NTree, type TreeOption } from 'naive-ui';
import { computed, h, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import type { MetricNode, Shape } from '@/api/types';

const props = defineProps<{
  nodes: MetricNode[];
  /** When set, only leaf nodes producing this shape are selectable. */
  filterShape?: Shape;
  selectedPath?: string;
}>();

const emit = defineEmits<{
  (e: 'select', payload: { node: MetricNode; shape: Shape }): void;
}>();

const { t } = useI18n();
const pattern = ref('');

const nodeByPath = computed(() => {
  const map = new Map<string, MetricNode>();
  const walk = (list: MetricNode[]) => {
    for (const n of list) {
      map.set(n.path, n);
      if (n.children?.length) walk(n.children);
    }
  };
  walk(props.nodes ?? []);
  return map;
});

function shapeTagType(s: Shape): 'info' | 'success' | 'warning' | 'default' {
  switch (s) {
    case 'Scalar':
      return 'info';
    case 'TimeSeries':
      return 'success';
    case 'Categorical':
      return 'warning';
    default:
      return 'default';
  }
}

function toTreeOptions(list: MetricNode[]): TreeOption[] {
  return list.map((n) => {
    const shapes = n.shapes ?? [];
    const compatible = !props.filterShape || shapes.includes(props.filterShape);
    const children = n.children?.length ? toTreeOptions(n.children) : undefined;
    return {
      key: n.path,
      label: `${n.label || n.path} (${n.path})`,
      disabled: n.leaf ? !compatible : false,
      children,
      suffix: n.leaf
        ? () =>
            h(
              'div',
              { class: 'flex items-center gap-1 ml-2' },
              shapes.map((s) =>
                h(
                  NTag,
                  {
                    size: 'tiny',
                    round: true,
                    bordered: false,
                    type: shapeTagType(s),
                    style: props.filterShape && s !== props.filterShape ? 'opacity: 0.35' : '',
                  },
                  { default: () => s },
                ),
              ),
            )
        : undefined,
    };
  });
}

const treeData = computed<TreeOption[]>(() => toTreeOptions(props.nodes ?? []));

function onSelectedKeys(keys: Array<string | number>): void {
  const key = keys[0];
  if (key == null) return;
  const node = nodeByPath.value.get(String(key));
  if (!node || !node.leaf) return;
  const shapes = node.shapes ?? [];
  const chosen: Shape | undefined = props.filterShape
    ? shapes.find((s) => s === props.filterShape)
    : shapes[0];
  if (!chosen) return;
  emit('select', { node, shape: chosen });
}
</script>

<template>
  <div class="space-y-2">
    <NInput
      v-model:value="pattern"
      size="small"
      clearable
      :placeholder="t('admin.datasources.searchMetric')"
    />
    <div class="max-h-72 overflow-y-auto rounded-lg border border-[color:var(--astro-admin-border)] p-2">
      <NTree
        block-line
        :data="treeData"
        :pattern="pattern"
        :selected-keys="selectedPath ? [selectedPath] : []"
        :show-irrelevant-nodes="false"
        default-expand-all
        selectable
        @update:selected-keys="onSelectedKeys"
      />
    </div>
  </div>
</template>
