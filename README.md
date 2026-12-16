# viral-app

Demo app from the DevFest Nagpur 2026 talk **"Containers in Production on Google Cloud: Autoscaling, Limits and Trade-offs from Cloud Run to GKE"**.

One small Go server that runs, unchanged, on your laptop, in Docker, with Docker Compose, on Cloud Run and on GKE. Follow the steps in order, or jump to the one you want.

## What you need

- [Go 1.24+](https://go.dev/dl/) for step 1
- [Docker](https://docs.docker.com/get-docker/) for steps 2 and 3
- [gcloud CLI](https://cloud.google.com/sdk/docs/install), a Google Cloud project with billing on, and [hey](https://github.com/rakyll/hey) for steps 4 and 5

## The app

| Endpoint | What it does |
|---|---|
| `GET /` | Says hello and shows which copy answered (`instance`). With Redis on, counts visits. |
| `GET /work` | Burns about 20 ms of CPU. The load test uses it to make Cloud Run add copies. |
| `GET /healthz` | Returns `ok`. Used by the Kubernetes readiness probe. On Cloud Run, Google reserves paths ending in `z`, so `/healthz` gives a Google 404 from outside. |

Every response has an `X-Instance` header with the name of the copy that answered. On Cloud Run every copy's hostname is `localhost`, so the app names itself `copy-xxxxxx` there.

## 1. On your laptop

```bash
go run .
curl localhost:8080
```

## 2. In a container

```bash
docker build -t viral-app .
docker run -p 8080:8080 viral-app
```

## 3. With Compose: app + Redis

```bash
docker compose up --build
curl localhost:8080    # run it twice: "visits" goes up
```

## 4. On Cloud Run

This creates real resources in your project. It costs very little for a short test, but run the teardown when you are done.

```bash
gcloud auth login
PROJECT_ID=your-project ./scripts/deploy_cloudrun.sh   # prints the service URL
URL=https://viral-app-xxxx.a.run.app ./scripts/load.sh # 5, then 40, then 100 users
./scripts/teardown.sh                                  # deletes the service, images and uploaded source
```

The deploy uses `--source .`: Cloud Build builds the image from the Dockerfile and stores it in Artifact Registry, then Cloud Run runs it. Settings: concurrency 4, min instances 0, max instances 20, region `asia-south1`. Change them in `scripts/deploy_cloudrun.sh`.

While the load test runs, open Cloud Run > viral-app > Metrics and watch the instance count climb. The script also prints how many different copies answered. It stops at 20 because of the max-instances cap.

If your free trial limits CPUs and copies stop climbing at around 8, run with `MAX_INSTANCES=8`.

## 5. On GKE (optional)

An Autopilot cluster costs money while it runs. Delete it when you are done.

```bash
gcloud container clusters create-auto viral --region asia-south1
gcloud container clusters get-credentials viral --region asia-south1
# build the same Dockerfile and push it to Artifact Registry
gcloud artifacts repositories create apps --repository-format=docker --location asia-south1
gcloud builds submit --tag asia-south1-docker.pkg.dev/$PROJECT_ID/apps/viral-app:1.0
# replace PROJECT_ID in k8s/deployment.yaml, then:
kubectl apply -f k8s/
kubectl get pods,svc,hpa

# clean up
gcloud container clusters delete viral --region asia-south1
gcloud artifacts repositories delete apps --location asia-south1
```

## Files

| File | Purpose |
|---|---|
| `main.go` | The server |
| `Dockerfile` | Multi-stage build: Go toolchain to build, distroless to run |
| `compose.yaml` | App + Redis on your laptop |
| `k8s/` | Deployment, Service and HorizontalPodAutoscaler for GKE |
| `scripts/` | Deploy, load test, count copies, tear down |
