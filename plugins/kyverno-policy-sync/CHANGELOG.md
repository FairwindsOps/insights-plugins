# Changelog

## 0.2.58
* Bump indirect libraries dependencies

## 0.2.57
* Bump library k8s.io/apimachinery to v0.38.0
* Bump library k8s.io/client-go to v0.38.0
* Bump indirect libraries dependencies

## 0.2.56
* Bump alpine to 3.25.1 and kubectlVersion to v1.38.0

## 0.2.55
* Bump library k8s.io/apimachinery to v0.37.4
* Bump library k8s.io/client-go to v0.37.4
* Bump indirect libraries dependencies

## 0.2.54
* Bump dependencies

## 0.2.53
* Bump indirect libraries dependencies

## 0.2.52
* Bump indirect libraries dependencies

## 0.2.51
* Bump library k8s.io/apimachinery to v0.37.3
* Bump library k8s.io/client-go to v0.37.3
* Bump indirect libraries dependencies

## 0.2.50
* Bump indirect libraries dependencies

## 0.2.49
* Bump dependencies

## 0.2.48
* Bump dependencies

## 0.2.47
* Bump indirect libraries dependencies

## 0.2.46
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 0.2.45
* Bump indirect libraries dependencies

## 0.2.44
* Bump library k8s.io/apimachinery to v0.37.2
* Bump library k8s.io/client-go to v0.37.2
* Bump indirect libraries dependencies

## 0.2.43
* Bump indirect libraries dependencies

## 0.2.42
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 0.2.41
* Bump dependencies

## 0.2.40
* Bump indirect libraries dependencies

## 0.2.39
* Bump indirect libraries dependencies

## 0.2.38
* Update Go module directive to 1.27.2

## 0.2.37
* Bump indirect libraries dependencies

## 0.2.36
* Bump library k8s.io/apimachinery to v0.37.1
* Bump library k8s.io/client-go to v0.37.1
* Bump indirect libraries dependencies

## 0.2.35
* Bump dependencies

## 0.2.34
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).
* Bump bundled kubectl to v1.37.0.

## 0.2.33
* Bump library github.com/imroc/req/v3 to v3.61.0
* Bump library github.com/stretchr/testify to v1.12.1
* Bump library k8s.io/apimachinery to v0.37.0
* Bump library k8s.io/client-go to v0.37.0
* Bump indirect libraries dependencies

## 0.2.32
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 0.2.31
* Bump dependencies

## 0.2.30
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 0.2.29
* Bump library k8s.io/apimachinery to v0.36.3
* Bump library k8s.io/client-go to v0.36.3
* Bump indirect libraries dependencies

## 0.2.28
* Bump dependencies

## 0.2.27
* Bump library github.com/imroc/req/v3 to v3.59.0
* Bump indirect libraries dependencies

## 0.2.26
* Bump library github.com/imroc/req/v3 to v3.58.0

## 0.2.25
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 0.2.24
* Bump dependencies

## 0.2.23
* Bump library k8s.io/apimachinery to v0.36.2
* Bump library k8s.io/client-go to v0.36.2
* Bump indirect libraries dependencies

## 0.2.22
* Bump dependencies

## 0.2.21
* Build with Go 1.26.3 (stdlib CVE-2026-42501, CVE-2026-39825, CVE-2026-39826, CVE-2026-39823) via module `go` version and `GOTOOLCHAIN=go1.26.3` in release builds.

## 0.2.20
* Bump library k8s.io/apimachinery to v0.36.1
* Bump library k8s.io/client-go to v0.36.1
* Bump indirect libraries dependencies

## 0.2.19
* Bump bundled `kubectl` to v1.35.4 (addresses stdlib and `moby/spdystream` findings in the client binary).

## 0.2.18
* Improving renovate

## 0.2.17
* Bump library k8s.io/apimachinery to v0.36.0
* Bump library k8s.io/client-go to v0.36.0
* Bump indirect libraries dependencies

## 0.2.16
* Bump library k8s.io/client-go to v0.35.4
* Bump indirect libraries dependencies

## 0.2.15
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Pin runtime image to Alpine 3.23.4 (addresses Alpine OpenSSL CVE-2026-28390 and musl CVE-2026-40200 where applicable).

## 0.2.14
* Bump library k8s.io/apimachinery to v0.35.4

## 0.2.13
* Bump library k8s.io/apimachinery to version v0.35.3
* Bump library k8s.io/client-go to version v0.35.3
* Bump library kubectlVersion to version 1.35.3
* Bump indirect library dependencies

## 0.2.12
* Harden Alpine-based Docker images: targeted upgrades for libcrypto3, libssl3, and zlib instead of full `apk upgrade` (narrower supply-chain exposure).

## 0.2.11
* Bump indirect library dependencies

## 0.2.10
* Bump library dependencies
* Bump indirect library dependencies

## 0.2.9
* Bump kubectlVersion to v1.35.2

## 0.2.8
* Bumped to Go 1.26
* Bump library dependencies
* Bump indirect library dependencies

## 0.2.7
* Bump kubectlVersion to v1.35.1
* Bump library k8s.io/api, k8s.io/apimachinery, k8s.io/client-go to v0.35.1
* Bump library golang.org/x/crypto to v0.48.0
* Bump library golang.org/x/net to v0.50.0
* Bump library golang.org/x/term to v0.40.0
* Bump library golang.org/x/text to v0.34.0
* Bump indirect library dependencies

## 0.2.6
* Bump library github.com/klauspost/compress to v1.18.4
* Bump library golang.org/x/oauth2 to v0.35.0
* Bump library golang.org/x/sys to v0.41.0
* Bump library sigs.k8s.io/structured-merge-diff/v6 to v6.3.2
* Bump indirect library dependencies

## 0.2.5
* Bump library dependencies
* Bump indirect library dependencies

## 0.2.4
* Bump indirect library dependencies
* Fix Dockerfile kubectl version variable syntax

## 0.2.3
* Bump indirect library dependencies

## 0.2.2
* Bump library github.com/imroc/req/v3 to v3.57.0

## 0.2.1
* add `action` field to policy sync results
* refactor to use `dry-run` implementations instead of flow control
* remove the necessity of a tmp folder/file to apply policies

## 0.2.0
* Bump k8s api libraries to 0.35.0

## 0.1.20
* Bump library dependencies

## 0.1.19
* Bump library dependencies

## 0.1.18
* Refactor sync lock mechanism to use k8s lease locks

## 0.1.17
* Bumped kubectlVersion to v1.34.3

## 0.1.16
* Fixed log message

## 0.1.15
* Fixed mixing errors from other policy applies

## 0.1.14
* Improve reliability of parsePoliciesFromYAML function
* Fix typo in deriveKindFromResourceName function

## 0.1.13
* Bumped kubectl

## 0.1.12
* Bumped to go 1.25.5

## 0.1.11
* fixed some kyverno groups

## 0.1.10
* added new kyverno CRDs

## 0.1.9
* added new kyverno CRDs

## 0.1.8
* Update policy apply status

## 0.1.7
* Fix vulnerbility

## 0.1.6
* Fix policy sync bug

## 0.1.5
* Code cleanup

## 0.1.4
* Bumped go for fixing vulnerabilities

## 0.1.3
* Bumped libs version

## 0.1.2
* Fixing vulnerability

## 0.1.1
* Bug fixes

## 0.1.0
* Initial release
