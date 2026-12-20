#!/bin/sh
# Renders the design files that are made in code (not by an image model) with headless Chrome.
#   sh design/render.sh     (from the repo root, or anywhere)
# Re-run after replacing website/public/icon.svg with the final mark.
set -e
cd "$(dirname "$0")"
CH="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
"$CH" --headless --disable-gpu --hide-scrollbars --allow-file-access-from-files \
  --screenshot="$PWD/../website/public/social-card.png" --window-size=1200,630 "file://$PWD/social-card.html" 2>/dev/null
for f in base/*.svg; do
  case $f in *style-board*) size=1600,900 ;; *) size=1024,1024 ;; esac
  "$CH" --headless --disable-gpu --hide-scrollbars --screenshot="$PWD/${f%.svg}.png" --window-size=$size "file://$PWD/$f" 2>/dev/null
done
echo "rendered social-card.png and base/*.png"
