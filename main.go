// viral-app: the demo app for "Containers in Production on Google Cloud" (DevFest Nagpur 2026).
//
// One small HTTP server that runs unchanged on a laptop, in Docker Compose,
// on Cloud Run and on GKE. Settings come from environment variables:
//
//	PORT        port to listen on (Cloud Run sets this; default 8080)
//	REDIS_ADDR  if set, count page visits in Redis (shows Compose wiring)
//	WORK_ITERS  CPU cost of /work, used to make Cloud Run scale (default 200000)
//	APP_VERSION shown in responses, handy for showing a rollout (default dev)
//
// Endpoints:
//
//	GET /         hello + which copy (instance) answered
//	GET /work     burns a little CPU, used by the load test
//	GET /healthz  liveness check for Cloud Run and Kubernetes
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
)

type app struct {
	instance  string        // hostname: different for every container copy
	version   string        // APP_VERSION
	workIters int           // CPU cost of /work
	rdb       *redis.Client // nil when REDIS_ADDR is not set
}

func main() {
	host, _ := os.Hostname()
	if host == "" || host == "localhost" {
		// Cloud Run gives every copy the hostname "localhost", so make up a unique name.
		b := make([]byte, 3)
		rand.Read(b)
		host = "copy-" + hex.EncodeToString(b)
	}
	a := &app{
		instance:  host,
		version:   env("APP_VERSION", "dev"),
		workIters: envInt("WORK_ITERS", 200000),
	}
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		a.rdb = redis.NewClient(&redis.Options{Addr: addr})
		log.Printf("visit counter: redis at %s", addr)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.hello)
	mux.HandleFunc("GET /work", a.work)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok\n")) })

	srv := &http.Server{Addr: ":" + env("PORT", "8080"), Handler: a.withInstanceHeader(mux)}

	// Cloud Run and Kubernetes send SIGTERM before stopping a copy.
	// Finish in-flight requests instead of dropping them.
	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, syscall.SIGTERM, os.Interrupt)
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		log.Print("shutting down")
		srv.Shutdown(ctx)
	}()

	log.Printf("viral-app %s listening on %s (instance %s)", a.version, srv.Addr, a.instance)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// hello says hi and reports which copy answered, plus a visit count if Redis is on.
func (a *app) hello(w http.ResponseWriter, r *http.Request) {
	resp := map[string]any{
		"message":  "Hello from DevFest Nagpur!",
		"instance": a.instance,
		"version":  a.version,
	}
	if a.rdb != nil {
		n, err := a.rdb.Incr(r.Context(), "visits").Result()
		if err != nil {
			resp["visits"] = "redis unavailable" // never fail the page because of the counter
		} else {
			resp["visits"] = n
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// work hashes in a loop so each request costs real CPU.
// That makes one copy busy quickly, so Cloud Run has to add more.
func (a *app) work(w http.ResponseWriter, _ *http.Request) {
	sum := sha256.Sum256([]byte("devfest"))
	for i := 0; i < a.workIters; i++ {
		sum = sha256.Sum256(sum[:])
	}
	w.Write([]byte("done by " + a.instance + "\n"))
}

// withInstanceHeader adds X-Instance to every response, so curl -i shows the copy.
func (a *app) withInstanceHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Instance", a.instance)
		next.ServeHTTP(w, r)
	})
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return v
	}
	return def
}
