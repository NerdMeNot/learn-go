echo "# fakeclaude -scenario builtin:hello   (a stand-in for the Messages API, in another terminal)"
serve -scenario builtin:hello -gap 25ms
sh_ 'gohelp ask "what is a goroutine?" 2>/tmp/err; echo; echo "--- stderr:"; cat /tmp/err'

echo "# a rate limit, then an overloaded server, then an answer: the retries are shown on stderr"
serve -scenario builtin:flaky -gap 5ms
run gohelp ask "are you there?"

echo "# the status said 200 and then the stream broke: nothing is retried once words were shown"
serve -scenario builtin:midstream -gap 25ms
run gohelp ask "tell me something"

echo "# three words, then silence with the connection open: the idle watchdog, not a total timeout, ends it"
serve -scenario builtin:stall -gap 25ms
run gohelp ask -idle 1s -tries 1 "tell me something"

echo "# Ctrl-C mid-answer (SIGINT after 1s)"
rm -rf /tmp/rec; serve -scenario builtin:slow -gap 25ms -record /tmp/rec
printf "\$ gohelp ask \"count slowly\"   # ^C after 1s\n"
gohelp ask "count slowly" & pid=$!; sleep 1; kill -INT $pid; wait $pid; echo "[exit $?]"; echo
echo "# what the server saw (fakeclaude -record):"; cat /tmp/rec/log.txt
