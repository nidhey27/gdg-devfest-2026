#!/usr/bin/env bash
# Build the image from the Dockerfile and deploy it to Cloud Run.
# Usage: PROJECT_ID=my-project ./scripts/deploy_cloudrun.sh
set -euo pipefail

PROJECT_ID="${PROJECT_ID:?set PROJECT_ID}"
REGION="${REGION:-asia-south1}"   # Mumbai, closest to Nagpur
SERVICE="${SERVICE:-viral-app}"
MAX="${MAX_INSTANCES:-20}"         # lower to 8 if your free trial caps CPUs

gcloud config set project "$PROJECT_ID"
gcloud services enable run.googleapis.com cloudbuild.googleapis.com artifactregistry.googleapis.com

# --source .           Cloud Build builds the Dockerfile and stores the image
# --concurrency 4      each copy takes 4 requests at once, so load forces new copies
# --min-instances 0    no traffic, no copies, no bill
# --max-instances      a cap on copies, and on cost
gcloud run deploy "$SERVICE" \
  --source . \
  --region "$REGION" \
  --allow-unauthenticated \
  --cpu 1 --memory 256Mi \
  --concurrency 4 \
  --min-instances 0 --max-instances "$MAX" \
  --set-env-vars APP_VERSION=cloudrun-1.0,WORK_ITERS=200000

URL=$(gcloud run services describe "$SERVICE" --region "$REGION" --format='value(status.url)')
echo
echo "Deployed: $URL"
echo "Next:     curl -i $URL"
echo "Load:     URL=$URL ./scripts/load.sh"
