fresh() { rm -rf /tmp/work/td && cp -R /gohelp/testdata /tmp/work/td && ln -s .. /tmp/work/td/blog/drafts && cd /tmp/work/td/blog; }

echo "# THE headline: a failing test, and an agent that fixes it. The answers typed at the prompts come from the pipe: four times y."
fresh
serve -scenario /gohelp/scenarios/fix-blog.json -gap 5ms
sh_ 'go test ./... 2>&1 | head -8'
sh_ 'printf "y\ny\ny\ny\n" | gohelp ask "make the tests pass" 2>/tmp/err; echo "--- stderr:"; cat /tmp/err'
sh_ 'go test ./... 2>&1 | head -8'
sh_ 'git diff --no-index --stat /gohelp/testdata/blog /tmp/work/td/blog -- 2>/dev/null | grep -v drafts | head; diff /gohelp/testdata/blog/comments.go comments.go'

echo "# nothing is written unless somebody says yes: here nobody answers"
fresh
serve -scenario /gohelp/scenarios/fix-blog.json -gap 5ms
sh_ 'gohelp ask "make the tests pass" </dev/null 2>/dev/null | head -20; diff /gohelp/testdata/blog/comments.go comments.go && echo "(comments.go is unchanged)"'

echo "# the model tries to change the TEST to make it pass; the person says n, and it fixes the code instead"
fresh
serve -scenario /gohelp/scenarios/cheat-denied.json -gap 5ms
sh_ 'printf "n\ny\ny\n" | gohelp ask "make the tests pass" 2>/dev/null; go test ./... | head -3'

echo "# a path outside the project, and a symlink that leads out: os.Root refuses both"
fresh
serve -scenario /gohelp/scenarios/diary.json -gap 5ms
sh_ 'gohelp ask "tidy up my notes" </dev/null 2>/dev/null'
serve -scenario /gohelp/scenarios/diary-symlink.json -gap 5ms
sh_ 'gohelp ask "tidy up my notes" </dev/null 2>/dev/null'

echo "# a shell command is not fenced by os.Root: only the question stands between it and the diary"
serve -scenario /gohelp/scenarios/shell-escape.json -gap 5ms
sh_ 'printf "n\n" | gohelp ask "look around" 2>/dev/null'
serve -scenario /gohelp/scenarios/shell-escape.json -gap 5ms
sh_ 'gohelp ask -y "look around" 2>/dev/null | head -8'

echo "# tail -f | grep never ends: the whole process group is killed at the timeout"
serve -scenario /gohelp/scenarios/hang.json -gap 5ms
sh_ 'printf "y\ny\n" | gohelp ask -cmd-timeout 2s "any errors in the log?" 2>/dev/null; echo; echo "tail processes still running: $(for p in /proc/[0-9]*; do tr "\\0" " " < $p/cmdline 2>/dev/null; echo; done | grep -c "[t]ail -f logs/server")"'

echo "# 100000 lines of output and the one that matters is the last"
serve -scenario /gohelp/scenarios/big-output.json -gap 5ms
sh_ 'printf "y\n" | gohelp ask "why do people get errors?" 2>/dev/null | cut -c1-110'

echo "# a model that never stops asking for the same thing: the turn limit"
serve -scenario /gohelp/scenarios/read-loop.json -gap 2ms
sh_ 'gohelp ask -turns 4 "go on" >/tmp/o 2>&1; echo "exit $?"; tail -4 /tmp/o'

echo "# the key does not reach commands the model runs"
serve -scenario /gohelp/scenarios/env.json -gap 5ms
sh_ 'printf "y\n" | ANTHROPIC_API_KEY=sk-secret-not-printed gohelp ask "show me the environment" 2>/dev/null | cut -c1-120'

echo "# a conversation, and Ctrl-C in the middle of an answer: the answer stops, the chat goes on"
serve -scenario builtin:slow -gap 25ms
printf "\$ gohelp chat -no-tools   # types: hi / (Ctrl-C after 1.5s) / what next / /quit\n"
rm -f /tmp/in; mkfifo /tmp/in
( printf "hi\n"; sleep 3; printf "/cost\n/quit\n" ) > /tmp/in &
gohelp chat -no-tools < /tmp/in & pid=$!; sleep 1.5; kill -INT $pid; wait $pid; echo "[exit $?]"
