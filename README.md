# Cogo

![Cogo 原生组件库](.github/banner.png)

Cogo 是使用 Go 和 MyGo 构建的原生桌面 UI 组件库。按钮、输入、导航、浮层和 Markdown 视图共享明暗主题，同一份 Go 组件代码也可在浏览器的 WebAssembly 目录中运行。

## 使用组件

模块路径为 `github.com/JerichoDing/cogo`。从本仓库构建需要 Go 1.27.3 或更新版本。在视图入口调用 `theme.Apply()`，组件从当前窗口读取 Cogo 的主题。应用可使用 `theme.NewConfig` 覆盖两套主题。自绘控件用 `theme.SurfaceTokens()` 获取随窗口外观更新的表面、文字与边框色。

- [入门与完整窗口示例](docs/getting-started.mdx)
- [组件目录](catalog)
- [桌面工作区示例](examples/desktop)
- [工作区 UI 改造提示词](prompts/ui-redesign.zh-CN.md)

```sh
go run ./examples/desktop
go test ./...
```

## 本地文档站

使用 Bun 1.4.5 安装锁定的依赖。开发服务器同时构建文档外壳和原生组件演示。

```sh
bun install --frozen-lockfile
bun run dev
```

`bun run build` 生成静态站点到 `dist/`。对外部署时将 `COGO_SITE_URL` 设置为实际站点地址，用于生成规范链接和站点地图。`bun run gen:shots` 从 Go 组件重新渲染首页截图。

## 构建与发布

Go 项目可用 `go get github.com/JerichoDing/cogo@v0.0.1` 安装首个版本。[GitHub Releases](https://github.com/JerichoDing/cogo/releases) 提供 macOS（Apple 芯片和 Intel）、Linux x86-64、Windows x86-64 桌面示例，以及包含 WASM 组件演示的静态文档站。下载后可按同一发布页中的 `SHA256SUMS` 校验文件。

提交到 `main` 或发起拉取请求时，GitHub Actions 会检查组件、构建文档站并打包桌面示例。发布新版本时，推送形如 `v0.0.2` 的 Git 标签。该标签的检查和构建全部通过后，工作流会创建对应的 GitHub Release 并附上产物。

GitHub Pages 文档站在 [jerichoding.github.io/cogo](https://jerichoding.github.io/cogo/) 自动更新。每次推送到 `main` 时，GitHub Actions 会构建并部署包含组件演示的站点。

## 升级 MyGo

当前依赖固定在 MyGo 1.0 的预发布版本 `v1.0.0-beta.2`。颜色、圆角和字体尺寸由 [Cogo 主题](pkg/theme/defaults.go) 定义，经 [主题映射](pkg/theme/theme.go) 传入引擎。组件语义、动效参数和桌面布局均有本项目的回归测试。

在项目根目录运行兼容性检查，参数为候选版本。脚本对临时的 Go 模块文件执行依赖解析，使用候选版本的官方 `mygo vet` 检查信号与事件用法，再运行全量测试并编译生产模式的 WASM 组件目录。

```sh
./scripts/check-mygo.sh v1.0.0-beta.2
```

候选版本通过后，再用 `go get github.com/egoist/mygo@版本号` 更新正式依赖，运行 `go mod tidy`。升级时用相同环境生成前后两套明暗截图，对照桌面设置页、菜单焦点、输入框和图片预览。涉及主版本路径变化时，先迁移 Go 导入和引擎适配代码，再运行同一套检查。把引擎迁移和视觉改版分别提交，便于定位差异和回退。

### 从 0.x 迁移调用方

| 用途 | 1.0 用法 |
| --- | --- |
| 窗口与主题 | 视图签名为 `func()`，在窗口根调用 `theme.Apply()`。样式放入 `.Style(...)`。 |
| 输入与选择 | 创建 `value := ui.NewSignal("")`，传给 `field.Input(value, props)`。表单控件使用 `form.Bind(f, &f.Values.Name)` 返回的信号。 |
| 操作与浮层 | 通过 `action.Button(label, props).OnClick(handler)` 接收点击。菜单用 `OnSelect` 接收选择，弹窗用 `open.Set(false)` 关闭。 |
| 响应式内容 | 用 `ui.Text(func() string { return value.Get() })` 绑定文本，用 `ui.Show` 控制子树显隐。 |

## 许可

Cogo 使用 MIT 许可证。源码快照保留了[原始版权声明](LICENSE)，Lucide 图标的许可见 [pkg/lucide/LICENSE](pkg/lucide/LICENSE)。
