#!/bin/bash
set -e

echo "==> Setting up APKeiz dependencies & tools..."

mkdir -p tools

JARS=(
  "android.jar:https://raw.githubusercontent.com/HashShin/H2APK/main/tools/android.jar"
  "d8.jar:https://raw.githubusercontent.com/HashShin/H2APK/main/tools/d8.jar"
  "apksigner.jar:https://raw.githubusercontent.com/HashShin/H2APK/main/tools/apksigner.jar"
  "bundletool.jar:https://raw.githubusercontent.com/HashShin/H2APK/main/tools/bundletool.jar"
)

for entry in "${JARS[@]}"; do
  name="${entry%%:*}"
  url="${entry#*:}"
  if [ ! -f "tools/$name" ]; then
    echo "Downloading $name..."
    wget -q -O "tools/$name" "$url" || curl -sL "$url" -o "tools/$name"
  else
    echo "$name already present."
  fi
done

echo "==> Checking system packages..."
if command -v apt-get >/dev/null 2>&1; then
  sudo apt-get update -qq
  sudo apt-get install -y openjdk-17-jdk-headless aapt2 zipalign zip golang-go || true
elif command -v pacman >/dev/null 2>&1; then
  sudo pacman -S --noconfirm jdk17-openjdk android-tools zip go || true
fi

echo "==> Setup complete! Run: go run main.go"
