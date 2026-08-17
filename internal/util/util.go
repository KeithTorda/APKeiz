package util

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"apkeiz/internal/types"
)

// WriteFile writes data to filename, creating all necessary parent directories.
func WriteFile(filename string, data interface{}) error {
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	switch v := data.(type) {
	case string:
		return os.WriteFile(filename, []byte(v), 0644)
	case []byte:
		return os.WriteFile(filename, v, 0644)
	default:
		return fmt.Errorf("unsupported data type for WriteFile: %T", data)
	}
}

// CompressPNG decodes any incoming image and re-encodes it as an optimized standard PNG.
func CompressPNG(raw []byte) []byte {
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return raw
	}
	buf := new(bytes.Buffer)
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(buf, img); err != nil {
		return raw
	}
	return buf.Bytes()
}

// ParseThemeColor returns both the hex string (e.g., "#1C1C1E") and the 32-bit integer color value.
func ParseThemeColor(req types.BuildRequest) (string, uint32) {
	hex := strings.TrimSpace(req.ThemeColor)
	if hex == "" {
		hex = "#0A0D1D" // Default deep cyber dark
	}
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 && len(hex) != 8 {
		hex = "0A0D1D"
	}
	val, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return "#0A0D1D", 0xFF0A0D1D
	}
	if len(hex) == 6 {
		val = 0xFF000000 | val
		return "#" + hex, uint32(val)
	}
	return "#" + hex, uint32(val)
}

// SelectionAccentColor provides a complementary highlighted color for Android UI highlights.
func SelectionAccentColor(hex string) string {
	return "#00F0FF" // Electric cyber cyan
}

// SanitizePackageID ensures package ID has at least two segments (e.g. com.apkeiz.app)
func SanitizePackageID(pkg string) string {
	pkg = strings.TrimSpace(pkg)
	if pkg == "" {
		return "com.apkeiz.app"
	}
	parts := strings.Split(pkg, ".")
	if len(parts) < 2 {
		return "com.apkeiz." + pkg
	}
	var clean []string
	for _, p := range parts {
		var valid []rune
		for i, r := range p {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (i > 0 && r >= '0' && r <= '9') || r == '_' {
				valid = append(valid, r)
			}
		}
		if len(valid) == 0 {
			clean = append(clean, "app")
		} else {
			clean = append(clean, string(valid))
		}
	}
	return strings.Join(clean, ".")
}

// InjectDexIntoZip copies all files from srcApk into destApk and adds classes.dex
func InjectDexIntoZip(srcApk, dexPath, destApk string) error {
	r, err := zip.OpenReader(srcApk)
	if err != nil {
		return err
	}
	defer r.Close()

	out, err := os.Create(destApk)
	if err != nil {
		return err
	}
	defer out.Close()

	w := zip.NewWriter(out)
	defer w.Close()

	// Copy all existing entries from srcApk
	for _, file := range r.File {
		if file.Name == "classes.dex" {
			continue // Skip if already exists
		}
		rc, err := file.Open()
		if err != nil {
			return err
		}
		header := file.FileHeader
		targetWriter, err := w.CreateHeader(&header)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(targetWriter, rc)
		rc.Close()
		if err != nil {
			return err
		}
	}

	// Add classes.dex
	dexData, err := os.ReadFile(dexPath)
	if err != nil {
		return err
	}
	dexHeader := &zip.FileHeader{
		Name:   "classes.dex",
		Method: zip.Deflate,
	}
	dexWriter, err := w.CreateHeader(dexHeader)
	if err != nil {
		return err
	}
	_, err = dexWriter.Write(dexData)
	return err
}
