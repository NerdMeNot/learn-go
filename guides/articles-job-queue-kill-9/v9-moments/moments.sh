#!/bin/bash
# The same four deaths, against the finished worker. After each one we start
# worker B, wait for it to finish, and ask Ada's inbox what happened.
stat() {
	curl -s localhost:4025/stats | awk -F': ' -v k="$1" '$1 == k { print $2 }'
}
die() {
	title=$1 freeze=$2 ack_delay=$3
	rm -f jobs.db* frozen
	./bin/mailserver -ack-delay "$ack_delay" > /dev/null 2>&1 &
	mail=$!
	until curl -s localhost:4025/stats > /dev/null; do sleep 0.1; done
	./bin/signup ada@example.com > /dev/null

	FREEZE=$freeze ./bin/worker -id A -concurrency 1 > a.log 2>&1 &
	a=$!
	if [ -n "$freeze" ]; then
		until [ -e frozen ]; do sleep 0.05; done # until it reaches that line
	else
		curl -s 'localhost:4025/wait?delivered=1' > /dev/null # until the email has landed
	fi
	{ kill -9 $a; wait $a; } 2>/dev/null

	timeout 60 ./bin/worker -id B -concurrency 1 -drain > b.log 2>&1

	echo "$title"
	echo "    worker B says:   $(head -n 1 b.log)"
	echo "    the jobs table:  $(sqlite3 jobs.db 'SELECT status FROM jobs')"
	echo "    the provider:    $(stat requests) request(s), $(stat deduplicated) deduplicated"
	echo "    Ada's inbox:     $(curl -s 'localhost:4025/inbox?to=ada@example.com' | grep -o '[0-9]* email(s)')"
	echo
	{ kill $mail; wait $mail; } 2>/dev/null || true
}

die 'DEATH 1: before it called the mail provider'         before-send  0s
die 'DEATH 2: while it waited for the provider to answer' ''           2s
die 'DEATH 3: after the answer, before it wrote "done"'   after-answer 0s
die 'DEATH 4: right after it wrote "done"'                after-done   0s
