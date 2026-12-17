import MarkdownIt from 'markdown-it'
import hljs from 'highlight.js/lib/common'
import { Image as readImage } from '../wailsjs/go/main/Reader'

export const desktop = 'go' in window
export type Graph = { target: HTMLElement; code: string }
const md = new MarkdownIt({
  html: false,
  linkify: true,
  highlight(code, language) {
    return language && hljs.getLanguage(language) ? hljs.highlight(code, { language }).value : ''
  },
})

// Support GFM task list items (- [ ] / - [x]) without enabling raw HTML.
md.core.ruler.after('inline', 'task-lists', (state) => {
  const tokens = state.tokens
  for (let i = 2; i < tokens.length; i++) {
    if (
      tokens[i].type === 'inline' &&
      tokens[i - 1].type === 'paragraph_open' &&
      tokens[i - 2].type === 'list_item_open' &&
      tokens[i].children?.length
    ) {
      const first = tokens[i].children![0]
      if (first.type !== 'text') continue
      const m = first.content.match(/^\[([ xX])\]\s+/)
      if (!m) continue
      first.content = first.content.slice(m[0].length)
      tokens[i - 2].attrJoin('class', 'task-item')
      const box = new state.Token('task_checkbox', 'input', 0)
      box.attrSet('type', 'checkbox')
      box.attrSet('class', 'task-box')
      box.attrSet('disabled', '')
      if (m[1].toLowerCase() === 'x') box.attrSet('checked', '')
      tokens[i].children!.unshift(box)
    }
  }
})
md.renderer.rules.task_checkbox = (tokens, idx) => {
  const checked = tokens[idx].attrGet('checked') !== null ? ' checked' : ''
  return `<input type="checkbox" class="task-box" disabled${checked}>`
}

const fence = md.renderer.rules.fence!
md.renderer.rules.fence = (tokens, i, options, env, self) => {
  const t = tokens[i],
    lang = t.info.trim().split(/\s/)[0].toLowerCase()
  if (lang === 'mermaid') {
    const index = env.diagrams.push(t.content) - 1
    return `<div class="graph" data-index="${index}"></div>`
  }
  return `<section class="snippet"><header>${md.utils.escapeHtml(lang || 'text')}<button data-copy>复制代码</button></header>${fence(tokens, i, options, env, self)}</section>`
}
// Do not issue network requests for Markdown images, including while parsing.
md.renderer.rules.image = (tokens, i) => {
  const t = tokens[i],
    esc = md.utils.escapeHtml
  return `<img data-ref="${esc(t.attrGet('src') || '')}" alt="${esc(t.content || '本地图片')}" loading="lazy">`
}
export function slugify(label: string) {
  return label
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{M}\p{N}\s_-]/gu, '')
    .replace(/\s+/g, '-')
}
export function renderPage(root: HTMLElement, text: string, path: string) {
  const diagrams: string[] = []
  root.innerHTML = md.render(text, { diagrams })
  const seen = new Map<string, number>()
  const headings = Array.from(root.querySelectorAll<HTMLElement>('h1,h2,h3,h4,h5,h6')).map((el, i) => {
    const label = el.textContent || '无标题'
    el.id = `section-${i}`
    const base = slugify(label)
    const count = seen.get(base) ?? 0
    seen.set(base, count + 1)
    const slug = count === 0 ? base : `${base}-${count}`
    return {
      el,
      label,
      depth: Number(el.tagName[1]),
      slug,
    }
  })
  for (const el of root.querySelectorAll('table')) {
    const wrap = document.createElement('div')
    wrap.className = 'table-wrap'
    el.replaceWith(wrap)
    wrap.append(el)
  }
  for (const img of root.querySelectorAll('img')) {
    const ref = img.dataset.ref || ''
    img.title = '无法加载图片：' + ref
    if (desktop && path && ref && !/^(?:https?:|data:|blob:|javascript:|mailto:)/i.test(ref)) {
      readImage(path, ref)
        .then((data) => {
          img.src = data
          img.title = img.alt ? `${img.alt}（点击查看大图）` : '点击查看大图'
        })
        .catch(() => {})
    }
  }
  const graphs: Graph[] = Array.from(root.querySelectorAll<HTMLElement>('.graph')).map((target) => ({
    target,
    code: diagrams[Number(target.dataset.index)],
  }))
  return { headings, graphs }
}
