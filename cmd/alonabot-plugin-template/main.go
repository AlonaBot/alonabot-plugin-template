package main

import (
	"log/slog"
	"os"

	"github.com/AlonaBot/AlonaBot/embedded"
	"github.com/owner/alonabot-plugin-template"
)

func main() {
	if err := embedded.New().Plugin(plugin.New()).Console().Run(); err != nil {
		slog.Error("Plugin runtime failed", "error", err)
		os.Exit(1)
	}
}
