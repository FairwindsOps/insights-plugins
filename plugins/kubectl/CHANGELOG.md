# Changelog

## 0.21.18
* Bump alpine to 3.25.1 and kubectlVersion to v1.38.0

## 0.21.17
* Bump dependencies

## 0.21.16
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 0.21.15
* Bump dependencies

## 0.21.14
* Bump dependencies

## 0.21.13
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).
* Bump bundled kubectl to v1.37.0.

## 0.21.12
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 0.21.11
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 0.21.10
* Bump dependencies

## 0.21.9
* Bump dependencies

## 0.21.8
* Bump bundled `kubectl` to v1.35.4 (addresses stdlib and `moby/spdystream` findings in the client binary).

## 0.21.7
* Improving renovate

## 0.21.6
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Pin runtime image to Alpine 3.23.4 (addresses Alpine OpenSSL CVE-2026-28390 and musl CVE-2026-40200 where applicable).

## 0.21.5
* Bump library kubectlVersion to version 1.35.3

## 0.21.4
* Harden Alpine-based Docker images: targeted upgrades for libcrypto3, libssl3, and zlib instead of full `apk upgrade` (narrower supply-chain exposure).

## 0.21.3
* Fixing vulnerabilities

## 0.21.2
* Bump kubectlVersion to v1.35.2

## 0.21.1
* Bump kubectlVersion to v1.35.1

## 0.21.0
* Bump k8s api libraries to 0.35.0

## 0.20.14
* Bump library dependencies

## 0.20.13
* Bumped kubectlVersion to v1.34.3

## 0.20.12
* Updated alpine to 3.23

## 0.20.11
* Bumped go to 1.24.6 for fixing vulnerability

## 0.20.10
* Fixing vulnerabilities

## 0.20.9
* bumped alpine to 3.22

## 0.20.8
* bumped alpine to 3.21

## 0.20.7
* bumped kubectl version

## 0.20.6
* upgraded goreleaser to v2

## 0.20.5
* Bump alpine to 3.20

## 0.20.4
* Bump alpine to 3.19

## 0.20.3
* update alpine and x/net

## 0.20.2
* update dependencies

## 0.20.1
* update x/net and alpine

## 0.20.0
* Build docker images for linux/arm64, and update to Go 1.19.1

## 0.19.20
* upgrade plugins on build

## 0.19.19
* Update dependencies

## 0.19.18
* Update alpine to remove CVE

## 0.19.17
* Bump alpine to 3.16

## 0.19.16
* update versions

## 0.19.15
* Update vulnerable packages

## 0.19.14
* Update alpine to remove CVE

## 0.19.13
* Update dependencies
## 0.19.12
* Bump alpine to 3.15
## 0.19.11
* rebuild to fix CVEs in alpine:3.14

## 0.19.10
* rebuild to fix CVEs in alpine:3.14

## 0.19.9
* rebuilt to fix CVEs in alpine 3.14

## 0.19.8
* Bump Alpine to 3.14

## 0.19.7
* Update alpine image

## 0.19.6

* Update to Kubectl 0.19.6

## 0.19.2

* Fix CVE in curl
