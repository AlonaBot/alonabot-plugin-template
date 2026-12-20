# alonabot-plugin-template

[简体中文](README.zh-CN.md)

A project template for developing AlonaBot plugins. It demonstrates the same hello example as `alonabot init`, plugintest integration tests, and five-platform packaging with GitHub Releases.

## Create a plugin project

1. Select [Use this template](https://github.com/new?template_owner=AlonaBot&template_name=alonabot-plugin-template), then clone your new repository.
2. Set the `module` in `go.mod` to your repository path and update imports of this project. Rename `cmd/alonabot-plugin-template/` to match your executable name. Keep the SDK path `github.com/AlonaBot/AlonaBot` unchanged.
3. Update `id`, `name`, `description`, `author`, and `source` in `plugin.yaml`. Use the `alonabot-plugin-` prefix followed by lowercase letters, digits, and hyphens for `id`. Set `source` to `github.com/<account>/<repository>`; the release script checks it against the actual repository.
4. Replace the `owner` assignee placeholder in `.github/`, choose a license, and add `LICENSE`. Replace both READMEs with development and usage instructions for your plugin.

## Set up the SDK and CLI

Plugins built from this template require **component protocol 3.0**. Upgrade Core and all components together; protocol 2 packages are incompatible.

Install the Go version declared in `go.mod`, then fetch the pinned SDK and install the matching CLI with the plugin project's Go toolchain.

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

## Write commands

- `plugin.go`: `New` creates the plugin and registers the hello command.
- `cmd/alonabot-plugin-template/main.go`: standalone Core and terminal chat entry point.
- `plugin_config_schema.json`: configuration declarations, initially empty.
- `plugin_test.go`: command reply tests using a real Core and test Adapter.
- `plugin.yaml`: plugin identity, version, and source.
- `scripts/release.sh`: version and source checks, followed by five-platform packaging.

The `hello` command is registered with:

```go
p.Command("hello").Menu().Description("Show a greeting").Handle(func(c *sdk.CommandContext) error {
    return c.Reply("Hello AlonaBot")
})
```

The handler replies with `c.Reply("Hello AlonaBot")`; `.Menu()` adds the command to automatic menus.

To add a command, register its handler in `New`, add configuration declarations as needed, and verify replies and failure paths in `plugin_test.go`. Split implementation files by feature as the plugin grows.

During plugin construction, register AI tools with `p.Tool(name).Description(text).Handle(fn)`, typed RPCs with `p.RPC(method).Handle(fn)` or `p.RPCStream(stream).Handle(fn)`, and HTTP routes with `p.HTTP(method, path).Handle(handler)`. RPC handlers receive `*sdk.RPCContext`. Use `plugintest.New(t).Plugin(p).Start()` to start an integration test. Declare command arguments as a struct parameter of the handler: `arg` tags name them, pointer fields are optional, and the `raw` option keeps the remaining text unchanged.

`New` loads the embedded manifest and configuration schema with `component.FromFS`. If you add `i18n/` or `assets/`, include those directories in the `//go:embed` directive. The matching CLI uses project resources during its own builds.

## Debug and check locally

Run the plugin directly with Go:

```bash
go run ./cmd/alonabot-plugin-template
```

Enter `/hello` in the terminal to receive `Hello AlonaBot`. Press Ctrl-C to stop Core. Runtime data is stored in `data/`. The entry point uses `embedded.New().Plugin(plugin.New()).Console().Run()`; an existing Go host can also register `plugin.New()` with its own embedded Core.

For automatic rebuilding during development, use the CLI:

```bash
alonabot run --reload .
```

This starts Core with the plugin and rebuilds it when source files change. Runtime data is stored in the ignored `data/` directory. Send `/hello` on a connected chat platform to try the example; the command prefix follows Core configuration.

Before submitting, select checks for the affected behavior using the [contribution guide](CONTRIBUTING.md#verify-changes). `go test` runs integration tests, `alonabot check .` validates component declarations, and `alonabot test .` checks offline loading and registration.

## Package and release

Build a package for one platform locally:

```bash
alonabot pack . --target linux/amd64 --out bin
```

To publish from your own repository:

1. Update `version` in `plugin.yaml`. Replace the examples in `CHANGELOG.md` with actual English release notes under a `## [version] - YYYY-MM-DD` heading.
2. Commit the changes, then create and push a matching `v<version>` tag, such as `v0.1.0`.
3. The `Release` workflow fetches the SDK pinned in `go.mod`, builds its matching CLI, runs tests, and packages linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, and windows/amd64. It uploads the archives and publishes the version's release notes.

Enable GitHub Actions in the generated repository. The tag must match the plugin version, and `source` must match the repository path; the release script stops if either check fails.

## Contribute to the plugin

See the [contribution guide](CONTRIBUTING.md) to add features, fix bugs, or improve documentation.

For more SDK usage, see the [Core plugin guide](https://alonabot.github.io/en/docs/tutorial/project).
