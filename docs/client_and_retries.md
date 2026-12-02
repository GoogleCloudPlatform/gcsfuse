# GCSFuse Network Clients and Retry Strategies

## Overview

GCSFuse uses multiple network clients to communicate with Google Cloud Storage (GCS). Each client has specific retry strategies tailored to its use case and the operations it performs.

## Network Clients

### 1. HTTP Storage Clients (HTTP/1.1 and HTTP/2)

**Purpose:** Primary storage operations using HTTP protocol

**Protocols:**
- **HTTP/1.1** (`cfg.HTTP1`): Used when `--client-protocol=http1` is set. Also the protocol used when `--client-protocol` is not set, except on high-performance GKE machine types (see [Default Protocol Selection](#default-protocol-selection))
- **HTTP/2** (`cfg.HTTP2`): Alternative protocol for better multiplexing
- **HTTP with mTLS** (`cfg.HTTPMtls`): Delegates connection creation to the Go SDK (enabling mTLS). Uses HTTP/2 by default, falling back to HTTP/1.1 if the server doesn't support it

**Configuration Options:**
- `MaxConnsPerHost`: The max number of TCP connections allowed per host. This is effective when client-protocol is set to 'http1'. A value of 0 indicates no limit on TCP connections (limited by the machine specifications). (Default: 0)
- `MaxIdleConnsPerHost`: The number of maximum idle connections allowed per host. (Default: 100)
- `HttpClientTimeout`: The time duration that http client will wait to get response from the server. A value of 0 indicates no timeout. (Default: 0s)
- `ExperimentalEnableJsonRead`: By default, GCSFuse uses the GCS XML API to read objects. When this flag is specified, GCSFuse uses the GCS JSON API instead. (Default: false)
- `ReadStallRetryConfig`: To turn on/off retries for stalled read requests. This is based on a timeout that changes depending on how long similar requests took in the past. (Default: true)

### 2. gRPC Storage Client (Standard)

**Purpose:** Storage operations using gRPC protocol for better performance and features.
**Configuration Options:**
- `GrpcConnPoolSize`: The number of gRPC channel in grpc client. (Default: 1)
- `EnableGrpcMetrics`: Enables support for gRPC metrics. (Default: true)
- `ReadStallRetryConfig`: Same option as for the HTTP storage clients. (Default: true)

**When Used:**
- When `--client-protocol=grpc` is set
- First tries DirectPath, defaulting to CloudPath as a secondary failover.
- Also used when `--client-protocol` is not set and gRPC is default ON. This selection behaves differently from `--client-protocol=grpc` (see [gRPC Default ON Selection](#grpc-default-on-selection)).

### 3. gRPC Storage Client with Bidi Configuration

**Purpose:** gRPC client optimized for rapid buckets with bidirectional read streaming

**When Used:**
- Automatically used for rapid buckets regardless of `--client-protocol` setting.

### 4. Storage Control Client

**Purpose:** Handles HNS folder operations and utilizes GetStorageLayout to determine the bucket type. All calls go through the [GCSFuse-level control client retry](#gcsfuse-level-control-client-retry-with-stall-detection); the default (GAX) retries of the client library are disabled.

**Operations:**
- GetStorageLayout
- CreateFolder
- DeleteFolder
- GetFolder
- RenameFolder

**When Used:**
- For HNS buckets folder operations.
- For the GetStorageLayout call, which is made for every bucket irrespective of its type.
- Not created when HNS support is disabled (`--enable-hns=false`) or when the custom endpoint is a REST endpoint (its path contains `/storage/v1`). The bucket is then treated as a non-HNS, non-rapid bucket.

### Default Protocol Selection

`--client-protocol` has no default value. When it is not set, GCSFuse selects the storage client for a bucket in the following order:

1. **Rapid bucket:** gRPC storage client with bidi configuration. This applies whatever the value of `--client-protocol`.
2. **gRPC is default ON and no custom endpoint is configured:** standard gRPC storage client (see [gRPC Default ON Selection](#grpc-default-on-selection)).
3. **Otherwise:** HTTP/1.1 storage client.

Resulting storage client for a non-rapid bucket when `--client-protocol` is not set:

| Environment | Storage client |
|---|---|
| Compute Engine VM, any machine type | HTTP/1.1 |
| GKE, other machine types | HTTP/1.1 |
| GKE, high-performance machine type | gRPC over DirectPath, with fallback to HTTP/1.1 |
| Any environment, with a custom endpoint | HTTP/1.1 |

### gRPC Default ON Selection

gRPC is default ON when `--enable-grpc-by-default` is true (Default: false). GCSFuse turns it on automatically only when both of the following hold:
- The bucket is mounted on GKE through the GCSFuse CSI driver
- The machine type is a high-performance machine type (GPU and TPU machine types, for example `a3-highgpu-8g`)

It is not turned on automatically when `--enable-grpc-by-default` is set explicitly or when `--disable-autoconfig` is set. It has no effect when `--client-protocol` is set.

Both selections use the standard gRPC storage client, but they differ in how they connect and in what happens when DirectPath is not available:

| | gRPC default ON (`--client-protocol` not set) | `--client-protocol=grpc` |
|---|---|---|
| Where it applies | High-performance machine types on GKE, or when `--enable-grpc-by-default` is set | Any environment |
| Custom endpoint | gRPC is not selected. The HTTP/1.1 storage client is used | gRPC is used with the custom endpoint |
| DirectPath | Enforced for all requests | Tried first, not enforced |
| CloudPath | Not used | Used as failover when DirectPath is not available |
| Verification when the bucket is mounted | DirectPath connectivity is verified with a stat call (see [DirectPath Verification Retry](#directpath-verification-retry)) | None |
| When DirectPath is not available | Falls back to the HTTP/1.1 storage client, or fails to mount the bucket with `--grpc-path-strategy=direct-path-only` | Requests go over CloudPath |
| `--grpc-path-strategy` | Applied | Not applied |

What is the same in both selections:
- The retry strategies: standard retry configuration, read stall retry, write stall retry and gRPC keepalive
- Rapid buckets are not affected. They always use the gRPC storage client with bidi configuration, without DirectPath enforcement

---

## Retry Strategies

### Standard Retry Configuration

**Applied To:**
- All HTTP storage clients
- All gRPC storage clients

**Parameters:**
```go
Initial Backoff:     1 second (Go SDK default, not configurable)
Max Backoff:         30 seconds (Configurable via `--max-retry-sleep`)
Multiplier:          2 (Configurable via `--retry-multiplier`)
Max Attempts:        0 (unlimited) (Configurable via `--max-retry-attempts`)
Policy:              storage.RetryAlways
```

**Retried Errors:**
- Errors that the Go SDK treats as transient: HTTP 408, 429 and 5xx, gRPC `UNAVAILABLE`, `RESOURCE_EXHAUSTED`, `INTERNAL` and `DEADLINE_EXCEEDED`, and transient network errors
- HTTP 401 and gRPC `UNAUTHENTICATED`, to work around cases where GCS rejects an access token that the client still considers valid

**Features:**
- Exponential backoff with jitter
- No overall time limit. Retries stop only when the maximum number of attempts is reached or the request context is cancelled
- Uploads are additionally bounded per chunk (see [Write Stall Retry Configuration](#write-stall-retry-configuration))

---

### GCSFuse-Level Control Client Retry with Stall Detection

Implemented [custom retry logic](https://github.com/GoogleCloudPlatform/gcsfuse/blob/master/internal/storage/storageutil/retry.go) for Folder APIs to mitigate stall issues and improve request reliability.

**Applied To:**
- GetStorageLayout calls (all buckets)
- All other control client operations (all buckets)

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
- No overall time budget. Retries stop only when the maximum number of attempts is reached or the request context is cancelled. With the default of unlimited attempts, the GetStorageLayout call made during mount is retried for as long as the error is retryable
- This is the only retry layer for the control client, as the default (GAX) retries of the client library are disabled

**RenameFolder Polling:**

RenameFolder is a long-running operation. After the RenameFolder call succeeds, GCSFuse polls the operation until it completes:
- The first poll is made immediately
- The delay between subsequent polls grows linearly from 50 milliseconds to 30 seconds over 10 minutes, with ±10% jitter
- Retryable errors while polling are ignored and the polling continues
- Polling stops only when the operation completes or fails, or when the request context is cancelled

---

### DirectPath Verification Retry

**Applied To:**
- The stat call that verifies DirectPath connectivity when the bucket is mounted and gRPC is default ON (see [gRPC Default ON Selection](#grpc-default-on-selection))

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
- An object-not-found response confirms connectivity. Any other error after the retries is treated as DirectPath being unavailable

---

### Read Stall Retry Configuration

**Configuration:** `ReadStallRetryConfig` in config

**Applied To** (when `ReadStallRetryConfig.Enable = true`):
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
- The timeout covers starting a read, until the first response is received. A read that times out is retried as per the standard retry configuration

### Write Stall Retry Configuration

**Applied To:**
- Resumable uploads through the HTTP storage clients
- Resumable and appendable uploads through the gRPC storage clients
- The chunk transfer timeout is not applied to uploads that are sent in a single request

**Default Parameters:**
```go
Chunk Transfer Timeout: 10 seconds (Configurable via `--chunk-transfer-timeout-secs`)
Chunk Retry Deadline:   120 seconds (Configurable via `--chunk-retry-deadline-secs`)
```

**Purpose:**
- Detect a chunk upload that is not completed or acknowledged within the chunk transfer timeout, then cancel and retry it
- Retry a chunk, for stalls and other retryable errors, with the exponential backoff of the standard retry configuration until the chunk retry deadline is reached

**Limitations:**
- Appends to an existing unfinalized object on rapid buckets do not use these settings. The Go SDK defaults apply instead: a chunk retry deadline of 32 seconds and no chunk transfer timeout

### gRPC Keepalive (gRPC Only)

**Applied To:**
- All gRPC storage clients
- Storage control client

**Parameters:**
```go
Keepalive Time:      30 seconds
Keepalive Timeout:   20 seconds
```

**Purpose:**
- Detect connections that stall while a request is in progress. If a keepalive ping is not acknowledged within the timeout, the connection is closed and the affected requests fail with gRPC `UNAVAILABLE`, which is a retryable error

---

## Client Selection Decision Tree

### Storage Operations

GCS APIs used for each storage operation:

| Operation | gRPC storage clients | HTTP storage clients |
|---|---|---|
| Read object | `ReadObject` (standard client), `BidiReadObject` (client with bidi configuration) | XML API `GET Object` (JSON API `objects.get` when `ExperimentalEnableJsonRead` is set) |
| Multi-range read | `BidiReadObject` (client with bidi configuration only) | Not available |
| Write object (create, append, flush and finalize) | `BidiWriteObject`, with `StartResumableWrite` and `QueryWriteStatus` for resumable uploads | JSON API `objects.insert` |
| Stat object | `GetObject` | JSON API `objects.get` |
| List objects | `ListObjects` | JSON API `objects.list` |
| Update object metadata | `UpdateObject` | JSON API `objects.patch` |
| Delete object | `DeleteObject` | JSON API `objects.delete` |
| Copy object | `RewriteObject` | JSON API `objects.rewrite` |
| Compose objects | `ComposeObject` | JSON API `objects.compose` |
| Move object | `MoveObject` | JSON API `objects.move` |

The chart below uses the gRPC API names. Green is a gRPC storage client, blue is an HTTP storage client and red is a failure.

```mermaid
flowchart TD
    ops["Storage operations<br/>Read: ReadObject, BidiReadObject<br/>Write: BidiWriteObject<br/>Object: GetObject, ListObjects, UpdateObject, DeleteObject,<br/>RewriteObject, ComposeObject, MoveObject"]
    bucket{"Bucket type?"}
    proto{"--client-protocol"}
    grpcOn{"gRPC default ON and<br/>no custom endpoint?"}
    dpCheck{"DirectPath verification<br/>succeeds?"}
    strategy{"--grpc-path-strategy"}

    bidi(["gRPC Storage Client<br/>with Bidi Configuration"])
    grpcExplicit(["Standard gRPC Storage Client<br/>DirectPath first, CloudPath failover"])
    grpcDefault(["Standard gRPC Storage Client<br/>DirectPath enforced"])
    http(["HTTP Storage Client<br/>HTTP/1.1, HTTP/2 or mTLS"])
    http1(["HTTP Storage Client<br/>HTTP/1.1"])
    invalid(["Error: invalid protocol"])
    mountFails(["Mount fails"])

    ops --> bucket
    bucket -- "Rapid" --> bidi
    bucket -- "Non-rapid" --> proto
    proto -- "http1 / http2 / httpmtls" --> http
    proto -- "grpc" --> grpcExplicit
    proto -- "not set" --> grpcOn
    proto -- "other" --> invalid
    grpcOn -- "No" --> http1
    grpcOn -- "Yes" --> dpCheck
    dpCheck -- "Yes" --> grpcDefault
    dpCheck -- "No" --> strategy
    strategy -- "direct-path-with-fallback" --> http1
    strategy -- "direct-path-only" --> mountFails

    classDef opsNode fill:#e8eaed,stroke:#5f6368,color:#202124
    classDef decision fill:#fef7e0,stroke:#f9ab00,color:#202124
    classDef grpcClient fill:#e6f4ea,stroke:#188038,color:#202124
    classDef httpClient fill:#e8f0fe,stroke:#1a73e8,color:#202124
    classDef failure fill:#fce8e6,stroke:#d93025,color:#202124

    class ops opsNode
    class bucket,proto,grpcOn,dpCheck,strategy decision
    class bidi,grpcExplicit,grpcDefault grpcClient
    class http,http1 httpClient
    class invalid,mountFails failure
```

### Control Operations

Control operations use the Storage Control API over gRPC.

```mermaid
flowchart TD
    ops["Control operations<br/>Bucket: GetStorageLayout<br/>Folder: CreateFolder, DeleteFolder, GetFolder, RenameFolder"]
    hns{"HNS enabled and no<br/>REST custom endpoint?"}
    noClient(["No Storage Control Client<br/>Bucket treated as non-HNS, non-rapid"])
    control(["Storage Control Client"])
    retries["GCSFuse retries for all APIs and all bucket types<br/>GAX retries disabled"]

    ops --> hns
    hns -- "No" --> noClient
    hns -- "Yes" --> control
    control --> retries

    classDef opsNode fill:#e8eaed,stroke:#5f6368,color:#202124
    classDef decision fill:#fef7e0,stroke:#f9ab00,color:#202124
    classDef grpcClient fill:#e6f4ea,stroke:#188038,color:#202124
    classDef neutral fill:#f1f3f4,stroke:#5f6368,color:#202124

    class ops opsNode
    class hns decision
    class control grpcClient
    class noClient,retries neutral
```

---
