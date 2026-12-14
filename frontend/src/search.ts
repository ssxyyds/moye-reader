import { ref, watch, nextTick } from 'vue'

export function useSearch(root: () => HTMLElement, scroller: () => HTMLElement) {
  const query = ref(''),
    searchOpen = ref(false),
    input = ref<HTMLInputElement>()
  const count = ref(0),
    current = ref(0)
  let hits: Range[] = []
  function go(delta: number) {
    if (!hits.length) return
    current.value = ((current.value - 1 + delta + hits.length) % hits.length) + 1
    const range = hits[current.value - 1]
    CSS.highlights.set('selected', new Highlight(range))
    const area = scroller(),
      y = range.getBoundingClientRect().top - area.getBoundingClientRect().top
    if (y < 55 || y > area.clientHeight - 45) area.scrollTop += y - area.clientHeight / 3
  }
  function scan() {
    hits = []
    current.value = 0
    count.value = 0
    CSS.highlights.delete('matches')
    CSS.highlights.delete('selected')
    const q = query.value.trim().toLowerCase()
    if (!q || !searchOpen.value) return
    const walk = document.createTreeWalker(root(), NodeFilter.SHOW_TEXT)
    let node
    while ((node = walk.nextNode()) && hits.length < 5000) {
      if (node.parentElement?.closest('.graph, button')) continue
      const text = (node.nodeValue || '').toLowerCase()
      for (let i = text.indexOf(q); i >= 0 && hits.length < 5000; i = text.indexOf(q, i + q.length)) {
        if (i + q.length > (node.nodeValue?.length ?? 0)) continue
        const r = new Range()
        r.setStart(node, i)
        r.setEnd(node, i + q.length)
        hits.push(r)
      }
    }
    const mark = new Highlight(...hits)
    mark.priority = 0
    CSS.highlights.set('matches', mark)
    count.value = hits.length
    go(1)
  }
  watch([query, searchOpen], scan)
  async function search() {
    searchOpen.value = true
    await nextTick()
    input.value?.select()
  }
  return { query, searchOpen, input, current, count, go, scan, search }
}
