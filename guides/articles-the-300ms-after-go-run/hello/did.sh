#!/usr/bin/env bash
# Runs `go run -x main.go`, and counts how often go called the compiler and the linker.
log=$(go run -x main.go 2>&1)
echo "it said:          $(tail -n 1 <<< "$log")"
echo "compiler ran:     $(grep -c '/compile -o' <<< "$log")"
echo "linker ran:       $(grep -c '/link -o' <<< "$log")"
