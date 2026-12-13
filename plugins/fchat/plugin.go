package main

import (
	"strings"
	"sync"

	"github.com/kiwiirc/webircgateway/pkg/webircgateway"
)

func Start(gateway *webircgateway.Gateway, pluginsQuit *sync.WaitGroup) {
	webircgateway.HookRegister("irc.line", func(hook *webircgateway.HookIrcLine) {
		if hook.ToServer {
			return
		}

		replacer := strings.NewReplacer(
			"libera.chat", "fchat",
			"Libera.Chat", "fchat",
			"LIBERA.CHAT", "fchat",
			"Libera", "fchat",
			"libera", "fchat",
			"LIBERA", "fchat",
		)

		hook.Line = replacer.Replace(hook.Line)
	})

	gateway.Log(2, "FChat branding plugin loaded")
	pluginsQuit.Done()
}
