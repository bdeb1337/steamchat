package steampage

import (
	"strings"
	"testing"
)

func TestLinkClickScript(t *testing.T) {
	script := linkClickScript()

	fragments := []string{
		"steamchat:open:",
		"steamchat:bridge-ready",
		"webkit.messageHandlers.external.postMessage",
		`console.error("steamchat: message handler missing")`,
		"_wails.invoke",
		"window.open",
		`addEventListener("navigate"`,
		"/^steam:/i",
		"preventDefault",
		"stopPropagation",
		"__steamchatLinkInstalled",
	}

	for _, fragment := range fragments {
		if !strings.Contains(script, fragment) {
			t.Errorf("link click script missing %q", fragment)
		}
	}
}
