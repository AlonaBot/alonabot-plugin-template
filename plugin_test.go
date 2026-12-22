package plugin

import (
	"testing"

	"github.com/AlonaBot/AlonaBot/plugintest"
)

func TestHello(t *testing.T) {
	h := plugintest.New(t).Plugin(New()).Start()
	user := plugintest.User{ID: "alice"}
	h.Text(plugintest.Private(user.ID), user, "/hello").RequireReply(t, "Hello AlonaBot")
}
