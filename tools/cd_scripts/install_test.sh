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

PYTHON_VERSION=3.11.9
INSTALL_PREFIX="$HOME/.local/python-$PYTHON_VERSION"

# Install common dependencies (Python 3.11, wget, tar)
# This is required for gcloud to function correctly (needs Python 3.10+) 
# and for the script to download/extract the SDK.
if command -v apt-get &> /dev/null; then
  sudo apt-get update -y > /dev/null
  sudo apt-get install -y \
      build-essential zlib1g-dev libncurses5-dev libgdbm-dev libnss3-dev \
      libssl-dev libreadline-dev libffi-dev curl libsqlite3-dev \
      libbz2-dev liblzma-dev tk-dev uuid-dev wget tar > /dev/null
elif command -v yum &> /dev/null; then
    # For RHEL-based systems, use 'yum' to install packages.
    # The "Development Tools" group is equivalent to 'build-essential' on Debian.
    # The '-devel' packages provide the necessary header files for compilation.
    sudo yum -y groupinstall "Development Tools" > /dev/null
    sudo yum -y install \
          zlib-devel ncurses-devel nss-devel openssl-devel \
          readline-devel libffi-devel curl sqlite-devel bzip2-devel \
          xz-devel tk-devel libuuid-devel wget > /dev/null
fi

# Download and build Python locally
cd /tmp
wget -q https://www.python.org/ftp/python/${PYTHON_VERSION}/Python-${PYTHON_VERSION}.tgz
tar -xf Python-${PYTHON_VERSION}.tgz
cd Python-${PYTHON_VERSION}

echo "Configuring Python build for local install..."
./configure --enable-optimizations --prefix="$INSTALL_PREFIX" > /dev/null

echo "Building Python $PYTHON_VERSION..."
make -j"$(nproc)" > /dev/null

echo "Installing Python $PYTHON_VERSION locally at $INSTALL_PREFIX..."
make altinstall > /dev/null

echo "Python $PYTHON_VERSION installed at $INSTALL_PREFIX/bin/python3.11"
"$INSTALL_PREFIX/bin/python3.11" --version

# Ensure gcloud uses the newly installed Python 3.11
export CLOUDSDK_PYTHON="$INSTALL_PREFIX/bin/python3.11"

echo "Upgrade gcloud version"
gcloud version
wget -O gcloud.tar.gz https://dl.google.com/dl/cloudsdk/channels/rapid/google-cloud-sdk.tar.gz -q
sudo tar xzf gcloud.tar.gz && sudo cp -r google-cloud-sdk /usr/local && sudo rm -r google-cloud-sdk
sudo /usr/local/google-cloud-sdk/install.sh --quiet
export PATH=/usr/local/google-cloud-sdk/bin:$PATH
gcloud version && rm gcloud.tar.gz

METADATA_URL="http://metadata.google.internal/computeMetadata/v1"

# Prints the value at the given metadata server path, e.g. instance/name.
get_metadata() {
  curl -sSf --retry 5 -H "Metadata-Flavor: Google" "${METADATA_URL}/$1"
}

# Prints the value of the given instance metadata attribute, or nothing if it is not set (HTTP 404).
# Exits non-zero on any other HTTP status or curl failure.
get_metadata_attribute() {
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

RESULTS_GCS_DIR=""
LOGS_UPLOADED=false

# On early exit, upload logs.txt once bucket, version, and VM name are known so Louhi fails fast
# instead of waiting for the stage timeout.
upload_logs_on_exit() {
  local exit_code=$?
  local last_command=${BASH_COMMAND%%$'\n'*}
  if [[ "$LOGS_UPLOADED" == "true" || -z "$RESULTS_GCS_DIR" ]]; then
    return 0
  fi
  touch ~/logs.txt
  printf "Failure: install_test.sh exited early with code %s while running: %s\nSee the startup-script output in the VM serial console for details.\n" \
    "$exit_code" "$last_command" >> ~/logs.txt
  gcloud storage cp ~/logs.txt "${RESULTS_GCS_DIR}/logs.txt" || true
}
trap upload_logs_on_exit EXIT

# details.txt contains: line 1 = release version, line 2 = commit hash, line 3 = VM instance name.
# Prefer GCE instance metadata (set by multi-project Louhi stages to avoid shared version-detail/details.txt
# races) and materialize details.txt locally so the rest of this script remains unchanged. Require
# RELEASE_VERSION, COMMIT_HASH, and UPLOAD_BUCKET all-or-nothing; fall back to GCS details.txt and the
# prod release bucket only when none of the three is set (legacy pipelines).
if ! vm_instance_name=$(get_metadata "instance/name") || [[ -z "$vm_instance_name" ]]; then
  echo "Error: Failed to read non-empty instance/name from metadata server." >&2
  exit 1
fi
to_release_version=$(get_metadata_attribute "RELEASE_VERSION") || exit 1
upload_bucket=$(get_metadata_attribute "UPLOAD_BUCKET") || exit 1
if [[ -n "$to_release_version" && -n "$upload_bucket" ]]; then
  RESULTS_GCS_DIR="gs://${upload_bucket}/v${to_release_version}/installation-test/${vm_instance_name}"
fi
commit_hash=$(get_metadata_attribute "COMMIT_HASH") || exit 1

if [[ -n "$to_release_version" || -n "$commit_hash" || -n "$upload_bucket" ]]; then
  if [[ -z "$to_release_version" || -z "$commit_hash" || -z "$upload_bucket" ]]; then
    echo "Error: Partial release metadata detected (RELEASE_VERSION='${to_release_version}', COMMIT_HASH='${commit_hash}', UPLOAD_BUCKET='${upload_bucket}'). All three must be set together." >&2
    exit 1
  fi
  printf '%s\n%s\n%s\n' "$to_release_version" "$commit_hash" "$vm_instance_name" > details.txt
else
  upload_bucket="gcsfuse-release-packages"
  if ! gcloud storage cp "gs://${upload_bucket}/version-detail/details.txt" ./details.txt; then
    echo "Error: Failed to fetch version-detail/details.txt from gs://${upload_bucket} and release metadata was not set." >&2
    exit 1
  fi
  to_release_version=$(sed -n 1p details.txt | tr -d '\r\n')
  printf '%s\n' "$vm_instance_name" >> details.txt
  if [[ -n "$to_release_version" ]]; then
    RESULTS_GCS_DIR="gs://${upload_bucket}/v${to_release_version}/installation-test/${vm_instance_name}"
  fi
fi

if [[ -z "$to_release_version" ]]; then
  echo "Error: RELEASE_VERSION is empty and could not be retrieved from metadata or details.txt." >&2
  exit 1
fi
touch ~/logs.txt

# Based on the os type(from vm instance name) in detail.txt, run the following
# commands to install gcsfuse.
if grep -q ubuntu details.txt || grep -q debian details.txt;
then
    if grep -q "~beta" details.txt;
    then
         export GCSFUSE_REPO=gcsfuse-beta
    else
         export GCSFUSE_REPO=gcsfuse-`lsb_release -c -s`
    fi
    #  For ubuntu and debian os

    # Use signed-by keyring unconditionally (all active Flow 2 images are Debian 12+ / Ubuntu 24.04+;
    # avoids deprecated apt-key and brittle VM-name lexicographical comparisons with custom VM prefixes).
    echo "deb [signed-by=/usr/share/keyrings/cloud.google.asc] https://packages.cloud.google.com/apt $GCSFUSE_REPO main" | sudo tee /etc/apt/sources.list.d/gcsfuse.list
    curl -sfS https://packages.cloud.google.com/apt/doc/apt-key.gpg | sudo tee /usr/share/keyrings/cloud.google.asc > /dev/null

    sudo apt-get update
    # Install to be released gcsfuse version (It can be a patch to older version so allow downgrades)
    sudo apt-get install -y --allow-downgrades gcsfuse="$to_release_version" >> ~/logs.txt
else
#  For rhel and centos
    sudo yum install fuse
    if grep -q "~beta" details.txt;
    then
        YUM_REPO_NAME=gcsfuse-el7-x86_64-beta
    else
        YUM_REPO_NAME=gcsfuse-el7-x86_64
    fi
    sudo tee /etc/yum.repos.d/gcsfuse.repo > /dev/null <<EOF
[gcsfuse]
name=gcsfuse (packages.cloud.google.com)
baseurl=https://packages.cloud.google.com/yum/repos/${YUM_REPO_NAME}
enabled=1
gpgcheck=1
repo_gpgcheck=0
gpgkey=https://packages.cloud.google.com/yum/doc/yum-key.gpg
      https://packages.cloud.google.com/yum/doc/rpm-package-key.gpg
EOF
# Attempt a install first, falling back to a standard downgrade if to be released is older version than already installed (patch releases).
sudo yum install -y gcsfuse-"$to_release_version" || sudo yum downgrade -y gcsfuse-"$to_release_version" >> ~/logs.txt
fi

# Verify gcsfuse version (successful installation)
gcsfuse --version |& tee version.txt
installed_version=$(echo $(sed -n 1p version.txt) | cut -d' ' -f3)
if grep -q $installed_version details.txt; then
    echo "GCSFuse to be released version installed correctly." &>> ~/logs.txt
else
    echo "Failure detected in to be released gcsfuse version installation." &>> ~/logs.txt
fi

# Uninstall gcsfuse and install old version.
if grep -q ubuntu details.txt || grep -q debian details.txt;
then
  sudo apt-get remove -y gcsfuse |& tee -a ~/logs.txt
  sudo apt-get install -y gcsfuse=1.2.0 |& tee -a ~/logs.txt
else
  sudo yum -y remove gcsfuse |& tee -a ~/logs.txt
  sudo yum install -y gcsfuse-1.2.0 |& tee -a ~/logs.txt
fi

# verify old version installation
gcsfuse --version |& tee version.txt
installed_version=$(echo $(sed -n 1p version.txt) | cut -d' ' -f3)
if [ $installed_version == "1.2.0" ]; then
  echo "GCSFuse old version (1.2.0) installed successfully" &>> ~/logs.txt
else
  echo "Failure detected in GCSFuse old version installation." &>> ~/logs.txt
fi

# Upgrade gcsfuse to latest version.
if grep -q ubuntu details.txt || grep -q debian details.txt;
then
    sudo apt-get install --only-upgrade gcsfuse |& tee -a ~/logs.txt
else
    sudo yum -y upgrade gcsfuse |& tee -a ~/logs.txt
fi

# Verify that gcsfuse has been upgraded to the to_be_released version using version comparison.
# This is to ensure that the correct version is installed after the upgrade.
gcsfuse --version |& tee version.txt
installed_version=$(echo $(sed -n 1p version.txt) | cut -d' ' -f3)
# The following command compares the two versions:
# 1. `printf` outputs to_release_version and installed_version on a new line.
# 2. `sort -V` sorts them naturally (version sort).
# 3. `tail -n 1` gets the last line, which is the highest version.
# The condition is true if installed_version is greater than or equal to to_release_version.
if [[ "$(printf '%s\n%s\n' "$to_release_version" "$installed_version" | sort -V | tail -n 1)" == "$installed_version" ]]; then
  echo "GCSFuse successfully upgraded to latest version: installed_version ($installed_version), to_release_version: ($to_release_version)" &>> ~/logs.txt
else
  echo "Failure detected in upgrading to latest gcsfuse version: installed_version ($installed_version), to_release_version: ($to_release_version)" &>> ~/logs.txt
fi

if grep -q Failure ~/logs.txt; then
    echo "Test failed" &>> ~/logs.txt ;
else
    touch success.txt
    gcloud storage cp success.txt "${RESULTS_GCS_DIR}/"   ;
fi

if gcloud storage cp ~/logs.txt "${RESULTS_GCS_DIR}/"; then
  LOGS_UPLOADED=true
fi
