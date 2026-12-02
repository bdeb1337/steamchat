package steampage

import "strings"

// voiceMessagePrefix starts a voice diagnostic line from the chat page.
const voiceMessagePrefix = "steamchat:voice:"

// chromeUserAgent is what Steam's voice gate sees. Steam starts voice only
// when UAParser names the browser Chrome (or Chromium Edge); the WebKit
// engine underneath implements every WebRTC API the voice code needs.
const chromeUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36"

// voiceCompatScript lets Steam's browser voice chat run in WebKit:
//   - navigator.userAgent reports Chrome, passing Steam's UAParser gate;
//   - RTCPeerConnection gets the legacy onaddstream/onremovestream handlers
//     Steam uses to receive audio, built on the standard track event;
//   - navigator.getUserMedia (legacy callback form) wraps
//     navigator.mediaDevices.getUserMedia, translating Chrome's old
//     {optional: [...]} audio constraints;
//   - HTMLMediaElement.setSinkId resolves as a no-op where WebKit lacks it
//     (Steam's mic test calls it without a catch);
//   - peer connection and track events are posted as voice diagnostics.
func voiceCompatScript() string {
	return `(function () {
  ` + steamchatBridgeJS + `

  if (window.__steamchatVoiceInstalled) return;
  window.__steamchatVoiceInstalled = true;

  function diag(m) {
    try { window.__steamchatPost("` + voiceMessagePrefix + `" + String(m).slice(0, 300)); } catch (e) {}
  }

  try {
    Object.defineProperty(Navigator.prototype, "userAgent", {
      get: function () { return "` + chromeUserAgent + `"; },
      configurable: true
    });
  } catch (e) { diag("user agent override failed: " + e); }

  if (window.HTMLMediaElement && !window.HTMLMediaElement.prototype.setSinkId) {
    window.HTMLMediaElement.prototype.setSinkId = function () { return Promise.resolve(); };
  }

  var PC = window.RTCPeerConnection;
  if (!PC) return;

  if (!("onaddstream" in PC.prototype)) {
    var hook = function (pc) {
      if (pc.__steamchatTrackHooked) return;
      pc.__steamchatTrackHooked = true;
      var seen = {};
      pc.addEventListener("track", function (ev) {
        var streams = ev.streams && ev.streams.length ? ev.streams : [new MediaStream([ev.track])];
        diag("remote track " + ev.track.kind + ", " + streams.length + " stream(s)");
        streams.forEach(function (s) {
          if (seen[s.id]) return;
          seen[s.id] = true;
          if (typeof pc.__steamchatOnAdd === "function") pc.__steamchatOnAdd({ type: "addstream", stream: s });
          s.addEventListener("removetrack", function () {
            if (s.getTracks().length > 0) return;
            delete seen[s.id];
            if (typeof pc.__steamchatOnRemove === "function") pc.__steamchatOnRemove({ type: "removestream", stream: s });
          });
        });
      });
    };
    Object.defineProperty(PC.prototype, "onaddstream", {
      get: function () { return this.__steamchatOnAdd || null; },
      set: function (fn) { hook(this); this.__steamchatOnAdd = fn; },
      configurable: true
    });
    Object.defineProperty(PC.prototype, "onremovestream", {
      get: function () { return this.__steamchatOnRemove || null; },
      set: function (fn) { hook(this); this.__steamchatOnRemove = fn; },
      configurable: true
    });
  }

  var Original = PC;
  var Wrapped = function (config) {
    var pc = new Original(config);
    diag("peer connection created");
    pc.addEventListener("iceconnectionstatechange", function () { diag("ice " + pc.iceConnectionState); });
    pc.addEventListener("connectionstatechange", function () { diag("connection " + pc.connectionState); });
    return pc;
  };
  Wrapped.prototype = Original.prototype;
  Object.setPrototypeOf(Wrapped, Original);
  window.RTCPeerConnection = Wrapped;

  // Steam calls the legacy navigator.getUserMedia(constraints, ok, fail)
  // with Chrome's old {optional: [...]} audio constraints. WebKit only has
  // navigator.mediaDevices.getUserMedia, so translate and forward.
  if (!navigator.getUserMedia && navigator.mediaDevices && navigator.mediaDevices.getUserMedia) {
    var modernAudio = function (audio) {
      if (!audio || typeof audio !== "object") return !!audio;
      var out = {};
      var items = [].concat(audio.optional || [], audio.mandatory ? [audio.mandatory] : []);
      items.forEach(function (item) {
        Object.keys(item || {}).forEach(function (k) {
          var v = item[k];
          if (k === "sourceId" || k === "deviceId") {
            if (v && v !== "default") out.deviceId = { ideal: v };
          } else if (k === "echoCancellation" || k === "googEchoCancellation") {
            out.echoCancellation = !!v;
          } else if (k === "googNoiseSupression" || k === "googNoiseSuppression" || k === "noiseSuppression" || k === "mozNoiseSuppression") {
            out.noiseSuppression = !!v;
          } else if (k === "googAutoGainControl" || k === "autoGainControl" || k === "mozAutoGainControl") {
            out.autoGainControl = !!v;
          }
        });
      });
      Object.keys(audio).forEach(function (k) {
        if (k !== "optional" && k !== "mandatory" && !(k in out)) out[k] = audio[k];
      });
      return Object.keys(out).length ? out : true;
    };
    navigator.getUserMedia = function (constraints, ok, fail) {
      var c = { audio: modernAudio(constraints && constraints.audio), video: false };
      diag("legacy getUserMedia " + JSON.stringify(c));
      navigator.mediaDevices.getUserMedia(c).then(ok, function (e) {
        if (typeof fail === "function") fail(e);
      });
    };
  }

  if (navigator.mediaDevices && navigator.mediaDevices.enumerateDevices) {
    var enumerate = navigator.mediaDevices.enumerateDevices.bind(navigator.mediaDevices);
    var rawGum = navigator.mediaDevices.getUserMedia.bind(navigator.mediaDevices);
    // WebKit hides devices until the page has been granted the microphone.
    // Steam lists devices once, when its voice settings open, so grant first
    // (stopping the stream at once) when the list has no labels yet.
    var unlock = function (list) {
      var hidden = list.some(function (d) { return d.kind === "audioinput" && !d.label; });
      if (!hidden) return Promise.resolve(list);
      return rawGum({ audio: true, video: false }).then(function (s) {
        s.getTracks().forEach(function (t) { t.stop(); });
        diag("microphone unlocked for device list");
        return enumerate();
      }, function () { return list; });
    };
    navigator.mediaDevices.enumerateDevices = function () {
      return enumerate().then(unlock).then(function (list) {
        diag("devices: " + list.map(function (d) {
          return d.kind + (d.label ? "[labelled]" : "[no label]") + (d.deviceId ? "" : "[no id]");
        }).join(", "));
        return list;
      });
    };
  }

  if (window.MediaRecorder) {
    var MR = window.MediaRecorder;
    // WebKit leaves mimeType empty until data arrives, and Steam labels its
    // mic test blob with the mimeType read right after start(). An unlabelled
    // blob does not play in WebKit, so ask for a concrete type up front.
    var pickType = function () {
      var types = ["audio/mp4", "audio/webm;codecs=opus"];
      for (var i = 0; i < types.length; i++) {
        if (!MR.isTypeSupported || MR.isTypeSupported(types[i])) return types[i];
      }
      return "";
    };
    var WrappedMR = function (stream, options) {
      if (!options || !options.mimeType) {
        var t = pickType();
        if (t) options = Object.assign({}, options || {}, { mimeType: t });
      }
      var r = new MR(stream, options);
      diag("recorder created " + JSON.stringify(options || {}) + " -> " + r.mimeType);
      r.addEventListener("dataavailable", function (e) { diag("recorder data " + (e.data ? e.data.size + " bytes " + e.data.type : "none")); });
      r.addEventListener("error", function (e) { diag("recorder error " + (e.error ? e.error.name : e)); });
      r.addEventListener("stop", function () { diag("recorder stopped, mime " + r.mimeType); });
      return r;
    };
    WrappedMR.prototype = MR.prototype;
    Object.setPrototypeOf(WrappedMR, MR);
    window.MediaRecorder = WrappedMR;
  }

  if (window.HTMLMediaElement && window.HTMLMediaElement.prototype.play) {
    var play = window.HTMLMediaElement.prototype.play;
    window.HTMLMediaElement.prototype.play = function () {
      var el = this;
      var src = el.srcObject ? "stream" : String(el.currentSrc || el.src).slice(0, 16);
      var p = play.apply(this, arguments);
      if (p && p.then) {
        p.then(function () { diag("play ok " + src + " vol " + el.volume + " muted " + el.muted); },
               function (e) { diag("play failed " + src + ": " + e.name + " " + e.message); });
      }
      return p;
    };
  }

  // Steam plays message sounds through WebAudio; log whether it tries and
  // whether WebKit lets the context run.
  ["AudioContext", "webkitAudioContext"].forEach(function (name) {
    var AC = window[name];
    if (!AC || AC.__steamchatWrapped) return;
    var WrappedAC = function (options) {
      var ctx = options === undefined ? new AC() : new AC(options);
      diag("audio context created, " + ctx.state);
      ctx.addEventListener("statechange", function () { diag("audio context " + ctx.state); });
      return ctx;
    };
    WrappedAC.prototype = AC.prototype;
    Object.setPrototypeOf(WrappedAC, AC);
    WrappedAC.__steamchatWrapped = true;
    window[name] = WrappedAC;
  });

  // Forward Steam's own voice log lines.
  ["log", "info", "warn", "error"].forEach(function (level) {
    var orig = console[level];
    if (typeof orig !== "function") return;
    console[level] = function () {
      try {
        var first = String(arguments[0]);
        if (first.indexOf("(VoiceChat)") >= 0 || first.indexOf("(WebRTC)") >= 0) diag("steam: " + first);
      } catch (e) {}
      return orig.apply(this, arguments);
    };
  });

  if (navigator.mediaDevices && navigator.mediaDevices.getUserMedia) {
    var gum = navigator.mediaDevices.getUserMedia.bind(navigator.mediaDevices);
    navigator.mediaDevices.getUserMedia = function (constraints) {
      diag("microphone requested");
      return gum(constraints).then(function (s) {
        diag("microphone granted, " + s.getAudioTracks().length + " audio track(s)");
        return s;
      }, function (e) {
        diag("microphone failed: " + e.name + " " + e.message);
        throw e;
      });
    };
  }
})();`
}

// parseVoiceDiag returns the text of a voice diagnostic message.
func parseVoiceDiag(message string) (string, bool) {
	text, ok := strings.CutPrefix(message, voiceMessagePrefix)
	if !ok || text == "" || len(text) > 300 {
		return "", false
	}
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, text), true
}
