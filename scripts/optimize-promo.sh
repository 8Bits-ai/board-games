#!/usr/bin/env bash
# Turns raw generated images (web/public/promo/raw/*.png|jpg|webp) into the
# exact sizes the web app uses (WebP, center-cropped) and writes manifest.json.
#
#   bash scripts/optimize-promo.sh
#
# Needs ImageMagick 7 (`magick`). Missing raw files are reported, not fatal.
# The spec table below is the single source of truth (see docs/image-brief.md).
set -euo pipefail
cd "$(dirname "$0")/.."
RAW=web/public/promo/raw
OUT=web/public/promo
command -v magick >/dev/null || { echo "ImageMagick (magick) gerekli: brew install imagemagick"; exit 1; }

# name  ratio  sizes(WxH, comma separated)
SPEC="
kb-hero           16:9  1920x1080,960x540
kb-hero-mobile    9:16  1080x1920,720x1280
kb-table          16:9  1600x900,800x450
kb-mico           3:4   900x1200,450x600
kb-korsan         3:4   900x1200,450x600
kb-karasakal      3:4   900x1200,450x600
kb-liman          2:3   800x1200,400x600
kb-acikdeniz      2:3   800x1200,400x600
kb-dutchman       16:9  1600x900,800x450
kb-plank          16:9  1600x900,800x450
yk-hero           16:9  1920x1080,960x540
yk-hero-mobile    9:16  1080x1920,720x1280
home-hero         16:9  1920x1080,960x540
home-hero-mobile  9:16  1080x1920,720x1280
"

manifest="{"
first=1
missing=()
while read -r name ratio sizes; do
  [ -z "${name:-}" ] && continue
  src=$(ls "$RAW/$name".{png,jpg,jpeg,webp} 2>/dev/null | head -1 || true)
  if [ -z "$src" ]; then missing+=("$name"); continue; fi
  files=""
  IFS=',' read -ra list <<<"$sizes"
  for wh in "${list[@]}"; do
    w=${wh%x*}; h=${wh#*x}
    dst="$OUT/$name-$w.webp"
    # cover-crop to the exact box, strip metadata, good-quality WebP
    magick "$src" -auto-orient -resize "${w}x${h}^" -gravity center -extent "${w}x${h}" \
      -strip -quality 80 -define webp:method=6 "$dst"
    files+="${files:+,}{\"w\":$w,\"h\":$h,\"src\":\"/promo/$name-$w.webp\"}"
    printf '  %-28s %6s KB\n' "$dst" "$(( $(stat -f%z "$dst" 2>/dev/null || stat -c%s "$dst") / 1024 ))"
  done
  [ $first -eq 1 ] || manifest+=","
  first=0
  manifest+="\"$name\":{\"ratio\":\"$ratio\",\"files\":[$files]}"
done <<<"$SPEC"
manifest+="}"
echo "$manifest" >"$OUT/manifest.json"
echo "manifest: $OUT/manifest.json"
if [ ${#missing[@]} -gt 0 ]; then
  echo "Eksik ham görseller (${#missing[@]}): ${missing[*]}"
fi
