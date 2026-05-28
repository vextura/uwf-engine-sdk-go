# uwf-engine-sdk-go

Official Go client for the **Vextura Workflow Engine API**.
Handles authentication, retries, and endpoint resolution automatically.

## Requirements

- Go 1.21+

## Installation

Both this SDK and its runtime dependency (`vex-sdk-go`) are hosted on private GitHub repositories. Configure Go to fetch them directly from GitHub (bypassing the public module proxy):

```bash
go env -w GOPRIVATE=github.com/vextura/*
go get github.com/vextura/uwf-engine-sdk-go
```

You will need a GitHub account with read access to the `vextura` org and a [Personal Access Token](https://github.com/settings/tokens) configured in your Git credentials:

```bash
git config --global url."https://<YOUR_GITHUB_TOKEN>@github.com/".insteadOf "https://github.com/"
```

## Setup

```go
import (
    uwf "github.com/vextura/uwf-engine-sdk-go"
    "github.com/vextura/vex-sdk-go/pkg/sdkrt"
)

client := uwf.NewWithEndpoint(
    "https://workflow.your-deployment.com",
    sdkrt.BearerAuth("YOUR_API_TOKEN"),
)
```

> If you are running inside the Vextura platform, use `uwf.New(ripURL, auth)` instead — the client will resolve the endpoint automatically via service discovery.

---

## Usage

### Check service health

```go
health, err := client.HealthCheck(ctx, &uwf.Unit{})
if err != nil {
    log.Fatal(err)
}
fmt.Println(health.Status) // "healthy"
```

### List available workflows

```go
resp, err := client.ListWorkflows(ctx, &uwf.Unit{})
for _, w := range resp.Workflows {
    fmt.Printf("%s — %s\n", w.Id, w.Name)
}
```

### Get a workflow definition

```go
wf, err := client.GetWorkflow(ctx, &uwf.WorkflowIdInput{
    WorkflowId: "kaspi-payment-v1",
})
fmt.Println(wf.Name, wf.Version)
```

### Execute a workflow (synchronous)

Blocks until the workflow finishes and returns the final result.
Automatically retries up to 3 times on server errors.

```go
result, err := client.ExecuteWorkflow(ctx, &uwf.ExecuteWorkflowInput{
    WorkflowId: "kaspi-payment-v1",
    InputData: map[string]interface{}{
        "amount":   5000,
        "currency": "KZT",
        "sender":   "acme-service",
    },
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(result.Status, result.Output)
```

### Execute a workflow (asynchronous)

Returns a `runId` immediately. Use it to poll status or receive a webhook callback.

```go
resp, err := client.AsyncExecuteWorkflow(ctx, &uwf.AsyncExecuteInput{
    WorkflowId:  "kaspi-payment-v1",
    InputData:   map[string]interface{}{"amount": 5000},
    CallbackUrl: "https://your-service.com/webhook", // optional
})
runId := resp.RunId
```

### Poll execution status

```go
status, err := client.GetExecutionStatus(ctx, &uwf.RunIdInput{RunId: runId})
// status.Status: "pending" | "running" | "completed" | "failed"
fmt.Println(status.Status, status.CurrentStep, status.Progress)
```

### Get execution result

Available once `status == "completed"`.

```go
result, err := client.GetExecutionResult(ctx, &uwf.RunIdInput{RunId: runId})
fmt.Println(result.Output)
```

### Get execution metrics

```go
metrics, err := client.GetExecutionMetrics(ctx, &uwf.RunIdInput{RunId: runId})
fmt.Printf("steps: %d/%d, duration: %dms\n",
    metrics.CompletedSteps, metrics.TotalSteps, metrics.DurationMs)
```

### List executions

```go
resp, err := client.ListExecutions(ctx, &uwf.ListExecutionsInput{
    WorkflowId: "kaspi-payment-v1", // optional
    Status:     "completed",        // optional
    Limit:      20,
    Offset:     0,
})
for _, e := range resp.Executions {
    fmt.Println(e.RunId, e.Status)
}
```

### Cancel, pause, resume, retry

```go
ack, err := client.CancelExecution(ctx, &uwf.RunIdInput{RunId: runId})
ack, err  = client.PauseExecution(ctx, &uwf.RunIdInput{RunId: runId})
ack, err  = client.ResumeExecution(ctx, &uwf.RunIdInput{RunId: runId})
retry, err = client.RetryExecution(ctx, &uwf.RunIdInput{RunId: runId})
```

---

## Error handling

```go
import "errors"
import "github.com/vextura/vex-sdk-go/pkg/sdkrt"

result, err := client.ExecuteWorkflow(ctx, req)
if err != nil {
    var httpErr *sdkrt.ErrHTTP
    if errors.As(err, &httpErr) {
        fmt.Println(httpErr.StatusCode, httpErr.Body)
    }
}
```

| Status | Meaning |
|--------|---------|
| 404 | Workflow or execution not found |
| 409 | Execution not yet complete (result not available) |
| 500 | Workflow execution failed |

---

## License

Apache 2.0
