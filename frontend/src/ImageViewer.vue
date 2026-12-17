<script setup lang="ts">
import { nextTick, onUnmounted, ref, watch } from 'vue'
import Panzoom from '@panzoom/panzoom'
import { Expand, ExternalLink, FolderOpen, Minus, Plus, X } from '@lucide/vue'

const props = defineProps<{
  src: string
  title: string
  path?: string
  desktop?: boolean
}>()
const emit = defineEmits<{
  close: []
  openExternal: [path: string]
  reveal: [path: string]
}>()

const dialog = ref<HTMLDialogElement>()
const viewport = ref<HTMLElement>()
const stage = ref<HTMLElement>()
const scale = ref(1)
let pan: ReturnType<typeof Panzoom> | undefined
let natW = 0
let natH = 0

function center(s: number) {
  if (!pan || !viewport.value || !natW || !natH) return
  const v = viewport.value
  const actual = pan.zoom(s, { animate: false }).scale
  pan.pan((v.clientWidth - natW) / (2 * actual), (v.clientHeight - natH) / (2 * actual), {
    animate: false,
    force: true,
  })
}

function fit() {
  if (!pan || !viewport.value || !natW || !natH) return
  const v = viewport.value
  const s = Math.min((v.clientWidth - 48) / natW, (v.clientHeight - 48) / natH, 1)
  center(Math.max(0.05, s))
}

function zoom(mult: number, event?: WheelEvent) {
  if (!pan || !viewport.value) return
  const r = viewport.value.getBoundingClientRect()
  pan.zoomToPoint(
    pan.getScale() * mult,
    event ?? { clientX: r.left + r.width / 2, clientY: r.top + r.height / 2 }
  )
}

function onWheel(e: WheelEvent) {
  e.preventDefault()
  zoom(e.deltaY < 0 ? 1.16 : 1 / 1.16, e)
}

function onChange(event: Event) {
  scale.value = (event as CustomEvent).detail.scale
}

function onImgLoad(e: Event) {
  const img = e.target as HTMLImageElement
  natW = img.naturalWidth || img.width || 600
  natH = img.naturalHeight || img.height || 400
  if (!stage.value) return
  stage.value.style.width = natW + 'px'
  stage.value.style.height = natH + 'px'
  pan?.destroy()
  pan = Panzoom(stage.value, { canvas: true, minScale: 0.05, maxScale: 12, cursor: 'grab' })
  stage.value.addEventListener('panzoomchange', onChange)
  setTimeout(fit, 0)
}

function close() {
  if (dialog.value?.open) dialog.value.close()
  pan?.destroy()
  pan = undefined
  emit('close')
}

watch(
  () => props.src,
  async (src) => {
    await nextTick()
    const el = dialog.value
    if (!el) return
    if (src) {
      if (!el.open) el.showModal()
    } else {
      if (el.open) el.close()
      pan?.destroy()
      pan = undefined
    }
  },
  { immediate: true }
)

onUnmounted(() => {
  pan?.destroy()
})
</script>

<template>
  <dialog ref="dialog" class="image-viewer" @cancel.prevent="close">
    <header class="bar">
      <span class="viewer-title" :title="path || title">{{ title || '图片预览' }}</span>
      <button title="缩小" @click="zoom(0.8)"><Minus /></button>
      <button title="原始大小" class="percent" @click="center(1)">{{ Math.round(scale * 100) }}%</button>
      <button title="放大" @click="zoom(1.25)"><Plus /></button>
      <i></i>
      <button title="适应窗口" @click="fit"><Expand /></button>
      <template v-if="desktop && path">
        <i></i>
        <button title="在资源管理器中显示" @click="emit('reveal', path)"><FolderOpen /></button>
        <button title="使用系统默认程序打开" @click="emit('openExternal', path)">
          <ExternalLink />
        </button>
      </template>
      <button title="关闭 (Esc)" @click="close"><X /></button>
    </header>
    <div ref="viewport" class="viewer-viewport" @wheel="onWheel" @dblclick.prevent="fit">
      <div v-if="src" ref="stage" class="viewer-stage">
        <img :src="src" :alt="title" @load="onImgLoad" draggable="false" />
      </div>
    </div>
    <div class="hint">滚轮缩放 · 按住拖动 · 双击适应窗口 · Esc 返回文档</div>
  </dialog>
</template>
