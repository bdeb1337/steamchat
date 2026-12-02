package steampage

// steamChromeScript removes the Steam Community page chrome from the chat
// WebView. It runs once immediately and then coalesces DOM mutation bursts:
// the trailing timer is not reset while a cleanup is already scheduled.
func steamChromeScript() string {
	return `(function () {
  if (window.__steamchatChromeInstalled) return;
  window.__steamchatChromeInstalled = true;

  function removeElement(selector) {
    const element = document.querySelector(selector);
    if (element) element.remove();
  }

  function replaceLogoHref(selector) {
    const logo = document.querySelector(selector);
    if (logo) {
      logo.querySelectorAll("a").forEach(function (link) {
        link.href = "` + ChatURL + `";
      });
    }
  }

  function cleanupSteamChrome() {
    removeElement("div.main_SteamPageHeader_3NLSM");
    ["responsive_menu_logo", "store_controls", "store_nav_area", "global_actions"].forEach(function (id) {
      removeElement('div[id="' + id + '"]');
    });
    removeElement('div[class="supernav_container"]');
    replaceLogoHref('div[class="logo"]');
    replaceLogoHref(".responsive_header_logo");
  }

  cleanupSteamChrome();

  let cleanupTimer = null;
  function scheduleCleanup() {
    if (cleanupTimer !== null) return;
    cleanupTimer = setTimeout(function () {
      cleanupTimer = null;
      cleanupSteamChrome();
    }, 200);
  }

  new MutationObserver(scheduleCleanup).observe(document, { childList: true, subtree: true });
})();`
}
