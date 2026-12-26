#!/bin/sh
# Start the site from local files, screenshot each page at phone, desktop and
# ultra-wide sizes in light and dark, then stop the site. See docs/screenshots.md.
set -eu

chrome="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
port="${SHOTS_PORT:-18099}"
content="${SHOTS_CONTENT:-storage/testdata}"
pages="${SHOTS_PAGES:-/ /articles /articles/test-article /projects /projects/timterests /reading-list /about}"
out="shots"
base="http://127.0.0.1:$port"

if [ ! -x "$chrome" ]; then
  echo "Google Chrome not found at: $chrome"
  echo "Install Chrome, or set CHROME to its path."
  exit 1
fi

if curl -s -o /dev/null "$base/"; then
  echo "Something is already running on port $port. Stop it, or set SHOTS_PORT."
  exit 1
fi

work="$(mktemp -d)"
cp -R "$content/." "$work/content"
mkdir -p "$work/content/settings" "$out"
printf 'articles: public\nprojects: public\nreading-list: public\nabout: public\nletters: public\n' >"$work/content/settings/sections.yaml"

PORT="$port" SESSION_NAME=shots SESSION_KEY=local-screenshots-only-not-a-secret \
  LOCAL_STORAGE_DIR="$work/content" ORIGIN_SECRET= SSM_PARAMETER_PATH= \
  SSL_CERT_FILE= SSL_KEY_FILE= GOATCOUNTER_URL= FONTAWESOME_KIT_ID= ./main >"$work/server.log" 2>&1 &
server=$!
trap 'kill "$server" 2>/dev/null; rm -rf "$work"' EXIT

tries=0
until curl -s -o /dev/null "$base/"; do
  tries=$((tries + 1))
  if [ "$tries" -ge 50 ] || ! kill -0 "$server" 2>/dev/null; then
    echo "The site didn't start. Its log:"
    cat "$work/server.log"
    exit 1
  fi
  sleep 0.2
done

# shoot <url> <file> <width> <height> <scheme: 0 dark, 1 light>
shoot() {
  "$chrome" --headless --disable-gpu --hide-scrollbars \
    --blink-settings=preferredColorScheme="$5" --window-size="$3,$4" \
    --virtual-time-budget=3000 --timeout=15000 --screenshot="$2" "$1" >/dev/null 2>&1
}

# Chrome won't draw a window narrower than about 500px, so phone shots load a
# saved copy of the page inside a 390px frame.
phone() {
  "$chrome" --headless --disable-gpu --dump-dom "$base$1" 2>/dev/null |
    sed "s|<head>|<head><base href=\"$base/\">|" >"$work/page.html"
  printf '<body style="margin:0"><iframe src="page.html" style="width:390px;height:1500px;border:0"></iframe></body>' >"$work/phone.html"
  shoot "file://$work/phone.html" "$2" 390 1500 "$3"
}

for page in $pages; do
  name="$(echo "$page" | sed 's|^/||; s|/|-|g')"
  name="${name:-home}"
  for scheme in light dark; do
    flag=1
    [ "$scheme" = dark ] && flag=0
    shoot "$base$page" "$out/$name-desktop-$scheme.png" 1440 1500 "$flag"
    shoot "$base$page" "$out/$name-wide-$scheme.png" 3440 1440 "$flag"
    phone "$page" "$out/$name-phone-$scheme.png" "$flag"
  done
  echo "Shot $page"
done

echo "Screenshots saved in $out/"
