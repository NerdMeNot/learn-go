#!/usr/bin/env bash
# Asks the real Redis (port 6379) and ours (port 6380) the same questions, in the same
# order, and prints every answer that isn't identical.
asked=0 different=0
while read -r question; do
  asked=$((asked + 1))
  theirs=$(redis-cli --no-raw -p 6379 $question)
  ours=$(redis-cli --no-raw -p 6380 $question)
  if [ "$theirs" != "$ours" ]; then
    different=$((different + 1))
    printf '%s\n   redis  %s\n   ours   %s\n\n' "$question" "$theirs" "$ours"
  fi
done < questions.txt
echo "$asked questions, $different different answers"
