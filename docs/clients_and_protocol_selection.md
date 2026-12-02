# GCSFuse Network Clients and Protocol Selection

## Overview

GCSFuse uses four network clients to communicate with Google Cloud Storage (GCS): three storage clients, of which one is selected per bucket, and one storage control client. This document shows which client is used when, and then describes each client.

For the retry strategies that these clients use, see [GCSFuse Retry Strategies](retries.md).

## Network Clients at a Glance

```mermaid
flowchart LR
    gcsfuse["GCSFuse"]
    storageOps["Storage operations<br/>Read / Write / List / Stat"]
    controlOps["Control operations<br/>GetStorageLayout / Folders"]
    http(["1. HTTP Storage Client"])
    grpc(["2. gRPC Storage Client<br/>Standard"])
    bidi(["3. gRPC Storage Client<br/>with Bidi Configuration"])
    control(["4. Storage Control Client"])

    gcsfuse --> storageOps
    gcsfuse --> controlOps
    storageOps -- "one of these, per bucket" --> http
    storageOps --> grpc
    storageOps --> bidi
    controlOps --> control

    classDef opsNode fill:#e8eaed,stroke:#5f6368,color:#202124
    classDef grpcClient fill:#e6f4ea,stroke:#188038,color:#202124
    classDef httpClient fill:#e8f0fe,stroke:#1a73e8,color:#202124

    class gcsfuse,storageOps,controlOps opsNode
    class grpc,bidi,control grpcClient
    class http httpClient
```

| Client | Protocol | Used for | Selected when |
|---|---|---|---|
| 1. HTTP Storage Client | HTTP/1.1, HTTP/2 or HTTP with mTLS | Storage operations | Non-rapid bucket, in most environments (see [Storage Client Selection](#storage-client-selection)) |
| 2. gRPC Storage Client (Standard) | gRPC | Storage operations | Non-rapid bucket, with `--client-protocol=grpc` or when gRPC is default ON |
| 3. gRPC Storage Client with Bidi Configuration | gRPC | Storage operations | Rapid bucket, always |
| 4. Storage Control Client | gRPC | GetStorageLayout and HNS folder operations | HNS support is enabled (see [Storage Control Client Selection](#storage-control-client-selection)) |

---

## Storage Client Selection

GCSFuse selects one storage client for a bucket by asking three questions in order:

1. **Is it a rapid bucket?** If yes, the gRPC storage client with bidi configuration is used, whatever the flags.
2. **Is `--client-protocol` set?** If yes, that protocol is used. The flag has no default value.
3. **Otherwise, is gRPC default ON?** It is ON for high-performance machine types on GKE. If yes, gRPC over DirectPath is used; if no, HTTP/1.1 is used.

Green is a gRPC storage client, blue is an HTTP storage client and red is a failure.

```mermaid
flowchart TD
    ops["Storage operation on a bucket"]
    rapid{"Rapid bucket?"}
    proto{"--client-protocol"}
    custom{"Custom endpoint<br/>configured?"}
    gke{"Mounted on GKE through<br/>the GCSFuse CSI driver?"}
    machine{"High-performance machine type?<br/>GPU or TPU machine types"}
    dpCheck{"DirectPath verification<br/>succeeds?"}
    strategy{"--grpc-path-strategy"}

    bidi(["gRPC Storage Client<br/>with Bidi Configuration"])
    grpcExplicit(["Standard gRPC Storage Client<br/>DirectPath first, CloudPath failover"])
    grpcDefault(["Standard gRPC Storage Client<br/>DirectPath enforced"])
    http(["HTTP Storage Client<br/>HTTP/1.1, HTTP/2 or mTLS"])
    http1(["HTTP Storage Client<br/>HTTP/1.1"])
    mountFails(["Mount fails"])

    ops --> rapid
    rapid -- "Yes" --> bidi
    rapid -- "No" --> proto
    proto -- "http1 / http2 / httpmtls" --> http
    proto -- "grpc" --> grpcExplicit
    proto -- "not set" --> custom
    custom -- "Yes" --> http1
    custom -- "No" --> gke
    gke -- "No" --> http1
    gke -- "Yes" --> machine
    machine -- "No" --> http1
    machine -- "Yes: gRPC is default ON" --> dpCheck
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
    class rapid,proto,custom,gke,machine,dpCheck,strategy decision
    class bidi,grpcExplicit,grpcDefault grpcClient
    class http,http1 httpClient
    class mountFails failure
```

The GKE and machine-type checks are how GCSFuse turns `--enable-grpc-by-default` (Default: false) on automatically. Two flags change that:
- Setting `--enable-grpc-by-default` explicitly replaces both checks: `true` makes gRPC default ON on any machine, and `false` keeps HTTP/1.1.
- `--disable-autoconfig` turns the automatic behaviour off.

Resulting storage client for a non-rapid bucket when `--client-protocol` is not set:

| Environment | Storage client |
|---|---|
| Compute Engine VM, any machine type | HTTP/1.1 |
| GKE, other machine types | HTTP/1.1 |
| GKE, high-performance machine type | gRPC over DirectPath, with fallback to HTTP/1.1 |
| Any environment, with a custom endpoint | HTTP/1.1 |

### gRPC Default ON Selection

The standard gRPC storage client can be selected in two ways: because gRPC is default ON, or because `--client-protocol=grpc` is set. The client is the same, but the two selections differ in how they connect and in what happens when DirectPath is not available:

| | gRPC default ON (`--client-protocol` not set) | `--client-protocol=grpc` |
|---|---|---|
| Where it applies | High-performance machine types on GKE, or when `--enable-grpc-by-default` is set | Any environment |
| Custom endpoint | gRPC is not selected. The HTTP/1.1 storage client is used | gRPC is used with the custom endpoint |
| DirectPath | Enforced for all requests | Tried first, not enforced |
| CloudPath | Not used | Used as failover when DirectPath is not available |
| Verification when the bucket is mounted | DirectPath connectivity is verified with a stat call (see [DirectPath Verification Retry](retries.md#directpath-verification-retry)) | None |
| When DirectPath is not available | Falls back to the HTTP/1.1 storage client, or fails to mount the bucket with `--grpc-path-strategy=direct-path-only` | Requests go over CloudPath |
| `--grpc-path-strategy` | Applied | Not applied |

What is the same in both selections:
- The [retry strategies](retries.md): standard retry configuration, read stall retry, write stall retry and gRPC keepalive
- Rapid buckets are not affected. They always use the gRPC storage client with bidi configuration, without DirectPath enforcement

---

## Storage Control Client Selection

The storage control client always uses gRPC, whatever the value of `--client-protocol`.

```mermaid
flowchart TD
    ops["Control operations<br/>GetStorageLayout / Folders"]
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

## Network Clients

### 1. HTTP Storage Clients (HTTP/1.1 and HTTP/2)

**Purpose:** Primary storage operations using HTTP protocol

**Protocols:**
- **HTTP/1.1** (`cfg.HTTP1`): Used when `--client-protocol=http1` is set. Also the protocol used when `--client-protocol` is not set, except on high-performance GKE machine types (see [Storage Client Selection](#storage-client-selection))
- **HTTP/2** (`cfg.HTTP2`): Alternative protocol for better multiplexing
- **HTTP with mTLS** (`cfg.HTTPMtls`): Delegates connection creation to the Go SDK (enabling mTLS). Uses HTTP/2 by default, falling back to HTTP/1.1 if the server doesn't support it

**Configuration Options:**
- `MaxConnsPerHost`: The max number of TCP connections allowed per host. This is effective when client-protocol is set to 'http1'. A value of 0 indicates no limit on TCP connections (limited by the machine specifications). (Default: 0)
- `MaxIdleConnsPerHost`: The number of maximum idle connections allowed per host. (Default: 100)
- `HttpClientTimeout`: The time duration that http client will wait to get response from the server. A value of 0 indicates no timeout. (Default: 0s)
- `ExperimentalEnableJsonRead`: By default, GCSFuse uses the GCS XML API to read objects. When this flag is specified, GCSFuse uses the GCS JSON API instead. (Default: false)
- `ReadStallRetryConfig`: To turn on/off retries for stalled read requests. This is based on a timeout that changes depending on how long similar requests took in the past (see [Read Stall Retry Configuration](retries.md#read-stall-retry-configuration)). (Default: true)

### 2. gRPC Storage Client (Standard)

**Purpose:** Storage operations using gRPC protocol for better performance and features.

**Configuration Options:**
- `GrpcConnPoolSize`: The number of gRPC channel in grpc client. (Default: 1)
- `EnableGrpcMetrics`: Enables support for gRPC metrics. (Default: true)
- `ReadStallRetryConfig`: Same option as for the HTTP storage clients. (Default: true)

**When Used:**
- When `--client-protocol=grpc` is set. It first tries DirectPath, defaulting to CloudPath as a secondary failover.
- When `--client-protocol` is not set and gRPC is default ON. This selection behaves differently from `--client-protocol=grpc` (see [gRPC Default ON Selection](#grpc-default-on-selection)).

### 3. gRPC Storage Client with Bidi Configuration

**Purpose:** gRPC client optimized for rapid buckets with bidirectional read streaming

**When Used:**
- Automatically used for rapid buckets regardless of `--client-protocol` setting.

### 4. Storage Control Client

**Purpose:** Handles HNS folder operations and utilizes GetStorageLayout to determine the bucket type. All calls go through the [GCSFuse-level control client retry](retries.md#gcsfuse-level-control-client-retry-with-stall-detection); the default (GAX) retries of the client library are disabled.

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

---
