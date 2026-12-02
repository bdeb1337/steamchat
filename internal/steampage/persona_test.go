package steampage

import (
	"strings"
	"testing"
)

func TestParsePersona(t *testing.T) {
	good, ok := parsePersona(`steamchat:persona:{"state":7,"unread":3,"name":"  bdeb  ","connected":true}`)
	if !ok || good != (Persona{State: 7, Unread: 3, Name: "bdeb", Connected: true}) {
		t.Fatalf("good = %+v, %v", good, ok)
	}
	long, ok := parsePersona(`steamchat:persona:{"state":1,"unread":0,"name":"` + strings.Repeat("é", 80) + `","connected":true}`)
	if !ok || len([]rune(long.Name)) != 64 {
		t.Fatalf("long name = %d runes, %v", len([]rune(long.Name)), ok)
	}
	for _, bad := range []string{
		`steamchat:persona:`,
		`steamchat:persona:{"state":8,"unread":0,"name":"","connected":true}`,
		`steamchat:persona:{"state":-1,"unread":0,"name":"","connected":true}`,
		`steamchat:persona:{"state":1,"unread":-2,"name":"","connected":true}`,
		`steamchat:persona:{"state":1,"unread":0,"name":"","connected":true,"x":1}`,
		`steamchat:persona:[1]`,
		`steamchat:persona:{"state":1,"unread":0,"name":"","connected":true}x`,
		`steamchat:persona:{"state":1,"unread":0,"name":"` + strings.Repeat("a", 1100) + `","connected":true}`,
		`steamchat:other:{}`,
	} {
		if _, ok := parsePersona(bad); ok {
			t.Errorf("parsePersona(%.60q) accepted", bad)
		}
	}
}

func TestPersonaScripts(t *testing.T) {
	script := personaScript()
	for _, f := range []string{
		personaMessagePrefix, "g_FriendsUIApp", "GetUnreadFriendMessageCount", "m_eUserPersonaState",
		"persona_name", "m_bConnected", "steamchat:alive", "json === last", "window.top !== window", "__steamchatPersonaInstalled",
	} {
		if !strings.Contains(script, f) {
			t.Errorf("persona script missing %q", f)
		}
	}
	if !strings.Contains(SetPersonaScript(PersonaAway), "SetUserPersonaState(3)") {
		t.Error("set persona script wrong")
	}
}

func TestPersonaLabel(t *testing.T) {
	if PersonaLabel(PersonaInvisible) != "Invisible" || PersonaLabel(PersonaAway) != "Away" || PersonaLabel(PersonaOnline) != "Online" {
		t.Error("persona labels wrong")
	}
}
