#!/usr/bin/env bash
# A Kubernetes cluster in about ten seconds, for a Linux (arm64) container. It needs root
# inside the container, and no special privileges.
#
# k3s gives us the real API server, the real controller manager, the real scheduler and the
# real kubectl, in one binary. --disable-agent leaves out the part that runs containers, and
# ./kubelet stands in for it.
set -eu
version='v1.36.0%2Bk3s1'
sha256='5a4e4e76ddacb7997384746992439b9a75ed930d8d2b9caf1938571d416d8a0e'

if ! [ -x /usr/local/bin/k3s ]; then
  tmp=$(mktemp -d)
  curl -sSfL --retry 5 --retry-all-errors -o "$tmp/k3s" \
    "https://github.com/k3s-io/k3s/releases/download/$version/k3s-arm64"
  echo "$sha256  $tmp/k3s" | sha256sum -c - >/dev/null
  install -m 755 "$tmp/k3s" /usr/local/bin/k3s
  rm -r "$tmp"
fi
# k3s's kubectl reads its own copy of the kubeconfig unless it's told otherwise.
printf '#!/bin/sh\nexport KUBECONFIG="${KUBECONFIG:-$HOME/.kube/config}"\nexec k3s kubectl "$@"\n' > /usr/local/bin/kubectl
chmod +x /usr/local/bin/kubectl
mkdir -p "$HOME/.kube"

bash cluster/apiserver.sh
CGO_ENABLED=0 go build -o /tmp/pretend-kubelet ./cluster/kubelet
setsid nohup /tmp/pretend-kubelet > /tmp/pretend-kubelet.log 2>&1 < /dev/null &

kubectl apply -f cluster/apps.yaml
kubectl rollout status deploy api > /dev/null
kubectl rollout status deploy web > /dev/null
kubectl -n staging rollout status deploy api > /dev/null
kubectl -n prod rollout status deploy web > /dev/null
until kubectl get pods -l app=emails | grep -q CrashLoopBackOff; do sleep 1; done
echo "ready"
