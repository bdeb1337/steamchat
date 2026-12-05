package steampage

// steamMessageSoundURL is Steam's own friend message sound, served by Steam's
// community CDN (the same file Steam's chat plays). It is loaded at runtime,
// not bundled.
const steamMessageSoundURL = "https://community.fastly.steamstatic.com/public/sounds/webui/ui_steam_message_old_smooth.m4a"

// SteamSoundScript sets whether page notifications play Steam's sound.
func SteamSoundScript(enabled bool) string {
	if enabled {
		return "window.__steamchatSteamSound = true;"
	}
	return "window.__steamchatSteamSound = false;"
}

// notificationClickScript replaces window.Notification so page notifications
// are delivered through the native OS notification service. It keeps the
// constructor's prototype, permission, and requestPermission surface without
// relying on a visible web notification.
//
// Steam marks its notifications silent and plays a sound per type itself,
// which does not work in this WebView. Chat messages (tags "message_" and
// "groupmsg_") get Steam's message sound from the shim when
// window.__steamchatSteamSound is true, and are silent only if it played, so
// a failed play falls back to the system sound. Friend state notifications
// (online, in game) are always silent, as Steam leaves them by default.
func notificationClickScript() string {
	return `(function () {
  ` + steamchatBridgeJS + `

  if (window.__steamchatNotifyInstalled) return;
  window.__steamchatNotifyInstalled = true;

  function sendNotification(title, body, steamSound, silent) {
    window.__steamchatPost("steamchat:notify:" + JSON.stringify({
      title: String(title || ""),
      body: String(body || ""),
      steamSound: !!steamSound,
      silent: !!silent,
    }));
  }

  function isChatMessage(tag) {
    return /^(message|groupmsg)_/.test(String(tag || ""));
  }

  var steamSound = null;
  function playSteamSound() {
    if (window.__steamchatSteamSound !== true) return Promise.resolve(false);
    try {
      if (!steamSound) steamSound = new Audio("` + steamMessageSoundURL + `");
      steamSound.currentTime = 0;
      var played = Promise.resolve(steamSound.play()).then(function () { return true; }, function () { return false; });
      var timeout = new Promise(function (resolve) { setTimeout(function () { resolve(false); }, 1500); });
      return Promise.race([played, timeout]);
    } catch (e) {
      return Promise.resolve(false);
    }
  }

  var OriginalNotification = window.Notification;

  var NewNotification = function (title, options) {
    var body = options && options.body;
    if (!isChatMessage(options && options.tag)) {
      sendNotification(title, body, false, true);
      return;
    }
    playSteamSound().then(function (played) { sendNotification(title, body, played, played); });
  };

  if (OriginalNotification) {
    NewNotification.prototype = OriginalNotification.prototype;
  }

  // The OS grants or denies notifications natively; WKWebView's own permission
  // is never "granted", and Steam does not notify unless it sees "granted".
  Object.defineProperty(NewNotification, "permission", {
    get: function () {
      return "granted";
    },
  });
  NewNotification.requestPermission = function (callback) {
    if (typeof callback === "function") callback("granted");
    return Promise.resolve("granted");
  };

  window.Notification = NewNotification;
})();`
}
