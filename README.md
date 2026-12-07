# Cogo

![Cogo 原生组件库](.github/banner.png)

Cogo 是使用 Go 和 MyGo 构建的原生桌面 UI 组件库。按钮、输入、导航、浮层和 Markdown 视图共享明暗主题，同一份 Go 组件代码也可在浏览器的 WebAssembly 目录中运行。

## 使用组件

模块路径为 `github.com/JerichoDing/cogo`。从本仓库构建需要 Go 1.27.3 或更新版本。在视图入口调用 `theme.Apply(c)`，组件从当前窗口读取 Cogo 的主题。应用可使用 `theme.NewConfig` 覆盖两套主题。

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

## 升级 MyGo

当前依赖基线为 `v0.11.1`。颜色、圆角和字体尺寸由 [Cogo 主题](pkg/theme/defaults.go) 定义，经 [主题映射](pkg/theme/theme.go) 传入引擎。组件语义、动效参数和桌面布局均有本项目的回归测试。

在项目根目录运行兼容性检查，参数为候选版本。脚本对临时的 Go 模块文件执行依赖解析，运行全量测试，并按生产参数编译 WASM 组件目录。

```sh
./scripts/check-mygo.sh v0.11.1
```

候选版本通过后，再用 `go get github.com/egoist/mygo@版本号` 更新正式依赖，运行 `go mod tidy`。升级时用相同环境生成前后两套明暗截图，对照桌面设置页、菜单焦点、输入框和图片预览。涉及主版本路径变化时，先迁移 Go 导入和引擎适配代码，再运行同一套检查。把引擎迁移和视觉改版分别提交，便于定位差异和回退。

已验证 `v0.10.0` 和 `v0.11.1`。对 `v1.0.0-beta.2` 的试编译发现颜色和动效类型已迁移，当前组件需要适配后才能采用该版本。

## 许可

Cogo 使用 MIT 许可证。源码快照保留了[原始版权声明](LICENSE)，Lucide 图标的许可见 [pkg/lucide/LICENSE](pkg/lucide/LICENSE)。
