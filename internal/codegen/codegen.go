package codegen

import (
	"fmt"

	"apkeiz/internal/types"
	"apkeiz/internal/util"
)

// GenMainActivitySrc creates the full source code for MainActivity.java
func GenMainActivitySrc(req types.BuildRequest, isURL bool) string {
	loadURL := "file:///android_asset/index.html"
	if isURL {
		loadURL = req.URL
	}

	themeColorHex, _ := util.ParseThemeColor(req)

	transparentNavCode := ""
	if req.TransparentNav {
		transparentNavCode = `
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.LOLLIPOP) {
            getWindow().setNavigationBarColor(android.graphics.Color.TRANSPARENT);
        }`
	}

	zoomSettings := ""
	if req.PinchZoom {
		zoomSettings = `
        settings.setSupportZoom(true);
        settings.setBuiltInZoomControls(true);
        settings.setDisplayZoomControls(false);`
	} else {
		zoomSettings = `
        settings.setSupportZoom(false);
        settings.setBuiltInZoomControls(false);`
	}

	scrollbars := ""
	if req.HideScrollbars {
		scrollbars = `
        webView.setVerticalScrollBarEnabled(false);
        webView.setHorizontalScrollBarEnabled(false);`
	}

	longPress := ""
	if req.DisableLongPress {
		longPress = `
        webView.setOnLongClickListener(new View.OnLongClickListener() {
            @Override
            public boolean onLongClick(View v) {
                return true;
            }
        });
        webView.setLongClickable(false);`
	}

	webDebug := "false"
	if req.WebDebug {
		webDebug = "true"
	}

	return fmt.Sprintf(`package com.apkeiz;

import android.app.Activity;
import android.app.DownloadManager;
import android.content.Intent;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.view.View;
import android.view.Window;
import android.view.WindowManager;
import android.webkit.CookieManager;
import android.webkit.DownloadListener;
import android.webkit.URLUtil;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.widget.FrameLayout;
import android.widget.Toast;

public class MainActivity extends Activity {
    private WebView webView;
    private ValueCallback<Uri[]> uploadMessageAboveL;
    public static final int FILE_CHOOSER_RESULT_CODE = 10001;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        requestWindowFeature(Window.FEATURE_NO_TITLE);

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.LOLLIPOP) {
            Window window = getWindow();
            window.addFlags(WindowManager.LayoutParams.FLAG_DRAWS_SYSTEM_BAR_BACKGROUNDS);
            window.setStatusBarColor(Color.parseColor("%s"));
        }
        %s

        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(Color.parseColor("%s"));

        webView = new WebView(this);
        webView.setBackgroundColor(Color.TRANSPARENT);

        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setDatabaseEnabled(true);
        settings.setAllowFileAccess(true);
        settings.setAllowContentAccess(true);
        settings.setAllowFileAccessFromFileURLs(true);
        settings.setAllowUniversalAccessFromFileURLs(true);
        settings.setMediaPlaybackRequiresUserGesture(false);
        settings.setCacheMode(WebSettings.LOAD_DEFAULT);
        %s
        %s
        %s

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.KITKAT) {
            WebView.setWebContentsDebuggingEnabled(%s);
        }

        // Native JS Bridges
        webView.addJavascriptInterface(new APKeizBridges.ClipboardHelper(this), "APKeizClip");
        webView.addJavascriptInterface(new APKeizBridges.ShareHelper(this), "APKeizShare");
        webView.addJavascriptInterface(new APKeizBridges.NotificationHelper(this), "APKeizNotify");

        webView.setWebChromeClient(new APKeizChromeClient(this));
        webView.setWebViewClient(new APKeizWebViewClient(this));

        // Native Download Listener for Files, APKs, PDFs
        webView.setDownloadListener(new DownloadListener() {
            @Override
            public void onDownloadStart(String url, String userAgent, String contentDisposition, String mimeType, long contentLength) {
                try {
                    DownloadManager.Request request = new DownloadManager.Request(Uri.parse(url));
                    if (mimeType != null && !mimeType.isEmpty()) {
                        request.setMimeType(mimeType);
                    }
                    String cookies = CookieManager.getInstance().getCookie(url);
                    if (cookies != null) {
                        request.addRequestHeader("cookie", cookies);
                    }
                    request.addRequestHeader("User-Agent", userAgent);
                    request.setDescription("Downloading file...");
                    String filename = URLUtil.guessFileName(url, contentDisposition, mimeType);
                    request.setTitle(filename);
                    request.setNotificationVisibility(DownloadManager.Request.VISIBILITY_VISIBLE_NOTIFY_COMPLETED);
                    request.setDestinationInExternalPublicDir(Environment.DIRECTORY_DOWNLOADS, filename);

                    DownloadManager dm = (DownloadManager) getSystemService(DOWNLOAD_SERVICE);
                    if (dm != null) {
                        dm.enqueue(request);
                        Toast.makeText(MainActivity.this, "Downloading " + filename + "...", Toast.LENGTH_SHORT).show();
                    } else {
                        Intent intent = new Intent(Intent.ACTION_VIEW, Uri.parse(url));
                        startActivity(intent);
                    }
                } catch (Exception e) {
                    try {
                        Intent intent = new Intent(Intent.ACTION_VIEW, Uri.parse(url));
                        startActivity(intent);
                    } catch (Exception ex) {
                        Toast.makeText(MainActivity.this, "Download failed: " + ex.getMessage(), Toast.LENGTH_SHORT).show();
                    }
                }
            }
        });

        root.addView(webView, new FrameLayout.LayoutParams(
            FrameLayout.LayoutParams.MATCH_PARENT, 
            FrameLayout.LayoutParams.MATCH_PARENT
        ));

        setContentView(root);
        webView.loadUrl("%s");
    }

    public void setUploadMessageAboveL(ValueCallback<Uri[]> callback) {
        this.uploadMessageAboveL = callback;
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == FILE_CHOOSER_RESULT_CODE) {
            if (uploadMessageAboveL != null) {
                Uri[] results = null;
                if (resultCode == Activity.RESULT_OK && data != null) {
                    String dataString = data.getDataString();
                    if (dataString != null) {
                        results = new Uri[]{Uri.parse(dataString)};
                    }
                }
                uploadMessageAboveL.onReceiveValue(results);
                uploadMessageAboveL = null;
            }
        }
    }

    @Override
    public void onBackPressed() {
        if (webView != null && webView.canGoBack()) {
            webView.goBack();
        } else {
            super.onBackPressed();
        }
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (webView != null) webView.onResume();
    }

    @Override
    protected void onPause() {
        super.onPause();
        if (webView != null) webView.onPause();
    }

    @Override
    protected void onDestroy() {
        if (webView != null) {
            webView.destroy();
        }
        super.onDestroy();
    }
}
`,
		themeColorHex,
		transparentNavCode,
		themeColorHex,
		zoomSettings,
		scrollbars,
		longPress,
		webDebug,
		loadURL,
	)
}

// GenChromeClientSrc generates the APKeizChromeClient.java file.
func GenChromeClientSrc() string {
	return `package com.apkeiz;

import android.Manifest;
import android.annotation.TargetApi;
import android.app.AlertDialog;
import android.content.DialogInterface;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;
import android.webkit.GeolocationPermissions;
import android.webkit.JsResult;
import android.webkit.PermissionRequest;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebView;

public class APKeizChromeClient extends WebChromeClient {
    private MainActivity activity;

    public APKeizChromeClient(MainActivity activity) {
        this.activity = activity;
    }

    @Override
    public boolean onJsAlert(WebView view, String url, String message, final JsResult result) {
        new AlertDialog.Builder(activity)
            .setTitle("Notice")
            .setMessage(message)
            .setPositiveButton("OK", new DialogInterface.OnClickListener() {
                public void onClick(DialogInterface dialog, int which) {
                    result.confirm();
                }
            })
            .setCancelable(false)
            .create()
            .show();
        return true;
    }

    @Override
    public boolean onJsConfirm(WebView view, String url, String message, final JsResult result) {
        new AlertDialog.Builder(activity)
            .setTitle("Confirm")
            .setMessage(message)
            .setPositiveButton("OK", new DialogInterface.OnClickListener() {
                public void onClick(DialogInterface dialog, int which) {
                    result.confirm();
                }
            })
            .setNegativeButton("Cancel", new DialogInterface.OnClickListener() {
                public void onClick(DialogInterface dialog, int which) {
                    result.cancel();
                }
            })
            .setCancelable(false)
            .create()
            .show();
        return true;
    }

    @Override
    public void onGeolocationPermissionsShowPrompt(String origin, GeolocationPermissions.Callback callback) {
        callback.invoke(origin, true, false);
    }

    @Override
    @TargetApi(Build.VERSION_CODES.LOLLIPOP)
    public void onPermissionRequest(final PermissionRequest request) {
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                request.grant(request.getResources());
            }
        });
    }

    @Override
    public boolean onShowFileChooser(WebView webView, ValueCallback<Uri[]> filePathCallback, FileChooserParams fileChooserParams) {
        activity.setUploadMessageAboveL(filePathCallback);
        Intent intent = new Intent(Intent.ACTION_GET_CONTENT);
        intent.addCategory(Intent.CATEGORY_OPENABLE);
        intent.setType("*/*");
        activity.startActivityForResult(Intent.createChooser(intent, "Select File"), MainActivity.FILE_CHOOSER_RESULT_CODE);
        return true;
    }
}
`
}

// GenWebViewClientSrc generates the APKeizWebViewClient.java file.
func GenWebViewClientSrc(req types.BuildRequest) string {
	blockAdsCode := ""
	if req.BlockAds || req.AdGuardDNS {
		blockAdsCode = `
        if (url != null) {
            String lower = url.toLowerCase();
            String[] blocked = new String[]{
                "doubleclick.net", "googleadservices.com", "googlesyndication.com",
                "adnxs.com", "adroll.com", "criteo.com", "quantserve.com",
                "outbrain.com", "taboola.com", "popads.net", "propellerads.com",
                "adservice.google", "pagead2.googlesyndication.com"
            };
            for (String b : blocked) {
                if (lower.contains(b)) {
                    return new android.webkit.WebResourceResponse("text/plain", "UTF-8", null);
                }
            }
        }`
	}

	return fmt.Sprintf(`package com.apkeiz;

import android.content.Context;
import android.content.Intent;
import android.graphics.Bitmap;
import android.net.Uri;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebView;
import android.webkit.WebViewClient;

public class APKeizWebViewClient extends WebViewClient {
    private Context context;

    public APKeizWebViewClient(Context context) {
        this.context = context;
    }

    @Override
    public boolean shouldOverrideUrlLoading(WebView view, String url) {
        if (url == null) return false;

        // Intercept download URLs (.apk, .zip, .pdf, /api/download/) to trigger native download
        if (url.contains("/api/download/") || url.endsWith(".apk") || url.endsWith(".zip") || url.endsWith(".pdf")) {
            try {
                Intent intent = new Intent(Intent.ACTION_VIEW, Uri.parse(url));
                context.startActivity(intent);
                return true;
            } catch (Exception e) {
                // let webview or download listener handle it
            }
        }

        if (url.startsWith("http://") || url.startsWith("https://") || url.startsWith("file://")) {
            return false;
        }
        try {
            Intent intent = new Intent(Intent.ACTION_VIEW, Uri.parse(url));
            context.startActivity(intent);
            return true;
        } catch (Exception e) {
            return false;
        }
    }

    @Override
    public WebResourceResponse shouldInterceptRequest(WebView view, String url) {
        %s
        return super.shouldInterceptRequest(view, url);
    }
}
`, blockAdsCode)
}

// GenBridgesSrc generates the APKeizBridges.java file.
func GenBridgesSrc() string {
	return `package com.apkeiz;

import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.os.Build;
import android.webkit.JavascriptInterface;
import android.widget.Toast;

public class APKeizBridges {

    public static class ClipboardHelper {
        private Context context;
        public ClipboardHelper(Context context) { this.context = context; }

        @JavascriptInterface
        public void copy(String text) {
            ClipboardManager cm = (ClipboardManager) context.getSystemService(Context.CLIPBOARD_SERVICE);
            if (cm != null) {
                ClipData clip = ClipData.newPlainText("APKeiz", text);
                cm.setPrimaryClip(clip);
            }
        }

        @JavascriptInterface
        public String paste() {
            ClipboardManager cm = (ClipboardManager) context.getSystemService(Context.CLIPBOARD_SERVICE);
            if (cm != null && cm.hasPrimaryClip() && cm.getPrimaryClip().getItemCount() > 0) {
                CharSequence text = cm.getPrimaryClip().getItemAt(0).getText();
                return text != null ? text.toString() : "";
            }
            return "";
        }
    }

    public static class ShareHelper {
        private Context context;
        public ShareHelper(Context context) { this.context = context; }

        @JavascriptInterface
        public void share(String title, String text, String url) {
            Intent sendIntent = new Intent(Intent.ACTION_SEND);
            sendIntent.setType("text/plain");
            StringBuilder sb = new StringBuilder();
            if (text != null && !text.isEmpty()) sb.append(text).append(" ");
            if (url != null && !url.isEmpty()) sb.append(url);
            sendIntent.putExtra(Intent.EXTRA_TEXT, sb.toString());
            if (title != null && !title.isEmpty()) sendIntent.putExtra(Intent.EXTRA_SUBJECT, title);

            Intent chooser = Intent.createChooser(sendIntent, title != null && !title.isEmpty() ? title : "Share via");
            chooser.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            context.startActivity(chooser);
        }
    }

    public static class NotificationHelper {
        private Context context;
        private static final String CHANNEL_ID = "apkeiz_notifications";

        public NotificationHelper(Context context) {
            this.context = context;
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                NotificationChannel channel = new NotificationChannel(
                    CHANNEL_ID,
                    "App Notifications",
                    NotificationManager.IMPORTANCE_DEFAULT
                );
                NotificationManager nm = (NotificationManager) context.getSystemService(Context.NOTIFICATION_SERVICE);
                if (nm != null) nm.createNotificationChannel(channel);
            }
        }

        @JavascriptInterface
        public void show(String title, String body) {
            NotificationManager nm = (NotificationManager) context.getSystemService(Context.NOTIFICATION_SERVICE);
            if (nm != null) {
                Intent intent = new Intent(context, MainActivity.class);
                PendingIntent pi = PendingIntent.getActivity(context, 0, intent, Build.VERSION.SDK_INT >= Build.VERSION_CODES.M ? PendingIntent.FLAG_IMMUTABLE : 0);

                android.app.Notification.Builder builder;
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                    builder = new android.app.Notification.Builder(context, CHANNEL_ID);
                } else {
                    builder = new android.app.Notification.Builder(context);
                }
                builder.setContentTitle(title)
                       .setContentText(body)
                       .setSmallIcon(android.R.drawable.ic_dialog_info)
                       .setContentIntent(pi)
                       .setAutoCancel(true);

                nm.notify((int) System.currentTimeMillis(), builder.build());
            }
        }
    }
}
`
}
