#!/usr/bin/env bash

# Prints needed=false only when staging already runs RELEASE_SHA, or a commit
# that differs from it only by release-please's version files. Any doubt,
# including a failed lookup, prints needed=true.

set -uo pipefail

deploy_because() {
  echo "Deploying to staging: $1" >&2
  echo "needed=true"
  exit 0
}

[[ "${RELEASE_SHA:-}" =~ ^[0-9a-f]{40}$ ]] || deploy_because "RELEASE_SHA is not a full commit SHA."

# The newest build must be the passing one: a later failed or unfinished build
# may have changed the staging database or services.
if ! newest_build="$(
  gcloud builds list \
    --project=acuity-health-staging \
    --region=us-east1 \
    --sort-by=~createTime \
    --limit=1 \
    --format='value(status,substitutions._RELEASE_ENVIRONMENT,substitutions._IMAGE_TAG)'
)"; then
  echo "::warning::Could not read staging's newest build, so nothing can be skipped." >&2
  deploy_because "its newest build is unknown."
fi
read -r status environment staged_sha <<<"$newest_build"
[[ "$status" == SUCCESS && "$environment" == staging && "$staged_sha" =~ ^[0-9a-f]{40}$ ]] ||
  deploy_because "its newest build is not a passing release."

git cat-file -e "$staged_sha^{commit}" 2>/dev/null ||
  git fetch --quiet --no-tags --depth=1 origin "$staged_sha" ||
  deploy_because "the commit it runs, $staged_sha, cannot be fetched."
changed_files="$(git diff --no-renames --name-only "$staged_sha" "$RELEASE_SHA")" ||
  deploy_because "$staged_sha and $RELEASE_SHA cannot be compared."

while IFS= read -r file; do
  case "$file" in
    "" | .release-please-manifest.json | CHANGELOG.md | version.txt) ;;
    web/package.json)
      staged_package="$(git show "$staged_sha:$file" | jq -e 'del(.version)')" &&
        release_package="$(git show "$RELEASE_SHA:$file" | jq -e 'del(.version)')" &&
        [[ "$staged_package" == "$release_package" ]] ||
        deploy_because "$file changed beyond its version."
      ;;
    *) deploy_because "$file changed since $staged_sha." ;;
  esac
done <<<"$changed_files"

echo "::notice::Staging already passed on $staged_sha, which differs from $RELEASE_SHA by version files at most." >&2
echo "needed=false"
