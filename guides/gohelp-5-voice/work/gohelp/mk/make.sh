#!/bin/bash
# Makes the recordings the page uses: espeak-ng, trimmed, as 8 kHz mu-law (what PCMU carries).
# Run once, in the runner image with the network on: it prints each clip as base64 between markers.
set -eu
apt-get update -qq >/dev/null
apt-get install -y -qq espeak-ng sox >/dev/null 2>&1
mkdir -p /out
clip() { # name voice text
  espeak-ng -v "$2" -s 165 -w /tmp/raw.wav "$3"
  sox /tmp/raw.wav -r 8000 -c 1 -e mu-law -t raw /tmp/$1.ul gain -3 \
    silence 1 0.01 0.5% reverse silence 1 0.01 0.5% reverse
  echo "== $1 $(stat -c %s /tmp/$1.ul)"
  base64 -w 120 /tmp/$1.ul > /out/$1.b64
}
you=en-gb+m3
clip goroutine $you "What is a goroutine?"
clip channel   $you "No wait, what is a channel?"
clip hello     $you "hello is anyone there"
clip thanks    $you "great thanks bye"
clip safe      $you "Is a channel"
clip toclose   $you "safe to close"
clip twice     $you "twice?"
