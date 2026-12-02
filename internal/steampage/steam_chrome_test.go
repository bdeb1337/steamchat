package steampage

import (
	"strings"
	"testing"
)

func TestSteamChromeScript(t *testing.T) {
	script := steamChromeScript()

	fragments := []string{
		"div.main_SteamPageHeader_3NLSM",
		"responsive_menu_logo",
		"store_controls",
		"store_nav_area",
		"global_actions",
		`div[class="supernav_container"]`,
		`div[class="logo"]`,
		".responsive_header_logo",
		"https://steamcommunity.com/chat",
		"200",
		"__steamchatChromeInstalled",
	}

	for _, fragment := range fragments {
		if !strings.Contains(script, fragment) {
			t.Errorf("steam chrome script missing %q", fragment)
		}
	}
}
