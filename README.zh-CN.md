# alonabot-plugin-template

[English](README.md)

用于开发 AlonaBot 插件的项目模板。提供双语 hello 示例、plugintest 集成测试，以及五平台打包与 GitHub Release 工作流。

## 创建插件项目

1. 点击[使用此模板](https://github.com/new?template_owner=AlonaBot&template_name=alonabot-plugin-template)，创建并克隆自己的仓库。
2. 将 `go.mod` 的 `module` 改为新仓库路径；代码中的本项目 import 同步修改。将 `cmd/alonabot-plugin-template/` 改为自己的可执行程序名。保留 SDK 的 `github.com/AlonaBot/AlonaBot` 路径。
3. 修改 `plugin.yaml`：设置 `id`、`name`、`description`、`author` 和 `source`。`id` 使用 `alonabot-plugin-` 前缀及小写字母、数字、连字符；`source` 填写 `github.com/<账号>/<仓库名>`，发布脚本会核对它与实际仓库一致。
4. 选择许可证并添加 `LICENSE`。将双语 README 改为自己插件的开发与使用说明。
5. 替换 `/hello` 后同步修改 `i18n/`、命令测试与使用示例。先跑 `go test ./...` 验证回复。仅在本地开发时可从模板快照开始，保留隐藏文件，按需裁剪 `.github/`。使用 Git 时在新目录执行 `git init -b main`，已克隆的仓库沿用原有历史。

## 准备 SDK 与 CLI

示例使用 AlonaBot 0.8 SDK，具体版本见 `go.mod`。部署前核对目标 Core 与组件的协议兼容性，升级 SDK 后用对应版本的 CLI 重新构建。

先安装 `go.mod` 声明的 Go 版本，再获取锁定的 SDK，并用插件工程的 Go 工具链安装配套 CLI。

**Bash (Linux / macOS)**

```bash
sdk=github.com/AlonaBot/AlonaBot
version=$(go list -m -f '{{.Version}}' "$sdk")
GOTOOLCHAIN="$(go env GOVERSION)" go install "${sdk}/cmd/alonabot@${version}"
```

**PowerShell (Windows)**

```powershell
$sdk = 'github.com/AlonaBot/AlonaBot'
$version = go list -m -f '{{.Version}}' $sdk
$env:GOTOOLCHAIN = go env GOVERSION
go install "${sdk}/cmd/alonabot@${version}"
Remove-Item Env:GOTOOLCHAIN
```

## 编写命令

- `plugin.go`：`New` 创建插件并注册 hello 命令。
- `cmd/alonabot-plugin-template/main.go`：独立 Core 与终端对话入口。
- `plugin_config_schema.json`：配置声明，初始为空。
- `plugin_test.go`：通过真实 Core 和测试 Adapter 验证命令回复。
- `plugin.yaml`：声明插件身份、版本与来源。
- `scripts/release.sh`：核对版本与来源并打包五个平台。

以 `hello` 为例：

```go
p.Command("hello").Permission(permission.User).Menu().Description("Show a greeting").Handle(func(c *sdk.CommandContext) error {
	return c.Reply(c.T("hello"))
})
```

处理函数通过 `c.Reply(c.T("hello"))` 回复；`.Menu()` 将命令加入自动菜单。

新增命令时，在 `New` 中注册处理函数，按需补充配置声明，并在 `plugin_test.go` 中验证回复与失败路径。单一职责的轻量插件无需创建 `internal/`，按职责与 `plugin.go` 平铺在根包即可；出现多职责或持久化后再在 `internal/` 下直接按领域平铺子包，不建与组件同名的单层包裹目录。

从 `sdk/permission` 导入 `permission`，从其子包导入 `caller` 和 `request`。工具必须显式声明权限。RPC 默认仅本插件可调用，HTTP 默认仅本插件页面可访问。

在插件构造期用 `p.Tool(name).Description(text).Permission(caller.ID("@agent").And(permission.User)).Handle(fn)` 注册 AI 工具，用 `p.RPC(method).Permission(caller.Self).Handle(fn)` 或 `p.RPCStream(stream).Permission(caller.Self).Handle(fn)` 注册类型化 RPC，RPC 处理函数接收 `*sdk.RPCContext`。HTTP 路由用 `p.HTTP(method, path).Permission(request.OwnPage).Handle(handler)` 登记。通过 `plugintest.New(t).Plugin(p).Start()` 启动集成测试。命令参数用处理函数的结构体参数声明：`arg` 标签写参数名，指针字段表示可选，`raw` 选项原样保留剩余文本。

配套 AlonaBot CLI 在构建时自动收集清单、配置 Schema、翻译和静态资源。直接使用 `go build` 时，Go 工具链不会注入工程资源。

## 本地调试与检查

使用与 SDK 配套的 CLI 构建并运行插件：

```bash
alonabot build ./cmd/alonabot-plugin-template --out bin
./bin/alonabot-plugin-template
```

在终端输入 `/hello`，可按语言设置收到 `Hello AlonaBot` 或 `你好，AlonaBot`。按 Ctrl-C 停止 Core。运行数据写入 `data/`。主程序通过 `embedded.New().Plugin(plugin.New()).Console().Run()` 启动；已有 Go 宿主也可将 `plugin.New()` 登记到自己的嵌入式 Core。

开发时需要自动重建，可使用 CLI：

```bash
alonabot run --reload .
```

该命令启动 Core 与插件，源码变化后自动重建。运行数据写入已忽略的 `data/`。在接入的聊天平台发送 `/hello` 可体验示例；命令前缀以 Core 配置为准。

提交前按改动范围运行检查，具体命令见[贡献指南](CONTRIBUTING.zh-CN.md#验证改动)。`go test` 执行集成测试；`alonabot check .` 校验组件声明，`alonabot test .` 验证离线加载与注册。

## 打包与发布

本地为单个平台打包：

```bash
alonabot pack . --target linux/amd64 --out bin
```

用本机平台的归档做安装验证。先在独立终端运行 `alonabot run --console --data-dir ./data/release-check --listen 127.0.0.1:17650`，再在同一目录的另一终端执行以下命令。示例使用 macOS ARM64，请替换文件名、插件 ID 和空闲端口。核对来源后确认安装，首次安装还需启用。回到第一个终端输入 `/hello` 验证回复，完成后按 Ctrl-C 停止。

```bash
alonabot plugin install bin/alonabot-plugin-template-0.1.0-darwin-arm64.tar.gz --data-dir ./data/release-check --admin-url http://127.0.0.1:17650
alonabot plugin enable alonabot-plugin-template --data-dir ./data/release-check --admin-url http://127.0.0.1:17650
```

发布到自己的仓库：

1. 将用户可见变化按 [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) 写入 `Unreleased`。发布时更新 `plugin.yaml` 的 `version`，将本次条目移至 `## [版本] - YYYY-MM-DD` 下，保留顶部 `Unreleased`。只写有内容的分类。
   发布前可在干净副本执行 `scripts/release.sh v0.1.0 owner/repo`，参数换成实际标签和仓库。脚本重建 `dist/`，检查五个归档和 `notes.md` 后再推送。
2. 提交变更后，创建并推送匹配的 `v<版本>` 标签，例如 `v0.1.0`。
3. `Release` 工作流获取 `go.mod` 锁定的 SDK、构建对应 CLI、运行测试，然后为 linux/amd64、linux/arm64、darwin/amd64、darwin/arm64、windows/amd64 打包。工作流校验五份归档，在隔离的 Core 中安装并启用运行器对应的平台包，成功后自动发布归档和版本说明。模板仓库自身跳过发布。

确保生成后仓库已启用 GitHub Actions。标签须与插件版本一致，`source` 须与仓库路径一致；校验失败时发布脚本会停止。

发布后核对 Release 附件，在独立数据目录安装并验证命令。需要上架时按 [商店提交指南](https://github.com/AlonaBot/plugin-store) 申请收录。

## 参与插件开发

提交功能、修复问题或改进文档，请阅读[贡献指南](CONTRIBUTING.zh-CN.md)。

更多 SDK 用法见 [Core 插件指南](https://alonabot.github.io/docs/tutorial/project)。
