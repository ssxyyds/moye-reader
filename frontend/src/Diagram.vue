<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import Panzoom from '@panzoom/panzoom'
import {
  Expand,
  Minimize2,
  Maximize2,
  Minus,
  Plus,
  MoveHorizontal,
  Braces,
  Workflow,
  ArrowLeftRight,
  X,
} from '@lucide/vue'
import { draw } from './diagrams'
const props = defineProps<{ code: string; dark: boolean }>()
const viewport = ref<HTMLElement>(),
  paper = ref<HTMLElement>(),
  shell = ref<HTMLDialogElement>()
const big = ref(false),
  source = ref(false),
  scale = ref(1),
  ready = ref(false),
  error = ref('')
const type = computed(() =>
  /\bsequenceDiagram\b/.test(props.code)
    ? '时序图'
    : /\b(flowchart|graph)\b/.test(props.code)
      ? '流程图'
      : 'Mermaid'
)
let pan: ReturnType<typeof Panzoom> | undefined,
  w = 0,
  h = 0,
  generation = 0,
  visible = false
let resize: ResizeObserver, observe: IntersectionObserver, shadow: ShadowRoot
let lastWidth = 0,
  lastHeight = 0
let prev: { x: number; y: number; s: number } | undefined
function center(s: number) {
  if (!pan) return
  const v = viewport.value!
  const actual = pan.zoom(s, { animate: false }).scale
  // Panzoom translates in unscaled units around the paper's center.
  pan.pan(
    (v.clientWidth - w) / (2 * actual),
    Math.max((v.clientHeight - h) / (2 * actual), (16 - (h * (1 - actual)) / 2) / actual),
    { animate: false, force: true }
  )
}
function fit(mode: 'width' | 'all' | 'auto' = 'auto') {
  if (!pan || source.value) return
  const v = viewport.value!,
    x = (v.clientWidth - 36) / w,
    y = (v.clientHeight - 32) / h
  center(
    mode === 'width'
      ? x
      : mode === 'all'
        ? Math.min(x, y)
        : big.value
          ? Math.min(x, y)
          : Math.min(x, 1.15)
  )
}
function resizeView() {
  if (!ready.value || source.value || !viewport.value) return
  const v = viewport.value!
  if (!big.value)
    v.style.height = `${Math.max(145, Math.min(600, h * Math.min((v.clientWidth - 36) / w, 1.15) + 32))}px`
  else v.style.height = ''
  lastWidth = v.clientWidth
  lastHeight = v.clientHeight
  fit()
}
function zoom(mult: number, event?: WheelEvent) {
  if (!pan) return
  const r = viewport.value!.getBoundingClientRect()
  pan.zoomToPoint(
    pan.getScale() * mult,
    event ?? { clientX: r.left + r.width / 2, clientY: r.top + r.height / 2 }
  )
}
function wheel(e: WheelEvent) {
  if (!big.value && !e.ctrlKey) return
  e.preventDefault()
  e.stopPropagation()
  zoom(e.deltaY < 0 ? 1.15 : 1 / 1.15, e)
}
async function toggle() {
  if (!pan) return
  const el = shell.value!
  if (!big.value) {
    prev = { ...pan.getPan(), s: pan.getScale() }
    el.parentElement!.style.height = el.offsetHeight + 'px'
    el.close()
    el.showModal()
    big.value = true
  } else {
    el.close()
    el.setAttribute('open', '')
    big.value = false
    el.parentElement!.style.height = ''
  }
  await nextTick()
  resizeView()
  if (!big.value && prev) {
    pan.zoom(prev.s)
    pan.pan(prev.x, prev.y)
  }
}
async function render() {
  const id = ++generation
  error.value = ''
  try {
    const result = await draw(props.code, props.dark, () => id === generation)
    if (id !== generation || !result) return
    w = result.w
    h = result.h
    const host = paper.value!
    host.style.width = w + 'px'
    host.style.height = h + 'px'
    shadow.replaceChildren(result.node)
    ready.value = true
    await nextTick()
    if (id !== generation) return
    pan?.destroy()
    pan = Panzoom(host, { canvas: true, minScale: 0.005, maxScale: 10, cursor: 'grab', step: 0.18 })
    setTimeout(resizeView, 0)
  } catch (e) {
    if (id === generation) {
      ready.value = false
      error.value = String(e)
      source.value = true
    }
  }
}
function changed(event: Event) {
  scale.value = (event as CustomEvent).detail.scale
}
onMounted(() => {
  shadow = paper.value!.attachShadow({ mode: 'open' })
  paper.value!.addEventListener('panzoomchange', changed)
  resize = new ResizeObserver(() => {
    const v = viewport.value!
    if (v.clientWidth !== lastWidth || v.clientHeight !== lastHeight) resizeView()
  })
  resize.observe(viewport.value!)
  observe = new IntersectionObserver(
    (entries) => {
      if (entries.some((entry) => entry.isIntersecting)) {
        visible = true
        observe.disconnect()
        render()
      }
    },
    { rootMargin: '700px' }
  )
  observe.observe(shell.value!)
})
watch(
  () => props.dark,
  () => {
    if (visible) render()
  }
)
onUnmounted(() => {
  generation++
  pan?.destroy()
  resize.disconnect()
  observe.disconnect()
})
</script>
<template>
  <dialog ref="shell" open class="diagram" :class="{ big }" @cancel.prevent="toggle" :aria-label="type">
    <header class="bar">
      <span class="graph-type"
        ><ArrowLeftRight v-if="type === '时序图'" /><Workflow v-else />{{ type }}</span
      >
      <template v-if="ready && !source">
        <button title="缩小" @click="zoom(0.8)"><Minus /></button>
        <button title="原始大小" class="percent" @click="center(1)">
          {{ scale < 0.01 ? (scale * 100).toFixed(1) : Math.round(scale * 100) }}%
        </button>
        <button title="放大" @click="zoom(1.25)"><Plus /></button>
        <i></i>
        <button title="适应宽度" @click="fit('width')"><MoveHorizontal /></button>
        <button title="显示整张图" @click="fit('all')"><Expand /></button>
      </template>
      <button
        v-if="ready && !big"
        :class="{ on: source }"
        :title="source ? '查看图表' : '查看源码'"
        @click="source = !source"
      >
        <Braces />
      </button>
      <button v-if="ready && !source" :title="big ? '退出大图 (Esc)' : '大图模式'" @click="toggle">
        <Minimize2 v-if="big" /><Maximize2 v-else />
      </button>
      <button v-if="big" title="返回文档" @click="toggle"><X /></button>
    </header>
    <div v-if="error" class="issue">
      图表解析失败，请检查下方源码。
      <pre>{{ error }}</pre>
    </div>
    <pre v-if="source">{{ code }}</pre>
    <div
      ref="viewport"
      v-show="!source"
      :title="big ? undefined : '双击看大图 · Ctrl + 滚轮缩放 · 按住拖动'"
      class="viewport"
      @wheel="wheel"
      @dblclick.prevent="toggle"
    >
      <span v-if="!ready">正在绘制图表…</span>
      <div ref="paper" class="paper"></div>
    </div>
    <div v-if="big" class="hint">滚轮缩放 · 按住拖动 · Esc 返回文档</div>
  </dialog>
</template>
