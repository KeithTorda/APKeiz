package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Resolver detects and locates all needed Android CLI build tools.
type Resolver struct {
	BaseDir string
}

func NewResolver(baseDir string) *Resolver {
	return &Resolver{BaseDir: baseDir}
}

// FindTool returns the path to an executable tool, checking PATH and common installation directories.
func (r *Resolver) FindTool(name string) string {
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}

	// 1. Check Microsoft JDK & Java 17+ installations first
	jdkRoots := []string{
		`C:\Program Files\Microsoft\jdk-17.0.20.8-hotspot\bin`,
		`C:\Program Files\Java\jdk-17\bin`,
		`C:\Program Files\Eclipse Adoptium\jdk-17\bin`,
	}
	for _, root := range jdkRoots {
		candidate := filepath.Join(root, name+ext)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}

	// 2. Check local tools/ directory
	local := filepath.Join(r.BaseDir, "tools", name+ext)
	if _, err := os.Stat(local); err == nil {
		return local
	}

	// 3. Check system PATH
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	if ext != "" {
		if p, err := exec.LookPath(name + ext); err == nil {
			return p
		}
	}

	// 4. Check Android SDK Build-Tools locations if applicable
	sdkRoots := []string{
		os.Getenv("ANDROID_HOME"),
		os.Getenv("ANDROID_SDK_ROOT"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Android", "Sdk"),
		filepath.Join(os.Getenv("HOME"), "Android", "Sdk"),
		"/data/data/com.termux/files/usr/opt/android-sdk",
	}

	for _, sdk := range sdkRoots {
		if sdk == "" {
			continue
		}
		buildToolsDir := filepath.Join(sdk, "build-tools")
		entries, err := os.ReadDir(buildToolsDir)
		if err == nil {
			for i := len(entries) - 1; i >= 0; i-- { // Newest version first
				candidate := filepath.Join(buildToolsDir, entries[i].Name(), name+ext)
				if _, err := os.Stat(candidate); err == nil {
					return candidate
				}
			}
		}
	}

	return name // Fallback to raw command name
}

// FindJar locates jar files (d8.jar, apksigner.jar, android.jar, bundletool.jar) in tools/ or Android SDK.
func (r *Resolver) FindJar(name string) string {
	// 1. Local tools/ directory
	local := filepath.Join(r.BaseDir, "tools", name)
	if _, err := os.Stat(local); err == nil {
		return local
	}

	// 2. Android SDK platforms for android.jar
	if name == "android.jar" {
		sdkRoots := []string{
			os.Getenv("ANDROID_HOME"),
			os.Getenv("ANDROID_SDK_ROOT"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Android", "Sdk"),
			filepath.Join(os.Getenv("HOME"), "Android", "Sdk"),
		}
		for _, sdk := range sdkRoots {
			if sdk == "" {
				continue
			}
			platformsDir := filepath.Join(sdk, "platforms")
			entries, err := os.ReadDir(platformsDir)
			if err == nil {
				for i := len(entries) - 1; i >= 0; i-- {
					candidate := filepath.Join(platformsDir, entries[i].Name(), "android.jar")
					if _, err := os.Stat(candidate); err == nil {
						return candidate
					}
				}
			}
		}
	}

	return local
}

// CheckStatus checks if core tools are available.
func (r *Resolver) CheckStatus() map[string]bool {
	status := make(map[string]bool)

	tools := []string{"javac", "aapt2", "zipalign", "zip", "keytool"}
	for _, t := range tools {
		p := r.FindTool(t)
		_, err := exec.LookPath(p)
		if err == nil {
			status[t] = true
		} else {
			if _, statErr := os.Stat(p); statErr == nil {
				status[t] = true
			} else {
				status[t] = false
			}
		}
	}

	jars := []string{"android.jar", "d8.jar", "apksigner.jar"}
	for _, j := range jars {
		p := r.FindJar(j)
		if _, err := os.Stat(p); err == nil {
			status[j] = true
		} else {
			status[j] = false
		}
	}

	return status
}

func (r *Resolver) String() string {
	return fmt.Sprintf("Resolver[BaseDir=%s]", r.BaseDir)
}
