#!/usr/bin/env bash
# bash try.sh <flag|cobra|kong|urfave>: the same few things go wrong in each program.
k=./k-$1
show() {
  echo "\$ k $*"
  $k "$@"
  echo "(exit status $?)"
  echo
}
show logs --help
show logs api -f
show logs --nope api
show lgos
echo '$ k completion bash | head -n 1'
$k completion bash 2>&1 | head -n 1
