package steampage

// mouseNavBlockScript blocks the mouse back and forward buttons on the chat
// page, matching the Electron app's disableMouseNavigation script.
func mouseNavBlockScript() string {
	return `(function () {
  if (window.__steamchatMouseNavInstalled) return;
  window.__steamchatMouseNavInstalled = true;

  document.addEventListener("mouseup", function (event) {
    if (event.button === 3 || event.button === 4) {
      event.preventDefault();
      event.stopPropagation();
    }
  });
})();`
}
