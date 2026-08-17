# APKeiz — Web to Android APK Converter 🚀

> **Fast, Lightweight, High-Speed HTML & URL to Native Android APK Compiler**  
> Built with pure Go and raw Android toolchains (`aapt2`, `javac`, `d8`, `apksigner`).  
> **No Android Studio. No Gradle. Instant compilation in under 5 seconds.**

---

## ⚡ Core Features

- 🌐 **HTML to APK**: Compile pure HTML/CSS/JavaScript code directly into standalone Android applications.
- 🔗 **URL to APK**: Convert any live website, SaaS dashboard, or PWA into a high-performance native Android WebView app.
- ⚡ **Fast and Easy to Use**: Simple one-click forge with live terminal build progress and instant download.
- 🎨 **Splash & Icon Settings**: Custom launcher icon generation and auto-mipmap scaling for all Android screen densities.
- 🔑 **Release Sign**: Built-in cryptographic APK signing with `apksigner` and `debug.keystore` (or custom release keys).
- ♾️ **Unli Build APK**: Unlimited, unrestricted APK generation with zero quotas, subscriptions, or waitlists.

---

## 🖥️ Live Cyberpunk Developer Interface

- **Dark Space Theme**: Deep-space starry backdrop, neon-purple and electric-blue accents, and modern typography.
- **Live Device Frame Preview**: Real-time interactive mobile preview of your web app before compiling.
- **Live Build Terminal**: Real-time Server-Sent Events (SSE) telemetry logs.
- **Android 14 (Target SDK 34) Ready**: Full compatibility with the latest Android security and OS requirements.

---

## 🛠️ Quick Start

### 1. Requirements
- **Go (Golang)** 1.20+
- **JDK 17+** (with `javac`, `keytool`)
- **Android Build Tools** (`aapt2`, `zipalign`)

### 2. Setup Toolchain

On Windows (PowerShell):
```powershell
powershell -ExecutionPolicy Bypass -File scripts\setup_tools.ps1
```

On Linux / macOS:
```bash
chmod +x setup.sh
./setup.sh
```

### 3. Run APKeiz Locally
```bash
go run main.go
```
The server will start and automatically open `http://localhost:8080` in your browser.

---

## 🌐 Live Server

👉 **Live Instance:** [https://keizdev.me:8443](https://keizdev.me:8443)  
👉 **Tools Repo:** [https://keizdev.me](https://keizdev.me)

---

## 📂 Project Structure

```
WEB TO APP/
├── cmd/apkeiz/main.go          # Entry point for the server
├── internal/
│   ├── app/app.go              # Web server & API routing
│   ├── assets/                 # Embedded assets (Static UI & keystore)
│   │   ├── static/             # Cyberpunk frontend (HTML, CSS, JS, Avatar)
│   │   └── keystore/           # Embedded debug.keystore
│   ├── build/                  # Build pipeline orchestrator
│   │   ├── build.go            # Sequential CLI execution (aapt2, javac, d8, etc.)
│   │   └── registry.go         # Concurrent job & log registry
│   ├── codegen/                # Code generation templates
│   │   ├── codegen.go          # Java source generation (MainActivity, ChromeClient)
│   │   ├── manifest.go         # AndroidManifest.xml generator (Target SDK 34)
│   │   └── shims.go            # JavaScript-to-Java bridges
│   ├── config/config.go        # Cross-platform CLI tool locator
│   ├── types/types.go          # Data structures & models
│   └── util/util.go            # File, zip & image helpers
├── scripts/setup_tools.ps1     # Automated Windows tool setup
├── tools/                      # Android JARs (android.jar, d8.jar, apksigner.jar)
├── go.mod                      # Go module
└── main.go                     # Root launcher
```

---

## 📄 License
MIT License. Crafted with ❤️ by [Keiz](https://keizdev.me).
