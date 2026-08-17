package types

import "time"

// BuildRequest defines all options passed from the Web UI to the builder.
type BuildRequest struct {
	// Basic App Identity
	AppName     string `json:"appName"`
	PackageID   string `json:"packageId"`
	VersionCode int    `json:"versionCode"`
	VersionName string `json:"versionName"`

	// Input Mode & Content
	Mode       string            `json:"mode"` // "url", "html", "upload"
	URL        string            `json:"url"`
	HTML       string            `json:"html"`
	CSS        string            `json:"css"`
	JS         string            `json:"js"`
	AssetFiles map[string]string `json:"assetFiles"` // filename -> base64 content

	// Visual Appearance & Splash
	Icon            string `json:"icon"` // base64 PNG
	ThemeColor      string `json:"themeColor"`
	TransparentNav  bool   `json:"transparentNav"`
	SplashEnabled   bool   `json:"splashEnabled"`
	SplashColor     string `json:"splashColor"`
	SplashImage     string `json:"splashImage"` // base64
	SplashDuration  int    `json:"splashDuration"`
	SplashAnimation string `json:"splashAnimation"` // "fade", "slide", "none"
	SplashUseIcon   bool   `json:"splashUseIcon"`

	// WebView Behaviors
	PullRefresh      bool `json:"pullRefresh"`
	PinchZoom        bool `json:"pinchZoom"`
	HideScrollbars   bool `json:"hideScrollbars"`
	DisableLongPress bool `json:"disableLongPress"`
	AllowCleartext   bool `json:"allowCleartext"`

	// Privacy & Ad Blocking (URL mode)
	BlockAds   bool `json:"blockAds"`
	AdGuardDNS bool `json:"adGuardDns"`

	// Permissions
	PermCamera       bool `json:"permCamera"`
	PermMic          bool `json:"permMic"`
	PermNotification bool `json:"permNotification"`
	PermLocation     bool `json:"permLocation"`

	// Build / Signing Mode
	ModeRelease    bool   `json:"modeRelease"` // false: Debug APK, true: Release AAB + APK
	KeystoreBase64 string `json:"keystoreBase64"`
	KeystorePass   string `json:"keystorePass"`
	KeyAlias       string `json:"keyAlias"`
	KeyPass        string `json:"keyPass"`

	// Advanced
	WebDebug bool `json:"webDebug"`
}

// BuildRecord holds current state and log streaming channels for an active or finished build.
type BuildRecord struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"` // "building", "success", "failed"
	Log       string    `json:"log"`
	LogCh     chan string `json:"-"`
	APKName   string    `json:"apkName,omitempty"`
	AABName   string    `json:"aabName,omitempty"`
	Err       string    `json:"err,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// BuildResponse is returned immediately when a build job is enqueued.
type BuildResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}
