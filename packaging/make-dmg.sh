#!/usr/bin/env bash
# 把 .app 打成 dmg：窗口里只有 ezshare.app 和 Applications 快捷方式，拖过去即可安装。
# 用法：make-dmg.sh <app 路径> <版本> <输出 dmg 路径>
set -euo pipefail

APP_PATH="$1"
VERSION="$2"
OUT="$3"

if [ ! -d "$APP_PATH" ]; then
  echo "找不到 $APP_PATH" >&2
  exit 1
fi

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT

cp -R "$APP_PATH" "$STAGE/"
ln -s /Applications "$STAGE/Applications"

# ad-hoc 签名，减少“已损坏，无法打开”的概率（真正的分发仍需开发者证书 + 公证）
codesign --force --deep --sign - "$STAGE/$(basename "$APP_PATH")" >/dev/null 2>&1 || true

mkdir -p "$(dirname "$OUT")"
rm -f "$OUT"
hdiutil create \
  -volname "ezshare $VERSION" \
  -srcfolder "$STAGE" \
  -ov -format UDZO -quiet \
  "$OUT"

echo "已生成 $OUT"
