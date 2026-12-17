<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import {
  PanelLeft,
  FilePlus2,
  FolderOpen,
  Plus,
  X,
  Search,
  ChevronUp,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Sun,
  Moon,
  Coffee,
  Settings2,
  FileText,
  Folder,
  FolderUp,
  Minus,
  Clock3,
  ListTree,
  RotateCw,
  Check,
  ExternalLink,
  Trash2,
} from '@lucide/vue'
import * as host from '../wailsjs/go/main/Reader'
import { OnFileDrop, WindowSetTitle, BrowserOpenURL } from '../wailsjs/runtime/runtime'
import { desktop, renderPage, slugify, type Graph } from './markdown'
import { useSearch } from './search'
import Diagram from './Diagram.vue'
import ImageViewer from './ImageViewer.vue'
import Outline from './Outline.vue'

type Doc = { path: string; text: string; version: string }
type Tab = Doc & { folded: Set<string> }
type Point = { index: number; offset: number; top: number }
type Heading = ReturnType<typeof renderPage>['headings'][number]

const hasHost = (name: string) =>
  typeof (window as unknown as { go?: { main?: { Reader?: Record<string, unknown> } } }).go?.main
    ?.Reader?.[name] === 'function'
const nameOf = (p: string) => p.replace(/[\\/]+$/, '').split(/[\\/]/).pop() || p
const directory = (p: string) => {
  const clean = p.replace(/[\\/]+$/, '')
  const sep = Math.max(clean.lastIndexOf('\\'), clean.lastIndexOf('/'))
  if (sep < 0) return clean
  return sep <= 2 ? clean.slice(0, sep + 1) : clean.slice(0, sep)
}
function safeDecode(s: string) {
  try {
    return decodeURIComponent(s)
  } catch {
    return s
  }
}
function load<T>(key: string, initial: T): T {
  try {
    return JSON.parse(localStorage.getItem(key) ?? 'null') ?? initial
  } catch {
    return initial
  }
}
function save(key: string, value: unknown) {
  try {
    localStorage.setItem(key, JSON.stringify(value))
  } catch {}
}
const settings = reactive({
  theme: 'light',
  font: 17,
  width: 840,
  spacing: 1.9,
  sidebarWidth: 238,
  ...load('prefs', {}),
})
watch(settings, () => save('prefs', settings))
const themes = [
  ['light', 'Vue', Sun],
  ['warm', '暖纸', Coffee],
  ['dark', '深色', Moon],
] as const
const options = [
  { label: '字号', key: 'font', step: 1, min: 13, max: 26 },
  { label: '行距', key: 'spacing', step: 0.1, min: 1.4, max: 2.6 },
  { label: '页宽', key: 'width', step: 60, min: 540, max: 1380 },
] as const
const page = ref<HTMLElement>(),
  area = ref<HTMLElement>(),
  picker = ref<HTMLInputElement>(),
  tabsBar = ref<HTMLElement>()
const { query, searchOpen, input, current, count, go, scan, search } = useSearch(
  () => page.value!,
  () => area.value!
)
const tabs = ref<Tab[]>([]),
  active = ref(''),
  doc = computed(() => tabs.value.find((t) => t.path === active.value))
const tabLabels = computed(() => {
  const counts = new Map<string, number>()
  for (const t of tabs.value) {
    const key = nameOf(t.path).toLowerCase()
    counts.set(key, (counts.get(key) ?? 0) + 1)
  }
  const map = new Map<string, string>()
  for (const t of tabs.value) {
    const base = nameOf(t.path)
    if ((counts.get(base.toLowerCase()) ?? 0) > 1) {
      const parent = nameOf(directory(t.path))
      map.set(t.path, parent && parent !== t.path ? `${parent}/${base}` : base)
    } else {
      map.set(t.path, base)
    }
  }
  return map
})
const size = computed(() => (doc.value?.text ?? '').replace(/\s/g, '').length.toLocaleString())
const headings = shallowRef<Heading[]>([]),
  graphs = shallowRef<Graph[]>([])
const selected = ref(0),
  progress = ref(0),
  sidebar = ref(true),
  prefs = ref(false),
  side = ref('大纲')
const recent = ref<string[]>(load('recent', [])),
  positions = load<Record<string, Point>>('positions', {})
const folder = ref(''),
  files = ref<Awaited<ReturnType<typeof host.Entries>>>([])
const back: string[] = [],
  forward: string[] = [],
  message = ref(''),
  warning = ref(''),
  updated = ref(false)
const canBack = ref(false),
  canForward = ref(false)
const viewer = reactive({ src: '', title: '', path: '' })
const resizing = ref(false)
let timer = 0,
  renderID = 0,
  restoring = false,
  refreshing = false
function notify(msg: unknown) {
  message.value = String(msg)
  clearTimeout(timer)
  timer = window.setTimeout(() => (message.value = ''), 3600)
}
function findHeading(list: Heading[], rawAnchor: string) {
  const anchor = rawAnchor.trim()
  if (!anchor) return -1
  const lower = anchor.toLowerCase()
  const slug = slugify(anchor)
  return list.findIndex(
    (h) =>
      h.slug === lower ||
      h.slug === slug ||
      h.label === anchor ||
      h.label.toLowerCase() === lower
  )
}
function remember() {
  if (!active.value || !area.value || restoring) return
  const y = area.value.scrollTop,
    heading = headings.value[selected.value]?.el
  positions[active.value] = { index: selected.value, offset: y - (heading?.offsetTop ?? 0), top: y }
  save('positions', positions)
}
function onScroll() {
  const el = area.value!
  const max = el.scrollHeight - el.clientHeight
  progress.value = max > 0 ? Math.round((el.scrollTop / max) * 100) : 100
  let n = headings.value.findLastIndex((h) => h.el.offsetTop <= el.scrollTop + 56)
  if (max > 0 && el.scrollTop >= max - 2) n = headings.value.length - 1
  selected.value = Math.max(0, n)
}
watch(selected, async () => {
  await nextTick()
  document.querySelector('.outline .chosen')?.scrollIntoView({ block: 'nearest' })
})
function jump(i: number) {
  const h = headings.value[i]
  if (h) {
    area.value!.scrollTop = Math.max(0, h.el.offsetTop - 28)
    selected.value = i
  }
}
async function paint(anchor = '', reuseDiagrams = false) {
  const target = doc.value
  if (!target) return
  const id = ++renderID
  restoring = true
  // On external saves, Vue moves unchanged diagram instances into the new article.
  if (!reuseDiagrams) graphs.value = []
  await nextTick()
  if (id !== renderID) return
  const data = renderPage(page.value!, target.text, target.path)
  headings.value = data.headings
  graphs.value = data.graphs
  const point = positions[target.path]
  const restore = () => {
    const el = area.value!
    if (anchor) {
      const i = findHeading(data.headings, anchor)
      if (i >= 0) {
        jump(i)
        return
      }
    }
    const h = data.headings[point?.index]?.el
    el.scrollTop = point ? (h ? h.offsetTop + point.offset : point.top) : 0
    onScroll()
  }
  await nextTick()
  if (id !== renderID) return
  restore()
  scan()
  // Keep the chapter in place while lazy diagrams above it acquire their real heights.
  const obs = new ResizeObserver(() => {
    if (id === renderID && !searchOpen.value) restore()
  })
  obs.observe(page.value!)
  const stop = () => {
    obs.disconnect()
    area.value?.removeEventListener('wheel', stop)
    area.value?.removeEventListener('pointerdown', stop)
    window.removeEventListener('keydown', stop)
    document.removeEventListener('click', stop, true)
  }
  area.value!.addEventListener('wheel', stop)
  area.value!.addEventListener('pointerdown', stop)
  window.addEventListener('keydown', stop)
  document.addEventListener('click', stop, true)
  setTimeout(stop, 1800)
  restoring = false
  if (desktop) {
    const title = data.headings.find((h) => h.depth === 1)?.label.slice(0, 72)
    WindowSetTitle(
      `${nameOf(target.path)}${title && !nameOf(target.path).startsWith(title) ? ' — ' + title : ''} · 墨页`
    )
  }
}
async function activate(item: Doc, anchor = '', record = true) {
  remember()
  warning.value = ''
  updated.value = false
  if (record && active.value && active.value !== item.path) {
    back.push(active.value)
    forward.length = 0
  }
  const existing = tabs.value.findIndex((d) => d.path === item.path)
  if (existing < 0) tabs.value.push({ ...item, folded: new Set<string>() })
  else if (tabs.value[existing] !== item) Object.assign(tabs.value[existing], item)
  active.value = item.path
  canBack.value = !!back.length
  canForward.value = !!forward.length
  if (desktop) {
    recent.value = [item.path, ...recent.value.filter((p) => p !== item.path)].slice(0, 18)
    save('recent', recent.value)
    if (!folder.value || side.value === '文件') void showFolder(directory(item.path), false)
  }
  await paint(anchor)
  document.querySelector('.tab.active')?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
}
async function open(path: string, anchor = '', record = true) {
  if (!path || (path === active.value && !anchor)) return
  try {
    const item = tabs.value.find((t) => t.path === path) ?? (await host.Read(path))
    await activate(item, anchor, record)
  } catch (e) {
    notify(e)
  }
}
async function openTarget(path: string, anchor = '', record = true) {
  if (!path) return
  if (!desktop || !hasHost('Kind')) {
    await open(path, anchor, record)
    return
  }
  try {
    const kind = await host.Kind(path)
    if (kind === 'markdown') {
      await open(path, anchor, record)
    } else if (kind === 'dir') {
      await showFolder(path, true)
      notify(`已打开目录：${nameOf(path) || path}`)
    } else if (kind === 'image') {
      const data = await host.Image('', path)
      viewer.src = data
      viewer.title = nameOf(path)
      viewer.path = path
    } else if (hasHost('OpenLocal')) {
      const res = await host.OpenLocal(path)
      notify(
        res === 'revealed'
          ? '为安全起见，已在资源管理器中定位该文件'
          : `已用系统默认程序打开：${nameOf(path)}`
      )
    } else {
      notify('暂不支持直接预览该类型文件')
    }
  } catch (e) {
    notify(e)
  }
}
function history(dir: number) {
  const src = dir < 0 ? back : forward,
    dst = dir < 0 ? forward : back
  if (src.length) {
    dst.push(active.value)
    open(src.pop()!, '', false)
  }
}
async function openMany(paths: string[] | null) {
  for (const p of paths ?? []) await openTarget(p)
}
async function choose() {
  if (!desktop) {
    picker.value?.click()
    return
  }
  try {
    await openMany(await host.Choose())
  } catch (e) {
    notify(e)
  }
}
async function browserFiles(list: FileList | null) {
  for (const f of Array.from(list ?? []))
    await activate({ path: f.name, text: await f.text(), version: '' })
  if (picker.value) picker.value.value = ''
}
async function showFolder(path: string, focus = true) {
  if (!path) return
  try {
    files.value = await host.Entries(path)
    folder.value = path
    if (focus) {
      sidebar.value = true
      side.value = '文件'
    }
  } catch (e) {
    notify(e)
  }
}
async function chooseFolder() {
  if (!desktop) return notify('请使用桌面版浏览本地文件夹')
  try {
    await showFolder(await host.Folder())
  } catch (e) {
    notify(e)
  }
}
async function revealPath(path: string) {
  if (!desktop || !path || !hasHost('Reveal')) return
  try {
    await host.Reveal(path)
  } catch (e) {
    notify(e)
  }
}
async function openExternalFile(path: string) {
  if (!desktop || !path || !hasHost('OpenLocal')) return
  try {
    const res = await host.OpenLocal(path)
    if (res === 'revealed') notify('为安全起见，已在资源管理器中定位该文件')
  } catch (e) {
    notify(e)
  }
}
function removeRecent(path: string) {
  recent.value = recent.value.filter((p) => p !== path)
  save('recent', recent.value)
}
function clearRecent() {
  recent.value = []
  save('recent', recent.value)
}
function close(path: string) {
  const i = tabs.value.findIndex((t) => t.path === path)
  if (i < 0) return
  if (path === active.value) {
    const next = tabs.value[i + 1] ?? tabs.value[i - 1]
    if (next) void activate(next, '', false)
    else {
      remember()
      ++renderID
      restoring = false
      active.value = ''
      headings.value = []
      graphs.value = []
      searchOpen.value = false
      query.value = ''
      if (desktop) WindowSetTitle('墨页 · Markdown 阅读器')
    }
  }
  tabs.value.splice(i, 1)
  for (const stack of [back, forward])
    for (let n = stack.length - 1; n >= 0; n--) if (stack[n] === path) stack.splice(n, 1)
  canBack.value = !!back.length
  canForward.value = !!forward.length
}
function switchTab(delta: number) {
  if (tabs.value.length < 2) return
  const idx = tabs.value.findIndex((t) => t.path === active.value)
  if (idx < 0) return
  const next = tabs.value[(idx + delta + tabs.value.length) % tabs.value.length]
  if (next) void open(next.path)
}
function onTabsWheel(e: WheelEvent) {
  if (!tabsBar.value || e.deltaY === 0) return
  e.preventDefault()
  tabsBar.value.scrollLeft += e.deltaY
}
function startResize(e: PointerEvent) {
  if (e.button !== 0) return
  e.preventDefault()
  const startX = e.clientX
  const startW = settings.sidebarWidth
  resizing.value = true
  const move = (ev: PointerEvent) => {
    settings.sidebarWidth = Math.max(180, Math.min(480, Math.round(startW + ev.clientX - startX)))
  }
  const up = () => {
    resizing.value = false
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', up)
  }
  window.addEventListener('pointermove', move)
  window.addEventListener('pointerup', up)
}
async function refresh(force = false) {
  const before = doc.value
  if (!desktop || !before || refreshing || document.querySelector('dialog:modal')) return
  refreshing = true
  try {
    const v = await host.Version(before.path)
    if (before !== doc.value) return
    if (!force && v === before.version) {
      warning.value = ''
      return
    }
    const after = await host.Read(before.path)
    if (before !== doc.value || document.querySelector('dialog:modal')) return
    remember()
    Object.assign(before, after)
    warning.value = ''
    updated.value = true
    await paint('', true)
    setTimeout(() => (updated.value = false), 2600)
  } catch {
    if (before === doc.value) warning.value = '无法读取文件，已保留原内容'
  } finally {
    refreshing = false
  }
}
async function articleClick(e: MouseEvent) {
  const node = e.target as HTMLElement
  const copy = node.closest<HTMLButtonElement>('[data-copy]')
  if (copy) {
    try {
      await navigator.clipboard.writeText(
        copy.closest('.snippet')!.querySelector('code')!.textContent || ''
      )
      copy.textContent = '已复制'
      setTimeout(() => (copy.textContent = '复制代码'), 1500)
    } catch {
      notify('复制失败，请手动选择代码')
    }
    return
  }
  const a = node.closest('a')
  if (!a) {
    const img = node.closest<HTMLImageElement>('img')
    if (img?.src) {
      viewer.src = img.src
      viewer.title = img.alt || nameOf(img.dataset.ref || '本地图片')
      viewer.path = ''
      if (desktop && active.value && img.dataset.ref && hasHost('Resolve')) {
        host
          .Resolve(active.value, img.dataset.ref)
          .then((p) => {
            if (viewer.src === img.src) viewer.path = p
          })
          .catch(() => {})
      }
    }
    return
  }
  e.preventDefault()
  const link = (a.getAttribute('href') || '').trim()
  if (!link) return
  try {
    if (/^(?:https?:\/\/|mailto:)/i.test(link)) {
      const url = new URL(link)
      if (desktop) BrowserOpenURL(url.href)
      else window.open(url.href, '_blank', 'noopener')
      return
    }
    const hashIdx = link.indexOf('#')
    const file = hashIdx >= 0 ? link.slice(0, hashIdx) : link
    const anchor = hashIdx >= 0 ? safeDecode(link.slice(hashIdx + 1)) : ''
    if (!file) {
      const i = findHeading(headings.value, anchor)
      if (i >= 0) jump(i)
      else if (!/^L\d+(?:-L?\d+)?$/i.test(anchor)) notify('未找到对应章节')
      return
    }
    if (!desktop || !active.value) return notify('请在桌面版中打开本地文档链接')
    const target = await host.Resolve(active.value, file)
    await openTarget(target, anchor)
  } catch (e) {
    notify(e)
  }
}
function keys(e: KeyboardEvent) {
  if (document.querySelector('dialog:modal')) return
  if (e.key === 'Escape') {
    prefs.value = false
    searchOpen.value = false
    return
  }
  if (e.altKey && ['ArrowLeft', 'ArrowRight'].includes(e.key)) {
    e.preventDefault()
    history(e.key === 'ArrowLeft' ? -1 : 1)
    return
  }
  if (!e.ctrlKey) return
  if (e.key === 'Tab') {
    e.preventDefault()
    switchTab(e.shiftKey ? -1 : 1)
    return
  }
  if (!e.shiftKey && !e.altKey && e.key >= '1' && e.key <= '9') {
    if (tabs.value.length) {
      const idx = e.key === '9' ? tabs.value.length - 1 : Number(e.key) - 1
      if (tabs.value[idx]) {
        e.preventDefault()
        void open(tabs.value[idx].path)
      }
    }
    return
  }
  switch (e.key.toLowerCase()) {
    case 'o':
      e.shiftKey ? chooseFolder() : choose()
      break
    case 'f':
      if (active.value) search()
      break
    case 'w':
      close(active.value)
      break
    case 'b':
      sidebar.value = !sidebar.value
      break
    case 'r':
      refresh(true)
      break
    case '=':
    case '+':
      settings.font = Math.min(26, settings.font + 1)
      break
    case '-':
      settings.font = Math.max(13, settings.font - 1)
      break
    case '0':
      settings.font = 17
      break
    default:
      return
  }
  e.preventDefault()
}
onMounted(async () => {
  window.addEventListener('keydown', keys)
  window.addEventListener('pagehide', remember)
  window.addEventListener('blur', remember)
  let saved = 0
  area.value!.addEventListener('scroll', () => {
    onScroll()
    clearTimeout(saved)
    saved = window.setTimeout(remember, 200)
  })
  area.value!.addEventListener(
    'wheel',
    (e: WheelEvent) => {
      if (!e.ctrlKey || (e.target as HTMLElement).closest('.viewport')) return
      e.preventDefault()
      settings.font = Math.max(13, Math.min(26, settings.font + (e.deltaY < 0 ? 1 : -1)))
    },
    { passive: false }
  )
  if (desktop) {
    OnFileDrop((_x, _y, paths) => openMany(paths), false)
    setInterval(() => refresh(), 1300)
    const path = await host.Initial()
    if (path) await openTarget(path, '', false)
  }
})
</script>
<template>
  <div
    class="reader"
    :class="{ resizing }"
    :data-theme="settings.theme"
    :style="{
      '--size': settings.font + 'px',
      '--measure': settings.width + 'px',
      '--spacing': settings.spacing,
      '--side-w': settings.sidebarWidth + 'px',
    }"
    @pointerdown="!($event.target as Element).closest('.settings') && (prefs = false)"
    @dragover.prevent
    @drop.prevent="!desktop && browserFiles($event.dataTransfer?.files ?? null)"
  >
    <input
      hidden
      ref="picker"
      type="file"
      accept=".md,.markdown,.mdown,.mkd"
      multiple
      @change="browserFiles(picker!.files)"
    />
    <aside v-if="sidebar">
      <div class="brand">
        <img src="/icon.png" class="brand-icon" alt="" draggable="false" />墨页<button
          title="收起侧栏 (Ctrl+B)"
          @click="sidebar = false"
        >
          <PanelLeft />
        </button>
      </div>
      <div class="openers">
        <button class="primary" @click="choose" title="打开文件 (Ctrl+O)"><FilePlus2 />打开文档</button
        ><button @click="chooseFolder" title="打开文件夹 (Ctrl+Shift+O)"><FolderOpen /></button>
      </div>
      <nav>
        <button
          v-for="(icon, key) in { 大纲: ListTree, 文件: Folder, 最近: Clock3 }"
          :class="{ selected: side === key }"
          @click="side = key"
        >
          <component :is="icon" />{{ key }}
        </button>
      </nav>
      <template v-if="side === '大纲'">
        <Outline
          v-if="doc"
          v-model:folded="doc.folded"
          :headings="headings"
          :selected="selected"
          @jump="jump"
        />
      </template>
      <div v-else-if="side === '文件'" class="list">
        <div v-if="folder" class="folder-bar">
          <button class="lead" :title="'返回上级：' + folder" @click="showFolder(directory(folder))">
            <FolderUp /><span>{{ nameOf(folder) || folder }}</span>
          </button>
          <button
            v-if="desktop"
            class="icon-btn"
            title="在资源管理器中打开目录"
            @click="revealPath(folder)"
          >
            <ExternalLink />
          </button>
        </div>
        <button v-else @click="chooseFolder"><FolderOpen />选择文档文件夹</button>
        <button
          v-for="f in files"
          :key="f.path"
          :title="f.path"
          :class="{ chosen: f.path === active }"
          @click="f.dir ? showFolder(f.path) : open(f.path)"
        >
          <Folder v-if="f.dir" /><FileText v-else /><span>{{ f.name }}</span>
        </button>
        <p v-if="folder && !files.length">没有 Markdown 文档</p>
      </div>
      <div v-else class="list recent-list">
        <div v-if="recent.length" class="recent-actions">
          <span>共 {{ recent.length }} 条记录</span>
          <button title="清空最近文档" @click="clearRecent"><Trash2 />清空</button>
        </div>
        <div
          v-for="p in recent"
          :key="p"
          class="recent-row"
          :class="{ chosen: p === active }"
          :title="p"
        >
          <button class="recent-item" @click="open(p)">
            <FileText />
            <div class="recent-meta">
              <span class="recent-name">{{ nameOf(p) }}</span>
              <small v-if="directory(p) !== p" class="recent-dir">{{ directory(p) }}</small>
            </div>
          </button>
          <button class="recent-del" title="从列表中移除" @click.stop="removeRecent(p)">
            <X />
          </button>
        </div>
        <p v-if="!recent.length">打开过的本地文档会显示在这里。</p>
      </div>
    </aside>
    <div
      v-if="sidebar"
      class="resizer"
      title="拖动调整侧栏宽度（双击恢复默认）"
      @pointerdown="startResize"
      @dblclick="settings.sidebarWidth = 238"
    ></div>
    <main>
      <div class="top">
        <button v-if="!sidebar" title="展开侧栏 (Ctrl+B)" @click="sidebar = true"><PanelLeft /></button>
        <button title="后退 (Alt+←)" :disabled="!canBack" @click="history(-1)"><ChevronLeft /></button>
        <button title="前进 (Alt+→)" :disabled="!canForward" @click="history(1)">
          <ChevronRight />
        </button>
        <div ref="tabsBar" class="tabs" @wheel="onTabsWheel">
          <div
            v-for="d in tabs"
            :key="d.path"
            :class="{ tab: true, active: d.path === active }"
            :title="d.path"
            @click="open(d.path)"
            @auxclick.middle="close(d.path)"
          >
            <button>
              <FileText /><span>{{ tabLabels.get(d.path) || nameOf(d.path) }}</span></button
            ><button title="关闭标签 (Ctrl+W)" @click.stop="close(d.path)">
              <X />
            </button>
          </div>
        </div>
        <button title="新标签打开文档" @click="choose"><Plus /></button>
        <div class="spacer"></div>
        <button
          title="查找 (Ctrl+F)"
          :disabled="!active"
          :class="{ on: searchOpen }"
          @click="searchOpen ? (searchOpen = false) : search()"
        >
          <Search />
        </button>
        <div class="settings">
          <button title="阅读设置" :class="{ on: prefs }" @click="prefs = !prefs"><Settings2 /></button>
          <div v-if="prefs" class="popover">
            <strong>阅读设置</strong>
            <div class="themes">
              <button
                v-for="[key, title, icon] in themes"
                :class="{ on: key === settings.theme }"
                @click="settings.theme = key"
              >
                <component :is="icon" />{{ title }}
              </button>
            </div>
            <label v-for="o in options"
              >{{ o.label
              }}<input
                type="range"
                :min="o.min"
                :max="o.max"
                :step="o.step"
                v-model.number="settings[o.key]"
              /><span>{{ settings[o.key] }}</span></label
            >
            <button
              @click="
                Object.assign(settings, {
                  theme: 'light',
                  font: 17,
                  width: 840,
                  spacing: 1.9,
                  sidebarWidth: 238,
                })
              "
            >
              恢复默认
            </button>
          </div>
        </div>
      </div>
      <div v-if="searchOpen" class="find popover">
        <input
          ref="input"
          v-model="query"
          placeholder="查找正文"
          @keydown.enter="go($event.shiftKey ? -1 : 1)"
        /><span>{{ current }} / {{ count }}</span>
        <button title="上一处" @click="go(-1)"><ChevronUp /></button
        ><button title="下一处" @click="go(1)"><ChevronDown /></button
        ><button title="关闭查找" @click="searchOpen = false"><X /></button>
      </div>
      <div class="scroll" ref="area" tabindex="0">
        <article v-if="active" ref="page" @click="articleClick"></article>
        <div v-else class="empty">
          <button @click="choose"><FolderOpen />打开 Markdown 文件</button>
          <span>拖入文件或文件夹，或按 Ctrl + O 打开</span>
        </div>
      </div>
      <Teleport v-for="g in graphs" :key="g.target.dataset.index + ':' + g.code" :to="g.target"
        ><Diagram :code="g.code" :dark="settings.theme === 'dark'"
      /></Teleport>
      <ImageViewer
        :src="viewer.src"
        :title="viewer.title"
        :path="viewer.path"
        :desktop="desktop"
        @close="viewer.src = ''"
        @reveal="revealPath"
        @open-external="openExternalFile"
      />
      <footer v-if="active">
        <span>{{ size }} 字符</span><span>{{ headings.length }} 个标题</span
        ><span>{{ graphs.length }} 张图表</span>
        <button v-if="desktop" @click="refresh(true)" class="sync" title="重新读取 (Ctrl+R)">
          <Check v-if="updated" /><RotateCw v-else />{{ warning || (updated ? '已刷新' : '自动刷新') }}
        </button>
        <button
          v-if="desktop"
          class="reveal-btn"
          :title="'在资源管理器中显示：' + active"
          @click="revealPath(active)"
        >
          <ExternalLink />定位文件
        </button>
        <div class="spacer"></div>
        <span>阅读进度 {{ progress }}%</span><progress :value="progress" max="100"></progress>
        <button title="减小字号" :disabled="settings.font <= 13" @click="settings.font--">
          <Minus /></button
        ><span>{{ settings.font }} px</span
        ><button title="增大字号" :disabled="settings.font >= 26" @click="settings.font++">
          <Plus />
        </button>
      </footer>
    </main>
    <div v-if="message" role="status" class="notice">{{ message }}</div>
  </div>
</template>
