// Package plugin 提供可在独立进程和嵌入式 Core 中使用的问候插件。
package plugin

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
)

// New 登记 hello 命令。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	p.Command("hello").Permission(permission.User).Menu().Description("Show a greeting").Handle(func(c *sdk.CommandContext) error {
		return c.Reply(c.T("hello"))
	})
	return p
}
