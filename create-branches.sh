#!/usr/bin/env bash
set -euo pipefail

# Optional: Override MONTH via argument or environment variable (e.g., MONTH=july ./create-patch-branches.sh)
# Default is current month abbreviation in lowercase (e.g., jan, feb, mar, jul)
MONTH="${1:-${MONTH:-$(date +%b | tr '[:upper:]' '[:lower:]')}}"

# Base branches to iterate over
BASE_BRANCHES=(
  "dev-v2.14"
  "dev-v2.15"
  "dev-v2.16"
  "dev-v2.17"
)

# Platforms to append
PLATFORMS=("k3s" "rke2")

echo "Creating patch branches for month: ${MONTH}"
echo "----------------------------------------"

for base in "${BASE_BRANCHES[@]}"; do
  # Verify base branch exists locally or remotely
  if ! git rev-parse --verify --quiet "$base" > /dev/null; then
    echo "⚠️ Base branch '$base' not found. Skipping..."
    continue
  fi

  for platform in "${PLATFORMS[@]}"; do
    new_branch="${base}-${platform}-${MONTH}-patch"

    # Check if target branch already exists
    if git rev-parse --verify --quiet "$new_branch" > /dev/null; then
      echo "⏭️ Branch '$new_branch' already exists. Skipping."
    else
      # Create new branch starting from base branch
      git branch "$new_branch" "$base"
      echo "✅ Created '$new_branch' from '$base'"
    fi
  done
done

echo "----------------------------------------"
echo "Done!"
