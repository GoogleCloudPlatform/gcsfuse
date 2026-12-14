# Copyright 2025 Google LLC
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

"""Common utilities for GKE tests."""

import asyncio
import json
import os
import shlex
import subprocess
import sys

# The Maximum Transmission Unit (MTU) for the network.
DEFAULT_MTU = 8896
# Default configuration for testing on TPU
DEFAULT_PROJECT_ID = "gcs-fuse-test-ml"
DEFAULT_ZONE = "europe-west4-a"


async def run_command_async(command_list, check=True, cwd=None):
  """Runs a command asynchronously, preventing command injection.

  Args:
      command_list: A list of strings representing the command and its
        arguments.
      check: If True, raises CalledProcessError if the command returns a
        non-zero exit code.
      cwd: The working directory to run the command in.

  Returns:
      A tuple containing (stdout, stderr, returncode).

  Raises:
      subprocess.CalledProcessError: If the command fails and check is True.
  """
  command_str = " ".join(map(shlex.quote, command_list))
  print(f"Executing command: {command_str}")
  process = await asyncio.create_subprocess_exec(
      *command_list,
      stdout=asyncio.subprocess.PIPE,
      stderr=asyncio.subprocess.PIPE,
      cwd=cwd,
  )
  stdout, stderr = await process.communicate()
  stdout_decoded = stdout.decode().strip()
  stderr_decoded = stderr.decode().strip()

  if check and process.returncode != 0:
    print(f"Error executing command: {command_str}", file=sys.stderr)
    if stdout_decoded:
        print(f"Stdout:\n{stdout_decoded}", file=sys.stderr)
    if stderr_decoded:
        print(f"Stderr:\n{stderr_decoded}", file=sys.stderr)
    raise subprocess.CalledProcessError(
        process.returncode, command_str, stdout_decoded, stderr_decoded
    )

  print(stdout_decoded)
  print(stderr_decoded, file=sys.stderr)
  sys.stdout.flush()
  return stdout_decoded, stderr_decoded, process.returncode


async def _setup_gcloud_apt_repo():
  """Sets up the Google Cloud SDK apt repository."""
  await run_command_async([
      "sudo",
      "apt",
      "install",
      "-y",
      "apt-transport-https",
      "ca-certificates",
      "gnupg",
      "curl",
  ])

  # Pipe curl output to gpg
  curl_process = await asyncio.create_subprocess_exec(
      "curl",
      "https://packages.cloud.google.com/apt/doc/apt-key.gpg",
      stdout=asyncio.subprocess.PIPE,
  )
  gpg_process = await asyncio.create_subprocess_exec(
      "sudo",
      "gpg",
      "--yes",
      "--dearmor",
      "-o",
      "/usr/share/keyrings/cloud.google.gpg",
      stdin=asyncio.subprocess.PIPE,
  )
  await gpg_process.communicate(input=await curl_process.stdout.read())

  # Pipe echo output to tee
  echo_process = await asyncio.create_subprocess_exec(
      "echo",
      "deb [signed-by=/usr/share/keyrings/cloud.google.gpg]"
      " https://packages.cloud.google.com/apt cloud-sdk main",
      stdout=asyncio.subprocess.PIPE,
  )
  tee_process = await asyncio.create_subprocess_exec(
      "sudo",
      "tee",
      "/etc/apt/sources.list.d/google-cloud-sdk.list",
      stdin=asyncio.subprocess.PIPE,
  )
  await tee_process.communicate(input=await echo_process.stdout.read())

  await run_command_async(["sudo", "apt", "update", "-y"])


async def check_prerequisites():
  """Checks for required command-line tools.

  Verifies that gcloud, git, make, and kubectl are installed. If a tool is
  missing, it attempts to install it.
  Exits the script if any required tool cannot be installed.
  """
  print("Checking for required tools...")
  tools = {
      "gcloud": ["gcloud", "--version"],
      "git": ["git", "--version"],
      "make": ["make", "--version"],
      "kubectl": ["kubectl", "version", "--client=true"],
      "gke-gcloud-auth-plugin": ["gke-gcloud-auth-plugin", "--version"],
  }
  gcloud_apt_repo_configured = False

  for tool, version_cmd in tools.items():
    try:
      await run_command_async(version_cmd)
    except (FileNotFoundError, subprocess.CalledProcessError):
      if tool == "gcloud":
        print("gcloud not found. Attempting to install...")
        try:
          if not gcloud_apt_repo_configured:
            await _setup_gcloud_apt_repo()
            gcloud_apt_repo_configured = True
          await run_command_async(
              ["sudo", "apt", "install", "-y", "google-cloud-sdk"]
          )
          # Re-check after installation
          await run_command_async(version_cmd)
        except (
            FileNotFoundError,
            subprocess.CalledProcessError,
        ) as install_e:
          print(
              f"Error: Failed to install gcloud: {install_e}", file=sys.stderr
          )
          sys.exit(1)

      elif tool == "make":
        print("make not found. Attempting to install...")
        try:
          await run_command_async(["sudo", "apt", "install", "-y", "make"])
          await run_command_async(version_cmd)
        except (
            FileNotFoundError,
            subprocess.CalledProcessError,
        ) as install_e:
          print(f"Error: Failed to install make: {install_e}", file=sys.stderr)
          sys.exit(1)

      elif tool == "kubectl":
        print("kubectl not found. Attempting to install...")
        try:
          await run_command_async(
              ["sudo", "snap", "install", "kubectl", "--classic"]
          )
        except (FileNotFoundError, subprocess.CalledProcessError) as e:
          print(f"Error: Failed to install kubectl: {e}", file=sys.stderr)
          sys.exit(1)

      elif tool == "gke-gcloud-auth-plugin":
        print("gke-gcloud-auth-plugin not found. Attempting to install...")
        try:
          if not gcloud_apt_repo_configured:
            await _setup_gcloud_apt_repo()
            gcloud_apt_repo_configured = True
          await run_command_async([
              "sudo",
              "apt",
              "install",
              "-y",
              "google-cloud-cli-gke-gcloud-auth-plugin",
          ])
        except (FileNotFoundError, subprocess.CalledProcessError) as e:
          print(
              f"Error: Failed to install gke-gcloud-auth-plugin: {e}",
              file=sys.stderr,
          )
          sys.exit(1)

      else:
        print(
            f"Error: Required tool '{tool}' is not installed. Please install it"
            " before running.",
            file=sys.stderr,
        )
        sys.exit(1)
  print("All required tools are installed.")


async def setup_gke_cluster(
    project_id,
    zone,
    cluster_name,
    network_name,
    subnet_name,
    region,
    machine_type,
    node_pool_name,
    reservation_name=None,
    release_channel=None,
    cluster_version=None,
):
  """Sets up the GKE cluster and required node pool.

  This function ensures a GKE cluster and a specific node pool are ready for
  the test. It will create the cluster, network, and node pool if they
  don't exist. If the node pool exists but is unhealthy, it will be recreated.

  Args:
      project_id: The Google Cloud project ID.
      zone: The GCP zone for the cluster and node pool.
      cluster_name: The name of the GKE cluster.
      network_name: The name of the VPC network.
      subnet_name: The name of the VPC subnet.
      region: The GCP region for the network.
      machine_type: The machine type for the node pool.
      node_pool_name: The name of the node pool.
      reservation_name: The specific reservation to use for the nodes.
      release_channel: The GKE release channel (e.g. rapid, regular, stable).
      cluster_version: The GKE cluster version (e.g. latest or a specific
        version).
  """
  print(f"Setting up GKE cluster '{cluster_name}' in zone '{zone}'...")
  if await get_cluster_async(project_id, zone, cluster_name):
    print(f"Cluster '{cluster_name}' already exists.")
    if await get_node_pool_async(
        project_id, zone, cluster_name, node_pool_name
    ):
      print(f"Node pool '{node_pool_name}' exists.")
      if not await is_node_pool_healthy_async(
          project_id, zone, cluster_name, node_pool_name
      ):
        print(f"Node pool '{node_pool_name}' is unhealthy. Recreating...")
        await delete_node_pool_async(
            project_id, zone, cluster_name, node_pool_name
        )
        await create_node_pool_async(
            project_id,
            zone,
            cluster_name,
            node_pool_name,
            machine_type,
            reservation_name,
        )
    else:
      print(f"Creating node pool '{node_pool_name}'...")
      await create_node_pool_async(
          project_id,
          zone,
          cluster_name,
          node_pool_name,
          machine_type,
          reservation_name,
      )
  else:
    print(f"Creating network '{network_name}' and subnet '{subnet_name}'...")
    await create_network(project_id, network_name, subnet_name, region)
    print(f"Creating cluster '{cluster_name}'...")
    cmd = [
        "gcloud",
        "container",
        "clusters",
        "create",
        cluster_name,
        f"--project={project_id}",
        f"--zone={zone}",
        f"--network={network_name}",
        f"--subnetwork={subnet_name}",
        f"--workload-pool={project_id}.svc.id.goog",
        "--addons=GcsFuseCsiDriver",
        "--num-nodes=1",
    ]
    if release_channel:
      cmd.append(f"--release-channel={release_channel}")
    if cluster_version:
      cmd.append(f"--cluster-version={cluster_version}")
    await run_command_async(cmd)
    print(f"Creating node pool '{node_pool_name}'...")
    await create_node_pool_async(
        project_id,
        zone,
        cluster_name,
        node_pool_name,
        machine_type,
        reservation_name,
    )

  # Get credentials for the cluster to allow kubectl to connect.
  print("Fetching cluster endpoint and auth data.")
  await run_command_async([
      "gcloud",
      "container",
      "clusters",
      "get-credentials",
      cluster_name,
      f"--project={project_id}",
      f"--zone={zone}",
  ])
  print("GKE cluster setup complete.")


async def get_cluster_async(project_id, zone, cluster_name):
  """Checks if a GKE cluster exists.

  Args:
      project_id: The Google Cloud project ID.
      zone: The GCP zone where the cluster is located.
      cluster_name: The name of the GKE cluster.

  Returns:
      True if the cluster exists, False otherwise.
  """
  cmd = [
      "gcloud",
      "container",
      "clusters",
      "describe",
      cluster_name,
      f"--project={project_id}",
      f"--zone={zone}",
      "--format=value(name)",
  ]
  _, _, returncode = await run_command_async(cmd, check=False)
  return returncode == 0


async def get_node_pool_async(project_id, zone, cluster_name, node_pool_name):
  """Checks if a node pool exists in a GKE cluster.

  Args:
      project_id: The Google Cloud project ID.
      zone: The GCP zone where the cluster is located.
      cluster_name: The name of the GKE cluster.
      node_pool_name: The name of the node pool.

  Returns:
      True if the node pool exists, False otherwise.
  """
  cmd = [
      "gcloud",
      "container",
      "node-pools",
      "describe",
      node_pool_name,
      f"--project={project_id}",
      f"--zone={zone}",
      f"--cluster={cluster_name}",
      "--format=value(name)",
  ]
  _, _, returncode = await run_command_async(cmd, check=False)
  return returncode == 0


async def is_node_pool_healthy_async(
    project_id, zone, cluster_name, node_pool_name
):
  """Checks if a node pool's status is RUNNING.

  Args:
      project_id: The Google Cloud project ID.
      zone: The GCP zone where the cluster is located.
      cluster_name: The name of the GKE cluster.
      node_pool_name: The name of the node pool.

  Returns:
      True if the node pool status is 'RUNNING', False otherwise.
  """
  cmd = [
      "gcloud",
      "container",
      "node-pools",
      "describe",
      node_pool_name,
      f"--project={project_id}",
      f"--zone={zone}",
      f"--cluster={cluster_name}",
      "--format=value(status)",
  ]
  status, _, returncode = await run_command_async(cmd, check=False)
  return returncode == 0 and status == "RUNNING"


async def get_available_reservation(project_id, zone, machine_type):
  """Looks up an available reservation for the given zone and machine type.

  Filters reservations by zone, machine_type, status=READY, and available
  capacity (count > inUseCount), returning the first match. Supports both
  specificReservation (standard/GPU VMs) and aggregateReservation (TPU VMs).

  Args:
      project_id: The Google Cloud project ID.
      zone: The GCP zone for the node pool.
      machine_type: The machine type for the nodes in the pool.

  Returns:
      The name of the available reservation, or an empty string if none is
      found.
  """
  print(
      f"Looking up available reservations in zone '{zone}' for machine type"
      f" '{machine_type}'..."
  )
  cmd = [
      "gcloud",
      "compute",
      "reservations",
      "list",
      f"--project={project_id}",
      f"--filter=zone:({zone}) AND status=READY",
      "--format=json",
  ]
  stdout, _, returncode = await run_command_async(cmd, check=False)
  if returncode == 0 and stdout:
    try:
      reservations = json.loads(stdout)
      tpu_prefix = machine_type.split("-")[0]
      for res in reservations:
        if not res.get("name"):
          continue

        specific_res = res.get("specificReservation")
        if specific_res:
          res_mt = (specific_res.get("instanceProperties") or {}).get(
              "machineType", ""
          )
          if res_mt == machine_type or res_mt.endswith(f"/{machine_type}"):
            count = int(specific_res.get("count") or 0)
            in_use_count = int(specific_res.get("inUseCount") or 0)
            if count > in_use_count:
              reservation_name = res["name"]
              print(f"Found available reservation: {reservation_name}")
              return reservation_name

        agg_res = res.get("aggregateReservation")
        if agg_res:
          reserved_resources = agg_res.get("reservedResources") or []
          in_use_resources = agg_res.get("inUseResources") or []

          def _matches_tpu(resource):
            if not resource:
              return False
            acc_type = (resource.get("accelerator") or {}).get(
                "acceleratorType", ""
            )
            return acc_type == tpu_prefix or acc_type.endswith(f"/{tpu_prefix}")

          reserved_count = sum(
              int((r.get("accelerator") or {}).get("acceleratorCount") or 0)
              for r in reserved_resources
              if _matches_tpu(r)
          )
          in_use_count = sum(
              int((r.get("accelerator") or {}).get("acceleratorCount") or 0)
              for r in in_use_resources
              if _matches_tpu(r)
          )
          if reserved_count > in_use_count:
            reservation_name = res["name"]
            print(f"Found available reservation: {reservation_name}")
            return reservation_name
    except (json.JSONDecodeError, ValueError, TypeError, AttributeError) as e:
      print(
          f"Warning: Failed to parse reservations output: {e}", file=sys.stderr
      )

  print(
      f"No available reservation found for machine type '{machine_type}' in"
      f" zone '{zone}'."
  )
  return ""


async def create_node_pool_async(
    project_id,
    zone,
    cluster_name,
    node_pool_name,
    machine_type,
    reservation_name=None,
):
  """Creates a new node pool.

  Args:
      project_id: The Google Cloud project ID.
      zone: The GCP zone for the node pool.
      cluster_name: The name of the GKE cluster.
      node_pool_name: The name for the new node pool.
      machine_type: The machine type for the nodes in the pool.
      reservation_name: The specific reservation to use for the nodes.
  """
  cmd = [
      "gcloud",
      "container",
      "node-pools",
      "create",
      node_pool_name,
      f"--project={project_id}",
      f"--cluster={cluster_name}",
      f"--zone={zone}",
      f"--machine-type={machine_type}",
      "--num-nodes=1",
      "--scopes=https://www.googleapis.com/auth/cloud-platform",
  ]
  if reservation_name:
    cmd.extend([
        f"--reservation-affinity=specific",
        f"--reservation={reservation_name}",
    ])
  await run_command_async(cmd)


async def delete_node_pool_async(
    project_id, zone, cluster_name, node_pool_name
):
  """Deletes an existing node pool.

  Args:
      project_id: The Google Cloud project ID.
      zone: The GCP zone where the node pool is located.
      cluster_name: The name of the GKE cluster.
      node_pool_name: The name of the node pool to delete.
  """
  cmd = [
      "gcloud",
      "container",
      "node-pools",
      "delete",
      node_pool_name,
      f"--project={project_id}",
      f"--cluster={cluster_name}",
      f"--zone={zone}",
      "--quiet",
  ]
  await run_command_async(cmd, check=False)


async def create_network(project_id, network_name, subnet_name, region):
  """Creates a new network and subnet if they don't exist.

  Args:
      project_id: The Google Cloud project ID.
      network_name: The name for the new VPC network.
      subnet_name: The name for the new subnet.
      region: The GCP region for the subnet.
  """
  await run_command_async(
      [
          "gcloud",
          "compute",
          "networks",
          "create",
          network_name,
          f"--project={project_id}",
          "--subnet-mode=custom",
          f"--mtu={DEFAULT_MTU}",
      ],
      check=False,
  )
  await run_command_async(
      [
          "gcloud",
          "compute",
          "networks",
          "subnets",
          "create",
          subnet_name,
          f"--project={project_id}",
          f"--network={network_name}",
          "--range=10.0.0.0/24",
          f"--region={region}",
      ],
      check=False,
  )


async def cleanup(project_id, zone, cluster_name, network_name, subnet_name):
  """Cleans up the created GKE, network, and firewall resources.

  Args:
      project_id: The Google Cloud project ID.
      zone: The GCP zone where the resources are located.
      cluster_name: The name of the GKE cluster to delete.
      network_name: The name of the VPC network to delete.
      subnet_name: The name of the subnet to delete.
  """
  print("Cleaning up GKE and network resources...")
  # First, delete the cluster, which is the primary user of the firewall rules.
  await run_command_async(
      [
          "gcloud",
          "container",
          "clusters",
          "delete",
          cluster_name,
          f"--project={project_id}",
          f"--zone={zone}",
          "--quiet",
      ],
      check=False,
  )

  # Find and delete firewall rules associated with the network.
  print(f"Finding and deleting firewall rules for network '{network_name}'...")
  list_fw_cmd = [
      "gcloud",
      "compute",
      "firewall-rules",
      "list",
      f"--project={project_id}",
      f"--filter=network~/{network_name}$",
      "--format=value(name)",
  ]
  fw_rules_str, _, returncode = await run_command_async(
      list_fw_cmd, check=False
  )
  if returncode == 0 and fw_rules_str:
    fw_rules = fw_rules_str.splitlines()
    delete_tasks = []
    for rule in fw_rules:
      print(f"Deleting firewall rule: {rule}")
      delete_fw_cmd = [
          "gcloud",
          "compute",
          "firewall-rules",
          "delete",
          rule,
          f"--project={project_id}",
          "--quiet",
      ]
      delete_tasks.append(run_command_async(delete_fw_cmd, check=False))
    if delete_tasks:
      await asyncio.gather(*delete_tasks)

  # Now, delete the subnetwork and network.
  print(f"Deleting subnetwork '{subnet_name}'...")
  await run_command_async(
      [
          "gcloud",
          "compute",
          "networks",
          "subnets",
          "delete",
          subnet_name,
          f"--project={project_id}",
          f"--region={zone.rsplit('-', 1)[0]}",
          "--quiet",
      ],
      check=False,
  )

  print(f"Deleting network '{network_name}'...")
  await run_command_async(
      [
          "gcloud",
          "compute",
          "networks",
          "delete",
          network_name,
          f"--project={project_id}",
          "--quiet",
      ],
      check=False,
  )

  print("Cleanup complete.")


# GCSFuse Build and Deploy
async def clone_and_log_branch_info(branch, temp_dir):
  """Clones GCSFuse, checks out the correct commit, and logs the info."""
  print("Fetching GCSFuse source and commit info...")
  
  is_kokoro = "KOKORO_ARTIFACTS_DIR" in os.environ
  
  if is_kokoro:
    # Resolve the root directory of the GCSFuse repository cloned by Kokoro
    gcsfuse_dir = os.path.join(os.environ["KOKORO_ARTIFACTS_DIR"], "github", "gcsfuse")
    
    # Get the branch name
    branch_cmd = "git branch --format='%(refname:short)' | grep -v 'HEAD' | head -n 1"
    stdout, _, _ = await run_command_async(["bash", "-c", branch_cmd], cwd=gcsfuse_dir)
    actual_branch = stdout.strip()
  else:
    gcsfuse_dir = os.path.join(temp_dir, "gcsfuse")
    actual_branch = branch
    await run_command_async([
        "git", "clone", "-b", actual_branch, "https://github.com/GoogleCloudPlatform/gcsfuse.git", gcsfuse_dir
    ])

  initiator = os.environ.get("KOKORO_BUILD_INITIATOR", "")
  if initiator == "kokoro":
    # If run in Kokoro via scheduler, pick the latest commit before yesterday to ensure stability
    stdout, _, _ = await run_command_async([
        "git", "log", "--before=yesterday 23:59:59", "--max-count=1", "--pretty=%H"
    ], cwd=gcsfuse_dir)
  else:
    stdout, _, _ = await run_command_async([
        "git", "log", "-n", "1", "--pretty=%H"
    ], cwd=gcsfuse_dir)
  
  commit_id = stdout.strip()
  print(f"GCSFuse branch: '{actual_branch}', commit ID: {commit_id} (initiator: {initiator})")
  # Use -f so workspace changes (e.g. Kokoro chmod on build_file) do not block checkout.
  await run_command_async(["git", "checkout", "-f", commit_id], cwd=gcsfuse_dir)
  return actual_branch, commit_id, gcsfuse_dir

# GCSFuse Build and Deploy
async def build_gcsfuse_image(project_id, gcsfuse_dir, staging_version):
  """Builds the CSI driver image from the provided repository directory.

  Args:
      project_id: The Google Cloud project ID.
      gcsfuse_dir: The path to the GCSFuse repository.
      staging_version: The staging version for the image.
  """
  await run_command_async([
      "make", "build-csi", f"PROJECT={project_id}", f"STAGINGVERSION={staging_version}"
  ], cwd=gcsfuse_dir)
