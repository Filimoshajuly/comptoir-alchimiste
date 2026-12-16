#!/usr/bin/env bash
# Pré-télécharge les images de la journée, à lancer pendant la pause.
# - images de construction et de Compose : dans le Docker de la machine ;
# - images de la stack et du TP : directement dans le profil minikube « comptoir »
#   (à créer d'abord : minikube start -p comptoir).
set -euo pipefail

for image in \
  golang:1.27.5-alpine3.25 \
  python:3.14.11-slim-trixie \
  node:26.15.0-alpine3.25 \
  gcr.io/distroless/static-debian13:nonroot \
  postgres:18.7-alpine3.25 \
  aquasec/trivy:0.77.0
do
  docker pull "$image"
done

for image in \
  docker.io/grafana/loki:3.7.11 \
  docker.io/grafana/tempo:3.1.2 \
  docker.io/grafana/grafana:13.4.0-distroless \
  docker.io/kiwigrid/k8s-sidecar:2.14.3 \
  quay.io/prometheus/prometheus:v3.17.0 \
  quay.io/prometheus-operator/prometheus-config-reloader:v0.96.0 \
  ghcr.io/open-telemetry/opentelemetry-collector-releases/opentelemetry-collector-contrib:0.167.0 \
  postgres:18.7-alpine3.25
do
  minikube -p comptoir image pull "$image"
done
echo "Toutes les images sont prêtes."
