# Changelog

## 2.18.16
* Bump indirect libraries dependencies

## 2.18.15
* Bump library k8s.io/api to v0.38.0
* Bump library k8s.io/apimachinery to v0.38.0
* Bump library k8s.io/client-go to v0.38.0
* Bump indirect libraries dependencies

## 2.18.14
* Bump alpine to 3.25.1

## 2.18.13
* Bump library k8s.io/api to v0.37.4
* Bump library k8s.io/apimachinery to v0.37.4
* Bump library k8s.io/client-go to v0.37.4
* Bump library k8s.io/utils to v0.0.0-20261209134722-0fdc4ec4e9cd
* Bump indirect libraries dependencies

## 2.18.12
* Bump dependencies

## 2.18.11
* Bump indirect libraries dependencies

## 2.18.10
* Bump library k8s.io/api to v0.37.3
* Bump library k8s.io/apimachinery to v0.37.3
* Bump library k8s.io/client-go to v0.37.3
* Bump indirect libraries dependencies

## 2.18.9
* Bump library github.com/fairwindsops/controller-utils to v0.4.1

## 2.18.8
* Add `LOG_LEVEL` environment variable to set the log level (`debug`, `info`, `warn`, `error`; default `info`)

## 2.18.7
* Bump library sigs.k8s.io/controller-runtime to v0.25.3
* Bump indirect libraries dependencies

## 2.18.6
* Bump dependencies

## 2.18.5
* Bump dependencies

## 2.18.4
* Bump indirect libraries dependencies

## 2.18.3
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 2.18.2
* Bump indirect libraries dependencies

## 2.18.1
* Bump indirect libraries dependencies

## 2.18.0
* Include CronJob suspend and schedule times, and Deployment or StatefulSet replica counts, on each controller

## 2.17.14
* Bump library k8s.io/api to v0.37.2
* Bump library k8s.io/apimachinery to v0.37.2
* Bump library k8s.io/client-go to v0.37.2
* Bump indirect libraries dependencies

## 2.17.13
* Bump library k8s.io/utils to v0.0.0-20261023123148-ca04ba58ecab

## 2.17.12
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 2.17.11
* Bump dependencies

## 2.17.10
* Bump indirect libraries dependencies

## 2.17.9
* Update Go module directive to 1.27.2
* Bump indirect libraries dependencies

## 2.17.8
* Bump library sigs.k8s.io/controller-runtime to v0.25.2
* Bump indirect libraries dependencies

## 2.17.7
* Bump library k8s.io/api to v0.37.1
* Bump library k8s.io/apimachinery to v0.37.1
* Bump library k8s.io/client-go to v0.37.1

## 2.17.6
* Bump dependencies

## 2.17.5
* Bump library sigs.k8s.io/controller-runtime to v0.25.1

## 2.17.4
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).

## 2.17.3
* Bump library github.com/sirupsen/logrus to v1.10.2
* Bump library github.com/stretchr/testify to v1.12.1
* Bump library k8s.io/api to v0.37.0
* Bump library k8s.io/apimachinery to v0.37.0
* Bump library k8s.io/client-go to v0.37.0
* Bump library sigs.k8s.io/controller-runtime to v0.25.0
* Bump indirect libraries dependencies

## 2.17.2
* Images inventory: skip empty ImageID with no warning when the container never started (Pending / not pulled). Still warn if it ran but `status.imageID` is empty.

## 2.17.1
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 2.17.0
* Add GatewayClass inventory, HTTPRoute extension references, and summaries for all `gateway.kgateway.dev/v1alpha1` resources (target refs/selectors, spec field names, ancestor conditions; no policy bodies or last-applied annotations).

## 2.16.5
* Bump dependencies

## 2.16.4
* Prefer GAR image refs in unit tests (pin semver; keep truncated-tag scenario for CRI preference)

## 2.16.3
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 2.16.2
* Bump library k8s.io/utils to v0.0.0-20260707023825-cf1189d6abe3

## 2.16.1
* Bump library k8s.io/api to v0.36.3
* Bump library k8s.io/apimachinery to v0.36.3
* Bump library k8s.io/client-go to v0.36.3
* Bump indirect libraries dependencies

## 2.16.0
* **Gateway API inventory:** optional top-level **`GatewayAPI`** object with **`Gateways[]`** and **`HTTPRoutes[]`**. Omitted when `gateway.networking.k8s.io` CRDs are not installed; when present, nested arrays are always emitted (including empty). Soft-fail (warn + empty nested arrays) when list is forbidden. Gateways include gatewayClassName, listeners (protocol/port/hostname/TLS), addresses, and conditions. HTTPRoutes include hostnames, parentRefs, and rules (path matches + backendRefs).

## 2.15.0
* **Karpenter inventory:** optional top-level **`Karpenter`** object with **`NodePools[]`**, **`NodeClaims[]`**, and **`EC2NodeClasses[]`** (AWS EC2NodeClass only). Omitted when `karpenter.sh` CRDs are not installed; when present, nested arrays are always emitted (including empty). Soft-fail (warn + empty nested arrays) when list is forbidden. EC2NodeClass includes role/instanceProfile, amiFamily, tags, and subnet/SG/AMI selector terms.

## 2.14.0
* **Controller node placement:** Controllers emit optional **`NodeNames[]`** — unique names of nodes where **Running** pods are scheduled (from live pods; empty `NodeName` skipped). Enables Inventory deep node topology (node → workload edges).

## 2.13.0
* **Controller volume claims:** Controllers emit optional **`VolumeClaims[]`** (`Name` = pod volume name, **`ClaimName`** = PVC name) collected from the pod template and from running pods (covers StatefulSet `volumeClaimTemplates` once materialized). Deduped by volume name + claim name. Enables Inventory PVC topology (controller → PVC edges).

## 2.12.0
* **Services inventory:** top-level **`Services[]`** with type, cluster IPs, selector, ports (including target/node ports), external name/IPs, and load-balancer status. Listed once cluster-wide (hard-fail like Ingresses); the same list feeds **`NamespaceCounts.ServiceCount`** (no second Service list).
* **PersistentVolumeClaims inventory:** top-level **`PersistentVolumeClaims[]`** with storage class, access modes, volume mode/name, request/capacity storage, and phase. Listed once cluster-wide (hard-fail like Ingresses).

## 2.11.0
* **Nodes inventory:** emit **`UID`**, **`Conditions`**, **`Taints`**, **`Unschedulable`**, **`Addresses`**, **`ProviderID`**, and nested **`NodeInfo`** (architecture, OS, runtime, kernel, kubelet version) alongside existing capacity and version fields. Top-level **`KubeletVersion`** is retained (also present under **`NodeInfo`**) for Insights compatibility. Top-level **`KubeProxyVersion`** is retained for compatibility but is typically empty (no longer reported by the node API on modern clusters).
* **Ingresses inventory:** emit **`IngressClassName`**, **`Rules`** (hosts/paths/backends), **`TLS`** (hosts and secret names only), **`DefaultBackend`**, and **`LoadBalancer`** status; prefer **`APIVersion`** from the object, else `networking.k8s.io/v1`. Ingresses are listed once cluster-wide.
* **NamespaceCounts:** top-level **`NamespaceCounts[]`** with per-namespace ResourceQuota, LimitRange, NetworkPolicy, Pod, Service, and Ingress counts. Pod counts reuse the shared cluster pod list used for node allocation; Service / ResourceQuota / LimitRange / NetworkPolicy lists soft-fail (warn + leave that counter at 0) so missing RBAC does not fail the report. Agent ClusterRoles should allow `list` on those resources for full counts.

## 2.10.6
* Bump dependencies

## 2.10.5
* **Images inventory:** include non-Running pods for **CronJob** and **Job** owners so short-lived batch workloads still populate repository after completion (empty ImageID still skipped). CronJob-owned Jobs are attributed to the **CronJob** (not the ephemeral Job). Standalone Jobs remain Job owners. Deployments and other long-running controllers stay Running-only. Rename **`ListRunningImages`** → **`ListImages`**. Prefer **pod spec image** over **status.image** for `Images[].Name` (some CRIs truncate dotted tags, e.g. `workloads:2.10` → `workloads:2`).

## 2.10.4
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 2.10.3
* Bump dependencies

## 2.10.2
* Bump library k8s.io/api to v0.36.2
* Bump library k8s.io/apimachinery to v0.36.2
* Bump library k8s.io/client-go to v0.36.2

## 2.10.1
* Bump dependencies

## 2.10.0
* **Cluster inventory:** top-level **`Images[]`** lists every running container image (regular, init, ephemeral) with workload owners. Runtime discovery via controller, orphan-pod, and active-job sweeps; entries without a normalized **`ID`** are skipped. Reuses the controller list from the main report pass; image discovery failures are logged and the rest of the report is still emitted.
* **Owner labels:** controller owners in **`Images[].Owners[]`** omit label/annotation maps (same data lives on **`Controllers[]`**). Orphan **`Pod`** and standalone **`Job`** owners include label maps for backends that cannot link to a controller row.

## 2.9.8
* Build with Go 1.26.3 (stdlib CVE-2026-42501, CVE-2026-39825, CVE-2026-39826, CVE-2026-39823) via module `go` version and `GOTOOLCHAIN=go1.26.3` in release builds.

## 2.9.7
* Bump library k8s.io/api to v0.36.1
* Bump library k8s.io/apimachinery to v0.36.1
* Bump library k8s.io/client-go to v0.36.1
* Bump library sigs.k8s.io/controller-runtime to v0.24.1
* Bump indirect libraries dependencies

## 2.9.6
* Bump library k8s.io/api to v0.36.0
* Bump library k8s.io/apimachinery to v0.36.0
* Bump library k8s.io/client-go to v0.36.0
* Bump indirect libraries dependencies

## 2.9.5
* Bump library k8s.io/api to v0.35.4
* Bump library k8s.io/client-go to v0.35.4

## 2.9.4

* **Spec applied stats:** **`SpecAppliedConvergedCount`** and **`SpecAppliedSkewPods`** compare each Running+Ready pod’s applied **`status.containerStatuses[].resources`** to the **top controller pod template** for that container (not the pod’s own spec). Pods resized in place while the template is unchanged are skew; **`results.schema`** descriptions updated.

## 2.9.3

* **Spec applied stats:** converged vs skew now compares **GPU-class extended resources** (e.g. `nvidia.com/gpu`, `amd.com/gpu`, same family as the prometheus plugin’s GPU request metrics) in addition to CPU and memory. **`SpecAppliedConvergedCount`** may decrease for workloads where spec and status matched on CPU/memory but differed on GPU.
* **GPU-class resources:** optional **`Resource.GPURequests`** / **`Resource.GPULimits`** (template spec maps; keys vary by accelerator resource name) and **`Applied.ExtendedRequests`** / **`Applied.ExtendedLimits`** (applied status on skew rows). **`ResourcesInfo`** remains **CPU/memory only**. **`results.schema`** updated accordingly.

## 2.9.2
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Pin runtime image to Alpine 3.23.4 (addresses Alpine OpenSSL CVE-2026-28390 and musl CVE-2026-40200 where applicable).

## 2.9.1
* Bump library k8s.io/apimachinery to v0.35.4

## 2.9.0
* Workloads report: per container, emit **`SpecAppliedConvergedCount`** and **`SpecAppliedSkewPods`** by comparing each Running+Ready pod’s container spec to **`status.containerStatuses[].resources`** (CPU/memory); skew entries include applied values for divergent pods only.

## 2.8.11
* Bump library k8s.io/api to version v0.35.3
* Bump library k8s.io/apimachinery to version v0.35.3
* Bump library k8s.io/client-go to version v0.35.3
* Bump indirect library dependencies

## 2.8.10
* Harden Alpine-based Docker images: targeted upgrades for libcrypto3, libssl3, and zlib instead of full `apk upgrade` (narrower supply-chain exposure).

## 2.8.9
* Bump indirect library dependencies

## 2.8.8
* Bump library dependencies
* Bump indirect library dependencies

## 2.8.6
* Bumped to Go 1.26
* Bump library dependencies
* Bump indirect library dependencies

## 2.8.5
* Bump library k8s.io/api, k8s.io/apimachinery, k8s.io/client-go to v0.35.1
* Bump library golang.org/x/net to v0.50.0
* Bump library golang.org/x/term to v0.40.0
* Bump library golang.org/x/text to v0.34.0
* Bump indirect library dependencies

## 2.8.4
* Bump library golang.org/x/oauth2 to v0.35.0
* Bump library golang.org/x/sys to v0.41.0
* Bump library sigs.k8s.io/structured-merge-diff/v6 to v6.3.2
* Bump indirect library dependencies

## 2.8.3
* Bump library dependencies
* Bump indirect library dependencies

## 2.8.2
* Bump indirect library dependencies

## 2.8.1
* Bumped all libs

## 2.8.0
* Add support to GPU metrics

## 2.7.2
* Bump indirect library dependencies

## 2.7.1
* Bump library dependencies

## 2.7.0
* Bump k8s api libraries to 0.35.0

## 2.6.26
* Bump library dependencies

## 2.6.25
* Bump library dependencies

## 2.6.24
* Bumped to go 1.25.5

## 2.6.23
* Bumped go for fixing vulnerabilities

## 2.6.22
* Bumped libs

## 2.6.21
* Bumped libs version

## 2.6.20
* Bumped go to 1.24.6 for fixing vulnerability

## 2.6.19
* Fixing vulnerabilities

## 2.6.18
* Update libraries

## 2.6.17
* bumped alpine to 3.22

## 2.6.16
* Added output temp file

## 2.6.15
* Bumped libs version

## 2.6.14
* Fixing vulnerabilities

## 2.6.13
* bumped alpine to 3.21

## 2.6.12
* bumped libs

## 2.6.11
* upgraded go to 1.22.7

## 2.6.10
* upgraded goreleaser to v2

## 2.6.9
* add support for go workspace

## 2.6.8
* Bump alpine to 3.20

## 2.6.7
* update dependencies

## 2.6.6
* update dependencies

## 2.6.5
* update dependencies

## 2.6.4
* update dependencies

## 2.6.3
* Bump alpine to 3.19

## 2.6.2
* update dependencies

## 2.6.1
* Update to go 1.21

## 2.6.0
* migrate from go-funk to lo

## 2.5.0
* add `PodLabels` and `PodAnnotations` to report output

## 2.4.10
* exposing workloads package version

## 2.4.9
* refactoring to make workloads a package

## 2.4.8
* workloads request set to limits if requests is not set

## 2.4.7
* update dependencies

## 2.4.6
* updated workload schema

## 2.4.5
* update alpine and x/net

## 2.4.4
* update dependencies

## 2.4.3
* update alpine and go modules

## 2.4.2
* update go modules

## 2.4.1
* update x/net and alpine

## 2.4.0
* Added ingresses support to workload report

## 2.3.4
* Update x/text to remove CVE

## 2.3.3
* update controller-utils to 0.3.0

## 2.3.2
* Fix for top-level controllers with no pod info

## 2.3.1
* Update to go 1.19

## 2.3.0
* Build docker images for linux/arm64, and update to Go 1.19.1

## 2.2.15
* upgrade plugins on build

## 2.2.14
* Update dependencies

## 2.2.13
* update to go 1.18 and update packages

## 2.2.12
* Update alpine to remove CVE

## 2.2.11
* Bump alpine to 3.16

## 2.2.10
* update versions

## 2.2.9
* update versions

## 2.2.8
* Update vulnerable packages

## 2.2.7
* Update alpine to remove CVE

## 2.2.6
* Add boolean `IsControlPlaneNode` to determine control-plane node vs worker node
## 2.2.5
* Fix go.mod `module`, and `import`s, to use plugins sub-directory.

## 2.2.4
* Update dependencies
## 2.2.3
* Update Go modules

## 2.2.2
* Bump alpine to 3.15

## 2.2.1
* Bump go modules

## 2.2.0
* Start using controller-utils to get all top workloads.

## 2.1.7
* rebuild to fix CVEs in alpine:3.14

## 2.1.6
* Update schema

## 2.1.5
* Bump dependencies and rebuild

## 2.1.4
* rebuild to fix CVEs in alpine:3.14

## 2.1.3
* rebuilt to fix CVEs in alpine 3.14

## 2.1.2
* update Go modules

## 2.1.1
* Update Go and modules

## 2.1.0
* update go dependencies

## 2.0.6
* Bump Alpine to 3.14

## 2.0.5
* Update alpine image

## 2.0.4
* Fixed a bug in the results schema

## 2.0.3

* Fixed a bug in the results schema

## 2.0.1

* Fixed a bug in the PodCount for Jobs with a nil start time or completed time.

## 2.0.0

* Set PodCount metric in the report instead of calculating on the backend.

## 1.3.0

* Updating to the new version of the kubernetes API

## 1.2.2

* Initial release
