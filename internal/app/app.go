package app

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"apkeiz/internal/assets"
	"apkeiz/internal/build"
	"apkeiz/internal/config"
	"apkeiz/internal/types"
)

// App manages the web server, router, and build engine.
type App struct {
	BaseDir  string
	Resolver *config.Resolver
	Registry *build.Registry
	Builder  *build.Builder
	Port     string
}

func NewApp() *App {
	baseDir, _ := os.Getwd()
	cfg := config.NewResolver(baseDir)
	reg := build.NewRegistry()
	b := build.NewBuilder(baseDir, cfg, reg)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &App{
		BaseDir:  baseDir,
		Resolver: cfg,
		Registry: reg,
		Builder:  b,
		Port:     port,
	}
}

func (a *App) Run() {
	mux := http.NewServeMux()

	// Static Files from Embedded FS
	staticSub, err := fs.Sub(assets.StaticFS, "static")
	if err != nil {
		fmt.Printf("[APKeiz Error] Failed to load static embed: %v\n", err)
	}
	fileServer := http.FileServer(http.FS(staticSub))
	mux.Handle("/", fileServer)

	// API Handlers
	mux.HandleFunc("/api/build", a.handleBuild)
	mux.HandleFunc("/api/status/", a.handleStatus)
	mux.HandleFunc("/api/log/", a.handleLogStream)
	mux.HandleFunc("/api/download/", a.handleDownload)
	mux.HandleFunc("/api/tools", a.handleToolsStatus)

	addr := ":" + a.Port
	fmt.Printf(`
  ╔════════════════════════════════════════════════════════════════╗
  ║                      APKeiz FORGE CORE                         ║
  ║         HTML & URL to Native Android APK Generator             ║
  ╚════════════════════════════════════════════════════════════════╝

  [+] Web UI Running at: http://localhost:%s
  [+] Platform:         %s (%s)
  [+] Working Dir:      %s
  [+] Ready for incoming builds...

`, a.Port, runtime.GOOS, runtime.GOARCH, a.BaseDir)

	go a.openBrowser("http://localhost:" + a.Port)

	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Printf("[APKeiz Fatal] Server failed to start: %v\n", err)
	}
}

func (a *App) openBrowser(url string) {
	time.Sleep(500 * time.Millisecond)
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		exec.Command("open", url).Start()
	case "linux":
		exec.Command("xdg-open", url).Start()
	}
}

func (a *App) handleBuild(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req types.BuildRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid JSON request: %v", err), http.StatusBadRequest)
		return
	}

	// Generate Random Unique ID
	b := make([]byte, 4)
	rand.Read(b)
	jobID := fmt.Sprintf("%d_%s", time.Now().Unix(), hex.EncodeToString(b))

	a.Registry.Create(jobID)

	isURL := (req.Mode == "url")
	go a.Builder.Build(jobID, req, isURL)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(types.BuildResponse{
		ID:     jobID,
		Status: "building",
	})
}

func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/status/")
	if id == "" {
		http.Error(w, "Missing job id", http.StatusBadRequest)
		return
	}

	rec, ok := a.Registry.Get(id)
	if !ok {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rec)
}

func (a *App) handleLogStream(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/log/")
	if id == "" {
		http.Error(w, "Missing job id", http.StatusBadRequest)
		return
	}

	rec, ok := a.Registry.Get(id)
	if !ok {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// If build already completed, send full log
	if rec.Status == "success" || rec.Status == "failed" {
		lines := strings.Split(rec.Log, "\n")
		for _, l := range lines {
			if l != "" {
				fmt.Fprintf(w, "data: %s\n\n", l)
			}
		}
		flusher.Flush()
		return
	}

	// Stream live logs
	for line := range rec.LogCh {
		fmt.Fprintf(w, "data: %s\n\n", line)
		flusher.Flush()
	}
}

func (a *App) handleDownload(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/download/")
	if id == "" {
		http.Error(w, "Missing job id", http.StatusBadRequest)
		return
	}

	rec, ok := a.Registry.Get(id)
	if !ok || rec.APKName == "" {
		http.Error(w, "Artifact not found", http.StatusNotFound)
		return
	}

	apkPath := filepath.Join(a.BaseDir, "output", rec.APKName)
	if _, err := os.Stat(apkPath); err != nil {
		http.Error(w, "File not on disk", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", rec.APKName))
	w.Header().Set("Content-Type", "application/vnd.android.package-archive")
	http.ServeFile(w, r, apkPath)
}

func (a *App) handleToolsStatus(w http.ResponseWriter, r *http.Request) {
	status := a.Resolver.CheckStatus()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
