#!/usr/bin/env bash
# Optional live lab: apply your manifests to a local cluster and watch a zero-downtime rollout.
# Prereqs: minikube start   (or kind create cluster)
set -euo pipefail
cd "$(dirname "$0")/../src/k8s"
kubectl get ns orders >/dev/null 2>&1 || kubectl create namespace orders
kubectl -n orders create secret generic orders-db --from-literal=password=dev-only --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f .
echo "Watching rollout (the image is fictional, so expect ImagePullBackOff unless you point it at a real image):"
kubectl -n orders rollout status deploy/orders --timeout=60s || true
kubectl -n orders get deploy,rs,pods,svc,pdb,hpa,netpol -o wide
echo
echo "Things to try:"
echo "  kubectl -n orders set image deploy/orders orders=nginxinc/nginx-unprivileged:1.27 && kubectl -n orders rollout status deploy/orders"
echo "  kubectl -n orders rollout undo deploy/orders"
echo "  kubectl drain <node> --ignore-daemonsets   # see the PDB in action"
