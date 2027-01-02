# 插件开发入口

- [README](README.zh-CN.md)：项目设置、SDK 与 CLI、命令开发、调试与发布。
- [CONTRIBUTING](CONTRIBUTING.zh-CN.md)：参与插件开发与验证改动。

## 项目背景

本仓是 AlonaBot 插件项目模板，提供双语 hello 示例、plugintest 集成测试，以及五平台打包与 GitHub Release 工作流。插件通过 SDK 与 Core 通信，身份、版本与来源由 `plugin.yaml` 声明。

从 `sdk/permission` 导入 `permission`，从其子包导入 `caller` 和 `request`。工具必须显式声明权限。RPC 默认仅本插件可调用，HTTP 默认仅本插件页面可访问。

在插件构造期用 `p.Tool(name).Description(text).Permission(caller.ID("@agent").And(permission.User)).Handle(fn)`、`p.RPC(method).Permission(caller.Self).Handle(fn)` 和 `p.HTTP(method, path).Permission(request.OwnPage).Handle(handler)` 注册 AI 工具、类型化 RPC 和 HTTP 路由。使用与 SDK 同版本的 `alonabot build` 生成组件资源并构建插件。

## 工程选择

默认采用 [Google Go Style](https://google.github.io/styleguide/go/)。有配套技能时，开发用 `alonabot-plugin`，设计、测试取舍与交付用 `alonabot-engineering`。根入口文件按角色固定为 `plugin.go`；单一职责的轻量插件不建 `internal/`，文件与 `plugin.go` 平铺在根包；出现多职责或持久化后再在 `internal/` 下直接按领域平铺子包，不建与组件同名的包裹层目录。从 `New` 追到回复，简单命令就地实现，保留每次 `New` 的状态隔离。

根包导出 `New() *sdk.Plugin`，与 `plugin.yaml` 同级，不建 `cmd/`。从根目录用 `alonabot run . --console` 验证命令和重载，用 `alonabot build .`、`alonabot pack .` 构建和打包。已有 Go 宿主直接嵌入 `plugin.New()`。新增翻译时同步 `i18n`，用户可感知的变化写入 `CHANGELOG.md` 顶部的 `Unreleased`。发布前按 README 归档。模板仓自身跳过发布。派生仓获授权后推送匹配的版本标签，工作流完成五平台打包和验包后自动发布。

## 硬规则

以下摘自 [Core 编码规范](https://github.com/AlonaBot/AlonaBot/blob/main/docs/standards/README.md)，写代码时直接遵守，细节以原文为准；Core 修改规范时同步本节。工具已检查的规则（gofmt、golangci-lint）不在此列。

1. 校验只放在信任边界（协议输入、插件数据、用户配置、文件系统、外部响应）；包内与包间调用不重复判空，不为不可能的情况写兜底分支。
2. 限额、超时、重试、截断、降级要有契约或可复现故障依据；新依赖先说明必要性并取得维护者批准。
3. 错误用 `%w` 保留原因，只在有处理权的一层记录；部分成功与错误一起返回，不伪造空成功。
4. 日志、错误字符串、CLI 输出用英文，错误小写开头、不加句号；面向用户的文字走 i18n；代码注释用简体中文。
5. 日志正文写成能独立读懂的句子（组件、动作、结果、原因）；用 `slog` 包函数记录，不为日志新增构造参数、结构字段或 context 值。
6. 命名不用 `Kind`、`Info`、`Data`、`Item`、`Manager`、`Helper`、`Util`、`Common` 等泛词，字段与导出符号不缩写（`Cfg`、`Mgr`、`Msg`、`Req`）；包名不用 `util`、`common`、`types`。
7. 有含义的数值和字符串写成命名常量，同一个值只定义一次。
8. 导出符号写文档注释，以标识符开头写它做什么、保证什么，不写「X 是……」「用于……」；重要私有函数补充名称未表达的约束，流程注释解释顺序或原因；注释只写现状，不写计划或进度。
9. 修改内部签名或语义时同步全部调用方；已发布的状态库迁移和公开接口按[版本与兼容性](https://github.com/AlonaBot/AlonaBot/blob/main/docs/standards/compatibility.md#版本与兼容性)维护。
10. 围绕可观察行为补最少的测试。用 plugintest 验证交互，数据隔离、迁移和部分成功等风险按需加回归用例，避免重复覆盖 SDK 或逐层 Mock。

## 检查命令

按改动范围运行 `go vet ./...`、`golangci-lint run`、`go test -race ./...`、`alonabot check .` 和 `alonabot test .`，详见[贡献指南](CONTRIBUTING.zh-CN.md#验证改动)。

## 提交约定

- 提交消息、PR 标题和 squash 消息采用 `type(scope): 中文摘要`；破坏性变更用 `!` 与独立 `BREAKING CHANGE:` 说明。按 [贡献指南](CONTRIBUTING.zh-CN.md)运行提交校验并完成 PR 模板。
