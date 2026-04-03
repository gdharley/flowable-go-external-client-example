# Flowable Go External Client Example

This repository is a minimal Go example for running a Flowable external worker with the [`flowable-external-client-golang`](https://github.com/flowable/flowable-external-client-golang) module.

The application:

- configures Flowable authentication and client logging
- subscribes to the `testing` topic
- polls a Flowable engine at `http://localhost:8090`
- processes acquired jobs with a custom handler
- echoes extracted variables back in the handler result
- adds a `processedBy=custom-worker` variable to successful responses

## Project Layout

- `main.go`: client configuration and worker subscription startup
- `worker_handler.go`: sample custom worker implementation

## Prerequisites

- Go 1.24+
- A reachable Flowable engine
- A process definition or job setup that produces external tasks for topic `testing`

## Run

From the repository root:

```bash
go run .
```

To build a binary:

```bash
go build -o flowable-go-external-client-example .
```

## Default Configuration

The sample currently uses these defaults in `main.go`:

- username: `admin`
- password: `test`
- topic: `testing`
- worker ID: `worker1`
- Flowable URL: `http://localhost:8090`
- lock duration: `PT10M`
- polling interval: `10s`

Update `main.go` if you need to change credentials, headers, topic subscription, polling interval, or engine URL.

## Worker Behavior

`CustomWorker` in `worker_handler.go` demonstrates a basic response handler:

- fails the job result when the acquire request returns an HTTP status `>= 400`
- returns success with no-op behavior when the response body is empty
- extracts variables from the response body using the Flowable client helper
- logs each extracted variable
- returns extracted variables together with a `processedBy` marker

This makes the project useful as a simple starting point for implementing domain-specific external task handling in Go.
