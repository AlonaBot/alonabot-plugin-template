// Package plugin 提供可在独立进程和嵌入式 Core 中使用的问候插件。
package plugin

import (
	"embed"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
)

//go:embed plugin.yaml plugin_config_schema.json i18n
var projectFiles embed.FS

// New 加载插件资源并登记 hello 命令。
func New() *sdk.Plugin {
	p := sdk.NewPlugin(component.FromFS(projectFiles))
	p.Command("hello").Permission(permission.User).Menu().Description("Show a greeting").Handle(func(c *sdk.CommandContext) error {
		return c.Reply(c.T("hello"))
	})
	return p
}
