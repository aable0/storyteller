#!/usr/bin/env sh
# Renders the PWA icons in static/icons/ from the sources in icons/.
# Run it by hand after changing an icon (needs rsvg-convert, from
# librsvg); the PNGs are committed, so the build doesn't need it.
set -eu
cd "$(dirname "$0")/.."
out=static/icons
mkdir -p "$out"
rsvg-convert -w 192 -h 192 icons/icon.svg -o "$out/icon-192.png"
rsvg-convert -w 512 -h 512 icons/icon.svg -o "$out/icon-512.png"
rsvg-convert -w 512 -h 512 icons/maskable.svg -o "$out/maskable-512.png"
# iOS's home-screen icon (180 px is what current iPhones use).
rsvg-convert -w 180 -h 180 icons/icon.svg -o "$out/apple-touch-icon.png"
rsvg-convert -w 96 -h 96 icons/badge.svg -o "$out/badge-96.png"
echo "Icons written to $out/"
