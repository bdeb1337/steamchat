package steampage

import (
	"strings"
	"testing"
)

func TestMouseNavBlockScript(t *testing.T) {
	script := mouseNavBlockScript()

	fragments := []string{
		"button === 3",
		"button === 4",
		"preventDefault",
		"stopPropagation",
		"__steamchatMouseNavInstalled",
	}

	for _, fragment := range fragments {
		if !strings.Contains(script, fragment) {
			t.Errorf("mouse navigation script missing %q", fragment)
		}
	}
}
