#!/usr/bin/env bash
# Starts k3s's control plane, or restarts it with extra flags:
#   bash cluster/apiserver.sh [--kube-apiserver-arg=...]
set -eu
if [ -f /tmp/k3s.pid ]; then
  pid=$(cat /tmp/k3s.pid)
  kill "$pid"
  # wait until it has exited (or is a zombie that nobody has collected yet)
  while [ -e "/proc/$pid" ] && ! grep -q '^State:.*Z' "/proc/$pid/status"; do sleep 0.5; done
fi
setsid nohup k3s server --disable-agent \
  --disable=traefik,servicelb,metrics-server,local-storage,coredns \
  --disable-cloud-controller --disable-helm-controller --disable-network-policy \
  --egress-selector-mode=disabled \
  --write-kubeconfig "$HOME/.kube/config" \
  "$@" > /tmp/k3s.log 2>&1 < /dev/null &
echo $! > /tmp/k3s.pid
for _ in $(seq 120); do
  kubectl get --raw /readyz > /dev/null 2>&1 && exit 0
  sleep 1
done
echo "the API server didn't come up:"; tail -n 30 /tmp/k3s.log; exit 1
