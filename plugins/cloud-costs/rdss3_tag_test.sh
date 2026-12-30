#!/bin/bash
# Builds the Athena WHERE clause with a fake aws CLI. Fails if RDS/S3 are not limited to their own tag.
set -euo pipefail
root=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cat > "$tmp/aws" << 'EOF'
#!/bin/bash
if [[ "$1" == "athena" && "$2" == "start-query-execution" ]]; then
  prev=""
  for a in "$@"; do
    if [[ "$prev" == "--query-string" ]]; then
      printf '%s' "$a" > "${FAKE_AWS_QUERY:?}"
    fi
    prev="$a"
  done
  echo '{"QueryExecutionId":"abc"}'
  exit 0
fi
if [[ "$1" == "athena" && "$2" == "get-query-execution" ]]; then
  echo SUCCEEDED
  exit 0
fi
if [[ "$1" == "athena" && "$2" == "get-query-results" ]]; then
  echo '{}'
  exit 0
fi
echo "unexpected: $*" >&2
exit 1
EOF
chmod +x "$tmp/aws"

export PATH="$tmp:$PATH"
export FAKE_AWS_QUERY="$tmp/query.sql"
export OUTPUT_DIR="$tmp/out"
mkdir -p "$OUTPUT_DIR"

"$root/cloud-costs.sh" \
  --provider aws \
  --tagprefix resource_tags_user_ \
  --tagkey kubernetes_cluster \
  --tagvalue production-eks \
  --databasetagkey cost_area \
  --databasetagvalue production \
  --s3tagkey cost_reason \
  --s3tagvalue infrastructure \
  --database athena_cur_database \
  --table fairwinds_insights_cur_report \
  --catalog AwsDataCatalog \
  --workgroup primary \
  --days 1 >/dev/null 2>&1

query=$(cat "$FAKE_AWS_QUERY")
grep -q "resource_tags_user_kubernetes_cluster='production-eks'" <<<"$query"
grep -q "line_item_product_code IN ('AmazonRDS', 'AmazonDynamoDB', 'AmazonElastiCache', 'AmazonMemoryDB', 'AmazonDocDB', 'AmazonNeptune', 'AmazonMCS', 'AmazonKeyspaces', 'AmazonTimestream', 'AmazonDAX', 'AmazonQLDB') AND resource_tags_user_cost_area='production'" <<<"$query"
grep -q "line_item_product_code = 'AmazonS3' AND resource_tags_user_cost_reason='infrastructure'" <<<"$query"

# Default cost basis is unblended; amortized swaps in RI/Savings Plan effective cost.
grep -q "sum(line_item_unblended_cost) AS cost" <<<"$query"
if grep -q "SavingsPlanCoveredUsage" <<<"$query"; then
  echo "expected unblended cost by default" >&2
  exit 1
fi

"$root/cloud-costs.sh" \
  --provider aws \
  --tagprefix resource_tags_user_ \
  --tagkey kubernetes_cluster \
  --tagvalue production-eks \
  --awscosttype amortized \
  --database athena_cur_database \
  --table fairwinds_insights_cur_report \
  --catalog AwsDataCatalog \
  --workgroup primary \
  --days 1 >/dev/null 2>&1

query=$(cat "$FAKE_AWS_QUERY")
grep -q "WHEN 'DiscountedUsage' THEN reservation_effective_cost WHEN 'SavingsPlanCoveredUsage' THEN savings_plan_savings_plan_effective_cost" <<<"$query"

if "$root/cloud-costs.sh" --provider aws --tagprefix resource_tags_user_ --tagkey kubernetes_cluster --tagvalue production-eks --awscosttype bogus --database athena_cur_database --table fairwinds_insights_cur_report --catalog AwsDataCatalog --workgroup primary --days 1 >/dev/null 2>&1; then
  echo "expected failure for invalid --awscosttype" >&2
  exit 1
fi

if "$root/cloud-costs.sh" --provider aws --tagprefix resource_tags_user_ --tagkey kubernetes_cluster --tagvalue production-eks --databasetagkey cost_area --database athena_cur_database --table fairwinds_insights_cur_report --catalog AwsDataCatalog --workgroup primary --days 1 >/dev/null 2>&1; then
  echo "expected failure when --databasetagvalue is missing" >&2
  exit 1
fi

echo "ok"
