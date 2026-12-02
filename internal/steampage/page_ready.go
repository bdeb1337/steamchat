package steampage

import "strings"

// pageReadyMessagePrefix starts the message the chat page sends once it knows
// what it is showing: "chat", "login", or "other".
const pageReadyMessagePrefix = "steamchat:page-ready:"

// pageReadyScript reports when the top-level page is usable. Steam chat is
// ready once its friends list has rendered. A login page is healthy too: it is
// waiting for the user, so reloading it would only get in their way. Any other
// page means the user navigated there. Error and maintenance pages stay on
// /chat without a friends list and report nothing, so the watchdog retries.
func pageReadyScript() string {
	return `(function () {
  ` + steamchatBridgeJS + `

  if (window.top !== window || window.__steamchatReadyInstalled) return;
  window.__steamchatReadyInstalled = true;

  // Wails queues ExecJS until a page reports its runtime ready. Steam's page
  // never loads the Wails runtime, so report it here; otherwise commands such
  // as a status change from the tray would wait forever.
  window.__steamchatPost("wails:runtime:ready");

  function state() {
    var path = location.pathname;
    if (/^\/login(\/|$)/.test(path)) return "login";
    if (!/^\/chat(\/|$)/.test(path)) return "other";
    var list = document.getElementById("friendslist-container");
    return list && list.childElementCount > 0 ? "chat" : "";
  }

  var polls = 0;
  var timer = setInterval(function () {
    var s = state();
    if (s) {
      clearInterval(timer);
      window.__steamchatPost("` + pageReadyMessagePrefix + `" + s);
      return;
    }
    if (++polls >= 600) clearInterval(timer);
  }, 500);
})();`
}

// parsePageReady returns the page state carried by a page-ready message.
func parsePageReady(message string) (string, bool) {
	state, ok := strings.CutPrefix(message, pageReadyMessagePrefix)
	if !ok {
		return "", false
	}
	switch state {
	case "chat", "login", "other":
		return state, true
	}
	return "", false
}
