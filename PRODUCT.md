# 墨页 · MD Reader

## 用户和场景
在 Windows 上阅读本地中文技术文档、设计方案，尤其需要看清长时序图。打开文档直接阅读，外部编辑时不需要手动反复打开文件。

## 目标与边界
图表独立缩放和移动，退出大图后仍在原章节。优先照顾阅读、导航、多文档切换和本地隐私，不做编辑器、账号、云同步。项目名与界面细节由实现方暂定。

## Platform
Web UI in Windows desktop WebView2.

## Stack
沿用已确认的建议：Go + Wails v2，Vue 3 + TypeScript，markdown-it 与 Mermaid。其他组件按阅读体验和本地打包需要选择。
