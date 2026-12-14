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
  await page.waitForTimeout(1050)
  const graph = page.locator('.graph').first(),
    view = graph.locator('.viewport'),
    paper = graph.locator('.paper')
  await paper.locator('svg').waitFor()
  const css = (selector, property) =>
    page.locator(selector).first().evaluate((el, key) => getComputedStyle(el)[key], property)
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
  await page.locator('.find input').fill('支付')
  await page.keyboard.press('Enter')
  assert.match(await page.locator('.find span').innerText(), /^2 \/ /)
  await page.keyboard.press('Escape')
  await page.getByTitle('订单状态流转').click()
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
    name: '示例.md',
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
  await page.keyboard.press('Control+w')
  assert.equal(await page.locator('h1').innerText(), '订单支付流程')
  // Exercise the desktop refresh path using an in-memory host with changing versions.
  await page.addInitScript(() => {
    window.version = 1
    window.runtime = { OnFileDrop() {}, WindowSetTitle() {} }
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
  assert.deepEqual(errors, [])
  console.log('阅读交互测试通过')
} finally {
  await browser.close()
  await server.close()
}
