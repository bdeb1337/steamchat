package steampage

import (
	"strings"
	"testing"
)

func TestNotificationClickScript(t *testing.T) {
	script := notificationClickScript()

	fragments := []string{
		"window.Notification",
		"prototype",
		"permission",
		"requestPermission",
		"steamchat:notify:",
		"JSON.stringify",
		"webkit.messageHandlers.external.postMessage",
		`console.error("steamchat: message handler missing")`,
		"__steamchatNotifyInstalled",
	}

	for _, fragment := range fragments {
		if !strings.Contains(script, fragment) {
			t.Errorf("notification script missing %q", fragment)
		}
	}
}
