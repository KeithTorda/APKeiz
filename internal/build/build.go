package build

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"apkeiz/internal/codegen"
	"apkeiz/internal/config"
	"apkeiz/internal/types"
	"apkeiz/internal/util"
)

// Builder coordinates the entire Android APK build pipeline.
type Builder struct {
	BaseDir string
	Cfg     *config.Resolver
	Reg     *Registry
	ksOnce  sync.Once
	ksPath  string
}

func NewBuilder(baseDir string, cfg *config.Resolver, reg *Registry) *Builder {
	return &Builder{
		BaseDir: baseDir,
		Cfg:     cfg,
		Reg:     reg,
	}
}

// EnsureKeystore ensures the debug keystore is present on disk.
func (b *Builder) EnsureKeystore() string {
	b.ksOnce.Do(func() {
		ks := filepath.Join(b.BaseDir, "keystore", "debug.keystore")
		if _, err := os.Stat(ks); err == nil {
			b.ksPath = ks
			return
		}
		// Create default keystore if missing
		os.MkdirAll(filepath.Dir(ks), 0755)
		keytool := b.Cfg.FindTool("keytool")
		cmd := exec.Command(keytool, "-genkeypair", "-v",
			"-keystore", ks,
			"-storepass", "android",
			"-alias", "androiddebugkey",
			"-keypass", "android",
			"-keyalg", "RSA",
			"-keysize", "2048",
			"-validity", "10000",
			"-dname", "CN=Android Debug,O=Android,C=US")
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Printf("[keystore] Generation warning: %v (%s)\n", err, string(out))
		}
		b.ksPath = ks
	})
	return b.ksPath
}

// Build executes the pipeline asynchronously.
func (b *Builder) Build(id string, req types.BuildRequest, isURL bool) {
	rec, _ := b.Reg.Get(id)
	work := filepath.Join(b.BaseDir, "output", "build_"+id)
	logs := &strings.Builder{}

	logf := func(format string, args ...interface{}) {
		msg := fmt.Sprintf(format, args...)
		timestamp := time.Now().Format("15:04:05")
		line := fmt.Sprintf("[%s] %s", timestamp, msg)
		logs.WriteString(line + "\n")
		fmt.Println("[APKeiz Build]", line)
		select {
		case rec.LogCh <- line:
		default:
		}
	}

	defer func() {
		if r := recover(); r != nil {
			if r != "build-fail" {
				rec.Status = "failed"
				rec.Err = fmt.Sprintf("Fatal error: %v", r)
				logf("BUILD PANIC: %v", r)
			}
		}
		rec.Log = logs.String()
		close(rec.LogCh)
		os.RemoveAll(work)
	}()

	logf("Initializing APKeiz build pipeline for [%s]...", req.AppName)

	os.MkdirAll(work, 0755)
	proj := filepath.Join(work, "project")
	assetsDir := filepath.Join(proj, "assets")
	resDir := filepath.Join(proj, "res")
	flatDir := filepath.Join(work, "compiled_res")
	os.MkdirAll(assetsDir, 0755)
	os.MkdirAll(resDir, 0755)
	os.MkdirAll(flatDir, 0755)

	androidJar := b.Cfg.FindJar("android.jar")
	if _, err := os.Stat(androidJar); err != nil {
		logf("ERROR: android.jar not found at %s", androidJar)
		rec.Status = "failed"
		rec.Err = "android.jar not found"
		panic("build-fail")
	}

	// 1. Process App Icon
	var flatFiles []string
	hasIcon := false
	if req.Icon != "" {
		logf("Processing custom app icon...")
		iconData, err := base64.StdEncoding.DecodeString(req.Icon)
		if err == nil {
			mipmapDir := filepath.Join(resDir, "mipmap")
			os.MkdirAll(mipmapDir, 0755)
			iconPath := filepath.Join(mipmapDir, "icon.png")
			os.WriteFile(iconPath, util.CompressPNG(iconData), 0644)

			aapt2 := b.Cfg.FindTool("aapt2")
			out, err := exec.Command(aapt2, "compile", "-o", flatDir, iconPath).CombinedOutput()
			if err != nil {
				logf("Warning: Icon compilation skipped: %s", string(out))
			} else {
				matches, _ := filepath.Glob(filepath.Join(flatDir, "*.flat"))
				flatFiles = append(flatFiles, matches...)
				hasIcon = true
				logf("App icon compiled successfully.")
			}
		}
	}

	// 2. Process Styles
	logf("Generating application theme styles...")
	valuesDir := filepath.Join(resDir, "values")
	os.MkdirAll(valuesDir, 0755)
	stylesPath := filepath.Join(valuesDir, "styles.xml")
	themeHex, _ := util.ParseThemeColor(req)
	accentColor := util.SelectionAccentColor(themeHex)

	stylesXml := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<resources>
    <style name="AppTheme" parent="@android:style/Theme.NoTitleBar">
        <item name="android:windowBackground">#FF%s</item>
        <item name="android:windowNoTitle">true</item>
        <item name="android:colorAccent">%s</item>
        <item name="android:colorControlActivated">%s</item>
    </style>
</resources>`, strings.TrimPrefix(themeHex, "#"), accentColor, accentColor)
	os.WriteFile(stylesPath, []byte(stylesXml), 0644)

	aapt2 := b.Cfg.FindTool("aapt2")
	out, err := exec.Command(aapt2, "compile", "-o", flatDir, stylesPath).CombinedOutput()
	if err == nil {
		sf, _ := filepath.Glob(filepath.Join(flatDir, "values_styles.arsc.flat"))
		flatFiles = append(flatFiles, sf...)
	}

	// 3. Generate AndroidManifest.xml
	logf("Generating AndroidManifest.xml...")
	manifestPath := filepath.Join(proj, "AndroidManifest.xml")
	manifestContent := codegen.GenAndroidManifest(req, hasIcon)
	util.WriteFile(manifestPath, manifestContent)

	// 4. Populate Assets
	if !isURL {
		logf("Bundling HTML, CSS, and JavaScript assets...")
		indexHTML := codegen.WrapHTML(req)
		util.WriteFile(filepath.Join(assetsDir, "index.html"), indexHTML)

		for name, b64Data := range req.AssetFiles {
			data, err := base64.StdEncoding.DecodeString(b64Data)
			if err == nil {
				dest := filepath.Join(assetsDir, filepath.Clean("/"+name))
				os.MkdirAll(filepath.Dir(dest), 0755)
				os.WriteFile(dest, data, 0644)
			}
		}
	}

	// 5. Generate Java Sources
	logf("Generating native Java source files...")
	srcDir := filepath.Join(work, "src", "com", "apkeiz")
	os.MkdirAll(srcDir, 0755)

	util.WriteFile(filepath.Join(srcDir, "MainActivity.java"), codegen.GenMainActivitySrc(req, isURL))
	util.WriteFile(filepath.Join(srcDir, "APKeizChromeClient.java"), codegen.GenChromeClientSrc())
	util.WriteFile(filepath.Join(srcDir, "APKeizWebViewClient.java"), codegen.GenWebViewClientSrc(req))
	util.WriteFile(filepath.Join(srcDir, "APKeizBridges.java"), codegen.GenBridgesSrc())

	// 6. Compile Java with javac
	logf("Compiling Java classes with javac...")
	classesDir := filepath.Join(work, "classes")
	os.MkdirAll(classesDir, 0755)

	javaFiles, _ := filepath.Glob(filepath.Join(srcDir, "*.java"))
	javac := b.Cfg.FindTool("javac")
	javacArgs := []string{"-cp", androidJar, "-d", classesDir, "-source", "1.8", "-target", "1.8"}
	javacArgs = append(javacArgs, javaFiles...)

	out, err = exec.Command(javac, javacArgs...).CombinedOutput()
	if err != nil {
		logf("Javac compilation error: %s", string(out))
		rec.Status = "failed"
		rec.Err = fmt.Sprintf("javac failed: %s", string(out))
		panic("build-fail")
	}
	logf("Java classes compiled.")

	// 7. Convert Bytecode to Dalvik Executable (classes.dex) with d8
	logf("Converting bytecode to classes.dex using d8...")
	dexDir := filepath.Join(work, "dex")
	os.MkdirAll(dexDir, 0755)

	var classFiles []string
	filepath.Walk(classesDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && strings.HasSuffix(path, ".class") {
			classFiles = append(classFiles, path)
		}
		return nil
	})

	d8Jar := b.Cfg.FindJar("d8.jar")
	javaExe := b.Cfg.FindTool("java")
	d8Args := []string{"-cp", d8Jar, "com.android.tools.r8.D8", "--lib", androidJar, "--output", dexDir}
	d8Args = append(d8Args, classFiles...)

	out, err = exec.Command(javaExe, d8Args...).CombinedOutput()
	if err != nil {
		logf("d8 conversion error: %s", string(out))
		rec.Status = "failed"
		rec.Err = fmt.Sprintf("d8 failed: %s", string(out))
		panic("build-fail")
	}
	logf("DEX conversion complete.")

	// 8. Package Resources & Manifest with aapt2 link
	logf("Linking resources and packaging APK skeleton with aapt2...")
	unalignedApk := filepath.Join(work, "unaligned.apk")

	linkArgs := []string{"link", "-I", androidJar, "--manifest", manifestPath, "--min-sdk-version", "21", "--target-sdk-version", "34", "-o", unalignedApk}
	if !isURL {
		linkArgs = append(linkArgs, "-A", assetsDir)
	}
	linkArgs = append(linkArgs, flatFiles...)

	out, err = exec.Command(aapt2, linkArgs...).CombinedOutput()
	if err != nil {
		logf("aapt2 link error: %s", string(out))
		rec.Status = "failed"
		rec.Err = fmt.Sprintf("aapt2 link failed: %s", string(out))
		panic("build-fail")
	}

	// 9. Inject classes.dex and align APK
	logf("Packaging classes.dex into APK...")
	dexPath := filepath.Join(dexDir, "classes.dex")
	alignedApk := filepath.Join(work, "aligned.apk")

	zipalign := b.Cfg.FindTool("zipalign")
	hasZipalign := false
	if _, err := os.Stat(zipalign); err == nil {
		hasZipalign = true
	} else if _, err := exec.LookPath("zipalign"); err == nil {
		hasZipalign = true
	}

	if hasZipalign {
		zipTool := b.Cfg.FindTool("zip")
		exec.Command(zipTool, "-j", "-u", unalignedApk, dexPath).CombinedOutput()
		exec.Command(zipalign, "-f", "-p", "4", unalignedApk, alignedApk).CombinedOutput()
	}

	// If alignedApk does not exist yet, use our built-in Go zip repackager
	if _, err := os.Stat(alignedApk); err != nil {
		logf("Packaging APK archive...")
		if err := util.InjectDexIntoZip(unalignedApk, dexPath, alignedApk); err != nil {
			logf("Packaging error: %v", err)
			rec.Status = "failed"
			rec.Err = fmt.Sprintf("packaging failed: %v", err)
			panic("build-fail")
		}
	}

	// 10. Sign APK with apksigner
	finalDir := filepath.Join(b.BaseDir, "output")
	os.MkdirAll(finalDir, 0755)
	safeAppName := strings.ReplaceAll(req.AppName, " ", "_")
	if safeAppName == "" {
		safeAppName = "apkeiz_app"
	}
	finalAPKName := fmt.Sprintf("%s_%s.apk", safeAppName, id)
	finalAPKPath := filepath.Join(finalDir, finalAPKName)

	ksPath := b.EnsureKeystore()
	ksPass := "pass:android"

	if req.KeystoreBase64 != "" {
		logf("Applying release signing key...")
		customKs := filepath.Join(work, "custom.keystore")
		if rawKs, err := base64.StdEncoding.DecodeString(req.KeystoreBase64); err == nil {
			os.WriteFile(customKs, rawKs, 0644)
			ksPath = customKs
			if req.KeystorePass != "" {
				ksPass = "pass:" + req.KeystorePass
			}
		}
	}

	logf("Signing Android APK with apksigner...")
	apksignerJar := b.Cfg.FindJar("apksigner.jar")
	signArgs := []string{"-cp", apksignerJar, "com.android.apksigner.ApkSignerTool", "sign",
		"--ks", ksPath,
		"--ks-pass", ksPass,
		"--out", finalAPKPath,
		alignedApk,
	}

	out, err = exec.Command(javaExe, signArgs...).CombinedOutput()
	if err != nil {
		logf("apksigner error: %s", string(out))
		rec.Status = "failed"
		rec.Err = fmt.Sprintf("apksigner failed: %s", string(out))
		panic("build-fail")
	}

	rec.Status = "success"
	rec.APKName = finalAPKName
	logf("COMPLETE: Your Android APK is ready for download!")
}
