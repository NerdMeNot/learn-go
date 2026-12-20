#!/bin/bash
# Three workers that are restarted whenever they die, and every half second
# one of them, picked at random, is killed with kill -9. Runs until no job is
# queued or running.
declare -A pid
start() {
	./bin/worker -id "$1" -drain >> "$1.log" 2>&1 &
	pid[$1]=$!
}
pending() {
	sqlite3 jobs.db "SELECT count(*) FROM jobs WHERE status IN ('queued', 'running')"
}

for w in A B C; do start $w; done
kills=0
while [ "$(pending)" != 0 ]; do
	sleep 0.5
	w=$(shuf -n 1 -e A B C)
	# 2>/dev/null hides bash's "Killed" notice, which names the process id.
	{ kill -9 "${pid[$w]}" && wait "${pid[$w]}"; } 2>/dev/null
	if [ $? = 137 ]; then # 128 + 9: it was running, and SIGKILL ended it
		kills=$((kills + 1))
		start $w
	fi
done
wait
echo "workers killed with kill -9: $kills"
