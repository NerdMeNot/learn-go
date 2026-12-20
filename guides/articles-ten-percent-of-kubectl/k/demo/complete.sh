#!/usr/bin/env bash
# Plays the part of bash pressing Tab. A real shell fills in COMP_WORDS (what is typed so far)
# and COMP_CWORD (which word the cursor is on), then calls the function that
# `complete -F` registered, and reads the answers out of COMPREPLY.
source <(./k completion bash)
tab() {
  COMP_WORDS=("$@")
  COMP_CWORD=$((${#COMP_WORDS[@]} - 1))
  COMPREPLY=()
  _k
  echo "\$ ${COMP_WORDS[*]:0:$COMP_CWORD} <Tab>    ${COMP_WORDS[$COMP_CWORD]:+(after '${COMP_WORDS[$COMP_CWORD]}')}"
  printf '  %s\n' "${COMPREPLY[@]}"
}
tab k l
tab k logs ""
tab k ls -o ""
tab k ls --color a
