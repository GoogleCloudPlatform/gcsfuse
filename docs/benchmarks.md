# GCSFuse Performance Benchmarks

[FIO](https://fio.readthedocs.io/en/latest/) is used to perform load tests on
GCSFuse. The tables below show performance metrics of GCSFuse for regional
bucket workloads for the given test setup:

## Test setup:

* Infra: GCP VM [c4-standard-192](https://cloud.google.com/compute/docs/general-purpose-machines#c4_series) (192 vCPUs)
* Network: [gVNIC](https://cloud.google.com/compute/docs/networking/using-gvnic) with [Tier_1](https://cloud.google.com/compute/docs/networking/configure-vm-with-high-bandwidth-configuration) Networking enabled on VM providing 200 Gbps egress bandwidth.
* OS Version: [Ubuntu 22.04 LTS](https://cloud.google.com/compute/docs/images/os-details#notable-difference-ubuntu)
* Image Family: [ubuntu-2204-lts](https://cloud.google.com/compute/docs/images/os-details#notable-difference-ubuntu)
* Disk Type: [Hyperdisk Balanced](https://cloud.google.com/compute/docs/disks/hd-types/hyperdisk-balanced) (3,000 GiB, 21,000 provisioned IOPS, 2,400 MiB/s provisioned throughput)
* VM Region: `us-south1` (`us-south1-a`)
* GCS Bucket ([HNS enabled](https://cloud.google.com/storage/docs/hns-overview), Standard storage class) Region: `us-south1`
* Framework: fio (version 3.42, built from source with `FIO_IO_U_PLAT_GROUP_NR=32`)
* GCSFuse version: [v4.0.0](https://github.com/GoogleCloudPlatform/gcsfuse/releases/tag/v4.0.0)

## Fio workloads

<!-- Benchmarks start -->
---

### Sequential Reads
| File Size | BlockSize | NumJobs | NRFiles | **Avg Bandwidth (GB/s)** | **Avg IOPS (K)** | **Avg Latency (msec)** | **P50 Latency (msec)** |
| :---      | :---      | ---:    | ---:    | ---:                     | ---:             | ---:                   | ---:                   |
| 128 KiB   | 128 KiB   | 192     | 30      |                     0.96 |             7.33 |                  19.78 |                  18.85 |
| 256 KiB   | 128 KiB   | 192     | 30      |                     1.93 |            14.71 |                  10.15 |                  10.84 |
| 1 MiB     | 1 MiB     | 192     | 30      |                     5.14 |             4.90 |                  30.10 |                  26.50 |
| 5 MiB     | 1 MiB     | 192     | 20      |                    10.88 |            10.37 |                  15.26 |                   5.91 |
| 10 MiB    | 1 MiB     | 192     | 20      |                    11.01 |            10.50 |                  17.73 |                   7.10 |
| 50 MiB    | 1 MiB     | 192     | 20      |                    13.00 |            12.40 |                  23.92 |                   6.49 |
| 100 MiB   | 1 MiB     | 144     | 10      |                    11.37 |            10.85 |                  38.15 |                   7.11 |
| 200 MiB   | 1 MiB     | 144     | 10      |                     7.19 |             6.86 |                  50.60 |                   9.40 |
| 1 GiB     | 1 MiB     | 144     | 10      |                    10.77 |            10.27 |                  68.78 |                   9.04 |

<details>
  <summary>GCSFuse Mount Option and fio configuration</summary>

##### GCSFuse Mount Options
See more details about each option [here](https://cloud.google.com/storage/docs/cloud-storage-fuse/cli-options#options).
```bash
--implicit-dirs
--metadata-cache-ttl-secs=-1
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
lat_percentiles=1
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
| File Size | BlockSize | NumJobs | NRFiles | **Avg Bandwidth (GB/s)** | **Avg IOPS (K)** | **Avg Latency (msec)** | **P50 Latency (msec)** |
| :---      | :---      | ---:    | ---:    | ---:                     | ---:             | ---:                   | ---:                   |
| 256 KiB   | 128 KiB   | 192     | 30      |                     1.37 |            10.47 |                  15.19 |                  16.87 |
| 5 MiB     | 1 MiB     | 192     | 20      |                     4.04 |             3.85 |                  42.93 |                  29.02 |
| 10 MiB    | 1 MiB     | 192     | 20      |                     3.45 |             3.29 |                  69.29 |                  31.06 |
| 50 MiB    | 1 MiB     | 192     | 20      |                     4.28 |             4.08 |                  97.45 |                  37.49 |
| 100 MiB   | 1 MiB     | 192     | 10      |                     4.36 |             4.15 |                 229.61 |                  48.71 |
| 200 MiB   | 1 MiB     | 192     | 10      |                     2.68 |             2.55 |                 431.46 |                  47.76 |
| 1 GiB     | 1 MiB     | 192     | 10      |                     3.80 |             3.62 |                 482.92 |                  54.16 |

<details>
  <summary>GCSFuse Mount Option and fio configuration</summary>

##### GCSFuse Mount Options
See more details about each option [here](https://cloud.google.com/storage/docs/cloud-storage-fuse/cli-options#options).
```bash
--implicit-dirs
--metadata-cache-ttl-secs=-1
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
lat_percentiles=1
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
| File Size | BlockSize | NumJobs | NRFiles | **Avg Bandwidth (GB/s)** | **Avg IOPS (K)** | **Avg Latency (msec)** | **P50 Latency (msec)** |
| :---      | :---      | ---:    | ---:    | ---:                     | ---:             | ---:                   | ---:                   |
| 256 KiB   | 16 KiB    | 96      | 30      |                     0.02 |             1.02 |                   0.25 |                   0.20 |
| 1 MiB     | 1 MiB     | 96      | 30      |                     0.07 |             0.06 |                   1.07 |                   1.06 |
| 50 MiB    | 1 MiB     | 96      | 30      |                     3.02 |             2.88 |                   2.35 |                   0.96 |
| 100 MiB   | 1 MiB     | 96      | 20      |                     3.98 |             3.80 |                  35.68 |                   3.75 |
| 500 MiB   | 1 MiB     | 96      | 20      |                     3.93 |             3.74 |                  90.46 |                  24.20 |
| 1 GiB     | 1 MiB     | 96      | 10      |                     4.13 |             3.94 |                 162.07 |                  23.51 |

<details>
  <summary>GCSFuse Mount Option and fio configuration</summary>

##### GCSFuse Mount Options
See more details about each option [here](https://cloud.google.com/storage/docs/cloud-storage-fuse/cli-options#options).
```bash
--implicit-dirs
--metadata-cache-ttl-secs=-1
--write-global-max-blocks=-1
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
lat_percentiles=1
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
> **Units and methodology:** Bandwidth is reported in decimal GB/s (`1 GB/s = 10^9 bytes/s`, computed from fio `bw_bytes`), IOPS from fio `iops`, Avg Latency from fio's measured total per-I/O latency (`lat_ns.mean`, which equals `slat_ns + clat_ns`), and P50 Latency from `lat_ns.percentile["50.000000"]`. File sizes and block sizes use binary units (`KiB`, `MiB`, `GiB`). The numbers published above are the average of 5 runs. Each iteration starts from a fresh GCSFuse mount, drops Linux kernel caches, and warms the GCSFuse metadata cache (`ls -R`) before running fio. Write iterations clear existing test files before and after each run so new objects are created instead of overwritten. Bandwidth and latency can vary by ~10-15% across runs due to normal fluctuations in Google Cloud Storage.

---
<!-- Benchmarks end -->

## Steps to benchmark GCSFuse performance

> [!IMPORTANT]
> GCSFuse performance may differ based on region of VM and GCS Bucket region and GCSFuse version in use. To reproduce the above benchmarks, use the exact testing infra setup mentioned above. Ensure the target directory (or GCS bucket) is empty before each sequential write run so objects are not overwritten.

1. [Create](https://cloud.google.com/compute/docs/instances/create-start-instance#publicimage)
   a GCP VM instance matching the test setup above (`c4-standard-192`, `gVNIC` with `Tier_1` networking, `ubuntu-2204-lts`, 3,000 GiB Hyperdisk Balanced with 21,000 provisioned IOPS and 2,400 MiB/s provisioned throughput, in `us-south1`).
2. [Connect](https://cloud.google.com/compute/docs/instances/connecting-to-instance)
   to the VM instance.
3. Install FIO (version 3.42, built from source with high-resolution latency buckets, or via `apt`):

    ```bash
    # Option A: Build FIO from source (matches the benchmark runs above)
    sudo apt-get update
    sudo apt-get install -y build-essential git libaio-dev
    git clone https://github.com/axboe/fio.git /tmp/fio
    cd /tmp/fio
    sed -i 's/define \+FIO_IO_U_PLAT_GROUP_NR \+\([0-9]\+\)/define FIO_IO_U_PLAT_GROUP_NR 32/g' stat.h
    ./configure && make && sudo make install

    # Option B: Install from Ubuntu packages
    sudo apt-get update
    sudo apt-get install -y fio
    ```

4. [Install GCSFuse](https://cloud.google.com/storage/docs/gcsfuse-install) (`v4.0.0`).
5. [Create a GCS Bucket](https://cloud.google.com/storage/docs/creating-buckets) with [HNS enabled](https://cloud.google.com/storage/docs/hns-overview) in the same region as the VM (`us-south1`, Standard storage class).
6. Create a mount directory on the VM and mount the GCS bucket with the mount options provided in the respective benchmark section:

    ```bash
    mkdir -p <path-to-mount-point>
    gcsfuse <mount options> <bucket-name> <path-to-mount-point>
    ```

7. Prepare the test directory and caches before each iteration:
   * For **Sequential Reads** and **Random Reads**, ensure the test dataset files matching `filename_format` exist in `<path-to-test-data-dir>`, then warm the GCSFuse metadata cache and drop Linux kernel caches:

     ```bash
     ls -R <path-to-test-data-dir> > /dev/null 2>&1
     sync && sudo sh -c 'echo 3 > /proc/sys/vm/drop_caches'
     ```

   * For **Sequential Writes**, clear any existing test files in `<path-to-test-data-dir>` and drop Linux kernel caches:

     ```bash
     mkdir -p <path-to-test-data-dir>
     find <path-to-test-data-dir> -mindepth 1 -delete
     sync && sudo sh -c 'echo 3 > /proc/sys/vm/drop_caches'
     ```

8. Create a fio job file with the templated fio configuration from the respective benchmark section:

    ```bash
    # Copy content of fio configuration to this file.
    vi samplejobspec.fio
    ```

9. Run FIO using the following command:

    ```bash
    # See the values of these variables from the respective benchmark result table.
    DIR=<path-to-test-data-dir> \
    NUMJOBS="" \
    BS="" \
    FILESIZE="" \
    NRFILES="" fio --alloc-size=$((512 * 1024)) --output-format=json --output=fio_output.json samplejobspec.fio

    # Example command for the last row of the sequential write benchmark result table:
    DIR=<path-to-test-data-dir> \
    NUMJOBS="96" \
    BS="1m" \
    FILESIZE="1g" \
    NRFILES="10" fio --alloc-size=$((512 * 1024)) --output-format=json --output=fio_output.json samplejobspec.fio
    ```

10. Repeat steps 6 through 9 for 5 iterations (unmounting with `fusermount -u <path-to-mount-point>` and dropping kernel caches between iterations), then average `bw_bytes / 1e9` (GB/s), `iops / 1000` (K IOPS), `lat_ns.mean / 1e6` (Avg Latency in msec), and `lat_ns.percentile["50.000000"] / 1e6` (P50 Latency in msec) across the 5 JSON outputs.

    > [!TIP]
    > To automate running the full benchmark suite across GCE VMs and aggregating results to CSV/BigQuery, you can also use the `distributed-micro-benchmark` harness in [GoogleCloudPlatform/gcsfuse-tools](https://github.com/GoogleCloudPlatform/gcsfuse-tools/tree/main/distributed-micro-benchmark).
