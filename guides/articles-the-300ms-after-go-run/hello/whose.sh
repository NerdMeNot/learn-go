#!/usr/bin/env bash
# Whose code is in this program? Adds up the functions in a Go binary by who wrote them.
go tool nm -size "$1" | awk '
  $3 == "T" || $3 == "t" {
    if      ($4 ~ /^main\./)                        who = "1 you"
    else if ($4 ~ /^(runtime|internal\/runtime)/)   who = "2 the Go runtime"
    else if ($4 ~ /^fmt\./)                         who = "3 fmt"
    else                                            who = "4 everything else"
    n[who]++; bytes[who] += $2; N++; B += $2
  }
  END {
    for (w in n) printf "%s|%d|%d|%.2f\n", w, n[w], bytes[w], 100 * bytes[w] / B
    printf "5 the lot|%d|%d|%.2f\n", N, B, 100
  }' | sort | awk -F'|' '
  BEGIN { printf "%-18s %9s %14s %8s\n", "", "functions", "bytes of code", "share" }
  { printf "%-18s %9d %14d %7.2f%%\n", substr($1, 3), $2, $3, $4 }'
