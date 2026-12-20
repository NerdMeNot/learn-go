#!/usr/bin/env bash
# Asks the server to say N bytes and then nap for 5 seconds, and reports how long curl
# waited for the very first byte of the response.
for n in 6 2000 3000 5000; do
  wait=$(curl -s -o /dev/null -w '%{time_starttransfer}' "localhost:8080/?bytes=$n")
  awk -v n="$n" -v s="$wait" 'BEGIN { printf "handler wrote %4d bytes   first byte reached curl after %.0fs\n", n, s }'
done
