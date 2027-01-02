# 参与插件开发

[English](CONTRIBUTING.md)

欢迎提交功能、问题修复、测试与文档改进。开发环境和本地调试见 [README](README.zh-CN.md#准备-sdk-与-cli)。

SDK 版本固定在 `go.mod`，由 Dependabot 每天检查并开 `build(deps): 升级 AlonaBot SDK` PR 升级。

从最新 `main` 创建 `feat/主题`、`fix/主题` 或 `docs/主题` 分支，每个 PR 聚焦一个问题。采用 [Google Go Style](https://google.github.io/styleguide/go/)，按业务风险选测试，用户可见变化记入 `CHANGELOG.md` 的 `Unreleased`。

## 修改插件

命令在 `plugin.go` 的 `New` 中注册。配置变化时同步调整 `plugin_config_schema.json`，优先更新现有行为测试，仅为新的回归风险补用例。涉及使用方式变化时，更新 README。

报告问题请附上插件与 SDK 版本、操作系统、复现步骤及相关日志，并移除凭据和私人数据。较大的功能建议先通过 Issue 讨论设计与使用场景。

## 验证改动

在含有 `plugin.yaml` 的仓库根目录按改动范围运行：

```bash
go vet ./...
golangci-lint run
go test -race ./...
alonabot check .
alonabot test .
alonabot build .
```

调试入口或资源变化时，运行 `alonabot run . --console`，在修改源码前后用 `/hello` 验证回复与自动重载。

提交前使用 `gofmt` 格式化修改的 Go 文件。`go test` 验证命令行为，`alonabot check .` 校验组件声明，`alonabot test .` 检查离线加载与注册。涉及打包时，按 [README](README.zh-CN.md#打包与发布) 构建目标平台的包。

## 提交 PR

提交消息、PR 标题与最终 squash 消息统一遵循 [Core 贡献规范](https://github.com/AlonaBot/AlonaBot/blob/main/CONTRIBUTING.zh-CN.md)。

1. 使用 `type(scope): 中文摘要`，例如 `fix(config): 修复配置读取`。类型采用 Core 支持的 Conventional Commits 类型；scope 为实际修改的模块名，使用小写英文字母或数字，可用连字符连接。摘要说明技术变化，省略任务编号、模型与执行工具署名。
2. 破坏性变更使用 `type(scope)!: 中文摘要`，并在提交正文、PR 的兼容性段落及最终 squash 正文中独立写一行 `BREAKING CHANGE: 具体影响及迁移方式`。
3. PR 指向 `main`，按 [PR 模板](.github/PULL_REQUEST_TEMPLATE.md)填写变更原因、实际验证、兼容性与风险，并完成清单。写明提交的测试新增行数与本地未提交测试结果，关联 Issue 使用 `Closes #编号`。
4. [PR metadata](.github/workflows/pr-metadata.yml) 校验标题、正文及相对 base 的全部新增提交；工作流读取受信 base，PR 内容与 head Git 对象仅作为数据校验。维护者核对确认项与实际改动。
5. 合并前用 `go run github.com/AlonaBot/AlonaBot/scripts/commitcheck <消息文件>` 校验最终 squash 消息。`main` 要求当前 head 的必需检查通过、同步主分支并解决讨论；仅开放 squash merge，规则同样约束管理员。

在仓库根执行 `git config --local core.hooksPath scripts/hooks` 启用提交消息校验；该设置对本仓库及关联 worktree 生效。Dependabot 保持每日 SDK 升级，生成的提交与 PR 同样遵循上述规范。
