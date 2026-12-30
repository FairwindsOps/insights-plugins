# Changelog

## 1.3.0
* AWS: optional `--awscosttype amortized` (or `CLOUD_COSTS_AWS_COST_TYPE=amortized`) reports RI/Savings Plan effective cost for covered usage instead of unblended cost, so discounted hours are not reported as $0. Default remains `unblended`.

## 1.2.1
* AWS database tag covers all AWS database product codes (RDS, Aurora, DynamoDB, ElastiCache, DocumentDB, Neptune, Keyspaces, MemoryDB, Timestream, DAX, QLDB), not only AmazonRDS. `--rdstagkey` and `--rdstagvalue` are now `--databasetagkey` and `--databasetagvalue`.

## 1.2.0
* AWS: optional `--rdstagkey`/`--rdstagvalue` and `--s3tagkey`/`--s3tagvalue` include AmazonRDS and AmazonS3 lines that carry their own cost-allocation tags, separate from the cluster tag.

## 1.1.12
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 1.1.11
* Bump Azure CLI base image to 2.92.0-azurelinux3.0 and `CLOUD_SDK_VERSION` to 592.0.0 (certifi GHSA-6q48-6c7w-9gw2).

## 1.1.10
* Bump Azure CLI base image to 2.89.0-azurelinux3.0 and `CLOUD_SDK_VERSION` to 584.0.0.
* Strip Cloud SDK/Azure `cryptography` from `python3.*` site-packages so the cleanup still works after the bundled interpreter moved to 3.14.

## 1.1.9
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 1.1.8
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 1.1.7
* AWS CUR (legacy + CUR 2.0): include `line_item_resource_id` in Athena SELECT/GROUP BY so Insights can join node billed cost to inventory `cloudResourceID`.
* GCP BigQuery: include `resource.name` as `resource_name` so Insights can join GCE instance costs to inventory node names.
* Azure: Cost Management output already includes `ResourceId` (FOCUS); Insights normalizes AKS VMSS paths to the scale-set name for the same join.

## 1.1.6
* Bump dependencies

## 1.1.5
* Bump dependencies

## 1.1.4
* Bump dependencies

## 1.1.3
* Bump dependencies

## 1.1.2
* Bump `CLOUD_SDK_VERSION` to 566.0.0 and remove unused `cryptography` documentation trees from the Cloud SDK Python layout.

## 1.1.1
* Bump dependencies

## 1.1.0
* AWS: support native **CUR 2.0** Athena tables via `--awscurversion cur2` (optional `--cur2tagcolumn`, `--tagmapkey`, env `CLOUD_COSTS_AWS_CUR_VERSION`). Legacy CUR behavior remains the default.

## 1.0.8
* Bump library CLOUD_SDK_VERSION to version 560.0.0

## 1.0.7
* Bump CLOUD_SDK_VERSION to 559.0.0

## 1.0.6
* Removed FOCUS format support for AWS and GCP. AWS and GCP now only support standard (native) output format. Azure continues to output FOCUS format only. Removed `--format` and `--focusview` options. Removed `gcp-FOCUS-query.sql` template.

## 1.0.5
* Fixing vulnerabilities

## 1.0.4
* Added aggregation to GPC FOCUS view

## 1.0.3
* Bump CLOUD_SDK_VERSION to 556.0.0

## 1.0.2
* Additional clause for filtering GCP Focus view

## 1.0.1
* Permissions bug fix

## 1.0.0
* Added Azure provider support via Cost Management API
* Added FOCUS (FinOps Open Cost and Usage Specification) format output for all providers
* New `--format focus` option to output standardized cost data
* New `--subscription` option for Azure subscription ID
* New `--focusview` option for GCP FOCUS view name
* Added Azure CLI to Docker image
* Added JSON schema files for Azure and FOCUS output formats
* Updated README with comprehensive documentation

## 0.5.2
* Bump CLOUD_SDK to 554.0.0

## 0.5.1
* Bumped all libs

## 0.5.0
* Added GPU for GCP cloud costs

## 0.4.0
* Added ProductGpu to aws cloud costs

## 0.3.18
* Build issue

## 0.3.17
* Fixing vulnerabilities

## 0.3.16
* fixing vulnerabilities

## 0.3.15
* updated image to python-alpine

## 0.3.14
* bumped alpine to 3.22

## 0.3.13
* added parameter project_id to bq

## 0.3.12
* allowing to input table name for GCP cloud costs

## 0.3.11
* bumped alpine to 3.21

## 0.3.10
* improved big query logs

## 0.3.9
* upgraded google cloud sdk

## 0.3.8
* upgraded google cloud sdk

## 0.3.7
* upgraded goreleaser to v2

## 0.3.6
* Bump google cloud sdk tp 491.0.0

## 0.3.5
* Bump alpine to 3.20

## 0.3.4
* refactoring docker file to remove vulnerabilities

## 0.3.3
* removed unused libs from google-cloud-sdk

## 0.3.2
* Removed anthoscli

## 0.3.1
* Replaced cloud costs image

## 0.3.0
* Bumped cloud cli version to 473.0.0

## 0.2.4
* GCP BigQuery labels bug fix

## 0.2.3
* GCP BigQuery aggregation bug fix

## 0.2.2
* Added aggregation to GCP BigQuery

## 0.2.1
* Reduced number of columns in BigQuery

## 0.2.0
* Added partition column to GCP big query

## 0.1.10
* Fixed AWS file name

## 0.1.9
* Tag prefix bug fix

## 0.1.8
* Added tag prefix

## 0.1.7
* Removing --quiet option

## 0.1.6
* Removing gcloud auth

## 0.1.5
* Error handling for provider parameter

## 0.1.4
* Installed awscli

## 0.1.3
* Fix cloud costs content

## 0.1.2
* Fix cloud costs file name

## 0.1.1
* Added cloud costs service account support

## 0.1.0
* Initial release supporting AWS and GCP
