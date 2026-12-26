#!/bin/sh
# Screenshot each page of any website at several sizes, in light and dark.
# Everything about the site comes from scripts/shots.env. See docs/screenshots.md.
set -eu

# load_settings <file>: export each NAME=value line, unless NAME is already set
load_settings() {
  while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in "" | \#*) continue ;; esac
    name="${line%%=*}"
    eval "[ -n \"\${$name+set}\" ]" || export "$name=${line#*=}"
  done <"$1"
}

load_settings "${SHOTS_ENV:-$(dirname "$0")/shots.env}"

chrome="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
url="${SHOTS_URL%/}"
start="${SHOTS_START:-}"
pages="${SHOTS_PAGES:-/}"
sizes="${SHOTS_SIZES:-phone:390x1500 desktop:1440x1500 wide:3440x1440}"
out="${SHOTS_OUT:-shots}"
wait="${SHOTS_WAIT:-30}"

if [ ! -x "$chrome" ]; then
  echo "Google Chrome not found at: $chrome"
  echo "Install Chrome, or set CHROME to its path."
  exit 1
fi

# is_up: whether anything answers at the site's address
is_up() {
  curl -s -o /dev/null --max-time 5 "$url/"
}

if [ -n "$start" ] && is_up; then
  echo "Something is already running at $url. Stop it, or change SHOTS_URL."
  exit 1
fi

if [ -z "$start" ] && ! is_up; then
  echo "Nothing is running at $url. Start the site, or set SHOTS_START."
  exit 1
fi

work="$(mktemp -d)"
server=""
trap '[ -z "$server" ] || kill -- "-$server" 2>/dev/null; rm -rf "$work"' EXIT
mkdir -p "$out"

if [ -n "$start" ]; then
  # Job control gives the site its own process group, so its child processes stop too.
  set -m
  sh -c "$start" >"$work/server.log" 2>&1 &
  server=$!
  set +m

  waited=0
  until is_up; do
    if [ "$waited" -ge "$wait" ] || ! kill -0 "$server" 2>/dev/null; then
      echo "The site didn't start. Its log:"
      cat "$work/server.log"
      exit 1
    fi
    waited=$((waited + 1))
    sleep 1
  done
fi

# stop_site: stop the site if this script started it
stop_site() {
  [ -n "$server" ] || return 0
  kill -- "-$server" 2>/dev/null || true
  wait "$server" 2>/dev/null || true
  server=""
}

# shoot <url> <file> <width> <height> <scheme: 0 dark, 1 light>
shoot() {
  "$chrome" --headless --disable-gpu --hide-scrollbars \
    --blink-settings=preferredColorScheme="$5" --window-size="$3,$4" \
    --virtual-time-budget=3000 --timeout=15000 --screenshot="$2" "$1" >/dev/null 2>&1
}

# shoot_narrow <url> <file> <width> <height> <scheme>: Chrome won't draw a window
# narrower than about 500px, so load a saved copy of the page inside a frame.
shoot_narrow() {
  "$chrome" --headless --disable-gpu --window-size="$3,$4" \
    --virtual-time-budget=3000 --timeout=15000 --dump-dom "$1" 2>/dev/null |
    sed "s|<head>|<head><base href=\"$url/\">|" >"$work/page.html"
  printf '<body style="margin:0"><iframe src="page.html" style="width:%spx;height:%spx;border:0"></iframe></body>' "$3" "$4" >"$work/frame.html"
  shoot "file://$work/frame.html" "$2" "$3" "$4" "$5"
}

for page in $pages; do
  name="$(echo "$page" | sed 's|^/||; s|/$||; s|/|-|g')"
  name="${name:-home}"
  for size in $sizes; do
    label="${size%%:*}"
    width="${size#*:}"
    height="${width#*x}"
    width="${width%x*}"
    take=shoot
    [ "$width" -ge 500 ] || take=shoot_narrow
    "$take" "$url$page" "$out/$name-$label-light.png" "$width" "$height" 1
    "$take" "$url$page" "$out/$name-$label-dark.png" "$width" "$height" 0
  done
  echo "Shot $page"
done

stop_site
echo "Screenshots saved in $out/"
