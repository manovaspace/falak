#!/usr/bin/env bash
# Decide which CI and deploy jobs a change needs.
#
# Modes:
#   classify
#       Reads a newline-separated list of changed paths on stdin and prints the
#       flags. Used by the tests; the other modes call the same code.
#   pr <base_sha> <head_sha>
#       Changed files are `git diff --name-only <base>...<head>` (since the merge
#       base). Used by the pull request jobs in ci.yml and vercel.yml.
#   since-deploy <workflow_file> <job_name> <branch> <head_sha>
#       Finds the last commit that <workflow_file>/<job_name> actually deployed
#       on <branch>; changed files are `git diff --name-only <deployed> <head_sha>`.
#       Walks the successful runs of the workflow, newest first. A run counts only
#       when its run-name ends in a full commit sha (the last word of its display
#       title), its <job_name> job concluded `success`, and the commit exists
#       locally. When no run qualifies, or a gh call fails, it falls back to
#       `all` and prints a ::notice:: line saying why.
#   all
#       Every flag true. Used for manual runs, pushes that need everything, and
#       fallbacks.
#
# Flags:
#   api  apps/api/, deploy/, scripts/build-demo-dist.sh, Dockerfile,
#        docker-compose.yml. Gates the Go jobs in ci.yml; do not widen it.
#   demo the api set, plus apps/console/ and packages/. Gates the demo deploy
#        (.github/workflows/demo.yml), which ships the API and the console.
#   web  apps/web/, packages/, apps/api/openapi/, openapi-ts.config.ts.
#   ts   every path not under apps/api/, plus apps/api/openapi/. The TypeScript
#        gate also runs gitleaks over the whole repository; the Go gate scans
#        only apps/api, so a change confined to apps/api/ does not need it.
#   SHARED paths (.github/*, scripts/ci/*, package.json, bun.lock, bunfig.toml,
#   .npmrc, biome.json, apps/api/.env.schema.yaml) set every flag.
#   An empty file list sets every flag false.
#
# Output: api=, web=, ts=, demo= and changed= on stdout. The first four are also
# appended to $GITHUB_OUTPUT when it is set. changed= is the changed file count,
# or "unknown" for modes that do not compute a file list (all, fallbacks).
#
# Requires git, and gh with GITHUB_REPOSITORY set for since-deploy.

set -euo pipefail

FLAG_API=false
FLAG_WEB=false
FLAG_TS=false
FLAG_DEMO=false
CHANGED_COUNT=0
DEPLOYED_SHA=""

usage() {
  echo "usage:" >&2
  echo "  changes.sh classify < files" >&2
  echo "  changes.sh pr <base_sha> <head_sha>" >&2
  echo "  changes.sh since-deploy <workflow_file> <job_name> <branch> <head_sha>" >&2
  echo "  changes.sh all" >&2
  exit 2
}

# Reads changed paths on stdin and sets FLAG_* and CHANGED_COUNT.
classify_stdin() {
  local f shared=false
  FLAG_API=false
  FLAG_WEB=false
  FLAG_TS=false
  FLAG_DEMO=false
  CHANGED_COUNT=0
  while IFS= read -r f || [[ -n "$f" ]]; do
    if [[ -z "$f" ]]; then
      continue
    fi
    CHANGED_COUNT=$((CHANGED_COUNT + 1))
    case "$f" in
      .github/* | scripts/ci/* | package.json | bun.lock | bunfig.toml | .npmrc | biome.json | apps/api/.env.schema.yaml)
        shared=true
        ;;
    esac
    case "$f" in
      apps/api/* | deploy/* | scripts/build-demo-dist.sh | Dockerfile | docker-compose.yml)
        FLAG_API=true
        FLAG_DEMO=true
        ;;
      apps/console/* | packages/*)
        FLAG_DEMO=true
        ;;
    esac
    case "$f" in
      apps/web/* | packages/* | apps/api/openapi/* | openapi-ts.config.ts)
        FLAG_WEB=true
        ;;
    esac
    case "$f" in
      apps/api/openapi/*)
        FLAG_TS=true
        ;;
      apps/api/*)
        ;;
      *)
        FLAG_TS=true
        ;;
    esac
  done
  if [[ "$shared" == true ]]; then
    FLAG_API=true
    FLAG_WEB=true
    FLAG_TS=true
    FLAG_DEMO=true
  fi
}

set_all() {
  FLAG_API=true
  FLAG_WEB=true
  FLAG_TS=true
  FLAG_DEMO=true
}

# Prints the flags to stdout and, when set, to $GITHUB_OUTPUT.
report() {
  local changed="$1"
  printf 'api=%s\nweb=%s\nts=%s\ndemo=%s\nchanged=%s\n' "$FLAG_API" "$FLAG_WEB" "$FLAG_TS" "$FLAG_DEMO" "$changed"
  if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
    printf 'api=%s\nweb=%s\nts=%s\ndemo=%s\n' "$FLAG_API" "$FLAG_WEB" "$FLAG_TS" "$FLAG_DEMO" >>"$GITHUB_OUTPUT"
  fi
}

# Sets DEPLOYED_SHA to the last commit that <workflow>/<job> deployed on <branch>.
# Returns 1, after printing a ::notice::, when none is found or a gh call fails.
find_deployed_sha() {
  local workflow="$1" job="$2" branch="$3"
  local runs line id title sha conclusion
  local -a lines=()
  DEPLOYED_SHA=""

  if [[ -z "${GITHUB_REPOSITORY:-}" ]]; then
    echo "::notice::GITHUB_REPOSITORY is not set; deploying all"
    return 1
  fi

  if ! runs="$(gh api "repos/$GITHUB_REPOSITORY/actions/workflows/$workflow/runs?branch=$branch&status=success&per_page=30" --jq '.workflow_runs[] | "\(.id) \(.display_title)"')"; then
    echo "::notice::gh could not list $workflow runs on $branch; deploying all"
    return 1
  fi

  mapfile -t lines <<<"$runs"
  for line in "${lines[@]}"; do
    if [[ -z "$line" ]]; then
      continue
    fi
    id="${line%% *}"
    title="${line#* }"
    sha="${title##* }"
    if ! [[ "$sha" =~ ^[0-9a-f]{40}$ ]]; then
      continue
    fi
    if ! conclusion="$(gh api "repos/$GITHUB_REPOSITORY/actions/runs/$id/jobs" --jq ".jobs[] | select(.name == \"$job\") | .conclusion")"; then
      echo "::notice::gh could not read the jobs of $workflow run $id; deploying all"
      return 1
    fi
    if [[ "$conclusion" != "success" ]]; then
      continue
    fi
    if ! git cat-file -e "$sha^{commit}" 2>/dev/null; then
      continue
    fi
    DEPLOYED_SHA="$sha"
    echo "::notice::last deployed commit for $workflow/$job on $branch is $sha (run $id)"
    return 0
  done

  echo "::notice::no successful $workflow run on $branch deployed a commit with a sha title; deploying all"
  return 1
}

mode_pr() {
  local base="$1" head="$2" files
  files="$(git diff --name-only "$base...$head")"
  classify_stdin <<<"$files"
  report "$CHANGED_COUNT"
}

mode_since_deploy() {
  local workflow="$1" job="$2" branch="$3" head="$4" files
  if find_deployed_sha "$workflow" "$job" "$branch"; then
    echo "deployed sha: $DEPLOYED_SHA"
    files="$(git diff --name-only "$DEPLOYED_SHA" "$head")"
    classify_stdin <<<"$files"
    report "$CHANGED_COUNT"
  else
    set_all
    report unknown
  fi
}

main() {
  local mode="${1:-}"
  if [[ $# -gt 0 ]]; then
    shift
  fi
  case "$mode" in
    classify)
      [[ $# -eq 0 ]] || usage
      classify_stdin
      report "$CHANGED_COUNT"
      ;;
    pr)
      [[ $# -eq 2 ]] || usage
      mode_pr "$1" "$2"
      ;;
    since-deploy)
      [[ $# -eq 4 ]] || usage
      mode_since_deploy "$1" "$2" "$3" "$4"
      ;;
    all)
      set_all
      report unknown
      ;;
    *)
      usage
      ;;
  esac
}

main "$@"
