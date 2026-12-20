echo "# the seam: gohelp talk. Each input line is something said; a new line while an answer is still coming talks over it."
rm -rf /tmp/rec; serve -scenario /gohelp/scenarios/talk.json -gap 25ms -record /tmp/rec
printf '$ ( echo "what is a goroutine"; sleep 1.2; echo "no wait, what is a channel" ) | gohelp talk\n'
( echo "what is a goroutine"; sleep 1.2; echo "no wait, what is a channel" ) | gohelp talk; echo "[exit $?]"
echo
echo "# what the server was sent (fakeclaude -record): the interrupted question is in the first request only"
sh_ 'ls /tmp/rec; for f in /tmp/rec/*; do printf "%s: %s mentions the goroutine question\n" "$f" "$(grep -c "what is a goroutine" $f)"; done'
