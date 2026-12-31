# Changelog

## 0.6.53
* Bump indirect libraries dependencies

## 0.6.52
* Bump indirect libraries dependencies

## 0.6.51
* Bump kubectlVersion to v1.38.0

## 0.6.50
* Bump indirect libraries dependencies

## 0.6.49
* Bump dependencies

## 0.6.48
* Bump library github.com/aquasecurity/kube-bench to v0.17.0
* Bump indirect libraries dependencies

## 0.6.47
* Bump dependencies

## 0.6.46
* Bump indirect libraries dependencies

## 0.6.45
* Bump indirect libraries dependencies

## 0.6.44
* Bump indirect libraries dependencies

## 0.6.43
* Add `LOG_LEVEL` environment variable to set the log level (`debug`, `info`, `warn`, `error`; default `info`)

## 0.6.42
* Bump indirect libraries dependencies

## 0.6.41
* Bump dependencies

## 0.6.40
* Bump indirect libraries dependencies

## 0.6.39
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 0.6.38
* Bump indirect libraries dependencies

## 0.6.37
* Bump indirect libraries dependencies

## 0.6.36
* Bump indirect libraries dependencies

## 0.6.35
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 0.6.34
* Bump indirect libraries dependencies

## 0.6.33
* Update Go module directive to 1.27.2

## 0.6.32
* Bump indirect libraries dependencies

## 0.6.31
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).
* Bump bundled kubectl to v1.37.0.
* Upgrade jq to 1.8.2-r0 (CVE-2026-32316, CVE-2026-40164).

## 0.6.30
* Bump library github.com/aquasecurity/kube-bench to v0.16.0
* Bump library github.com/sirupsen/logrus to v1.10.2
* Bump indirect libraries dependencies

## 0.6.29
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 0.6.28
* Bump dependencies

## 0.6.27
* Bump dependencies

## 0.6.26
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 0.6.25
* Bump dependencies

## 0.6.24
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 0.6.23
* Bump dependencies

## 0.6.22
* Build with Go 1.26.3 (stdlib CVE-2026-42501, CVE-2026-39825, CVE-2026-39826, CVE-2026-39823) via module `go` version and `GOTOOLCHAIN=go1.26.3` in release builds.

## 0.6.21
* Bump library github.com/aquasecurity/kube-bench to v0.15.6

## 0.6.20
* Bump library github.com/aquasecurity/kube-bench to v0.15.5

## 0.6.19
* Bump dependencies

## 0.6.18
* Bump library github.com/aquasecurity/kube-bench to v0.15.4

## 0.6.17
* Bump dependencies

## 0.6.16
* Bump library github.com/aquasecurity/kube-bench to v0.15.2

## 0.6.15
* Fixing kubectl URL

## 0.6.14
* Bump library github.com/aquasecurity/kube-bench to v0.15.1

## 0.6.13
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Harden packages on the upstream `aquasec/kube-bench` base image: targeted `apk` upgrades for libcrypto3, libssl3, and zlib.

## 0.6.12
* Bump library kubectlVersion to version 1.35.3
* Bump indirect library dependencies

## 0.6.11
* Harden Alpine-based Docker images: targeted upgrades for libcrypto3, libssl3, and zlib instead of full `apk upgrade` (narrower supply-chain exposure).

## 0.6.10
* Bump indirect library dependencies

## 0.6.9
* Bump library dependencies
* Bump indirect library dependencies

## 0.6.8
* Bump kubectlVersion to v1.35.2

## 0.6.7
* Bumped to Go 1.26
* Bump library dependencies
* Bump indirect library dependencies

## 0.6.6
* Bump kubectlVersion to v1.35.1
* Bump library k8s.io/client-go to v0.35.1
* Bump library golang.org/x/text to v0.34.0
* Bump indirect library dependencies

## 0.6.5
* Bump library golang.org/x/sys to v0.41.0
* Bump indirect library dependencies

## 0.6.4
* Bump indirect library dependencies

## 0.6.3
* Bumped all libs

## 0.6.2
* Bump indirect library dependencies

## 0.6.1
* updated kubve-bench to 0.14.1

## 0.6.0
* Bump k8s api libraries to 0.35.0

## 0.5.25
* Bump library dependencies

## 0.5.24
* Bump library dependencies

## 0.5.23
* Bumped kubectlVersion to v1.34.3

## 0.5.22
* Updated kubectlVersion to 1.34.2

## 0.5.21
* Bumped to go 1.25.5

## 0.5.20
* Fix vulnerbility

## 0.5.19
* Bumped go for fixing vulnerabilities

## 0.5.18
* Bumped libs

## 0.5.17
* Bumped libs version

## 0.5.16
* Bumped kube-bench to 0.12.0

## 0.5.15
* Bumped kube-bench

## 0.5.14
* Bumped go to 1.24.6 for fixing vulnerability

## 0.5.13
* Fixing vulnerabilities

## 0.5.12
* Fixing vulnerabilities

## 0.5.11
* Update libraries

## 0.5.10
* Bumped kube-brench

## 0.5.9
* Bumped kube-brench

## 0.5.8
* Added output temp file

## 0.5.7
* Bumped docker image

## 0.5.6
* Bumped libs version

## 0.5.5
* Fixing vulnerabilities

## 0.5.4
* bumped libs

## 0.5.3
- bumped kube-bench to v0.9.1

## 0.5.2
- bumped kube-bench to v0.9.0

## 0.5.1
* upgraded goreleaser to v2

## 0.5.0
* bumped kube-bench to 0.8.0

## 0.4.16
* add support for go workspace

## 0.4.15
* update dependencies

## 0.4.14
* update dependencies

## 0.4.13
* update dependencies

## 0.4.12
* update dependencies

## 0.4.11
* Update to go 1.21

## 0.4.10
* update dependencies

## 0.4.9
* update dependencies

## 0.4.8
* update alpine and x/net

## 0.4.7
* update dependencies

## 0.4.6
* update alpine and go modules

## 0.4.5
* update go modules

## 0.4.4
* update x/net and alpine

## 0.4.3
* Update kube-bench to 0.6.10

## 0.4.2
* Update x/text to remove CVE

## 0.4.1
* Update to go 1.19

## 0.4.0
* Build docker images for linux/arm64, and update to Go 1.19.1

## 0.3.17
* Update dependencies

## 0.3.16
* update packages

## 0.3.15
* update to go 1.18 and update packages

## 0.3.14
* Update alpine to remove CVE

## 0.3.13
* update versions

## 0.3.12
* update versions

## 0.3.11
* Update kube-bench to 0.6.7

## 0.3.10
* Fix go.mod `module`, and `import`s, to use plugins sub-directory.

## 0.3.9
* update base image

## 0.3.8
* Update dependencies
## 0.3.7
* Bump go modules

## 0.3.6
* rebuild to fix CVEs in alpine:3.14

## 0.3.5
* Bump dependencies and rebuild

## 0.3.4
* rebuild to fix CVEs in alpine:3.14

## 0.3.3
* rebuilt to fix CVEs in alpine 3.14

## 0.3.2
* Update kube-bench to 0.6.4

## 0.3.1
* Update Go and modules

## 0.3.0
* update go dependencies

## 0.2.1
* Update kube-bench to 0.6.3

## 0.2.0
* Update kube-bench to 0.6.2

## 0.1.3
* Reverted update to kube-bench version

## 0.1.2
* Reverted update to kube-bench version

## 0.1.1
* Reverted update to kube-bench version

## 0.1.0
* Initial release
