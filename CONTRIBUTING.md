# Contribute to the plugin

[简体中文](CONTRIBUTING.zh-CN.md)

Contributions to features, bug fixes, tests, and documentation are welcome. See the [README](README.md#set-up-the-sdk-and-cli) for development setup and local debugging.

The SDK version is pinned in `go.mod`; Dependabot checks daily and opens `build(deps): 升级 AlonaBot SDK` PRs to upgrade it.

Branch from current `main` using `feat/topic`, `fix/topic` or `docs/topic`. Keep each PR focused. Follow [Google Go Style](https://google.github.io/styleguide/go/), test observable risks and record notable user-facing changes under `Unreleased` in `CHANGELOG.md`.

## Change the plugin

Commands are registered in `New` in `plugin.go`. Update `plugin_config_schema.json` when configuration changes. Prefer updating existing behavior tests and add cases for new regression risks. Update the README when usage changes.

For bug reports, include the plugin and SDK versions, operating system, reproduction steps, and relevant logs. Remove credentials and private data. Discuss larger features in an Issue with a proposed design and use cases.

## Verify changes

From the repository root containing `plugin.yaml`, run checks relevant to your change:

```bash
go vet ./...
golangci-lint run
go test -race ./...
alonabot check .
alonabot test .
alonabot build .
```

For entry point or resource changes, run `alonabot run . --console` and try `/hello` before and after a source edit to verify replies and automatic reload.

Format changed Go files with `gofmt` before submitting. `go test` verifies command behavior, `alonabot check .` validates component declarations, and `alonabot test .` checks offline loading and registration. For packaging changes, build a package for the target platform using the [README](README.md#package-and-release).

## Submit a PR

Commit messages, PR titles, and final squash messages follow the [Core contribution rules](https://github.com/AlonaBot/AlonaBot/blob/main/CONTRIBUTING.md).

1. Use `type(scope): 中文摘要`, for example `fix(config): 修复配置读取`. Use a Conventional Commits type supported by Core. Name the actual module with lowercase English letters or digits, optionally joined by hyphens. Describe the technical change in Simplified Chinese and omit task numbers, model names, and tool attribution.
2. For breaking changes, use `type(scope)!: 中文摘要` and a separate, non-empty `BREAKING CHANGE: impact and migration` line in the commit body, the PR compatibility section, and the final squash body.
3. Target `main` and complete the [PR template](.github/PULL_REQUEST_TEMPLATE.md) with reasons, actual verification, compatibility, risks, and confirmations. State added committed test lines and local uncommitted test results. Link issues with `Closes #number`.
4. [PR metadata](.github/workflows/pr-metadata.yml) validates the title, body, and every commit added relative to the base. It reads the trusted base and treats PR content and head Git objects only as data. Maintainers verify that confirmations match the changes.
5. Validate the final squash message with `go run github.com/AlonaBot/AlonaBot/scripts/commitcheck <message-file>`. Merging to `main` requires current-head checks, an up-to-date branch, and resolved discussions. Squash is the only merge method, and protection also applies to administrators.

Run `git config --local core.hooksPath scripts/hooks` at the repository root to enable commit message validation for this repository and its linked worktrees. Dependabot continues daily SDK updates; its commits and PRs follow the same rules.
