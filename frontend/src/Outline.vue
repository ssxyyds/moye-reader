<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown, ChevronRight, ChevronsDownUp, ChevronsUpDown } from '@lucide/vue'

const props = defineProps<{
  headings: { label: string; depth: number }[]
  selected: number
}>()
const emit = defineEmits<{ jump: [index: number] }>()
const folded = defineModel<Set<string>>('folded', { required: true })

type Row = {
  index: number
  key: string
  depth: number
  label: string
  level: number
  branch: boolean
  closed: boolean
  hiddenBy?: number
}

const rows = computed(() => {
  const parents: Row[] = []
  const occurrences = new Map<string, number>()
  return props.headings.map(({ label, depth }, index) => {
    // Use actual ancestors for indentation, including documents that skip heading levels.
    while (parents.length && parents.at(-1)!.depth >= depth) parents.pop()
    const parent = parents.at(-1)
    // A heading path plus sibling occurrence survives edits and insertions above it.
    const path = `${parent?.key ?? ''}/${encodeURIComponent(label)}`
    const occurrence = (occurrences.get(path) ?? 0) + 1
    occurrences.set(path, occurrence)
    const key = `${path}:${occurrence}`
    const row: Row = {
      index,
      key,
      label,
      depth,
      level: parents.length,
      branch: props.headings[index + 1]?.depth > depth,
      closed: folded.value.has(key),
      hiddenBy: parent?.hiddenBy ?? (parent?.closed ? parent.index : undefined),
    }
    parents.push(row)
    return row
  })
})
const visible = computed(() => rows.value.filter((row) => row.hiddenBy === undefined))
const branches = computed(() => rows.value.filter((row) => row.branch))
const current = computed(() => rows.value[props.selected]?.hiddenBy ?? props.selected)
function toggle(row: Row) {
  const next = new Set(folded.value)
  if (row.closed) next.delete(row.key)
  else next.add(row.key)
  folded.value = next
}
</script>

<template>
  <div v-if="branches.length" class="outline-actions">
    <button
      :disabled="branches.every((row) => row.closed)"
      @click="folded = new Set(branches.map((row) => row.key))"
    >
      <ChevronsDownUp />全部收起
    </button>
    <button :disabled="!branches.some((row) => row.closed)" @click="folded = new Set()">
      <ChevronsUpDown />全部展开
    </button>
  </div>
  <div class="outline list">
    <p v-if="!headings.length">本文没有章节标题</p>
    <div
      v-for="row in visible"
      :key="row.key"
      class="outline-row"
      :class="{ chosen: row.index === current }"
      :style="{ paddingLeft: row.level * 14 + 'px' }"
    >
      <button
        v-if="row.branch"
        class="toggle"
        :aria-expanded="!row.closed"
        :title="(row.closed ? '展开：' : '收起：') + row.label"
        @click="toggle(row)"
      >
        <ChevronRight v-if="row.closed" /><ChevronDown v-else />
      </button>
      <button
        class="label"
        :class="{ lead: row.depth === 1 }"
        :title="row.label"
        :aria-current="row.index === current ? 'location' : undefined"
        @click="emit('jump', row.index)"
      >
        <span>{{ row.label }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.outline-actions {
  display: flex;
  margin: -5px 10px 6px;
}
.outline-actions button {
  flex: 1;
  gap: 4px;
  padding: 0 3px;
  font-size: 12px;
}
.outline-actions svg {
  width: 14px;
}
.outline-row {
  display: flex;
  border-radius: 6px;
  margin-bottom: 2px;
}
.outline-row:hover {
  background: var(--hover);
}
.outline-row.chosen {
  color: var(--accent-text);
  background: var(--soft);
}
.outline-row button {
  margin: 0;
  padding: 0;
  min-width: 0;
}
.outline-row .toggle {
  width: 25px;
  justify-content: center;
}
.toggle:hover:not(:disabled) {
  background: color-mix(in srgb, var(--accent) 15%, transparent);
  color: var(--accent-text);
}
.outline-row .label {
  flex: 1;
  padding-right: 7px;
  background: none;
}
.label:only-child {
  margin-left: 25px;
}
.chosen .label {
  color: inherit;
}
</style>
