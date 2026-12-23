# Quiet 0.2.16 桌面界面对照

对照本地 `quiet-md` 的 `1809f7a2` 和 macOS 的 Quiet 0.2.16。核对了自文件夹动效基准 `b359a0389` 以来的源码变动、设置导航及控件、文档主题、文件格式和目录。运行中的桌面应用用于比对新建菜单和通用页。其它页按源码实现，用 MyGo Tester 导出浅深色截图检查。没有完成逐像素或全应用逐帧比对。

| 区域与源码 | MyGo 入口和可操作内容 | 仍有差异 |
| --- | --- | --- |
| 工作区 `sidebar.rs`、`tabs.rs`、`page_order.rs` | `workspace.TabStrip`、`workspace.SidebarFunc`、`folder.Orders`。打开、关闭、拖动标签页，切换和恢复已关闭的标签页。侧栏全局排序、子文件夹覆盖和恢复，树节点展开、重命名、置顶、移动 | gallery 使用内存路由。未覆盖多窗口间拖出标签页、文件系统监听和桌面端完整多选语义 |
| 新建与导入 `templates.rs`、`import_apps.rs` | 「文档、Markdown、数据库、画板、文件夹」和模板、导入子菜单。四个模板从真实格式解码，各次打开持有独立对象。支持打开本地文件、Markdown 文件夹导入、CSV 新建 | 不扫描第三方笔记库，不回写 Quiet 文件。新建普通笔记继续使用 gallery 的草稿弹窗 |
| 侧栏与设置 `settings.rs`、`settings/view.rs`、`design/rows.rs` | `workspace/settings.State`，十项导航、640 点居中列、分组卡片、窄栏纵排、局部滚动。通用、外观、编辑、Agent、快捷键、同步、网络与隐私、回收站、更新日志、关于 | gallery 保留外观快捷切换和 Philo 专属的 Classic / Clean。设置的其它窗口、账号、后台服务与系统操作只做演示 |
| 外观与编辑 `settings/view.rs`、`settings/spelling.rs` | 字体搜索、字号与间距、宽度、标题、目录位置、文档属性、四套文字尺寸、代码块样式。输入偏好、快速笔记、粘贴、打印、图片、评论、历史和拼写控件 | 界面语言、输入法、Vim、拼写、图床、字体下载和持久化不连接系统服务。正文排版选择在阅读器挂载时应用。四套排版共用当前应用调色板 |
| 资料和服务 `settings/profile.rs`、`settings/agent.rs`、`cloud/ui/` | 昵称及头像首字、Agent 说明与复制、云同步开关及模拟登录、代理、回收站、更新说明、关于。日志与图标源自 Quiet 的 `assets/releases` 和 `assets/branding` | 头像裁剪、登录验证、服务器部署、Git 镜像、设备管理、回滚、删除数据和安装命令行工具未实际执行。部分二级页面以按钮反馈代替 |
| 快捷键 `shortcuts.rs` | 108 个动作，按名称或组合键过滤，原生单组合键录制和恢复默认 | 未实现多段键序列、冲突解决和系统级注册 |
| 文档 `editor/`、`rich_text/`、`assets/themes/` | `document.Page.View` 供编辑与块拖放示例使用，`Reader` 供带大纲的文件阅读使用。正文、九级标题、列表、引用、提示块、表格、分栏、代码、图片、附件、公式、属性和评论。阅读器支持标题折叠、链接及正文目录跳转 | 多光标支持连续正文块和 Markdown 源码。长文采用分段解析和虚拟列表。仍缺完整版本差异、拼写波浪线、网页部件运行时和完整批注编辑 |
| 数据库 `table/`、`crates/core/src/table/sqlite.rs` | `database.Block`、`engine.Open`。可浏览多个表，创建、复制和管理视图，筛选、排序、分组、批量粘贴、拖动填充、编辑字段与撤销数据变更 | 不还原全部表达式、视图类型、筛选树和数据库同步状态 |
| 画板 `board/` | `board.Canvas`、`board.Block`。图形、连线、手绘、文字、图片、便签、画框、选取、缩放、撤销、查找与定位。Excalidraw 数据进入原生画板 | 已支持旋转、压感、等宽笔、线型和纹理填充。激光笔、自动形状、素材库、图表与导出菜单仍有差异 |
| 动效 `design/motion.rs`、`sidebar_slide.rs`、`folder_card/`、`editor/catalogue.rs` | 侧栏开合、标签重排、目录浮层与折叠、弹窗及控件状态、玻璃文件夹、正文拖放、链接卡和图片查看器。系统减弱动态效果由 MyGo 处理 | 玻璃文件夹原有参考测试继续使用旧基准。动画偏好未覆盖每一处悬停、图片轮播和跨窗口过渡 |

## 验证入口

- `make ci` 执行格式、MyGo vet、无 cgo 构建、无 Inspector 构建、架构检查与竞态测试。
- `go test ./engine/... ./examples/gallery ./workspace/... ./board ./folder` 覆盖格式、目录、切换图表源码、设置页导航、搜索、排序和标签页。
- `GALLERY_SNAPSHOT_DIR=/tmp/quiet-gallery go run ./examples/gallery` 导出 48 个示例、首页和十个设置页面的浅深两套 PNG。Philo 中从 `philo-ui` 目录执行同一命令。
- 文件格式、资源边界和嵌入方式见[引擎文档](engine/README.md)。
