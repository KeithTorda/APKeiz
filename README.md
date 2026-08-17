# APKeiz // Web to Android APK Forge 🚀

> **Fast, Lightweight, Cyberpunk-themed HTML & URL to Android APK Builder**  
> Built with pure Go and raw Android CLI SDK tools (`aapt2`, `javac`, `d8`, `zipalign`, `apksigner`).  
> **No Android Studio. No Gradle. Instant compilation.**

---

## ⚡ Features

- **Cyberpunk Developer UI**: Deep-space starry backdrop, neon-purple and electric-blue accents, cyan glow, live telemetry HUD, and real-time SSE streaming terminal.
- **3 Input Modes**:
  - 🌐 **Live Web URL**: Wrap any website, SaaS dashboard, or PWA into a high-performance Android APK.
  - 💻 **HTML / CSS / JS Playground**: Built-in editor with live device sandbox preview.
  - 📦 **Bundle Upload**: Drag & drop multi-file static web apps (.html, .css, .js, assets).
- **Native Android Hardware Bridges**:
  - Polyfilled Clipboard API (`navigator.clipboard.writeText`)
  - Web Share API (`navigator.share`)
  - Native Notifications API (`Notification.requestPermission`)
  - Camera, Microphone, and Geolocation prompts
- **Privacy & Security Shields**:
  - Integrated 50+ Ad & Tracker domain blocklist
  - AdGuard DNS blocking options
  - App intent redirect protection
- **Instant Output**:
  - Debug APK for instant sideloading
  - Signed Play Store Release bundle (`.aab`) and APK

---

## 🛠️ Quick Start

### 1. Requirements
- **Go (Golang)** 1.20+
- **JDK 17+** (with `javac`, `keytool`)
- **Android Build Tools** (`aapt2`, `zipalign`)

### 2. Setup Tools
On Windows (PowerShell):
```powershell
powershell -ExecutionPolicy Bypass -File scripts\setup_tools.ps1
```

On Linux / macOS:
```bash
chmod +x setup.sh
./setup.sh
```

### 3. Run APKeiz
```bash
go run main.go
```
The server will start and automatically open `http://localhost:8080` in your browser.

---

## 📂 Project Structure

```
WEB TO APP/
├── cmd/apkeiz/main.go          # Entry point for the server
├── internal/
│   ├── app/app.go              # Web server & API routing
│   ├── assets/                 # Embedded assets (Static UI & keystore)
│   │   ├── static/             # Cyberpunk frontend (HTML, CSS, JS)
│   │   └── keystore/           # Embedded debug.keystore
│   ├── build/                  # Build pipeline orchestrator
│   │   ├── build.go            # Sequential CLI execution (aapt2, javac, d8, etc.)
│   │   └── registry.go         # Concurrent job & log registry
│   ├── codegen/                # Code generation templates
│   │   ├── codegen.go          # Java source generation (MainActivity, ChromeClient)
│   │   ├── manifest.go         # AndroidManifest.xml generator
│   │   └── shims.go            # JavaScript-to-Java bridges
│   ├── config/config.go        # Cross-platform CLI tool locator
│   ├── types/types.go          # Data structures & models
│   └── util/util.go            # File & image helpers
├── scripts/setup_tools.ps1     # Automated Windows tool setup
├── tools/                      # Android JARs (android.jar, d8.jar, apksigner.jar)
├── go.mod                      # Go module
└── main.go                     # Root launcher
```

---

## 📄 License
MIT License. Built for high-speed Android application packaging.
