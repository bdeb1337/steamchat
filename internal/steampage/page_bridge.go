package steampage

// steamchatBridgeJS defines the shared message helper for injected page
// scripts. It uses the WebKit message handler (macOS, Linux), else WebView2's
// chrome.webview (Windows), else the Wails runtime invoke.
const steamchatBridgeJS = `if (!window.__steamchatPost) {
    window.__steamchatHasPost = function () {
      if (window.webkit && window.webkit.messageHandlers && window.webkit.messageHandlers.external &&
          typeof window.webkit.messageHandlers.external.postMessage === "function") {
        return true;
      }
      if (window.chrome && window.chrome.webview && typeof window.chrome.webview.postMessage === "function") {
        return true;
      }
      return !!(window._wails && typeof window._wails.invoke === "function");
    };

    window.__steamchatPost = function (message) {
      if (window.webkit && window.webkit.messageHandlers && window.webkit.messageHandlers.external &&
          typeof window.webkit.messageHandlers.external.postMessage === "function") {
        window.webkit.messageHandlers.external.postMessage(message);
        return;
      }
      if (window.chrome && window.chrome.webview && typeof window.chrome.webview.postMessage === "function") {
        window.chrome.webview.postMessage(message);
        return;
      }
      if (window._wails && typeof window._wails.invoke === "function") {
        window._wails.invoke(message);
        return;
      }
      console.error("steamchat: message handler missing");
    };
  }`
