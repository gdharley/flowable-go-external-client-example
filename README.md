# Flowable External Client (Go) — sample client implementation

This is a small Go app that uses the Flowable external client Go module.

Quick start

1. Build:

```bash
cd /Users/greg.harley/dev/external-client-apps/golang/sample2
go build -o sample2
```

2. Run (requires a Flowable engine reachable at the URL in `main.go` — default `http://localhost:8090`):

```bash
go run .
```

The sample `main.go` configures a worker subscribed to topic `testing` and uses `worker.ExternalWorker`.

Edit `main.go` to change credentials, URL, topic, or worker behaviour as needed.
