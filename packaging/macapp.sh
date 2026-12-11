#!/usr/bin/env bash
# 把可执行文件打成一个可直接双击的 macOS .app
set -euo pipefail

APP_NAME="ezshare"
VERSION="${VERSION:-dev}"
SRC_BIN="${1:-${APP_NAME}}"
OUT_DIR="${OUT_DIR:-dist}"
BUNDLE="${OUT_DIR}/${APP_NAME}.app"
ICON_SRC="internal/assets/icons/appicon.png"

rm -rf "$BUNDLE"
mkdir -p "$BUNDLE/Contents/MacOS" "$BUNDLE/Contents/Resources"

cp "$SRC_BIN" "$BUNDLE/Contents/MacOS/$APP_NAME"
chmod +x "$BUNDLE/Contents/MacOS/$APP_NAME"

sed "s/__VERSION__/${VERSION}/g" packaging/Info.plist.tmpl > "$BUNDLE/Contents/Info.plist"

if [ -f "$ICON_SRC" ]; then
  ICONSET="${OUT_DIR}/AppIcon.iconset"
  rm -rf "$ICONSET"
  mkdir -p "$ICONSET"
  for s in 16 32 128 256 512; do
    sips -z "$s" "$s" "$ICON_SRC" --out "$ICONSET/icon_${s}x${s}.png" >/dev/null
    d=$((s * 2))
    sips -z "$d" "$d" "$ICON_SRC" --out "$ICONSET/icon_${s}x${s}@2x.png" >/dev/null
  done
  iconutil -c icns "$ICONSET" -o "$BUNDLE/Contents/Resources/AppIcon.icns"
  rm -rf "$ICONSET"
fi

plutil -lint "$BUNDLE/Contents/Info.plist" >/dev/null
echo "已生成 $BUNDLE"
