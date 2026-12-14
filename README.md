# 墨页 · MD Reader

Windows 本地 Markdown 阅读器，主要用于查看中文技术文档、Mermaid 时序图和流程图。只读，不改原文。可运行文件为 `build\bin\MoYe.exe`，需要 WebView2。直接启动或关闭最后一个标签后，阅读区不显示文档。按 `Ctrl + O` 打开文件，也可以把 Markdown 文件拖到程序图标或窗口中。没有自动修改 Windows 默认打开方式。

![带时序图的文档](docs/preview.png)

## 看图

- 在正文里，普通滚轮翻文档，鼠标指向图表时用 `Ctrl + 滚轮` 缩放。按住左键拖动图表。
- 双击图表进入[大图模式](docs/big.png)，直接滚轮缩放。按 `Esc` 或再次双击退出，恢复进入前的位置与比例。
- 图表上方工具栏可以调整缩放、适应宽度、显示整张图、查看源码。点击百分比恢复到 100%。对很长的时序图，建议先放大查看，再点“适应宽度”，按住拖动到要看的步骤。
- 图表按需绘制。错误的 Mermaid 块显示错误与源码，不影响下方内容。另见[流程图与表格](docs/flow.png)、[窄窗口深色模式](docs/narrow.png)。

## 阅读

默认采用 Typora Vue 主题配色，保留暖纸与深色模式。正文、标题、代码块、表格和 Mermaid 图表已同步适配，布局与字体继续沿用阅读器设置。浅色主题在设置中显示为 `Vue`，已有浅色设置自动使用新配色。


| 快捷键 | 用途 |
| --- | --- |
| Ctrl + O / Ctrl + Shift + O | 打开文档 / 文件夹 |
| Ctrl + B | 显示或收起侧栏 |
| Ctrl + F，Enter / Shift + Enter | 查找正文，下一处 / 上一处 |
| Ctrl + 加号 / 减号 / 0 | 调整或恢复正文字号 |
| Alt + 左 / 右 | 后退 / 前进 |
| Ctrl + W | 关闭当前标签 |
| Ctrl + R | 立即重读本地文件 |

当前文件约每 1.3 秒检查一次修改。保存后重新解析正文，按标题位置尽量恢复阅读进度；序号和源码都没变的图表复用原图。查看大图时暂缓刷新，退出后再检查。字号、行距、页宽、主题、最近文件路径和阅读位置保存在本机 WebView2 用户数据目录（默认 `%LOCALAPPDATA%\MoYe\WebView2`）。

## 范围

- 支持本机 UTF-8 文档（`.md`、`.markdown`、`.mdown`、`.mkd`，最大 16 MB）。链接支持文内标题和当前目录及子目录下的 Markdown 文档。
- 本地相对路径图片支持 PNG、JPEG、GIF、BMP、WebP，每张最大 24 MB。不会自动下载外部图片，普通图片暂不提供图表工具栏。点击 HTTP(S) 链接会交给系统浏览器。
- 不执行原始 HTML。Mermaid 使用严格模式，禁用图形内嵌链接、外部图片和 HTML 标签，部分依赖这些功能的图可能无法完整展示。搜索范围为正文和代码，不含图中文字。

## 本地开发

本机使用 Go 1.26 工具链（可由 Go 自动选择）、Wails CLI v2.17.1、Node.js 24 和 npm。命令在项目根目录执行。

```powershell
wails dev                # 开发模式，自动生成前后端连接代码
wails build              # 安装锁定依赖、检查类型、构建前端并打包 EXE
go test ./...            # 本地文档、目录和图片读取
go vet ./...
npm.cmd test --prefix frontend  # 构建后用本机 Edge 运行阅读和图表交互测试
.\smoke.ps1              # PowerShell 7.4+，启动隐藏的 EXE，检查打开与二次保存
```

源码入口：`main.go`、`reader.go`、`frontend/src/App.vue`。图表交互在 `Diagram.vue`，渲染在 `diagrams.ts`，文档解析与搜索分别在 `markdown.ts`、`search.ts`。

