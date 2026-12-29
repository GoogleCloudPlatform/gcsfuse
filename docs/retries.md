# GCSFuse Retry Strategies

## Overview

GCSFuse uses multiple network clients to communicate with Google Cloud Storage (GCS). Each client has specific retry strategies tailored to its use case and the operations it performs. This document describes those retry strategies.

For the clients themselves and how GCSFuse selects the client and protocol for a bucket, see [GCSFuse Network Clients and Protocol Selection](clients_and_protocol_selection.md).

## Retry Strategies

### Standard Retry Configuration

**Applied To:**
- All HTTP and gRPC storage clients

**Parameters:**
```go
Initial Backoff:     1 second (Go SDK default, not configurable)
Max Backoff:         30 seconds (Configurable via `--max-retry-sleep`)
Multiplier:          2 (Configurable via `--retry-multiplier`)
Max Attempts:        0 (unlimited) (Configurable via `--max-retry-attempts`)
Policy:              storage.RetryAlways
```

**Retried Errors:**
- Errors that the Go SDK treats as transient, as defined by its [`ShouldRetry`](https://github.com/googleapis/google-cloud-go/blob/main/storage/invoke.go) function
- In addition, HTTP 401 and gRPC `UNAUTHENTICATED` errors, to work around cases where GCS rejects an access token that the client still considers valid

**Features:**
- Exponential backoff with jitter
- No overall time limit. Retries stop only when the maximum number of attempts is reached or the request context is cancelled
- Uploads are additionally bounded per chunk (see [Write Stall Retry Configuration](#write-stall-retry-configuration))

---

### GCSFuse-Level Control Client Retry with Stall Detection

Implemented [custom retry logic](https://github.com/GoogleCloudPlatform/gcsfuse/blob/master/internal/storage/storageutil/retry.go) for storage control APIs to mitigate stall issues and improve request reliability.

**Applied To:**
- All control client operations on all bucket types, except the long-running operation status call (`GetOperation`) that RenameFolder uses for polling (see RenameFolder Polling below)

**Default Parameters:**
```go
Retry Deadline:      30 seconds (per attempt)
Initial Backoff:     1 second
Max Backoff:         30 seconds (Configurable via `--max-retry-sleep`)
Multiplier:          2 (Configurable via `--retry-multiplier`)
Max Attempts:        0 (unlimited) (Configurable via `--max-retry-attempts`)
```

**Features:**
- Exponential backoff with jitter
- Stall detection with deadline per attempt
- Retries on timeout and retryable errors (the same errors as the standard retry configuration)
- No overall time budget. Retries stop only when the maximum number of attempts is reached or the request context is cancelled. The GetStorageLayout call does not use a request context, so with the default of unlimited attempts it is retried for as long as the error is retryable
- This is the only retry layer for these operations, as the default (GAX) retries of the client library are disabled for them

**RenameFolder Polling:**

RenameFolder is a long-running operation. After the RenameFolder call succeeds, GCSFuse polls the operation until it completes:
- The first poll is made immediately
- The delay between subsequent polls grows linearly from 50 milliseconds to 30 seconds over 10 minutes, with ±10% jitter
- Each poll keeps the client library defaults: a timeout of 10 seconds, and retries on gRPC `UNAVAILABLE` within that timeout
- Retryable errors while polling are ignored and the polling continues
- Polling stops only when the operation completes or fails, or when the request context is cancelled

---

### DirectPath Verification Retry

**Applied To:**
- The stat call that verifies DirectPath connectivity when the bucket is mounted and gRPC is default ON (see [gRPC Default ON Selection](clients_and_protocol_selection.md#grpc-default-on-selection))

**Parameters:**
```go
Retry Deadline:      15 seconds (per attempt)
Max Attempts:        5
Initial Backoff:     1 second
Max Backoff:         5 seconds
Multiplier:          2 (Configurable via `--retry-multiplier`)
```

**Features:**
- Uses the GCSFuse-level retry logic. Go SDK retries are disabled for this call
- A successful response or an object-not-found response confirms connectivity. Any other error after the retries is treated as DirectPath being unavailable

---

### Read Stall Retry Configuration

**Configuration:** `ReadStallRetryConfig` in config. Enabled by default

**Applied To:**
- HTTP storage clients, for reads through the XML API. Not applied when `ExperimentalEnableJsonRead` is set
- gRPC storage clients, including the gRPC storage client with bidi configuration

**Default Parameters:**
```go
Min Timeout:         1.5 seconds (Configurable via `--read-stall-min-req-timeout`)
Target Percentile:   0.99 (Configurable via `--read-stall-req-target-percentile`)
Initial Timeout:     20 seconds (Configurable via `--read-stall-initial-req-timeout`)
Max Timeout:         1 hour (Fixed in the Go SDK. `--read-stall-max-req-timeout` is currently not applied)
Increase Rate:       15 (Configurable via `--read-stall-req-increase-rate`)
```

**Purpose:**
- Handle stalled read operations
- Dynamic timeout adjustment based on request performance

**Features:**
- The timeout covers starting a read, until the first response is received. On rapid buckets, several reads can share one read stream. The timeout then applies when the stream is first opened, not to each read on it. An attempt that times out is retried as per the standard retry configuration

### Write Stall Retry Configuration

**Applied To:**
- Resumable uploads through the HTTP storage clients
- Resumable and appendable uploads through the gRPC storage clients

**Default Parameters:**
```go
Chunk Transfer Timeout: 10 seconds (Configurable via `--chunk-transfer-timeout-secs`; 0 disables the per-chunk timeout)
Chunk Retry Deadline:   120 seconds (Configurable via `--chunk-retry-deadline-secs`; 0 uses the Go Storage SDK default of 32 seconds)
```

**Purpose:**
- Detect a chunk upload that is not completed or acknowledged within the chunk transfer timeout, then cancel and retry it
- Retry a chunk, for stalls and other retryable errors, with the exponential backoff of the standard retry configuration until the chunk retry deadline is reached

**Limitations:**
- On non-rapid buckets, an object smaller than one chunk (by default 32 MiB for streaming writes, 16 MiB for other uploads) is uploaded in a single request. For such an upload:
  - The HTTP storage clients apply neither setting. They retry it with the exponential backoff of the standard retry configuration, without a deadline
  - The gRPC storage clients apply the chunk retry deadline, but not the chunk transfer timeout
- Appends to an existing unfinalized object on rapid buckets do not use these settings. The Go SDK defaults apply instead: a chunk retry deadline of 32 seconds and no chunk transfer timeout

### gRPC Keepalive (gRPC Only)

**Applied To:**
- All gRPC storage clients & storage control client

**Parameters:**
```go
Keepalive Time:      30 seconds
Keepalive Timeout:   20 seconds
```

**Purpose:**
- Detect connections that stall while a request is in progress. If a keepalive ping is not acknowledged within the timeout, the connection is closed and the affected requests fail with gRPC `UNAVAILABLE`, which is a retryable error

---
