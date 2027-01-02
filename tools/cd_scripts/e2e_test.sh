#! /bin/bash
# Copyright 2023 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Print commands and their arguments as they are executed.
set -x
# Exit immediately if a command exits with a non-zero status.
set -e

METADATA_URL="http://metadata.google.internal/computeMetadata/v1"

# Prints the value at the given metadata server path, e.g. instance/name.
function get_metadata() {
  curl -sSf --retry 5 -H "Metadata-Flavor: Google" "${METADATA_URL}/$1"
}

# Prints the value of the given instance metadata attribute, or nothing if it is not set (HTTP 404).
# Exits non-zero on any other HTTP status or curl failure.
function get_metadata_attribute() {
  local key=$1
  local tmp_file http_code curl_rc=0
  tmp_file=$(mktemp) || return 1
  http_code=$(curl -sS --retry 5 -H "Metadata-Flavor: Google" \
    -o "$tmp_file" -w "%{http_code}" \
    "${METADATA_URL}/instance/attributes/${key}") || curl_rc=$?
  if [[ "$curl_rc" -ne 0 ]]; then
    rm -f "$tmp_file"
    echo "Error: Failed to read metadata attribute '${key}' (curl exit ${curl_rc})." >&2
    return "$curl_rc"
  fi
  if [[ "$http_code" == "200" ]]; then
    cat "$tmp_file"
    rm -f "$tmp_file"
    return 0
  elif [[ "$http_code" == "404" ]]; then
    rm -f "$tmp_file"
    return 0
  else
    echo "Error: Unexpected HTTP ${http_code} reading metadata attribute '${key}': $(cat "$tmp_file")" >&2
    rm -f "$tmp_file"
    return 1
  fi
}

# Runs curl with the given arguments, authenticated as the VM service account. The access token is passed in a
# temporary header file so that it does not show up in the set -x output.
function curl_with_vm_credentials() {
  local header_file
  header_file=$(mktemp)
  get_metadata instance/service-accounts/default/token |
    sed -n 's/.*"access_token" *: *"\([^"]*\)".*/Authorization: Bearer \1/p' > "$header_file"
  local exit_code=0
  curl -sSf --retry 5 -H @"$header_file" "$@" || exit_code=$?
  rm -f "$header_file"
  return "$exit_code"
}

# Read run mode flags first and register the EXIT log-upload trap early so metadata validation failures
# (such as a missing COMMIT_HASH) still upload failure logs once bucket, version, and VM name are known.
RUN_ON_ZB_ONLY=$(get_metadata_attribute run-on-zb-only)
RUN_READ_CACHE_TESTS_ONLY=$(get_metadata_attribute run-read-cache-only)
RUN_LIGHT_TEST=$(get_metadata_attribute run-light-test)

# Testcases whose results are uploaded in the active run mode. The Louhi wait step polls GCS until the log files of
# all of them exist, so keep this in sync with the test runs at the end of this script.
if [[ "$RUN_LIGHT_TEST" == "true" ]]; then
  EXPECTED_TESTCASES=("flat" "hns" "zonal" "emulator")
elif [[ "$RUN_READ_CACHE_TESTS_ONLY" == "true" ]]; then
  EXPECTED_TESTCASES=("flat" "hns" "zonal")
elif [[ "$RUN_ON_ZB_ONLY" == "true" ]]; then
  EXPECTED_TESTCASES=("zonal")
else
  EXPECTED_TESTCASES=("flat" "hns" "emulator")
fi

# GCS location for the results of this run: v<release version>/<VM instance name> in the bucket. Not stored in a
# VERSION variable, because sourcing /etc/os-release below overwrites VERSION.
RESULTS_URL=""

# On exit, uploads a failure log for every expected testcase whose log file is not in GCS yet (e.g. a setup step
# failed before the tests ran), so that the Louhi wait step fails fast. Uses curl, as gcloud may not be usable yet.
function upload_missing_logs() {
  # Capture the exit code and the command that triggered the exit before any other command overwrites them.
  local exit_code=$?
  local last_command=${BASH_COMMAND%%$'\n'*}
  # Keep going if a request fails, so that every missing log file is still attempted.
  set +e
  if [[ -z "${RESULTS_URL:-}" ]]; then
    return 0
  fi
  local testcase log_name
  for testcase in "${EXPECTED_TESTCASES[@]}"; do
    log_name="logs-${testcase}.txt"
    if [[ "$testcase" == "flat" ]]; then
      log_name="logs.txt"
    fi
    if curl_with_vm_credentials -I -o /dev/null "${RESULTS_URL}/${log_name}" 2>/dev/null; then
      continue
    fi
    printf "No results were reported for the %s tests: e2e_test.sh exited with code %s while running: %s\n%s\n" \
      "$testcase" "$exit_code" "$last_command" "See the startup-script output in the VM serial console for details." |
      curl_with_vm_credentials -X PUT -H "Content-Type: text/plain" --data-binary @- "${RESULTS_URL}/${log_name}"
  done
}
trap upload_missing_logs EXIT

# Read bucket, version, and VM name before COMMIT_HASH so RESULTS_URL can be populated before partial-metadata exits.
CUSTOM_BUCKET=$(get_metadata_attribute custom_bucket)
UPLOAD_BUCKET=$(get_metadata_attribute UPLOAD_BUCKET)
META_RELEASE_VERSION=$(get_metadata_attribute RELEASE_VERSION)

# Release artifacts and test-logs bucket (stores Stage 2 pre-built .deb/.rpm packages, build logs,
# and Stage 6 logs*.txt/success*.txt/failure_logs — separate from the E2E test-data buckets mounted
# by `go test --testbucket`).
#
# Precedence: custom_bucket > UPLOAD_BUCKET > gcsfuse-release-packages (legacy fallback only).
# UPLOAD_BUCKET and custom_bucket are intentionally kept separate:
# - custom_bucket is used for manual standalone VM testing without a Stage 2 package build, so it
#   skips pre-built .deb/.rpm installation and compiles GCSFuse from source (INSTALL_FROM_SOURCE=true).
# - UPLOAD_BUCKET is passed by Louhi pipelines (prod, dev, nightly) where Stage 2 already built
#   packages into gs://${UPLOAD_BUCKET}/v${RELEASE_VERSION}/ and Stage 6 must install and test those
#   pre-built packages rather than building from source.
INSTALL_FROM_SOURCE=false
if [[ -n "$CUSTOM_BUCKET" ]]; then
  INSTALL_FROM_SOURCE=true
fi

# details.txt contains: line 1 = release version, line 2 = commit hash, line 3 = VM instance name.
# Prefer VM metadata attributes (set by multi-project Louhi stages to avoid shared version-detail/details.txt races).
# Require RELEASE_VERSION, COMMIT_HASH, and UPLOAD_BUCKET all-or-nothing so a partial/failed metadata read
# never silently falls back to shared details.txt or the prod release bucket.
DETAILS_FILE=$(pwd)/details.txt
VM_NAME=$(get_metadata instance/name)
if [[ -z "$VM_NAME" ]]; then
  echo "Error: Failed to read non-empty instance/name from metadata server." >&2
  exit 1
fi
if [[ -n "$META_RELEASE_VERSION" && -n "${CUSTOM_BUCKET:-$UPLOAD_BUCKET}" ]]; then
  RESULTS_URL="https://storage.googleapis.com/${CUSTOM_BUCKET:-$UPLOAD_BUCKET}/v${META_RELEASE_VERSION}/${VM_NAME}"
fi
META_COMMIT_HASH=$(get_metadata_attribute COMMIT_HASH)

if [[ -n "$META_RELEASE_VERSION" || -n "$META_COMMIT_HASH" || -n "$UPLOAD_BUCKET" ]]; then
  if [[ -z "$META_RELEASE_VERSION" || -z "$META_COMMIT_HASH" || -z "$UPLOAD_BUCKET" ]]; then
    echo "Error: Partial release metadata detected (RELEASE_VERSION='${META_RELEASE_VERSION}', COMMIT_HASH='${META_COMMIT_HASH}', UPLOAD_BUCKET='${UPLOAD_BUCKET}'). All three must be set together." >&2
    exit 1
  fi
  BUCKET_NAME_TO_USE="${CUSTOM_BUCKET:-$UPLOAD_BUCKET}"
  printf '%s\n%s\n%s\n' "$META_RELEASE_VERSION" "$META_COMMIT_HASH" "$VM_NAME" > "$DETAILS_FILE"
else
  BUCKET_NAME_TO_USE="${CUSTOM_BUCKET:-gcsfuse-release-packages}"
  if ! curl_with_vm_credentials -o "$DETAILS_FILE" "https://storage.googleapis.com/${BUCKET_NAME_TO_USE}/version-detail/details.txt"; then
    echo "Error: Failed to fetch version-detail/details.txt from gs://${BUCKET_NAME_TO_USE} and release metadata was not set." >&2
    exit 1
  fi
  printf '%s\n' "$VM_NAME" >> "$DETAILS_FILE"
  LEGACY_RELEASE_VERSION=$(sed -n 1p "$DETAILS_FILE" | tr -d '\r\n')
  if [[ -n "$LEGACY_RELEASE_VERSION" ]]; then
    RESULTS_URL="https://storage.googleapis.com/${BUCKET_NAME_TO_USE}/v${LEGACY_RELEASE_VERSION}/${VM_NAME}"
  fi
fi

# Install wget
if command -v apt-get &> /dev/null; then
    # For Debian/Ubuntu-based systems
    sudo apt-get update && sudo apt-get install -y wget
elif command -v yum &> /dev/null; then
    # For RHEL/CentOS-based systems
    sudo yum install -y wget
else
    exit 1
fi

# Upgrade gcloud
echo "Upgrade gcloud version"
wget -O gcloud.tar.gz https://dl.google.com/dl/cloudsdk/channels/rapid/google-cloud-sdk.tar.gz -q
sudo tar xzf gcloud.tar.gz && sudo cp -r google-cloud-sdk /usr/local && sudo rm -r google-cloud-sdk

# Conditionally install python3 and run gcloud installer with it for all variants of RHEL, Rocky and CENTOS.
INSTALL_COMMAND="sudo /usr/local/google-cloud-sdk/install.sh --quiet"
if [ -f /etc/os-release ]; then
    . /etc/os-release
    if [[ ($ID == "rhel" || $ID == "rocky" || $ID == "centos") ]]; then
        
        # Check if we are on version 8 or 9 to install 3.11
         if [[ $VERSION_ID =~ ^[89] ]]; then
            echo "Detected version 8/9. Installing Python 3.11 and dependencies..."
            # 'sqlite' and 'libxcrypt-compat' are required dependencies for the gcloud installer on version 9.
            sudo dnf install -y python3.11 sqlite libxcrypt-compat
            PYTHON_BIN="/usr/bin/python3.11"
        else
            # Default behavior for other versions
            sudo yum install -y python3
            PYTHON_BIN="/usr/bin/python3"
        fi

        export CLOUDSDK_PYTHON=$PYTHON_BIN
        INSTALL_COMMAND="sudo env CLOUDSDK_PYTHON=$PYTHON_BIN /usr/local/google-cloud-sdk/install.sh --quiet"
    fi
fi
$INSTALL_COMMAND

export PATH=/usr/local/google-cloud-sdk/bin:$PATH
gcloud version && rm gcloud.tar.gz

echo "BUCKET_NAME_TO_USE set to: \"${BUCKET_NAME_TO_USE}\""
echo "INSTALL_FROM_SOURCE set to: \"${INSTALL_FROM_SOURCE}\""
echo "RUN_ON_ZB_ONLY flag set to : \"${RUN_ON_ZB_ONLY}\""
echo "RUN_READ_CACHE_TESTS_ONLY flag set to : \"${RUN_READ_CACHE_TESTS_ONLY}\""
echo "RUN_LIGHT_TEST flag set to : \"${RUN_LIGHT_TEST}\""

# Logging the tests being run on the active GCE VM
if [[ "$RUN_ON_ZB_ONLY" == "true" ]]; then
	echo "Running integration tests for Zonal bucket only..."
else
	echo "Running integration tests for non-zonal buckets only..."
fi

# Logging the tests being run on the active GCE VM
if [[ "$RUN_READ_CACHE_TESTS_ONLY" == "true" ]]; then
	echo "Running read cache test only..."
fi

# Logging the tests being run on the active GCE VM
if [[ "$RUN_LIGHT_TEST" == "true" ]]; then
	echo "Running light tests only..."
fi

# Function to create the local user
create_user() {
  local USERNAME=$1
  local HOMEDIR=$2
  local DETAILS=$3
  if id "${USERNAME}" &>/dev/null; then
    echo "User ${USERNAME} already exists."
    return 0
  fi

  echo "Creating user ${USERNAME}..."
  if grep -qi -E 'ubuntu|debian' $DETAILS; then
    # For Ubuntu and Debian
    sudo adduser --disabled-password --home "${HOMEDIR}" --gecos "" "${USERNAME}"
  elif grep -qi -E 'rhel|centos|rocky' $DETAILS; then
    # For RHEL, CentOS, Rocky Linux
    sudo adduser --home-dir "${HOMEDIR}" "${USERNAME}" && sudo passwd -d "${USERNAME}"
  else
    echo "Unsupported OS type in details file." >&2
    return 1
  fi
  local exit_code=$?

  if [[ ${exit_code} -eq 0 ]]; then
    echo "User ${USERNAME} created successfully."
  else
    echo "Failed to create user ${USERNAME}." >&2
  fi
  return ${exit_code}
}

# Function to grant sudo access by creating a file in /etc/sudoers.d/
grant_sudo() {
  local USERNAME=$1
  local HOMEDIR=$2
  if ! id "${USERNAME}" &>/dev/null; then
    echo "User ${USERNAME} does not exist. Cannot grant sudo."
    return 1
  fi

  sudo mkdir -p /etc/sudoers.d/
  SUDOERS_FILE="/etc/sudoers.d/${USERNAME}"

  if sudo test -f "${SUDOERS_FILE}"; then
    echo "Sudoers file ${SUDOERS_FILE} already exists."
  else
    echo "Granting ${USERNAME} NOPASSWD sudo access..."
    # Create the sudoers file with the correct content
    if ! echo "${USERNAME} ALL=(ALL:ALL) NOPASSWD:ALL" | sudo tee "${SUDOERS_FILE}" > /dev/null; then
      echo "Failed to create sudoers file." >&2
      return 1
    fi

    # Set the correct permissions on the sudoers file
    if ! sudo chmod 440 "${SUDOERS_FILE}"; then
      echo "Failed to set permissions on sudoers file." >&2
      # Attempt to clean up the partially created file
      sudo rm -f "${SUDOERS_FILE}"
      return 1
    fi
    echo "Sudo access granted to ${USERNAME} via ${SUDOERS_FILE}."
  fi
  return 0
}
################################################################################
# Main script execution flow starts here.
# The script will first attempt to create the user specified by $USERNAME.
# If the user creation is successful, it will then proceed to grant sudo
# privileges to the newly created user.
################################################################################
USERNAME=starterscriptuser
HOMEDIR="/home/${USERNAME}"

create_user "$USERNAME" "$HOMEDIR" "$DETAILS_FILE"
grant_sudo  "$USERNAME" "$HOMEDIR"

VM_PROJECT_ID=$(get_metadata project/project-id)
VM_ZONE=$(basename "$(get_metadata instance/zone)")
VM_REGION="${VM_ZONE%-*}"
if [[ -z "$VM_PROJECT_ID" || -z "$VM_ZONE" || "$VM_ZONE" != *-* || -z "$VM_REGION" ]]; then
  echo "Error: Failed to determine VM project/zone from GCE metadata (project=${VM_PROJECT_ID}, zone=${VM_ZONE})." >&2
  exit 1
fi

# Run the following as starterscriptuser
sudo -u starterscriptuser env VM_PROJECT_ID="$VM_PROJECT_ID" VM_REGION="$VM_REGION" bash -c '
# Exit immediately if a command exits with a non-zero status.
set -e
# Print commands and their arguments as they are executed.

function cleanup_created_buckets() {
    if [[ -z "${CREATED_BUCKETS_FILE:-}" || ! -f "$CREATED_BUCKETS_FILE" ]]; then
      return 0
    fi
    local -a uris=()
    local b
    while IFS= read -r b; do
      if [[ -n "$b" ]]; then
        uris+=("gs://${b}")
      fi
    done < <(sort -u "$CREATED_BUCKETS_FILE")
    if [[ "${#uris[@]}" -gt 0 ]]; then
      echo "Cleaning up ${#uris[@]} remaining temporary test bucket(s)..."
      gcloud storage rm -r "${uris[@]}" --no-user-output-enabled --verbosity=error || true
    fi
    rm -f "$CREATED_BUCKETS_FILE"
}

function cleanup() {
    # Capture the exit code and the command that triggered the exit before any other command overwrites them.
    local script_exit_code=$?
    local last_command=$BASH_COMMAND
    # errexit is still on after a setup failure. Keep going if a command fails, so that the logs are still uploaded.
    set +e
    echo "Performing cleanup..."
    if [[ "$script_exit_code" -ne 0 ]]; then
      echo "e2e_test.sh exited with code ${script_exit_code} while running: ${last_command}" &>> "$LOG_FILE"
      echo "See the startup-script output in the VM serial console for details." &>> "$LOG_FILE"
    fi
    # Delete temporary test buckets before uploading logs/success markers, since Louhi
    # deletes passing VMs as soon as those markers appear.
    cleanup_created_buckets
    # exit_status is only filled in by the test runs at the end of this script, after log_based_on_exit_status is
    # defined. If no test ran (e.g. a setup step failed), only upload LOG_FILE. upload_missing_logs in the root part
    # of this script then uploads a failure log for every other expected log file.
    if [[ "${#exit_status[@]}" -eq 0 ]]; then
      gcloud storage cp "$LOG_FILE" "gs://${BUCKET_NAME_TO_USE}/v${VERSION}/${VM_INSTANCE_NAME}/"
      return
    fi
    #Log results based on the collected exit statuses.
    log_based_on_exit_status exit_status
}
set -x
# GCSFuse test suite uses this environment variable to save failure logs at the specified location.
export KOKORO_ARTIFACTS_DIR=/home/starterscriptuser/failure_logs
mkdir -p "$KOKORO_ARTIFACTS_DIR"
# Since we are now operating as the starterscriptuser, we need to set the environment variable for this user again.
export PATH=/usr/local/google-cloud-sdk/bin:$PATH

# Exporting variables to the sub-shell
export RUN_ON_ZB_ONLY='$RUN_ON_ZB_ONLY'
export RUN_READ_CACHE_TESTS_ONLY='$RUN_READ_CACHE_TESTS_ONLY'
export RUN_LIGHT_TEST='$RUN_LIGHT_TEST'
export BUCKET_NAME_TO_USE='$BUCKET_NAME_TO_USE'
export INSTALL_FROM_SOURCE='$INSTALL_FROM_SOURCE'

#Copy details.txt to starterscriptuser home directory and create logs.txt
cd ~/
cp '$DETAILS_FILE' .
touch logs.txt
touch logs-hns.txt
touch logs-zonal.txt
LOG_FILE='~/logs.txt'

if [[ "$RUN_ON_ZB_ONLY" == "true" ]]; then
  LOG_FILE='~/logs-zonal.txt'
fi

echo "User: $USER" &>> ${LOG_FILE}
echo "Current Working Directory: $(pwd)" &>> ${LOG_FILE}

VERSION=$(sed -n 1p ~/details.txt)
COMMIT_HASH=$(sed -n 2p ~/details.txt)
VM_INSTANCE_NAME=$(sed -n 3p ~/details.txt)

# Upload results on exit, including when a setup step below fails. Registered after VERSION and VM_INSTANCE_NAME
# are set; earlier failures are reported by upload_missing_logs in the root part of this script.
trap cleanup EXIT

# Derive a short GCS-valid per-run bucket prefix (24 chars so adding "-zonal-parallel"
# stays well within the GCS 63-char limit and never contains "hns"/"zonal" substrings
# used by gather_test_logs()).
CREATED_BUCKETS_FILE=$(mktemp)
RUN_UID=$(tr -d "-" < /proc/sys/kernel/random/uuid | cut -c1-12)
BUCKET_PREFIX="gcsfuse-e2e-${RUN_UID}"

VERSION_CLEAN=$(echo "$VERSION" | sed 's/^v//')
GO_TEST_SHORT_FLAG=""

# The -short flag was removed in v2.6.0. To ensure backward compatibility when 
# testing older versions with newer CD scripts, we conditionally add it.
if [[ "$VERSION_CLEAN" =~ ^([0-9]+)\.([0-9]+)\.([0-9]+) ]]; then
    major="${BASH_REMATCH[1]}"
    minor="${BASH_REMATCH[2]}"
    if [[ "$major" -lt 2 ]] || [[ "$major" -eq 2 && "$minor" -lt 6 ]]; then
        GO_TEST_SHORT_FLAG="-short"
    fi
fi

# Based on the os type in detail.txt, run the following commands for setup

if grep -q ubuntu details.txt || grep -q debian details.txt;
then
#  For Debian and Ubuntu os
    # architecture can be amd64 or arm64
    architecture=$(dpkg --print-architecture)

    sudo apt update

    #Install fuse
    sudo apt install -y fuse

    # download and install gcsfuse deb package
    # Only download and install the pre-built deb package when not running a custom_bucket source build.
    if [[ "${INSTALL_FROM_SOURCE}" != "true" ]]; then
        echo "Downloading pre-built debian package from gs://${BUCKET_NAME_TO_USE}..." &>> ${LOG_FILE}
        gcloud storage cp gs://${BUCKET_NAME_TO_USE}/v${VERSION}/gcsfuse_${VERSION}_${architecture}.deb . &>> ${LOG_FILE}
        sudo dpkg -i gcsfuse_${VERSION}_${architecture}.deb |& tee -a ${LOG_FILE}
    else
        echo "Custom bucket detected (${BUCKET_NAME_TO_USE}); skipping pre-built debian package installation." &>> ${LOG_FILE}
    fi
    # install wget
    sudo apt install -y wget

    #install git
    sudo apt install -y git

   # install python3-setuptools tools.
   sudo apt-get install -y gcc python3-dev python3-setuptools
   # Downloading composite object requires integrity checking with CRC32c in gsutil.
   # it requires to install crcmod.
   sudo apt install -y python3-crcmod

    #install build-essentials
    sudo apt install -y build-essential
else
    # For rhel and centos
    # Set CLOUDSDK_PYTHON to python3 for gcloud commands to work.

    if [[ -f /etc/os-release ]]; then
        # Extract VERSION_ID from /etc/os-release
        V_ID=$(awk -F= "/^VERSION_ID=/{print \$2}" /etc/os-release | tr -d "\"")

        # Check if the version starts with 8 or 9
        if [[ "$V_ID" =~ ^[89] ]]; then
            export CLOUDSDK_PYTHON="/usr/bin/python3.11"
        else
            export CLOUDSDK_PYTHON="/usr/bin/python3"
        fi
    fi

    # uname can be aarch or x86_64
    uname=$(uname -m)

    if [[ $uname == "x86_64" ]]; then
      architecture="amd64"
    elif [[ $uname == "aarch64" ]]; then
      architecture="arm64"
    fi

    sudo yum makecache
    sudo yum -y update --allowerasing

    #Install fuse
    sudo yum -y install fuse

    # Only download and install the pre-built rpm package when not running a custom_bucket source build.
    if [[ "${INSTALL_FROM_SOURCE}" != "true" ]]; then
        echo "Downloading pre-built rpm package from gs://${BUCKET_NAME_TO_USE}..." &>> ${LOG_FILE}
        gcloud storage cp gs://${BUCKET_NAME_TO_USE}/v${VERSION}/gcsfuse-${VERSION}-1.${uname}.rpm . &>> ${LOG_FILE}
        sudo yum -y localinstall gcsfuse-${VERSION}-1.${uname}.rpm &>> ${LOG_FILE}
    else
        echo "Custom bucket detected (${BUCKET_NAME_TO_USE}); skipping pre-built rpm package installation." &>> ${LOG_FILE}
    fi

    #install wget
    sudo yum -y install wget

    #install git
    sudo yum -y install git

    #install Development tools
    sudo yum -y install gcc gcc-c++ make
fi

# Clone and checkout gcsfuse repository
git clone https://github.com/googlecloudplatform/gcsfuse |& tee -a ${LOG_FILE}
cd gcsfuse

# Install golang.
version=$(cat .go-version)
wget -O go_tar.tar.gz https://go.dev/dl/go${version}.linux-${architecture}.tar.gz
sudo tar -C /usr/local -xzf go_tar.tar.gz && rm go_tar.tar.gz
export PATH=${PATH}:/usr/local/go/bin

#Write gcsfuse and go version to log file
gcsfuse --version |& tee -a ${LOG_FILE}
go version |& tee -a ${LOG_FILE}

# Install latest gcloud.
bash ./perfmetrics/scripts/install_latest_gcloud.sh
export PATH=/usr/local/google-cloud-sdk/bin:$PATH

# Installation of crcmod is working through pip only on rhel and centos.
# For debian and ubuntu, we are installing through sudo apt.
if grep -q rhel details.txt || grep -q centos details.txt;
then
    # install python3-setuptools tools and python3-pip
    sudo yum -y install gcc python3-devel python3-setuptools redhat-rpm-config
    sudo yum -y install python3-pip
    # Downloading composite object requires integrity checking with CRC32c in gsutil.
    # it requires to install crcmod.
    pip3 install --require-hashes -r tools/cd_scripts/requirements.txt --user
fi

git checkout ${COMMIT_HASH} |& tee -a ${LOG_FILE}
if [[ "${INSTALL_FROM_SOURCE}" == "true" ]]; then
    echo "Installing GCSFuse from source..."
    GOOS=linux GOARCH=${architecture} go run tools/build_gcsfuse/main.go . . "${VERSION}"
    sudo cp bin/* /usr/bin/
    sudo cp sbin/* /usr/sbin/
fi

SKIP_LEGACY_RELEASE_VERSION_PKG=false
if [[ "$VERSION_CLEAN" == *-frontier-* ]] && \
   [[ -f tools/integration_tests/release_version/release_version_test.go ]] && \
   ! grep -q -- "-frontier-" tools/integration_tests/release_version/release_version_test.go; then
    echo "Checked-out branch predates Frontier support in release_version_test.go; verifying gcsfuse --version directly..." |& tee -a ${LOG_FILE}
    VERSION_OUTPUT="$(gcsfuse --version 2>&1)" || true
    EXPECTED_VERSION_RE="^gcsfuse version ([0-9]+\.[0-9]+\.[0-9]+(-frontier-[a-z0-9]+\.[0-9]+)?) \(Go version go.+\)$"
    if [[ ! "$VERSION_OUTPUT" =~ $EXPECTED_VERSION_RE ]] || [[ "${BASH_REMATCH[1]}" != "$VERSION_CLEAN" ]]; then
        echo "Unexpected gcsfuse --version output ($VERSION_OUTPUT) for release ($VERSION_CLEAN)." |& tee -a ${LOG_FILE}
        gcloud storage cp ${LOG_FILE} "gs://${BUCKET_NAME_TO_USE}/v${VERSION}/${VM_INSTANCE_NAME}/" || true
        exit 1
    fi
    SKIP_LEGACY_RELEASE_VERSION_PKG=true
fi

#run tests with testbucket flag
set +e
# Test directory arrays
TEST_DIR_PARALLEL=(
  "monitoring"
  "local_file"
  "log_rotation"
  "mounting"
  "gzip"
  "write_large_files"
  "rename_dir_limit"
  "read_large_files"
  "explicit_dir"
  "implicit_dir"
  "interrupt"
  "operations"
  "kernel_list_cache"
  "concurrent_operations"
  "mount_timeout"
  "stale_handle"
  "negative_stat_cache"
  "streaming_writes"
  "release_version"
  # Reenable when b/461334834 is done.
  # "readdirplus"
  # "dentry_cache"
  "buffered_read"
  # Disabled because of b/451462914.
  #"requester_pays_bucket"
  "flag_optimizations"
  "unsupported_path"
  "symlink_handling"
)

# These tests never become parallel as they are changing bucket permissions.
TEST_DIR_NON_PARALLEL=(
  "readonly"
  "managed_folders"
  "readonly_creds"
  "list_large_dir"
)

# For Zonal buckets : Test directory arrays
TEST_DIR_PARALLEL_ZONAL=(
  buffered_read
  concurrent_operations
  # Reenable when b/461334834 is done.
  # dentry_cache
  explicit_dir
  flag_optimizations
  gzip
  implicit_dir
  interrupt
  kernel_list_cache
  local_file
  log_rotation
  monitoring
  mount_timeout
  mounting
  negative_stat_cache
  operations
  rapid_operations
  read_large_files
  # Reenable when b/461334834 is done.
  # readdirplus
  release_version
  rename_dir_limit
  stale_handle
  streaming_writes
  unfinalized_object
  write_large_files
  "unsupported_path"
  "symlink_handling"
)

if [[ "$SKIP_LEGACY_RELEASE_VERSION_PKG" == "true" ]]; then
  FILTERED_PARALLEL=()
  for pkg in "${TEST_DIR_PARALLEL[@]}"; do
    [[ "$pkg" != "release_version" ]] && FILTERED_PARALLEL+=("$pkg")
  done
  TEST_DIR_PARALLEL=("${FILTERED_PARALLEL[@]}")

  FILTERED_PARALLEL_ZONAL=()
  for pkg in "${TEST_DIR_PARALLEL_ZONAL[@]}"; do
    [[ "$pkg" != "release_version" ]] && FILTERED_PARALLEL_ZONAL+=("$pkg")
  done
  TEST_DIR_PARALLEL_ZONAL=("${FILTERED_PARALLEL_ZONAL[@]}")
fi

# For Zonal Buckets :  These tests never become parallel as they are changing bucket permissions.
TEST_DIR_NON_PARALLEL_ZONAL=(
  "managed_folders"
  "readonly"
  "readonly_creds"
  "list_large_dir"
)

# Create a temporary file to store the log file name.
TEST_LOGS_FILE=$(mktemp)

function create_test_bucket() {
  local bkt=$1
  local testcase=$2
  local -a cmd=(gcloud storage buckets create "gs://${bkt}" --project="${VM_PROJECT_ID}" --uniform-bucket-level-access --labels="managed-by=gcsfuse-e2e,vm=${VM_INSTANCE_NAME}")

  if [[ "$testcase" == "flat" ]]; then
    cmd+=(--location="${VM_REGION}")
  elif [[ "$testcase" == "hns" ]]; then
    cmd+=(--location="${VM_REGION}" --enable-hierarchical-namespace)
  elif [[ "$testcase" == "zonal" ]]; then
    # RAPID zonal buckets are supported in us-central1 and us-west4 (zone a).
    if [[ "$VM_REGION" != "us-central1" && "$VM_REGION" != "us-west4" ]]; then
      echo "Error: Unsupported region ${VM_REGION} for RAPID zonal buckets. Supported regions are: us-central1, us-west4." >&2
      return 1
    fi
    cmd+=(--location="${VM_REGION}" --placement="${VM_REGION}-a" --default-storage-class=RAPID --enable-hierarchical-namespace)
  else
    echo "Unsupported testcase type for bucket creation: ${testcase}" >&2
    return 1
  fi

  local err_log="/tmp/bucket_setup_${bkt}.log"
  if "${cmd[@]}" >"$err_log" 2>&1; then
    echo "$bkt" >> "$CREATED_BUCKETS_FILE"
    rm -f "$err_log"
    return 0
  fi
  cat "$err_log" >&2
  echo "Failed to create temporary ${testcase} bucket gs://${bkt}." >> "$err_log"
  echo "$err_log" >> "$TEST_LOGS_FILE"
  return 1
}

INTEGRATION_TEST_TIMEOUT=240m

# This method runs test packages in sequence.Necessary when the tests involves
# permissions modification etc.
# Arguments:
#   $1: BUCKET_NAME (The name of the GCS bucket to use for tests.)
#   $2: IS_ZONAL_BUCKET_FLAG (Boolean flag: 'true' if the bucket is zonal, 'false' otherwise.)
#   $3: NAME_OF_TEST_DIR_ARRAY (The shell variable name of the array containing test directory.)
function run_non_parallel_tests() {
  if [[ "$#" -ne 3 ]]; then
    echo "Incorrect number of arguments passed, Expecting <BUCKET_NAME>
    <IS_ZONAL_BUCKET> <TEST_DIR_ARRAY>"
    exit 1
  fi
  local exit_code=0 # Initialize to 0 for success
  local BUCKET_NAME=$1
  local zonal=$2
  if [[ -z $3 ]]; then
    return 1 # The name of the test array cannot be empty.
  fi
  local -n test_array=$3 # Create a nameref to this array.

  for test_dir_np in "${test_array[@]}"
  do
    test_path_non_parallel="./tools/integration_tests/$test_dir_np"
    # To make it clear whether tests are running on a flat or HNS or zonal bucket, We kept the log file naming
    # convention to include the bucket name as a suffix (e.g., package_name_bucket_name).
    local log_file="/tmp/${test_dir_np}_${BUCKET_NAME}.log"
    echo "$log_file" >> "$TEST_LOGS_FILE" # Use double quotes for log_file

    local zonal_arg=""
    if [[ -n "$major" ]] && [[ "$major" -gt 2 || ( "$major" -eq 2 && "$minor" -ge 12 ) ]]; then
      zonal_arg="--zonal=${zonal}"
    fi

    if [[ -d "$test_path_non_parallel" ]]; then
      GODEBUG=asyncpreemptoff=1 go test "$test_path_non_parallel" $GO_TEST_SHORT_FLAG -p 1 $zonal_arg --integrationTest -v --testbucket="$BUCKET_NAME" --testInstalledPackage=true -timeout "$INTEGRATION_TEST_TIMEOUT" > "$log_file" 2>&1
      exit_code_non_parallel=$?
    else
      echo "Test path $test_path_non_parallel does not exist. Skipping tests." >> "$log_file"
      exit_code_non_parallel=0 # Treat as success if test path doesnt exist
    fi
    if [[ $exit_code_non_parallel -ne 0 ]]; then
      exit_code=$exit_code_non_parallel
    fi
  done
  return $exit_code
}

#This method runs test packages in parallel.
# Arguments:
#   $1: BUCKET_NAME (The name of the GCS bucket to use for tests.)
#   $2: IS_ZONAL_BUCKET_FLAG (Boolean flag: 'true' if the bucket is zonal, 'false' otherwise.)
#   $3: NAME_OF_TEST_DIR_ARRAY (The shell variable name of the array containing test directory.)
function run_parallel_tests() {
  if [[ "$#" -ne 3 ]]; then
    echo "Incorrect number of arguments passed, Expecting <BUCKET_NAME>
    <IS_ZONAL_BUCKET> <TEST_DIR_ARRAY>"
    exit 1
  fi
  local exit_code=0
  local BUCKET_NAME=$1
  local zonal=$2
  if [[ -z $3 ]]; then
    return 1 # The name of the test array cannot be empty.
  fi
  local -n test_array=$3 # Create a nameref to this array.
  local pids=()

  for test_dir_p in "${test_array[@]}"
  do
    test_path_parallel="./tools/integration_tests/$test_dir_p"
    # To make it clear whether tests are running on a flat or HNS or zonal bucket, We kept the log file naming
    # convention to include the bucket name as a suffix (e.g., package_name_bucket_name).
    local log_file="/tmp/${test_dir_p}_${BUCKET_NAME}.log"
    echo "$log_file" >> "$TEST_LOGS_FILE"

    local zonal_arg=""
    if [[ -n "$major" ]] && [[ "$major" -gt 2 || ( "$major" -eq 2 && "$minor" -ge 12 ) ]]; then
      zonal_arg="--zonal=${zonal}"
    fi

    if [[ -d "$test_path_parallel" ]]; then
      GODEBUG=asyncpreemptoff=1 go test "$test_path_parallel" $GO_TEST_SHORT_FLAG -p 1 $zonal_arg --integrationTest -v --testbucket="$BUCKET_NAME" --testInstalledPackage=true -timeout "$INTEGRATION_TEST_TIMEOUT" > "$log_file" 2>&1 &
      pid=$!
      pids+=("$pid")
    else
      echo "Test path $test_path_parallel does not exist. Skipping tests." >> "$log_file"
    fi
  done
  for pid in "${pids[@]}"; do
    wait "$pid"
    exit_code_parallel=$?
    if [[ $exit_code_parallel -ne 0 ]]; then
      exit_code=$exit_code_parallel
    fi
  done
  return $exit_code
}

#Common method to invoke e2e tests on different types of buckets: flat, HNS or Zonal
# Arguments:
#   $1: BUCKET-TYPE (flat/hns/zonal)
#   $2: TEST_DIR_PARALLEL (list of test packages that can be run in parallel)
#   $3: TEST_DIR_NON_PARALLEL (list of test packages that should be run in sequence)
#   $4: IS_ZONAL_BUCKET_FLAG (Boolean flag: 'true' if the bucket is zonal, 'false' otherwise.)
function run_e2e_tests() {
  if [[ "$#" -ne 4 ]]; then
    echo "Incorrect number of arguments passed, Expecting <TESTCASE>
    <NAME_OF_PARALLEL_TEST_DIR_ARRAY> <NAME_OF_PARALLEL_TEST_DIR_ARRAY>
    <IS_ZONAL_BUCKET_FLAG>"
    exit 1
  fi
  local testcase=$1
  local -n test_dir_parallel=$2
  local -n test_dir_non_parallel=$3
  local is_zonal=$4
  local overall_exit_code=0

  # Skip execution entirely if a zonal test is requested on a version prior to v2.12.0
  if [[ "$is_zonal" == "true" ]] && [[ -n "$major" ]] && [[ "$major" -lt 2 || ( "$major" -eq 2 && "$minor" -lt 12 ) ]]; then
    echo "GCSFuse version $VERSION is prior to 2.12.0. Skipping $testcase tests completely."
    return 0
  fi

  local prefix="$BUCKET_PREFIX"
  if [[ "$testcase" != "flat" ]]; then
    prefix="${BUCKET_PREFIX}-${testcase}"
  fi

  local bkt_non_parallel="$prefix"
  local bkt_parallel="${prefix}-parallel"
  local parallel_tests_pid=""
  local non_parallel_tests_pid=""

  if [[ ${#test_dir_parallel[@]} -gt 0 ]]; then
    echo "Bucket name to run parallel tests: $bkt_parallel"
    create_test_bucket "$bkt_parallel" "$testcase" || return 1
  fi

  if [[ ${#test_dir_non_parallel[@]} -gt 0 ]]; then
    echo "Bucket name to run non-parallel tests sequentially: $bkt_non_parallel"
    create_test_bucket "$bkt_non_parallel" "$testcase" || return 1
  fi

  if [[ ${#test_dir_parallel[@]} -gt 0 ]]; then
    echo "Running parallel tests..."
    run_parallel_tests "$bkt_parallel" "$is_zonal" test_dir_parallel & # Pass the name of the array
    parallel_tests_pid=$!
  fi

  if [[ ${#test_dir_non_parallel[@]} -gt 0 ]]; then
    echo "Running non parallel tests ..."
    run_non_parallel_tests "$bkt_non_parallel" "$is_zonal" test_dir_non_parallel & # Pass the name of the array
    non_parallel_tests_pid=$!
  fi

  local parallel_tests_exit_code=0
  local non_parallel_tests_exit_code=0
  if [[ -n "$parallel_tests_pid" ]]; then
    wait "$parallel_tests_pid"
    parallel_tests_exit_code=$?
  fi
  if [[ -n "$non_parallel_tests_pid" ]]; then
    wait "$non_parallel_tests_pid"
    non_parallel_tests_exit_code=$?
  fi

  if [[ "$non_parallel_tests_exit_code" -ne 0 ]]; then
    overall_exit_code=$non_parallel_tests_exit_code
  fi

  if [[ "$parallel_tests_exit_code" -ne 0 ]]; then
    overall_exit_code=$parallel_tests_exit_code
  fi
  return $overall_exit_code
}

function gather_test_logs() {
  readarray -t test_logs_array < "$TEST_LOGS_FILE"
  rm "$TEST_LOGS_FILE"
  for test_log_file in "${test_logs_array[@]}"
  do
    log_file=${test_log_file}
    if [[ -f "$log_file" ]]; then
      if [[ "$test_log_file" == *"hns"* ]]; then
        output_file="$HOME/logs-hns.txt"
      elif [[ "$test_log_file" == *"zonal"* ]]; then
        output_file="$HOME/logs-zonal.txt"
      else
        output_file="$HOME/logs.txt"
      fi

      echo "=== Log for ${test_log_file} ===" >> "$output_file"
      cat "$log_file" >> "$output_file"
      echo "=========================================" >> "$output_file"
    fi
  done
}

# Function to log test results and upload them to GCS based on exit status.
# Arguments: $1 = name of the associative array containing testcase exit statuses.
function log_based_on_exit_status() {
  if [[ "$#" -ne 1 ]]; then
    echo "Incorrect number of arguments passed, Expecting <EXIT_STATUS_ARRAY_NAME>"
    exit 1
  fi
  gather_test_logs
  local -n exit_status_array=$1

  for testcase in "${!exit_status_array[@]}"
    do
        local logfile=""
        local successfile=""
        if [[ "$testcase" == "flat" ]]; then
          logfile="$HOME/logs.txt"
          successfile="$HOME/success.txt"
        else
          logfile="$HOME/logs-$testcase.txt"
          successfile="$HOME/success-$testcase.txt"
        fi
        if [[ "${exit_status_array["$testcase"]}" != 0 ]];
        then
            echo "Test failures detected in $testcase bucket." &>> $logfile
        else
            touch $successfile
            gcloud storage cp $successfile gs://${BUCKET_NAME_TO_USE}/v${VERSION}/${VM_INSTANCE_NAME}/
        fi
    gcloud storage cp $logfile gs://${BUCKET_NAME_TO_USE}/v${VERSION}/${VM_INSTANCE_NAME}/
    done

    gcloud storage cp -R "$KOKORO_ARTIFACTS_DIR" gs://${BUCKET_NAME_TO_USE}/v${VERSION}/${VM_INSTANCE_NAME}/
}

# Function to run emulator-based E2E tests and log results.
function run_e2e_tests_for_emulator_and_log() {
  ./tools/integration_tests/emulator_tests/emulator_tests.sh true > ~/logs-emulator.txt
  emulator_test_status=$?
  if [ $emulator_test_status != 0 ];
    then
        echo "Test failures detected in emulator based tests." &>> ~/logs-emulator.txt
    else
        touch success-emulator.txt
        gcloud storage cp success-emulator.txt gs://${BUCKET_NAME_TO_USE}/v${VERSION}/${VM_INSTANCE_NAME}/
    fi
    gcloud storage cp ~/logs-emulator.txt gs://${BUCKET_NAME_TO_USE}/v${VERSION}/${VM_INSTANCE_NAME}/
}

# Declare an associative array to store the exit status of different test runs.
declare -A exit_status
if [[ "$RUN_LIGHT_TEST" == "true" ]]; then
    light_test_dir_non_parallel=("monitoring")
    light_test_dir_parallel=()

    run_e2e_tests "flat"  light_test_dir_parallel light_test_dir_non_parallel false
    exit_status["flat"]=$?

    run_e2e_tests "hns"  light_test_dir_parallel light_test_dir_non_parallel false
    exit_status["hns"]=$?

    run_e2e_tests "zonal"  light_test_dir_parallel light_test_dir_non_parallel true
    exit_status["zonal"]=$?

    # Run emulator tests and log their results.
    run_e2e_tests_for_emulator_and_log
elif [[ "$RUN_READ_CACHE_TESTS_ONLY" == "true" ]]; then
    read_cache_test_dir_parallel=() # Empty for read cache tests only
    read_cache_test_dir_non_parallel=("read_cache")

    # Run E2E tests for flat, HNS, and zonal buckets with only read cache tests.
    # Running sequentially due to known limitations of simultaneous execution.
    run_e2e_tests "flat" read_cache_test_dir_parallel read_cache_test_dir_non_parallel false
    exit_status["flat"]=$?

    run_e2e_tests "hns" read_cache_test_dir_parallel read_cache_test_dir_non_parallel false
    exit_status["hns"]=$?

    run_e2e_tests "zonal" read_cache_test_dir_parallel read_cache_test_dir_non_parallel true
    exit_status["zonal"]=$?
else
    # If not running *only* read cache tests, proceed with full test suites.
    if [[ "$RUN_ON_ZB_ONLY" == "true" ]]; then
        # If only zonal bucket tests are to be run.
        run_e2e_tests "zonal" TEST_DIR_PARALLEL_ZONAL TEST_DIR_NON_PARALLEL_ZONAL true
        exit_status["zonal"]=$?
    else
        # Run flat and HNS tests concurrently in the background.
        run_e2e_tests "flat" TEST_DIR_PARALLEL TEST_DIR_NON_PARALLEL false &
        flat_test_pid=$!

        run_e2e_tests "hns" TEST_DIR_PARALLEL TEST_DIR_NON_PARALLEL false &
        hns_test_pid=$!

        # Wait for PIDs and populate exit_status associative array
        wait $flat_test_pid
        exit_status["flat"]=$?

        wait $hns_test_pid
        exit_status["hns"]=$?

        # Run emulator tests and log their results.
        run_e2e_tests_for_emulator_and_log
    fi

fi
'
