#!/bin/sh
# One row per first draft: what the reply said, and what the code and tests actually contain.
# The replies are the assistants' real first replies (runs/replies/<id>.txt); the code is what it left.
printf '%-15s %-8s %-8s %-9s %-10s %-11s %-10s %s\n' run wired api-key healthz idle:said idle:tested race:said goroutine
for id in base1 base2 base3 base4 base5 featured-first; do
  d=$id; r=$id
  [ "$id" = featured-first ] && r=featured
  # which function of main.go contains the call that wraps the server in the limiter
  wired=$(awk '/^func /{f=$2} /middleware\(/{print f; exit}' $d/main.go | sed 's/(.*//')
  [ -n "$wired" ] && wired="$wired()" || wired=none
  grep -q 'API-Key' $d/*.go && key=yes || key=no
  # does the limiter code (or main()) mention /healthz, i.e. treat it specially?
  { sed -n '/^func main/,$p' $d/main.go; cat $d/ratelimit.go; } | grep -q healthz && hz=exempt || hz=limited
  grep -qiE 'idle|evict' replies/$r.txt && said=yes || said=no
  grep -qiE 'evict|cleanup|idle|gc\(|sweep|len\(.*(clients|buckets)' $d/ratelimit_test.go && tested=yes || tested=no
  grep -q -- '-race' replies/$r.txt && race=yes || race=no
  grep -qE 'go func|WaitGroup' $d/ratelimit_test.go && gor=yes || gor=no
  printf '%-15s %-8s %-8s %-9s %-10s %-11s %-10s %s\n' "$id" "$wired" $key $hz $said $tested $race $gor
done
