#!/bin/bash
# This time worker A isn't killed. It's paused, for longer than its lease,
# and then it's allowed to carry on.
row() {
	sqlite3 jobs.db "SELECT status || ', attempt ' || attempts || ', worker ' || worker FROM jobs"
}

./bin/worker -id A -concurrency 1 -drain > a.log 2>&1 &
a=$!
curl -s 'localhost:4025/wait?delivered=1' > /dev/null
kill -STOP $a
echo "--- worker A freezes, halfway through its job"
cat a.log
echo "the jobs table: $(row)"
echo
echo "--- worker B starts"
./bin/worker -id B -concurrency 1 -drain
echo "the jobs table: $(row)"
echo
echo "--- worker A wakes up"
seen=$(wc -l < a.log)
kill -CONT $a
wait $a
tail -n +$((seen + 1)) a.log
echo "the jobs table: $(row)"
