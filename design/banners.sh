#!/bin/sh
# Turns design/originals/<article>.png into the sizes the site serves, in website/public/banners/,
# with the site's mark stamped top-left.
#   sh design/banners.sh [article ...]      (needs cwebp and Google Chrome; sips comes with macOS)
# With no article named it rebuilds them all.
# Then add the article to website/src/lib/banners.ts.
set -e
cd "$(dirname "$0")"
out=../website/public/banners
mkdir -p "$out"
CH="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
mark="$PWD/../website/public/icon.svg"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
[ $# -gt 0 ] || set -- $(ls originals | sed -n 's/\.png$//p')
for s in "$@"; do
  o="originals/$s.png"
  w=$(sips -g pixelWidth "$o" | awk '/pixelWidth/ {print $2}')
  h=$(sips -g pixelHeight "$o" | awk '/pixelHeight/ {print $2}')
  # The mark goes on the full-size art, far enough down to survive the social card's crop.
  printf '<body style="margin:0"><img src="file://%s" style="display:block;width:%spx;height:%spx"><img src="file://%s" style="position:absolute;left:3vw;top:7vh;width:7.5vw">' \
    "$PWD/$o" "$w" "$h" "$mark" > "$tmp/stamp.html"
  f="$tmp/stamped.png"
  rm -f "$f"
  "$CH" --headless --disable-gpu --hide-scrollbars --allow-file-access-from-files \
    --screenshot="$f" --window-size="$w,$h" "file://$tmp/stamp.html" 2>/dev/null
  cwebp -quiet -q 80 -resize 1600 0 "$f" -o "$out/$s.webp"
  cwebp -quiet -q 80 -resize 800 0 "$f" -o "$out/$s-800.webp"
  # The social card is 1200x630, a little wider than the art: cut more from the top, where
  # there is nothing, than from the bottom, where the headline is.
  crop=$((w * 630 / 1200))
  sips -c "$crop" "$w" --cropOffset $(((h - crop) * 6 / 10)) 0 "$f" --out "$out/$s-card.jpg" -s format jpeg -s formatOptions 82 >/dev/null
  sips -z 630 1200 "$out/$s-card.jpg" >/dev/null
done
echo "$(ls originals/*.png | wc -l | tr -d ' ') banners in website/public/banners"
