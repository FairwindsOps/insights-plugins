# Changelog

## 0.0.24
* Bump alpine to 3.25.1

## 0.0.23
* Bump dependencies

## 0.0.22
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 0.0.21
* Bump dependencies

## 0.0.20
* Bump dependencies

## 0.0.19
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).

## 0.0.18
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 0.0.17
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 0.0.16
* Bump dependencies

## 0.0.15
* Bump dependencies

## 0.0.14
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Pin runtime image to Alpine 3.23.4 (addresses Alpine OpenSSL CVE-2026-28390 and musl CVE-2026-40200 where applicable).

## 0.0.13
* Harden Alpine-based Docker images: targeted upgrades for libcrypto3, libssl3, and zlib instead of full `apk upgrade` (narrower supply-chain exposure).

## 0.0.12
* Security: upgrade OS packages in image (e.g. zlib CVE-2026-22184)

## 0.0.11
* bumped alpine to 3.23

## 0.0.10
* bumped alpine to 3.22

## 0.0.9
* bumped alpine to 3.21

## 0.0.8
* upgraded goreleaser to v2

## 0.0.7
* Bump alpine to 3.20

## 0.0.6
* Bump alpine to 3.19

## 0.0.5
* update dependencies

## 0.0.4
* update alpine and x/net

## 0.0.3
* update dependencies

## 0.0.2
* update x/net and alpine

## 0.0.1
* Initial release
