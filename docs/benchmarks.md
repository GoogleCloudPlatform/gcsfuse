# GCSFuse Performance Benchmarks

[FIO](https://fio.readthedocs.io/en/latest/) is used to perform load tests on
GCSFuse. The tables below show performance metrics of GCSFuse comparing `http1`
(default) and `grpc` (`--client-protocol=grpc`) across different workloads for
the given test setup:

## Test setup:

* Infra: GCP VM [C4-standard-192](https://cloud.google.com/compute/docs/general-purpose-machines#c4_series)
* Network: [Tier_1](https://cloud.google.com/compute/docs/networking/configure-vm-with-high-bandwidth-configuration) Networking enabled on VM providing 200 Gbps egress bandwidth.
* OS Version: [Ubuntu 22.04 LTS](https://cloud.google.com/compute/docs/images/os-details#notable-difference-ubuntu)
* Image Family: [ubuntu-2204-lts](https://cloud.google.com/compute/docs/images/os-details#notable-difference-ubuntu)
* Disk Type: [Hyperdisk Balanced](https://cloud.google.com/compute/docs/disks/hd-types/hyperdisk-balanced)
* VM Region: us-south1
* GCS Bucket ([HNS enabled](https://cloud.google.com/storage/docs/hns-overview)) Region: us-south1
* Client Protocols: `http1` (default) and `grpc` (`--client-protocol=grpc`)
* Framework: fio (version 3.39)
* GCSFuse version: [v4.0.0](https://github.com/GoogleCloudPlatform/gcsfuse/releases/tag/v4.0.0)

## Fio workloads

<!-- Benchmarks start -->
---

### Sequential Reads

#### HTTP/1 (default)
| File Size | BlockSize | NumJobs | NRFiles | **Avg Bandwidth (GB/s)** | **Avg IOPS (K)** | **Avg Latency (msec)** |
| :---      | :---      | ---:    | ---:    | ---:                     | ---:             | ---:                   |
| 128 KiB   | 128 KiB   | 192     | 30      |                     1.07 |             8.17 |                  18.33 |
| 256 KiB   | 128 KiB   | 192     | 30      |                     2.08 |            15.85 |                   9.65 |
| 1 MiB     | 1 MiB     | 192     | 30      |                     5.49 |             5.23 |                  30.65 |
| 5 MiB     | 1 MiB     | 192     | 20      |                    12.46 |            11.88 |                  15.36 |
| 10 MiB    | 1 MiB     | 192     | 20      |                    14.64 |            13.96 |                  14.79 |
| 50 MiB    | 1 MiB     | 192     | 20      |                    15.78 |            15.05 |                  21.43 |
| 100 MiB   | 1 MiB     | 144     | 10      |                    13.92 |            13.28 |                  35.65 |
| 200 MiB   | 1 MiB     | 144     | 10      |                    14.39 |            13.73 |                  44.52 |
| 1 GiB     | 1 MiB     | 144     | 10      |                    14.74 |            14.06 |                  73.73 |

#### gRPC (`--client-protocol=grpc`)
| File Size | BlockSize | NumJobs | NRFiles | **Avg Bandwidth (GB/s)** | **Avg IOPS (K)** | **Avg Latency (msec)** |
| :---      | :---      | ---:    | ---:    | ---:                     | ---:             | ---:                   |
| 128 KiB   | 128 KiB   | 192     | 30      |                     1.34 |            10.23 |                  15.40 |
| 256 KiB   | 128 KiB   | 192     | 30      |                     2.64 |            20.16 |                   8.09 |
| 1 MiB     | 1 MiB     | 192     | 30      |                     8.87 |             8.46 |                  19.28 |
| 5 MiB     | 1 MiB     | 192     | 20      |                    15.48 |            14.77 |                  10.39 |
| 10 MiB    | 1 MiB     | 192     | 20      |                    18.00 |            17.17 |                  10.24 |
| 50 MiB    | 1 MiB     | 192     | 20      |                    17.29 |            16.48 |                  15.52 |
| 100 MiB   | 1 MiB     | 144     | 10      |                    16.62 |            15.85 |                  26.04 |
| 200 MiB   | 1 MiB     | 144     | 10      |                    17.04 |            16.25 |                  33.10 |
| 1 GiB     | 1 MiB     | 144     | 10      |                    18.66 |            17.80 |                  46.99 |

<details>
  <summary>GCSFuse Mount Option and fio configuration</summary>

##### GCSFuse Mount Options
See more details about each option [here](https://cloud.google.com/storage/docs/cloud-storage-fuse/cli-options#options). Set `--client-protocol` to `http1` or `grpc`.
```bash
--implicit-dirs
--metadata-cache-ttl-secs=-1
--client-protocol=<http1|grpc>
```
##### Fio templated configuration
```ini
[global]
ioengine=libaio
direct=1
fadvise_hint=0
fallocate=none
iodepth=64
invalidate=1
thread=1
openfiles=1
group_reporting=1
create_serialize=0
allrandrepeat=0
file_service_type=random
rw=read
filename_format=$jobname.$jobnum.$filenum.size-${FILESIZE}

[seq_read]
directory=${DIR}
filesize=${FILESIZE}
bs=${BS}
numjobs=${NUMJOBS}
nrfiles=${NRFILES}
```
</details>

---

### Random Reads

#### HTTP/1 (default)
| File Size | BlockSize | NumJobs | NRFiles | **Avg Bandwidth (GB/s)** | **Avg IOPS (K)** | **Avg Latency (msec)** |
| :---      | :---      | ---:    | ---:    | ---:                     | ---:             | ---:                   |
| 256 KiB   | 128 KiB   | 192     | 30      |                     1.35 |            10.29 |                  16.16 |
| 5 MiB     | 1 MiB     | 192     | 20      |                     5.73 |             5.46 |                  37.31 |
| 10 MiB    | 1 MiB     | 192     | 20      |                     5.48 |             5.22 |                  46.96 |
| 50 MiB    | 1 MiB     | 192     | 20      |                     5.35 |             5.11 |                  89.29 |
| 100 MiB   | 1 MiB     | 192     | 10      |                     4.98 |             4.75 |                 232.66 |
| 200 MiB   | 1 MiB     | 192     | 10      |                     5.03 |             4.79 |                 290.16 |
| 1 GiB     | 1 MiB     | 192     | 10      |                     4.83 |             4.60 |                 392.98 |

#### gRPC (`--client-protocol=grpc`)
| File Size | BlockSize | NumJobs | NRFiles | **Avg Bandwidth (GB/s)** | **Avg IOPS (K)** | **Avg Latency (msec)** |
| :---      | :---      | ---:    | ---:    | ---:                     | ---:             | ---:                   |
| 256 KiB   | 128 KiB   | 192     | 30      |                     1.67 |            12.77 |                  12.64 |
| 5 MiB     | 1 MiB     | 192     | 20      |                     7.17 |             6.84 |                  30.85 |
| 10 MiB    | 1 MiB     | 192     | 20      |                     6.84 |             6.52 |                  38.28 |
| 50 MiB    | 1 MiB     | 192     | 20      |                     4.83 |             4.61 |                  99.74 |
| 100 MiB   | 1 MiB     | 192     | 10      |                     4.19 |             3.99 |                 253.48 |
| 200 MiB   | 1 MiB     | 192     | 10      |                     3.94 |             3.76 |                 363.36 |
| 1 GiB     | 1 MiB     | 192     | 10      |                     3.63 |             3.46 |                 498.93 |

<details>
  <summary>GCSFuse Mount Option and fio configuration</summary>

##### GCSFuse Mount Options
See more details about each option [here](https://cloud.google.com/storage/docs/cloud-storage-fuse/cli-options#options). Set `--client-protocol` to `http1` or `grpc`.
```bash
--implicit-dirs
--metadata-cache-ttl-secs=-1
--client-protocol=<http1|grpc>
```
##### Fio templated configuration
```ini
[global]
ioengine=libaio
direct=1
fadvise_hint=0
fallocate=none
iodepth=64
invalidate=1
thread=1
openfiles=1
group_reporting=1
create_serialize=0
allrandrepeat=0
file_service_type=random
rw=randread
filename_format=$jobname.$jobnum.$filenum.size-${FILESIZE}

[rand_read]
directory=${DIR}
filesize=${FILESIZE}
bs=${BS}
numjobs=${NUMJOBS}
nrfiles=${NRFILES}
```
</details>

---

### Sequential Writes

#### HTTP/1 (default)
| File Size | BlockSize | NumJobs | NRFiles | **Avg Bandwidth (GB/s)** | **Avg IOPS (K)** | **Avg Latency (msec)** |
| :---      | :---      | ---:    | ---:    | ---:                     | ---:             | ---:                   |
| 256 KiB   | 16 KiB    | 96      | 30      |                     0.02 |             1.01 |                   0.25 |
| 1 MiB     | 1 MiB     | 96      | 30      |                     0.07 |             0.06 |                   1.16 |
| 50 MiB    | 1 MiB     | 96      | 30      |                     2.80 |             2.67 |                   2.45 |
| 100 MiB   | 1 MiB     | 96      | 20      |                     4.06 |             3.88 |                  41.27 |
| 500 MiB   | 1 MiB     | 96      | 20      |                     4.36 |             4.16 |                  79.19 |
| 1 GiB     | 1 MiB     | 96      | 10      |                     4.37 |             4.17 |                 158.36 |

#### gRPC (`--client-protocol=grpc`)
| File Size | BlockSize | NumJobs | NRFiles | **Avg Bandwidth (GB/s)** | **Avg IOPS (K)** | **Avg Latency (msec)** |
| :---      | :---      | ---:    | ---:    | ---:                     | ---:             | ---:                   |
| 256 KiB   | 16 KiB    | 96      | 30      |                     0.02 |             1.03 |                   0.23 |
| 1 MiB     | 1 MiB     | 96      | 30      |                     0.07 |             0.06 |                   1.13 |
| 50 MiB    | 1 MiB     | 96      | 30      |                     2.90 |             2.76 |                   2.36 |
| 100 MiB   | 1 MiB     | 96      | 20      |                     4.28 |             4.09 |                  45.30 |
| 500 MiB   | 1 MiB     | 96      | 20      |                     4.82 |             4.60 |                  72.88 |
| 1 GiB     | 1 MiB     | 96      | 10      |                     4.71 |             4.49 |                 142.34 |

<details>
  <summary>GCSFuse Mount Option and fio configuration</summary>

##### GCSFuse Mount Options
See more details about each option [here](https://cloud.google.com/storage/docs/cloud-storage-fuse/cli-options#options). Set `--client-protocol` to `http1` or `grpc`.
```bash
--implicit-dirs
--metadata-cache-ttl-secs=-1
--write-global-max-blocks=-1
--client-protocol=<http1|grpc>
```
##### Fio templated configuration
```ini
[global]
ioengine=libaio
direct=1
fadvise_hint=0
iodepth=64
verify=0
invalidate=1
file_append=0
create_on_open=1
end_fsync=1
thread=1
openfiles=1
group_reporting=1
allrandrepeat=1
filename_format=$jobname.$jobnum.$filenum.size-${FILESIZE}
rw=write

[write_seq]
directory=${DIR}
filesize=${FILESIZE}
bs=${BS}
numjobs=${NUMJOBS}
nrfiles=${NRFILES}
```
</details>

> [!NOTE]
> Edits and appends to existing files are handled by first downloading the entire file. After changes are made locally, the entire file is uploaded again on `close` or `sync`. This results in performance similar to a full file read followed by a full file write.

> [!NOTE]
> The bandwidth observed during benchmark runs can vary by up to 10%. This variation is expected and is due to normal fluctuations in Google Cloud Storage. To obtain more statistically reliable results, we recommend running the benchmarks multiple times. The numbers published above are the average of 5 runs. Latency reports FIO's measured per-I/O mean latency (`lat_ns.mean` at `iodepth=64`; for writes, this excludes `open`/`fsync`/`close` overhead).

---
<!-- Benchmarks end -->

## Steps to benchmark GCSFuse performance

> [!IMPORTANT]
> GCSFuse performance may differ based on region of VM and GCS Bucket region and GCSFuse version in use. To reproduce above benchmark please use the exact testing infra setup mentioned above. Use new GCS Bucket for each fio run which ensures for sequential write objects are not being overwritten.

1. [Create](https://cloud.google.com/compute/docs/instances/create-start-instance#publicimage)
   a GCP VM instance
2. [Connect](https://cloud.google.com/compute/docs/instances/connecting-to-instance)
   to the VM instance
3. Install FIO.

    ```bash
    sudo apt-get update
    sudo apt-get install fio
    ```

4. [Install GCSFuse](https://cloud.google.com/storage/docs/gcsfuse-install)
5. [Create GCS Bucket](https://cloud.google.com/storage/docs/creating-buckets)
6. Create a directory on the VM and then mount the gcs bucket to that directory with the mount options provided in benchmark result section.

    ```bash
    mkdir <path-to-mount-point>
    gcsfuse <mount options> <bucket-name> <path-to-mount-point>
    ```

7. Create a fio job file with the templated fio configuration content provided in benchmark result section.
    ```bash
    # Copy content of fio configuration to this file.
    vi samplejobspec.fio
    ```

8. Run the FIO tool using following command.

    ```bash
    # See the values of these variables from the respective benchmark result table.
    DIR=<path-to-mount-point> \
    NUMJOBS="" \
    BS="" \
    FILESIZE="" \
    NRFILES="" fio samplejobspec.fio

    # Example command for last row of sequential write benchmark result table.
    DIR=<path-to-mount-point> \
    NUMJOBS="96" \
    BS="1M" \
    FILESIZE="1G" \
    NRFILES="10" fio samplejobspec.fio
    ```

9. Metrics will be displayed on the terminal after test is completed.
