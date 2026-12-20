#!/bin/sh
# alive.sh PATTERN...: list the processes whose command line contains any of the patterns.
n=0
for p in /proc/[0-9]*; do
	cmd=$(tr '\0' ' ' < "$p/cmdline" 2>/dev/null)
	case "$cmd" in *alive.sh*) continue ;; esac
	for pat in "$@"; do
		case "$cmd" in
		*"$pat"*) echo "still running: $cmd"; n=$((n+1)); break ;;
		esac
	done
done
echo "$n still running"
