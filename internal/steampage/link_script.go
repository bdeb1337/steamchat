package steampage

// linkClickScript routes non-in-app clicks, window.open calls and steam://
// navigations to the host for classification. Steam pages without a linkfilter stay in the chat
// window. The installer is guarded so a second navigation cannot add another
// click listener.
func linkClickScript() string {
	return `(function () {
  ` + steamchatBridgeJS + `

  if (!window.__steamchatLinkInstalled) {
    window.__steamchatLinkInstalled = true;

    function isSteamHost(url) {
      try {
        var hostname = url.hostname.toLowerCase();
        if (hostname.endsWith(".")) hostname = hostname.slice(0, -1);
        return hostname === "steamcommunity.com" ||
          hostname === "steampowered.com" ||
          hostname.endsWith(".steamcommunity.com") ||
          hostname.endsWith(".steampowered.com");
      } catch (e) {
        return false;
      }
    }

    function openInHost(href) {
      window.__steamchatPost("steamchat:open:" + href);
    }

    document.addEventListener("click", function (event) {
      var anchor = event.target && event.target.closest ? event.target.closest("a[href]") : null;
      if (!anchor) return;

      var url = null;
      try {
        url = new URL(anchor.href);
      } catch (e) {
        url = null;
      }

      var isLinkFilter = url && (url.pathname === "/linkfilter" || url.pathname === "/linkfilter/");
      var target = (anchor.target || "").toLowerCase();

      if (url && isSteamHost(url) && !isLinkFilter && target !== "_blank") {
        return;
      }

      event.preventDefault();
      event.stopPropagation();
      openInHost(anchor.href);
    }, true);

    window.open = function (url) {
      openInHost(url);
      return null;
    };

    // Steam's chat sets window.location to steam:// links (join game, run
    // game), which the web view cannot open. Hand them to the host instead.
    if (window.navigation && typeof window.navigation.addEventListener === "function") {
      window.navigation.addEventListener("navigate", function (event) {
        var dest = event.destination && event.destination.url;
        if (typeof dest === "string" && /^steam:/i.test(dest) && event.cancelable) {
          event.preventDefault();
          openInHost(dest);
        }
      });
    }
  }

  if (!window.__steamchatBridgeReady && window.__steamchatHasPost()) {
    window.__steamchatBridgeReady = true;
    window.__steamchatPost("steamchat:bridge-ready");
  }
})();`
}
