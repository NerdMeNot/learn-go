#!/usr/bin/env bash
# Runs a command in a session of its own, so everything it starts (and everything left behind when its
# parent dies) is still in that session. If it is still going after 20 seconds, lists who is alive in it,
# and after 30 seconds it pulls the plug on all of them.
setsid "$@" <&0 &
pid=$!

members() { # the pids in the command's session
	for p in /proc/[0-9]*; do
		read -r stat 2>/dev/null <"$p/stat" || continue
		read -r _ _ _ session _ <<<"${stat##*) }"
		[ "$session" = "$pid" ] && echo "${p#/proc/}"
	done
}

for second in $(seq 30); do
	sleep 1
	if ! kill -0 "$pid" 2>/dev/null; then
		wait "$pid"
		echo "--- gohelp finished ---"
		exit
	fi
	if [ "$second" = 20 ]; then
		echo "--- it's been 20 seconds. still running:"
		for p in $(members); do
			what=$(tr '\0' ' ' 2>/dev/null <"/proc/$p/cmdline")
			[ -n "$what" ] && echo "      $what"
		done
	fi
done
echo "--- 30 seconds. pulling the plug ---"
kill -9 $(members) 2>/dev/null
wait "$pid" 2>/dev/null
exit 1
