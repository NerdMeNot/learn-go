#!/bin/sh
# Takes the code from each of the 30 recorded sessions, adds a test the assistant
# never saw (checks/<task>/), and asks four questions of it: is it formatted, does
# go vet like it, does the test pass, does the program run?
printf '%-21s %-6s %-5s %-5s %s\n' session gofmt vet test run
total=0 clean=0
for dir in "$PWD"/recordings/*.files; do
	id=$(basename "$dir" .files)
	task=${id%%-*}
	work=$(mktemp -d)
	cp -R "$dir"/. "$work"
	cp "$PWD/checks/$task"/* "$work"
	fmt=ok vet=ok test=ok run=ok
	[ -z "$(cd "$work" && gofmt -l .)" ] || fmt=FAIL
	(cd "$work" && go vet .) >/dev/null 2>&1 || vet=FAIL
	(cd "$work" && go test .) >/dev/null 2>&1 || test=FAIL
	(cd "$work" && go run .) >/dev/null 2>&1 || run=FAIL
	printf '%-21s %-6s %-5s %-5s %s\n' "$id" $fmt $vet $test $run
	total=$((total + 1))
	[ "$fmt$vet$test$run" = okokokok ] && clean=$((clean + 1))
	rm -rf "$work"
done
echo
echo "$clean of $total passed all four"
