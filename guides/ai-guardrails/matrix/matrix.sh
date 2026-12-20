#!/bin/bash
# For each bug: copy the clean program, put that one bug back, run every guard.
# A guard "catches" the bug when it exits non-zero. X = caught, . = it let it through.
# The first row is the clean program: if any guard fails there, the table means nothing.

BUGS="format swallowed-error goroutine-leak data-race type-assertion nil-map defer-in-loop body-not-closed ctx-ignored test-order"
GUARDS="gofmt vet staticcheck lint test-own test-reqs test-race test-shuffle"
HERE=$PWD
WORK=$(mktemp -d)

guard() { # guard name; runs in the current folder
  case $1 in
    gofmt)        test -z "$(gofmt -l .)" ;;
    vet)          go vet ./... ;;
    staticcheck)  go tool staticcheck ./... ;;
    lint)         golangci-lint run ;;
    test-own)     rm requirements_test.go && go test -count=1 ./... ;;
    test-reqs)    go test -count=1 ./... ;;
    test-race)    CGO_ENABLED=1 go test -count=1 -race ./... ;;
    test-shuffle) for seed in 1 2 3 4 5 6 7 8 9 10; do go test -count=1 -shuffle=$seed ./... || exit 1; done ;;
  esac
}

# build one variant: the clean program plus the files of one bug
variant() { # bug dir
  mkdir -p "$2"
  cp -r "$HERE"/. "$2"/ && rm -rf "$2/bugs" "$2/matrix.sh"
  if [ "$1" != clean ]; then
    for f in "$HERE/bugs/$1"/*; do
      name=$(basename "$f"); cp "$f" "$2/${name%.txt}"
    done
  fi
}

printf '%-17s' bug; for g in $GUARDS; do printf '%-13s' $g; done; echo
for bug in clean $BUGS; do
  printf '%-17s' $bug
  for g in $GUARDS; do
    d="$WORK/$bug/$g"; variant $bug "$d"
    ( cd "$d" && guard $g ) >"$d.log" 2>&1
    if [ $? -ne 0 ]; then touch "$d.log.failed"; printf '%-13s' X; else printf '%-13s' .; fi
  done
  echo
done

echo
echo "--- the first line each guard printed when it caught a bug ---"
PICK='[a-z.]+\.go(\.txt)?(:[0-9]+)?|panic:|--- FAIL|DATA RACE|fatal error|unexpected goroutines|^FAIL'
for bug in $BUGS; do
  echo "[$bug]"
  for g in $GUARDS; do
    log="$WORK/$bug/$g.log"
    [ -f "$log.failed" ] || continue
    printf '  %-13s %s\n' $g "$(grep -m1 -E "$PICK" "$log" | cut -c1-110)"
  done
done
