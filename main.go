package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/flowable/flowable-external-client-golang/flowable"
)

// Sample main function to start the Flowable external worker subscription

func main() {

	flowable.SetAuth("admin", "test")
	// flowable.SetBearerToken("token")
	// override headers if needed
	// flowable.SetDefaultHeader("X-My-Header", "value")
	// Enable logging (default is true)
	flowable.SetEnableLogging(true)

	opts := flowable.SubscribeOptions{
		Topic:           "testing",
		LockDuration:    "PT10M",
		NumberOfTasks:   1,
		NumberOfRetries: 5,
		WorkerId:        "worker1",
		ScopeType:       "bpmn",
		URL:             "http://localhost:8090",
		PollingInterval: 10 * time.Second,
		// Consumers working on jobs at the same time. Each one polls and locks
		// its own jobs, so raise this rather than NumberOfTasks to go faster.
		Concurrency: 4,
		// Must exceed the slowest handler and the HTTP timeout, and be shorter
		// than any container grace period.
		ShutdownTimeout: 30 * time.Second,
		// Called when jobs cannot be acquired, or when the engine will not
		// accept a result. A refused result leaves the job locked until its lock
		// expires, after which another worker runs it again.
		OnError: func(sub *flowable.Subscription, e flowable.WorkerError) {
			log.Printf("worker problem: %s", e.Error())
			// A problem that will not clear on its own can stop the
			// subscription. Use Stop here, not Unsubscribe: this runs on a
			// consumer goroutine.
			if e.Status == http.StatusUnauthorized {
				sub.Stop()
			}
		},
	}

	sub := flowable.SubscribeWithOptions(opts, CustomWorker)

	// Wait for whichever comes first: the process being asked to stop, or the
	// subscription winding up on its own because OnError stopped it.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case <-stop:
		// Stop polling and let any job already in progress finish and report its
		// result before exiting.
		log.Println("shutdown requested, finishing in-flight jobs...")
		if err := sub.Unsubscribe(); err != nil {
			log.Printf("unclean shutdown: %v", err)
			os.Exit(1)
		}
		log.Println("stopped cleanly")

	case <-sub.Done():
		// Every consumer has exited, so this process would otherwise sit here
		// alive and doing no work.
		log.Println("subscription stopped on its own; exiting so it can be restarted")
		os.Exit(1)
	}
}
