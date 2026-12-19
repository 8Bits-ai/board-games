#!/usr/bin/env bash
# Renders docs/pdf/guide.html to docs/Nasil-Oynanir-8bits.pdf with headless Chrome.
set -euo pipefail
cd "$(dirname "$0")/.."
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --disable-gpu --no-pdf-header-footer \
  --allow-file-access-from-files --virtual-time-budget=5000 \
  --print-to-pdf="$PWD/docs/Nasil-Oynanir-8bits.pdf" "file://$PWD/docs/pdf/guide.html" 2>/dev/null
echo "docs/Nasil-Oynanir-8bits.pdf"
