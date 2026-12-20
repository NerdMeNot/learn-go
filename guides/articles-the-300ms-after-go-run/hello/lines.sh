#!/usr/bin/env bash
# Lists every .go file in every package main.go needs, and counts their lines.
files=$(go list -deps -f '{{$dir := .Dir}}{{range .GoFiles}}{{$dir}}/{{.}}{{"\n"}}{{end}}' main.go | grep .)
echo "files of Go:  $(wc -l <<< "$files")"
echo "lines of Go:  $(cat $files | wc -l)"
echo "written by you: $(wc -l < main.go)"
