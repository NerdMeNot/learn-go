#!/usr/bin/env bash
# The opening scene: list the pods, copy a name, and be a little bit slow about using it.
run() { echo "\$ $*"; "$@"; }

run kubectl get pods -l app=api
name=$(kubectl get pods -l app=api -o jsonpath='{.items[0].metadata.name}')

echo
echo "# You select the first name with your mouse. Copy. Switch windows."
echo "# Somebody says hi on Slack. You say hi back."
echo "# Three desks away, a colleague merges a pull request, and it deploys."
kubectl rollout restart deploy api > /dev/null
kubectl rollout status deploy api > /dev/null
until [ "$(kubectl get pods -l app=api -o name | wc -l)" -eq 2 ]; do sleep 1; done
echo

run kubectl logs -f "$name"
