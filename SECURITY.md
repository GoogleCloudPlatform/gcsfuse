# Security Policy

## Reporting a Vulnerability

To report a security issue, please use [g.co/vulnz](https://g.co/vulnz). We use
g.co/vulnz for our intake, and do coordination and disclosure here on GitHub
(including using
[GitHub Security Advisory](https://github.com/GoogleCloudPlatform/gcsfuse/security/advisories)).
The Google Security Team will respond within 5 working days of your report on
g.co/vulnz.

Please **do not** report security vulnerabilities through public GitHub issues,
discussions, or pull requests.

When reporting, please include as much of the following as you can:

*   A description of the issue and its potential impact.
*   The affected Cloud Storage FUSE version(s) and how Cloud Storage FUSE is
    deployed (for example, standalone install or the GKE Cloud Storage FUSE CSI
    driver).
*   Steps to reproduce the issue, or a proof of concept.
*   Any known mitigations or workarounds.

## Supported Versions

Security fixes are provided for the following versions:

| Version                                                 | Supported |
| ------------------------------------------------------- | --------- |
| Latest minor release                                    | Yes       |
| Minor releases used by currently supported GKE versions | Yes       |
| All other releases                                      | No        |

*   **Standalone users** (installing from
    [GitHub Releases](https://github.com/GoogleCloudPlatform/gcsfuse/releases/latest),
    `apt`, or `yum`): security fixes are released in the latest minor version.
    Please upgrade to the latest release to receive them.
*   **GKE users** (Cloud Storage FUSE CSI driver): the minor release streams used
    by GKE versions that are still within
    [GKE's support window](https://docs.cloud.google.com/kubernetes-engine/docs/release-notes#current_versions)
    (up to two years) receive backported security fixes, which are delivered
    through GKE patch releases.

## Disclosure Policy

We follow a coordinated disclosure process. Reported vulnerabilities are
triaged and fixed privately. Once a fix is available in the supported versions,
we publish a
[GitHub Security Advisory](https://github.com/GoogleCloudPlatform/gcsfuse/security/advisories)
describing the issue, the affected and fixed versions, and any recommended
mitigations.
