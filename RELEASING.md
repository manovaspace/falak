# Releasing Falak

`falak` is a Bun monorepo: a Next.js web app in `apps/web`, a Go API in `apps/api` and
the shared workspace packages under `packages/`. A release publishes no package and no image. The
repository ships a `Dockerfile` and a `docker-compose.yml`; no workflow builds or publishes an
image. Deployment is separate: `.github/workflows/demo.yml` deploys the API demo on every push to
`main`, and `.github/workflows/vercel.yml` deploys the web app on that same push. Merging the
release pull request is such a push, so it redeploys dev like any other merge; the release tag and
its GitHub release deploy nothing.

## How a release happens

Write Conventional Commit messages and merge them into `main` through a pull request. On a daily
schedule (`03:00 UTC`) and on manual dispatch (`Actions → release-please → Run workflow`), the
`release-please` workflow opens or updates one bot release pull request titled
`chore(main): release X.Y.Z`. That pull request runs the release-tier check. When it is green and
reviewed, a maintainer merges it, and on the next scheduled or manual `release-please` run the
workflow creates the `vX.Y.Z` tag and the GitHub release with the generated notes. Nobody bumps a
version or pushes a tag by hand. To create the tag right away after merging the release PR, run
`release-please` manually from `main` (`Actions → release-please → Run workflow`).

The release pull request bumps the `version` field in the root `package.json` and in
`apps/web/package.json` (listed under `extra-files` in `release-please-config.json`). The root
`package.json` and `CHANGELOG.md` are the version authority; `.release-please-manifest.json` records
the last released version; its version matches the root `package.json` version.

The release branch (`release-please--branches--main--components--falak`) exists only while the pull request is open.
There is no long-lived release branch. A push to `main` deploys the dev environment: the API from its
own build, the web app straight away. A release tag deploys nothing and is reserved for a
production environment, which Falak does not have yet.

## Conventional Commit types and what bumps

| Commit | Bump |
| --- | --- |
| `feat:` / `feature:` | MINOR |
| `fix:`, `perf:`, `refactor:`, `revert:` | PATCH |
| `!` after the type or scope (`feat!:`, `fix(api)!:`), or a `BREAKING CHANGE:` footer | MAJOR |
| `chore:`, `docs:`, `ci:`, `test:`, `style:`, `build:` | none |
| any type not listed above | none |

Until the repository reaches 1.0.0, `bump-minor-pre-major` makes a breaking change bump MINOR
instead of MAJOR, so the bot never proposes 1.0.0 on its own; `bump-patch-for-minor-pre-major` is off,
so a `feat:` still bumps MINOR.

`refactor:` bumps a patch because `release-please-config.json` lists it as a visible changelog
section; the release-please defaults would hide it and release nothing. A release pull request
appears only when at least one merged commit has a visible section, so a docs-only or CI-only change
does not create one. Squash titles are the commit subject on `main`, so the pull request title must
also be a Conventional Commit.

## How to read the release pull request

- **Title** — `chore(main): release X.Y.Z`.
- **Branch** — `release-please--branches--main--components--falak`.
- **Label** — `autorelease: pending` until the release is tagged.
- **Files** — only the `version` field in the root `package.json` and in `apps/web/package.json`
  (listed under `extra-files` in `release-please-config.json`), `CHANGELOG.md` (created on the
  first release, a new version section after that) and `.release-please-manifest.json` (the new
  version). Any other changed file means the release pull request is wrong. Other workspace packages
  under `apps/` and `packages/` keep their own versions; the bot does not bump them.
- **Body** — the commits and the notes for the proposed version. It updates as new commits land on
  `main`, and the proposed version grows with them.

Never edit the release pull request by hand except to resolve a genuine conflict in `CHANGELOG.md`.
Land the conflicting change on `main` and let the bot rebuild the pull request.

## The heavy check on the release pull request

`.github/workflows/release-check.yml` is an inline job triggered when a push lands on a release
branch (`release-please--**` or `changeset-release/main`). It starts PostgreSQL and Redis service
containers plus NATS itself, and runs the Go release-tier tests against `apps/api`. A skipped test
fails the job unless the skip is listed in `.github/allowed-skips.txt`. The `go-integration` job in
`ci.yml` runs the same database suite on manual runs and on Renovate branches that change the API.

The same release-branch push also runs `.github/workflows/ci.yml`'s TypeScript `check` job (`lint`,
`typecheck`, `selfcheck`, `test`, `build`, and `gitleaks` over the repository tree). The Go gate does
not run on release branches, and squawk migration linting does not run on `push` events.

Do not merge while these checks are red or pending. `o pr merge` refuses in both cases (ADR-037).

## Deploys and checks

`.github/workflows/demo.yml` and `.github/workflows/vercel.yml` deploy on every push to `main` when
their inputs changed. `vercel.yml` also builds a preview deployment for pull requests targeting `main`
when web inputs changed. Both workflows run a post-deploy smoke check on `main` against the live build
ID (`https://api.falak.demo.manova.space/api/v1/meta/version` + `/healthz` for the API, and
`https://fryto.falak.demo.manova.space/api/web-version` for the web app). A missing `DEMO_SSH_KEY`,
`DEMO_SSH_HOST`, or `DEMO_SSH_KNOWN_HOSTS` fails the `demo` run with an error.

## What merging does

Merging the release pull request does not immediately create the tag; the next scheduled (`03:00 UTC`
daily) or manual `release-please` run creates the tag `vX.Y.Z` on `main` and publishes a GitHub
release whose notes come from the `CHANGELOG.md` entry, then relabels the pull request
`autorelease: tagged`. Run `release-please` manually from `main` (`Actions → release-please → Run workflow`)
if you want the tag immediately.

Merging the release pull request publishes no image. No workflow builds or publishes an image, and no
workflow runs on `v*` tags. The merge is itself a push to `main`, so it redeploys the hosted demo via
`.github/workflows/demo.yml` and deploys the web app to Vercel via `.github/workflows/vercel.yml`.
The release tag does not trigger either deployment.

## Rollback

Do not move or force-push a published tag. If a release is wrong, revert the change through a
`fix:` or `revert:` pull request and let the bot publish the next patch.

A bad API deployment is rolled back on the host through the deploy gate (`falak rollback demo`). Do not rewrite the tag.
A bad web deployment is rolled back by redeploying a known-good commit (merging a revert PR to `main`,
or running the `Vercel` workflow manually on `main`); Vercel's own dashboard rollback is also available
to the project owner.

If a tag should never have existed and no consumer could have fetched it, the owner may delete the
GitHub release and the tag, then revert the release commit on `main` through a pull request. Deleting
a tag is destructive and needs the owner.

## Who approves

The bot never merges its own pull request. A maintainer reviews the release pull request and merges
it with `o pr merge`, which refuses while checks fail or are pending (ADR-037). Where the public
`main-protection` ruleset is installed it requires the CI check but no approval count, so the human
review is a convention, not a server-side gate.

## Secrets used

Names only — never put a value in this file.

| Secret | Used by | Purpose |
| --- | --- | --- |
| `RELEASE_TOKEN` | `release-please` workflow | Personal access token so the release pull request triggers its own checks |
| `DEMO_SSH_KEY` | `demo` workflow | Private SSH key for the forced-command deploy gate |
| `DEMO_SSH_HOST` | `demo` workflow | Demo host name or address |
| `DEMO_SSH_PORT` | `demo` workflow | SSH port (defaults to 22) |
| `DEMO_SSH_KNOWN_HOSTS` | `demo` workflow | Pinned host key lines (`StrictHostKeyChecking=yes`) |
| `VERCEL_TOKEN` | `Vercel` workflow | Vercel deploy token |
| `VERCEL_ORG_ID` | `Vercel` workflow | Vercel organization ID |
| `VERCEL_PROJECT_ID` | `Vercel` workflow | Vercel project ID |

If `RELEASE_TOKEN` is empty, the `release-please` workflow prints `RELEASE_TOKEN not set, skipping`
and succeeds without opening a release pull request.
