#!/usr/bin/env bash
# Delete the Cloud Run service and the images Cloud Build stored. Run when you are done.
set -euo pipefail
REGION="${REGION:-asia-south1}"
SERVICE="${SERVICE:-viral-app}"

gcloud run services delete "$SERVICE" --region "$REGION" --quiet || true
gcloud artifacts repositories delete cloud-run-source-deploy --location "$REGION" --quiet || true
# --source deploys also upload your code to this bucket
gcloud storage rm -r "gs://run-sources-$(gcloud config get-value project)-$REGION" --quiet || true
echo "Cleaned up. Check that nothing is left:"
gcloud run services list
gcloud artifacts repositories list
gcloud storage buckets list --format='value(name)'
