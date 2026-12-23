package main

import (
	"fmt"
	"log"

	"github.com/flowable/flowable-external-client-golang/flowable"
)

// CustomWorker is a sample custom handler that demonstrates parsing variables
// and returning a HandlerResult. It matches the flowable.ResponseHandler
// signature: func(status int, body string) (flowable.HandlerStatus, *flowable.HandlerResult)
func CustomWorker(status int, body string) (flowable.HandlerStatus, *flowable.HandlerResult) {
	res := &flowable.HandlerResult{
		Status:    flowable.HandlerSuccess,
		Variables: []flowable.HandlerVariable{},
		ErrorCode: "",
	}

	// status is the HTTP status of the acquire that produced this job, so it is
	// normally 2xx: an acquire that fails outright is reported through OnError
	// and retried without reaching the handler.
	if status >= 400 {
		res.ErrorCode = fmt.Sprintf("acquire_status_%d", status)
		res.Status = flowable.HandlerFail
		return res.Status, res
	}

	if body == "" {
		// No job body; nothing to do
		return res.Status, res
	}

	vars, err := flowable.ExtractVariablesFromBody(body)
	if err != nil {
		res.ErrorCode = err.Error()
		res.Status = flowable.HandlerFail
		return res.Status, res
	}

	// Echo extracted variables into the result and print their values
	if len(vars) > 0 {
		res.Variables = append(res.Variables, vars...)
		for _, v := range vars {
			log.Printf("CustomWorker: variable %s = %v", v.Name, v.Value)
		}
	}

	// Add a small metadata variable so callers can see this was processed by the custom handler
	res.Variables = append(res.Variables, flowable.HandlerVariable{Name: "processedBy", Type: "string", Value: "custom-worker"})

	log.Printf("CustomWorker: processed job, vars=%d", len(vars))
	res.Status = flowable.HandlerSuccess
	return res.Status, res
}
