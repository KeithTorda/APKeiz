package codegen

import (
	"fmt"
	"strings"

	"apkeiz/internal/types"
	"apkeiz/internal/util"
)

// GenAndroidManifest builds a complete AndroidManifest.xml string tailored to user configuration.
func GenAndroidManifest(req types.BuildRequest, hasIcon bool) string {
	pkgID := util.SanitizePackageID(req.PackageID)
	appName := req.AppName
	if appName == "" {
		appName = "APKeiz App"
	}
	appName = strings.ReplaceAll(appName, "&", "&amp;")
	appName = strings.ReplaceAll(appName, "<", "&lt;")
	appName = strings.ReplaceAll(appName, ">", "&gt;")
	appName = strings.ReplaceAll(appName, "\"", "&quot;")

	iconAttr := ""
	if hasIcon {
		iconAttr = ` android:icon="@mipmap/icon" android:roundIcon="@mipmap/icon"`
	}

	cleartextAttr := ""
	if req.AllowCleartext {
		cleartextAttr = ` android:usesCleartextTraffic="true"`
	}

	var perms []string
	perms = append(perms, `    <uses-permission android:name="android.permission.INTERNET" />`)
	perms = append(perms, `    <uses-permission android:name="android.permission.ACCESS_NETWORK_STATE" />`)
	perms = append(perms, `    <uses-permission android:name="android.permission.WRITE_EXTERNAL_STORAGE" android:maxSdkVersion="28" />`)
	perms = append(perms, `    <uses-permission android:name="android.permission.READ_EXTERNAL_STORAGE" android:maxSdkVersion="32" />`)

	if req.PermCamera {
		perms = append(perms, `    <uses-permission android:name="android.permission.CAMERA" />`)
		perms = append(perms, `    <uses-feature android:name="android.hardware.camera" android:required="false" />`)
		perms = append(perms, `    <uses-feature android:name="android.hardware.camera.autofocus" android:required="false" />`)
	}
	if req.PermMic {
		perms = append(perms, `    <uses-permission android:name="android.permission.RECORD_AUDIO" />`)
		perms = append(perms, `    <uses-permission android:name="android.permission.MODIFY_AUDIO_SETTINGS" />`)
	}
	if req.PermNotification {
		perms = append(perms, `    <uses-permission android:name="android.permission.POST_NOTIFICATIONS" />`)
		perms = append(perms, `    <uses-permission android:name="android.permission.VIBRATE" />`)
	}
	if req.PermLocation {
		perms = append(perms, `    <uses-permission android:name="android.permission.ACCESS_FINE_LOCATION" />`)
		perms = append(perms, `    <uses-permission android:name="android.permission.ACCESS_COARSE_LOCATION" />`)
	}

	vCode := req.VersionCode
	if vCode <= 0 {
		vCode = 1
	}
	vName := req.VersionName
	if vName == "" {
		vName = "1.0.0"
	}

	mainActivity := `        <activity
            android:name="com.apkeiz.MainActivity"
            android:exported="true"
            android:theme="@style/AppTheme"
            android:configChanges="orientation|screenSize|keyboardHidden|screenLayout|smallestScreenSize|uiMode"
            android:windowSoftInputMode="adjustResize"
            android:hardwareAccelerated="true">
            <intent-filter>
                <action android:name="android.intent.action.MAIN" />
                <category android:name="android.intent.category.LAUNCHER" />
            </intent-filter>
        </activity>`

	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android"
    package="%s"
    android:versionCode="%d"
    android:versionName="%s">

    <uses-sdk
        android:minSdkVersion="21"
        android:targetSdkVersion="34" />

%s

    <application
        android:label="%s"%s%s
        android:theme="@style/AppTheme"
        android:hardwareAccelerated="true"
        android:allowBackup="true"
        android:supportsRtl="true">

%s

    </application>
</manifest>`,
		pkgID,
		vCode,
		vName,
		strings.Join(perms, "\n"),
		appName,
		iconAttr,
		cleartextAttr,
		mainActivity,
	)
}
