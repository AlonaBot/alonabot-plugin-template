# alonabot-plugin-template

[简体中文](README.zh-CN.md)

A project template for developing AlonaBot plugins. It demonstrates a bilingual hello command, plugintest integration tests, and five-platform packaging with GitHub Releases.

## Create a plugin project

1. Select [Use this template](https://github.com/new?template_owner=AlonaBot&template_name=alonabot-plugin-template), then clone your new repository.
2. From the repository root, run `go mod edit -module github.com/<account>/<repository>` with your repository path. Keep the SDK path `github.com/AlonaBot/AlonaBot` unchanged.
3. Update `id`, `name`, `description`, `author`, and `source` in `plugin.yaml`. Use the `alonabot-plugin-` prefix followed by lowercase letters, digits, and hyphens for `id`. Set `source` to `github.com/<account>/<repository>`; the release script checks it against the actual repository.
4. Choose a license and add `LICENSE`. Replace both READMEs with development and usage instructions for your plugin.
5. Replace `/hello` together with its `i18n/` messages, test and usage example. Run `go test ./...` to verify the reply. For local development, start from a template snapshot including dotfiles and trim `.github/` as needed. If using Git, run `git init -b main` in a fresh directory. Keep existing history in a clone.

## Set up the SDK and CLI

The examples use the AlonaBot 0.8 SDK. See `go.mod` for the exact version. Check protocol compatibility with the target Core before deploying. Rebuild with the matching CLI after upgrading the SDK.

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
- `plugin_config_schema.json`: configuration declarations, initially empty.
- `plugin_test.go`: command reply tests using a real Core and test Adapter.
- `plugin.yaml`: plugin identity, version, and source.
- `scripts/release.sh`: version and source checks, followed by five-platform packaging.

The `hello` command is registered with:

```go
p.Command("hello").Permission(permission.User).Menu().Description("Show a greeting").Handle(func(c *sdk.CommandContext) error {
	return c.Reply(c.T("hello"))
})
```

The handler replies with `c.Reply(c.T("hello"))`; `.Menu()` adds the command to automatic menus.

To add a command, register its handler in `New`, add configuration declarations as needed, and verify replies and failure paths in `plugin_test.go`. Single-purpose plugins do not need an `internal/` directory—keep files flat alongside `plugin.go` in the root package; once multiple responsibilities or persistence emerge, flatten domain packages directly under `internal/` without a component-named wrapper directory.

Import `permission` from `sdk/permission` and `caller` and `request` from its subpackages. Tools require an explicit condition. RPC defaults to the plugin itself and HTTP to its own page.

During plugin construction, register AI tools with `p.Tool(name).Description(text).Permission(caller.ID("@agent").And(permission.User)).Handle(fn)`, typed RPCs with `p.RPC(method).Permission(caller.Self).Handle(fn)` or `p.RPCStream(stream).Permission(caller.Self).Handle(fn)`, and HTTP routes with `p.HTTP(method, path).Permission(request.OwnPage).Handle(handler)`. RPC handlers receive `*sdk.RPCContext`. Use `plugintest.New(t).Plugin(p).Start()` to start an integration test. Declare command arguments as a struct parameter of the handler: `arg` tags name them, pointer fields are optional, and the `raw` option keeps the remaining text unchanged.

The matching AlonaBot CLI collects the manifest, configuration schemas, translations and assets at build time. Plain `go build` does not inject project resources.

## Debug and check locally

Run these commands from the repository root containing `plugin.yaml`:

```bash
alonabot check .
alonabot test .
alonabot run . --console
```

After validation and offline registration, enter `/hello` in the console. Expect `Hello AlonaBot` or `你好，AlonaBot`. Edit the reply in `plugin.go`, save, and try `/hello` again after automatic reload. Press Ctrl-C to stop Core. Runtime data stays in `data/`.

Run `alonabot build .` to build the component into `bin/`. A Go host can import the root package and run an embedded Core with `embedded.New().Plugin(plugin.New()).Console().Run()`. Follow the [contribution guide](CONTRIBUTING.md#verify-changes) before submitting.

## Package and release

Run `alonabot pack .` from the project root for a host archive. Add a target such as `--target linux/amd64` to cross-package.

In a new empty directory, run `alonabot run --console --listen 127.0.0.1:17650` and confirm that no development component loaded. In a second terminal in that same directory, substitute the absolute archive path, plugin ID and port below. Review the source before confirming installation. After enabling the plugin, enter `/hello` in the first terminal and press Ctrl-C when done.

```bash
alonabot plugin install /path/to/bin/alonabot-plugin-template-0.1.0-darwin-arm64.tar.gz --admin-url http://127.0.0.1:17650
alonabot plugin enable alonabot-plugin-template --admin-url http://127.0.0.1:17650
```

To publish from your own repository:

1. Record user-visible changes under `Unreleased` following [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). At release, update `version` in `plugin.yaml` and move the relevant entries under `## [version] - YYYY-MM-DD`. Keep `Unreleased` at the top and omit empty categories.
   In a clean copy, run `scripts/release.sh v0.1.0 owner/repo` with your tag and repository. It replaces `dist/`. Inspect the five archives and `notes.md` before pushing.
2. Commit the changes, then create and push a matching `v<version>` tag, such as `v0.1.0`.
3. The `Release` workflow fetches the SDK pinned in `go.mod`, builds its matching CLI, runs tests, and packages linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, and windows/amd64. It verifies all five archives and activates the runner’s native package in an isolated Core before publishing the archives and release notes. The template repository skips publication.

Enable GitHub Actions in the generated repository. The tag must match the plugin version, and `source` must match the repository path; the release script stops if either check fails.

Verify the Release assets and test installation and commands with a separate data directory. To list the plugin, follow the [store submission guide](https://github.com/AlonaBot/plugin-store).

## Contribute to the plugin

See the [contribution guide](CONTRIBUTING.md) to add features, fix bugs, or improve documentation.

For more SDK usage, see the [Core plugin guide](https://alonabot.github.io/en/docs/tutorial/project).
