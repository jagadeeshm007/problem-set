#!/usr/bin/env bash
# Optional live lab: deploy the ORIGINAL broken manifests (from the `stubs` tag) into a scratch
# namespace and debug them for real with kubectl. Prereq: minikube start
set -euo pipefail
ns=p5-broken
root="$(git rev-parse --show-toplevel)"
kubectl get ns $ns >/dev/null 2>&1 || kubectl create namespace $ns
for f in 01-crashloop 02-imagepull 03-pending 04-no-endpoints 05-readiness 06-oomkilled 08-rollout-stuck; do
  git -C "$root" show "stubs:devops/problem_5/src/broken/$f.yaml" | kubectl -n $ns apply -f - || true
done
echo
echo "Now investigate:   kubectl -n $ns get pods,svc,endpoints"
echo "                   kubectl -n $ns describe pod <name> ; kubectl -n $ns get events --sort-by=.lastTimestamp"
echo "Clean up with:     kubectl delete ns $ns"
