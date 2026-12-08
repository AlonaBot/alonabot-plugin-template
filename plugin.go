package plugin

import (
	"embed"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/component"
)

//go:embed plugin.yaml plugin_config_schema.json
var projectFiles embed.FS

// New 加载插件资源并登记 hello 命令。
func New() *sdk.Plugin {
	p := sdk.NewPlugin(component.FromFS(projectFiles))
	p.Command("hello").Menu().Description("Show a greeting").Handle(func(c *sdk.CommandContext) error {
		return c.Reply("Hello AlonaBot")
	})
	return p
}
