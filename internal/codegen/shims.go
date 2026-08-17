package codegen

import (
	"strings"

	"apkeiz/internal/types"
)

// InjectShims inserts Android JavaScript bridge shims before </body> or at the end of HTML content.
func InjectShims(htmlContent string, req types.BuildRequest) string {
	script := `
<script>
(function() {
    // APKeiz Native Bridge Initialization
    window.__APKEIZ_NATIVE__ = true;

    // Clipboard Polyfill
    if (window.APKeizClip && (!navigator.clipboard || !navigator.clipboard.writeText)) {
        navigator.clipboard = navigator.clipboard || {};
        navigator.clipboard.writeText = function(text) {
            return new Promise(function(resolve, reject) {
                try {
                    window.APKeizClip.copy(String(text));
                    resolve();
                } catch(e) {
                    reject(e);
                }
            });
        };
        navigator.clipboard.readText = function() {
            return new Promise(function(resolve) {
                try {
                    resolve(window.APKeizClip.paste() || "");
                } catch(e) {
                    resolve("");
                }
            });
        };
    }

    // Web Share API Polyfill
    if (window.APKeizShare && !navigator.share) {
        navigator.share = function(data) {
            return new Promise(function(resolve, reject) {
                try {
                    var title = data.title || "";
                    var text = data.text || "";
                    var url = data.url || "";
                    window.APKeizShare.share(title, text, url);
                    resolve();
                } catch(e) {
                    reject(e);
                }
            });
        };
    }

    // Notification API Polyfill
    if (window.APKeizNotify) {
        window.Notification = function(title, options) {
            options = options || {};
            var body = options.body || "";
            window.APKeizNotify.show(String(title), String(body));
        };
        window.Notification.permission = "granted";
        window.Notification.requestPermission = function(cb) {
            if (cb) cb("granted");
            return Promise.resolve("granted");
        };
    }
})();
</script>`

	lower := strings.ToLower(htmlContent)
	if idx := strings.LastIndex(lower, "</body>"); idx != -1 {
		return htmlContent[:idx] + script + "\n" + htmlContent[idx:]
	}
	return htmlContent + "\n" + script
}

// WrapHTML packages raw HTML, CSS, and JS strings into a clean single HTML document.
func WrapHTML(req types.BuildRequest) string {
	html := req.HTML
	if html == "" {
		html = "<div style=\"display:flex;align-items:center;justify-content:center;height:100vh;font-family:sans-serif;\"><h1>Welcome to APKeiz</h1></div>"
	}

	// Check if already a full HTML document
	lower := strings.ToLower(html)
	if strings.Contains(lower, "<html") || strings.Contains(lower, "<!doctype") {
		// Inject custom CSS and JS if present
		if req.CSS != "" {
			styleTag := "<style>\n" + req.CSS + "\n</style>"
			if idx := strings.Index(lower, "</head>"); idx != -1 {
				html = html[:idx] + styleTag + "\n" + html[idx:]
			} else {
				html = styleTag + "\n" + html
			}
		}
		if req.JS != "" {
			scriptTag := "<script>\n" + req.JS + "\n</script>"
			lower = strings.ToLower(html)
			if idx := strings.LastIndex(lower, "</body>"); idx != -1 {
				html = html[:idx] + scriptTag + "\n" + html[idx:]
			} else {
				html = html + "\n" + scriptTag
			}
		}
		return InjectShims(html, req)
	}

	// Otherwise wrap into a full responsive HTML template
	full := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
    <title>` + req.AppName + `</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif; background: #000; color: #fff; }
` + req.CSS + `
    </style>
</head>
<body>
` + html + `
` + `<script>` + req.JS + `</script>` + `
</body>
</html>`

	return InjectShims(full, req)
}
