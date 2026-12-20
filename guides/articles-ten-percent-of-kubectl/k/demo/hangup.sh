#!/usr/bin/env bash
# Opens a watch with curl, does nothing at all, and times how long the connection lasts.
cd "$(mktemp -d)"
get() { kubectl config view --raw -o jsonpath="{$1}" | base64 -d; }
get '.clusters[0].cluster.certificate-authority-data' > ca.crt
get '.users[0].user.client-certificate-data' > me.crt
get '.users[0].user.client-key-data' > me.key

echo "watching the pods..."
SECONDS=0
curl -sS -o /dev/null --cacert ca.crt --cert me.crt --key me.key \
  'https://127.0.0.1:6443/api/v1/namespaces/default/pods?watch=true'
status=$?
echo "the server hung up after $SECONDS seconds. curl's exit status: $status"
