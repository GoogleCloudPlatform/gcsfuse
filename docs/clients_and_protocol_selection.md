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

---

## Storage Client Selection

GCSFuse selects one storage client per bucket. `--client-protocol` has no default value.

Green is a gRPC storage client, blue is an HTTP storage client and red is a failure.

```mermaid
flowchart TD
    ops["Storage operation on a bucket"]
    rapid{"Rapid bucket?"}
    proto{"--client-protocol"}
    custom{"Custom endpoint<br/>configured?"}
    grpcFlag{"--enable-grpc-by-default"}
    gke{"Mounted on GKE through<br/>the GCSFuse CSI driver?"}
    machine{"High-performance machine type?<br/>GPU or TPU machine types"}
    grpcOn["gRPC is default ON"]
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
    custom -- "No" --> grpcFlag
    grpcFlag -- "true" --> grpcOn
    grpcFlag -- "false" --> http1
    grpcFlag -- "not set" --> gke
    gke -- "No" --> http1
    gke -- "Yes" --> machine
    machine -- "No" --> http1
    machine -- "Yes" --> grpcOn
    grpcOn --> dpCheck
    dpCheck -- "Yes" --> grpcDefault
    dpCheck -- "No" --> strategy
    strategy -- "direct-path-with-fallback" --> http1
    strategy -- "direct-path-only" --> mountFails

    classDef opsNode fill:#e8eaed,stroke:#5f6368,color:#202124
    classDef decision fill:#fef7e0,stroke:#f9ab00,color:#202124
    classDef grpcClient fill:#e6f4ea,stroke:#188038,color:#202124
    classDef httpClient fill:#e8f0fe,stroke:#1a73e8,color:#202124
    classDef failure fill:#fce8e6,stroke:#d93025,color:#202124

    class ops,grpcOn opsNode
    class rapid,proto,custom,grpcFlag,gke,machine,dpCheck,strategy decision
    class bidi,grpcExplicit,grpcDefault grpcClient
    class http,http1 httpClient
    class mountFails failure
```

When `--enable-grpc-by-default` is not set, the GKE and machine-type checks decide whether gRPC is default ON. `--disable-autoconfig` skips these checks, and HTTP/1.1 is then used.

### gRPC Default ON Selection

The standard gRPC storage client can be selected in two ways: because gRPC is default ON, or because `--client-protocol=grpc` is set. The client is the same, but the two selections differ in how they connect and in what happens when DirectPath is not available:

| | gRPC default ON (`--client-protocol` not set) | `--client-protocol=grpc` |
|---|---|---|
| Where it applies | High-performance machine types on GKE, or when `--enable-grpc-by-default` is `true` | Any environment |
| Custom endpoint | gRPC is not selected. The HTTP/1.1 storage client is used | gRPC is used with the custom endpoint |
| DirectPath | Enforced for all requests | Tried first, not enforced |
| CloudPath | Not used | Used as failover when DirectPath is not available |
| Verification when the bucket is mounted | DirectPath connectivity is verified with a stat call (see [DirectPath Verification Retry](retries.md#directpath-verification-retry)) | None |
| When DirectPath is not available | Falls back to the HTTP/1.1 storage client (default), or fails to mount the bucket with `--grpc-path-strategy=direct-path-only` | Requests go over CloudPath |
| `--grpc-path-strategy` | Applied | Not applied |

Both selections use the same [retry strategies](retries.md).

---

## Storage Control Client Selection

The storage control client always uses gRPC, whatever the value of `--client-protocol`.

```mermaid
flowchart TD
    ops["Control operations<br/>GetStorageLayout / Folders"]
    hns{"--enable-hns is true, and the custom endpoint<br/>path does not contain /storage/v1 (REST)?"}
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

### 1. HTTP Storage Clients

**Purpose:** Primary storage operations using HTTP protocol

**Protocols:**
- **HTTP/1.1** (`cfg.HTTP1`): The protocol used in most environments when `--client-protocol` is not set (see [Storage Client Selection](#storage-client-selection))
- **HTTP/2** (`cfg.HTTP2`): Alternative protocol for better multiplexing
- **HTTP with mTLS** (`cfg.HTTPMtls`): Delegates connection creation to the Go SDK (enabling mTLS). Uses HTTP/2 by default, falling back to HTTP/1.1 if the server doesn't support it

**Configuration Options:**
- `MaxConnsPerHost`: The maximum number of TCP connections allowed per host. Applies to HTTP/1.1 and HTTP/2. A value of 0 indicates no limit on TCP connections (limited by the machine specifications). (Default: 0)
- `MaxIdleConnsPerHost`: The maximum number of idle connections allowed per host. Applies to HTTP/1.1 only. (Default: 100)
- `HttpClientTimeout`: The time duration that the HTTP client will wait to get a response from the server. Applies to HTTP/1.1 and HTTP/2. A value of 0 indicates no timeout. (Default: 0s)
- `ExperimentalEnableJsonRead`: By default, GCSFuse uses the GCS XML API to read objects. When this flag is specified, GCSFuse uses the GCS JSON API instead. (Default: false)
- `ReadStallRetryConfig`: Enables or disables retries for stalled read requests. This is based on a timeout that changes depending on how long similar requests took in the past (see [Read Stall Retry Configuration](retries.md#read-stall-retry-configuration)). (Default: true)

`MaxConnsPerHost`, `MaxIdleConnsPerHost` and `HttpClientTimeout` are not applied to HTTP with mTLS, because the Go SDK creates the HTTP client for it.

### 2. gRPC Storage Client (Standard)

**Purpose:** Storage operations using gRPC protocol for better performance and features.

**Configuration Options:**
- `GrpcConnPoolSize`: The number of gRPC channels in the gRPC client. (Default: 1)
- `EnableGrpcMetrics`: Enables support for gRPC metrics. (Default: true)
- `ReadStallRetryConfig`: Same option as for the HTTP storage clients. (Default: true)

### 3. gRPC Storage Client with Bidi Configuration

**Purpose:** gRPC client optimized for rapid buckets with bidirectional read streaming

**Configuration Options:** Same as for the standard gRPC storage client

### 4. Storage Control Client

**Purpose:** Handles HNS folder operations and utilizes GetStorageLayout to determine the bucket type. These operations go through the [GCSFuse-level control client retry](retries.md#gcsfuse-level-control-client-retry-with-stall-detection); the default (GAX) retries of the client library are disabled for them.

**Operations:**
- GetStorageLayout
- CreateFolder
- DeleteFolder
- GetFolder
- RenameFolder

**When Used:**
- For HNS buckets folder operations.
- For the GetStorageLayout call, which is made for every bucket irrespective of its type.

---
