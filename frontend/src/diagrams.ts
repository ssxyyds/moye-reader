import DOMPurify from 'dompurify'

let nextID = 0
let queue = Promise.resolve()
// Mermaid shares a single configuration across renders. Serialize theme changes, too.
export function draw(code: string, dark: boolean, live: () => boolean) {
  const job = queue.then(async () => {
    const { default: m } = await import('mermaid')
    if (!live()) return
    m.initialize({
      startOnLoad: false,
      securityLevel: 'strict',
      suppressErrorRendering: true,
      theme: dark ? 'dark' : 'base',
      fontFamily: 'Segoe UI, Microsoft YaHei UI, sans-serif',
      htmlLabels: false,
      flowchart: { htmlLabels: false },
      sequence: { width: 146, height: 45, actorMargin: 64, messageMargin: 30, mirrorActors: true },
      themeVariables: dark
        ? {}
        : {
            primaryColor: '#ecf8f1',
            primaryBorderColor: '#42b983',
            primaryTextColor: '#34495e',
            secondaryColor: '#f8f8f8',
            tertiaryColor: '#fafafa',
            lineColor: '#60796b',
            textColor: '#34495e',
            mainBkg: '#ecf8f1',
            nodeTextColor: '#34495e',
            clusterBkg: '#fafafa',
            clusterBorder: '#dfe2e5',
            edgeLabelBackground: '#fff',
            actorBkg: '#f1faf5',
            actorBorder: '#42b983',
            actorTextColor: '#34495e',
            actorLineColor: '#b4c9bc',
            signalColor: '#34495e',
            signalTextColor: '#34495e',
            labelBoxBkgColor: '#ecf8f1',
            labelBoxBorderColor: '#42b983',
            labelTextColor: '#34495e',
            loopTextColor: '#34495e',
            activationBkgColor: '#dcf1e5',
            activationBorderColor: '#42b983',
            noteBkgColor: '#f1faf5',
            noteBorderColor: '#42b983',
            noteTextColor: '#34495e',
            fontSize: '16px',
          },
    })
    const { svg } = await m.render('drawing' + ++nextID, code)
    const clean = DOMPurify.sanitize(svg, {
      USE_PROFILES: { svg: true, svgFilters: true },
      RETURN_DOM_FRAGMENT: true,
      FORBID_TAGS: ['a', 'image', 'foreignObject'],
    })
    const node = clean?.querySelector('svg')
    if (!node) throw Error('没有生成有效的图形')
    const box = node.viewBox.baseVal
    if (!box.width || !box.height) throw Error('图表尺寸无效')
    node.style.cssText = 'display:block;width:100%;height:100%;max-width:none;pointer-events:none'
    return { node, w: box.width, h: box.height }
  })
  queue = job.then(
    () => {},
    () => {}
  )
  return job
}
