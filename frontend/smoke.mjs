import { preview } from 'vite'
import { chromium } from 'playwright-core'
import assert from 'node:assert/strict'
const server = await preview({ preview: { host: '127.0.0.1', port: 0, open: false } })
const browser = await chromium.launch({ channel: 'msedge', headless: true })
const page = await browser.newPage({ viewport: { width: 1280, height: 840 } })
page.setDefaultTimeout(5500)
const errors = []
page.on('pageerror', (e) => {
  console.log(e)
  errors.push(e.message)
})
page.on('console', (m) => {
  if (m.type() === 'error') console.log(m.text().slice(0, 300))
})
const snap = async (name) => {
  if (process.env.PREVIEW) await page.screenshot({ path: `../docs/${name}.png` })
}
try {
  await page.goto(server.resolvedUrls.local[0])
  const checkEmpty = async () => {
    await page.locator('.empty').waitFor()
    assert.equal(await page.locator('.tab, article, footer, .find, .outline button').count(), 0)
    assert.equal(await page.getByTitle('后退 (Alt+←)').isDisabled(), true)
    assert.equal(await page.getByTitle('查找 (Ctrl+F)').isDisabled(), true)
  }
  await checkEmpty()
  await page.keyboard.press('Control+w')
  await page.keyboard.press('Control+f')
  await checkEmpty()
  const picker = page.waitForEvent('filechooser')
  await page.locator('.empty button').click()
  await (
    await picker
  ).setFiles({
    name: '文档同步.md',
    mimeType: 'text/markdown',
    buffer: Buffer.from(
      [
        '# 文档同步',
        '编辑器保存文档后，阅读器检查文件版本。**只有文件发生变化时**，阅读器才重新加载正文并恢复阅读位置。',
        '## 同步时序',
        '```mermaid',
        'sequenceDiagram',
        'participant E as 编辑器',
        'participant F as 文件系统',
        'participant R as 阅读器',
        'participant V as 阅读窗口',
        'E->>F: 保存文档',
        'F-->>E: 写入完成',
        'R->>F: 检查文档版本',
        'F-->>R: 返回修改时间与大小',
        'R->>F: 读取最新内容',
        'F-->>R: 返回正文',
        'R->>V: 更新章节与图表',
        'V-->>R: 完成渲染',
        'R->>V: 恢复阅读位置',
        '```',
        '按 `Ctrl + R` 可立即重新读取文档。',
        '## 同步流程',
        '```mermaid',
        'flowchart LR',
        'A[检查版本] -->|有修改| B[读取文件] --> C[更新正文] --> D[恢复位置]',
        'A -->|无变化| E[保持原文]',
        '```',
        '## 同步状态',
        '| 状态 | 显示内容 |',
        '| --- | --- |',
        '| 已保存 | 更新后的正文 |',
        '| 无法读取 | 上一次读取的正文 |',
        '| 大图模式 | 退出后再刷新 |',
        '## 阅读位置',
        '优先按章节位置恢复，找不到对应标题时使用原来的滚动位置。',
      ].join('\n')
    ),
  })
  await page.locator('article').waitFor()
  assert.equal(await page.getByTitle('后退 (Alt+←)').isDisabled(), true)
  const graph = page.locator('.graph').first(),
    view = graph.locator('.viewport'),
    paper = graph.locator('.paper')
  await paper.locator('svg').waitFor()
  await page.waitForTimeout(200)
  const css = (selector, property) =>
    page
      .locator(selector)
      .first()
      .evaluate((el, key) => getComputedStyle(el)[key], property)
  const actor = '.paper rect.actor'
  const expectVue = async () => {
    assert.equal(await css('.reader', 'backgroundColor'), 'rgb(255, 255, 255)')
    assert.equal(await css('article p', 'color'), 'rgb(52, 73, 94)')
    assert.equal(await css('article p code', 'color'), 'rgb(233, 105, 0)')
    assert.equal(await css('article p code', 'backgroundColor'), 'rgb(248, 248, 248)')
    assert.equal(await css('article th', 'backgroundColor'), 'rgb(242, 242, 242)')
    assert.equal(await css(actor, 'stroke'), 'rgb(66, 185, 131)')
    assert.equal(await css('.paper text.actor tspan', 'fill'), 'rgb(52, 73, 94)')
  }
  await expectVue()
  await snap('preview')
  const init = await paper.boundingBox()
  await view.hover()
  await page.keyboard.down('Control')
  await page.mouse.wheel(0, -100)
  await page.keyboard.up('Control')
  await page.waitForTimeout(100)
  const enlarged = await paper.boundingBox()
  assert(enlarged.width > init.width)
  await page.mouse.down()
  await page.mouse.move(550, 470, { steps: 4 })
  await page.mouse.up()
  await page.waitForTimeout(100)
  const moved = await paper.boundingBox()
  assert(Math.abs(moved.x - enlarged.x) > 25)
  await view.dblclick()
  await page.locator('dialog:modal').waitFor()
  await page.waitForTimeout(180)
  await snap('big')
  await page.mouse.wheel(0, -100)
  await page.keyboard.press('Escape')
  await page.waitForTimeout(180)
  assert.equal(await page.locator('dialog:modal').count(), 0)
  const back = await paper.boundingBox()
  assert(Math.abs(back.x - moved.x) < 1 && Math.abs(back.y - moved.y) < 1)
  assert(Math.abs(back.width - moved.width) < 1)
  await page.keyboard.press('Control+f')
  await page.locator('.find input').fill('文档')
  await page.keyboard.press('Enter')
  assert.match(await page.locator('.find span').innerText(), /^2 \/ /)
  await page.keyboard.press('Escape')
  await page.getByTitle('同步流程').click()
  await page.locator('.graph').nth(1).locator('.paper svg').waitFor()
  await snap('flow')
  await page.getByTitle('阅读设置').click()
  await page.getByText('深色', { exact: true }).click()
  await page.locator('h2').first().click()
  await page.setViewportSize({ width: 780, height: 610 })
  await page.waitForTimeout(500)
  await snap('narrow')
  assert.equal(await css('.reader', 'backgroundColor'), 'rgb(27, 34, 39)')
  assert.notEqual(await css(actor, 'stroke'), 'rgb(66, 185, 131)')
  const darkSvg = await paper.locator('svg').getAttribute('id')
  await page.getByTitle('阅读设置').click()
  await page.getByText('暖纸', { exact: true }).click()
  assert.equal(await css('.reader', 'backgroundColor'), 'rgb(251, 245, 232)')
  await paper.locator(`svg#${darkSvg}`).waitFor({ state: 'detached' })
  await page.getByText('Vue', { exact: true }).click()
  await expectVue()
  await page.getByTitle('阅读设置').click()
  await page.locator('input[type=file]').setInputFiles({
    name: '错误图表.md',
    mimeType: 'text/markdown',
    buffer: Buffer.from(
      '# 本地文件\n\n```mermaid\ninvalid\n```\n\n## 仍可阅读\n\n```mermaid\nsequenceDiagram\nA->>B: test\n```'
    ),
  })
  await page.locator('.issue').waitFor()
  await page.locator('.paper svg').waitFor()
  assert.equal(await page.locator('h2').innerText(), '仍可阅读')
  await page.getByTitle('关闭标签 (Ctrl+W)').first().click()
  assert.equal(await page.locator('.tab').count(), 1)
  await page.keyboard.press('Control+f')
  await page.locator('.find input').fill('本地')
  await page.keyboard.press('Control+w')
  await checkEmpty()
  await page.locator('input[type=file]').setInputFiles({
    name: '重开.md',
    mimeType: 'text/markdown',
    buffer: Buffer.from('# 重新打开'),
  })
  assert.equal(await page.locator('h1').innerText(), '重新打开')
  await page.getByTitle('关闭标签 (Ctrl+W)').click()
  await checkEmpty()
  // Exercise the desktop refresh path using an in-memory host with changing versions.
  await page.addInitScript(() => {
    window.version = 1
    window.runtime = {
      OnFileDrop() {},
      WindowSetTitle(title) {
        document.title = title
      },
    }
    window.go = {
      main: {
        Reader: {
          Initial: async () => 'C:\\demo.md',
          Entries: async () => [],
          Version: async () => String(window.version),
          Read: async (path) => ({
            path,
            version: String(window.version),
            text:
              '# 更新 ' +
              window.version +
              '\n\n```mermaid\nsequenceDiagram\nA->>B: ' +
              (window.version < 3 ? 'start' : 'end') +
              '\n```',
          }),
        },
      },
    }
  })
  await page.reload()
  await paper.locator('svg').waitFor()
  await page.waitForTimeout(200)
  await graph.getByTitle('放大', { exact: true }).click()
  await page.waitForTimeout(100)
  const beforeRefresh = await paper.boundingBox()
  await page.evaluate(() => (window.version = 2))
  await page.locator('h1', { hasText: '更新 2' }).waitFor()
  await page.waitForTimeout(160)
  assert(Math.abs((await paper.boundingBox()).width - beforeRefresh.width) < 1)
  await page.evaluate(() => (window.version = 3))
  await paper.locator('svg', { hasText: 'end' }).waitFor()
  await page.keyboard.press('Control+w')
  await checkEmpty()
  assert.equal(await page.title(), '墨页 · Markdown 阅读器')
  await page.getByText('最近', { exact: true }).click()
  await page.getByText('demo.md', { exact: true }).click()
  await page.locator('h1', { hasText: '更新 3' }).waitFor()
  assert.deepEqual(errors, [])
  console.log('阅读交互测试通过')
} finally {
  await browser.close()
  await server.close()
}
