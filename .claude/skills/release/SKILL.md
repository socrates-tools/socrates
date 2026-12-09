---
name: release
description: Cut a release of socrates. Use when asked to release, tag, publish or ship a version, to write the changelog entry for one, or to find out what happened to a release already under way.
---

# Cut a release

A release is a tag and nothing else.
Pushing a tag matching `v*` starts `.github/workflows/release.yml`, which runs the full verification matrix on the tagged commit and publishes only if it passes.
Nothing is published by hand or through the GitHub web interface.

Yours before the tag: choosing the version, writing the changelog entry, and proving locally that the archives build.

## Before you tag

1. Be on `main`, with a clean tree, level with `origin/main`.
   Each of these must print nothing:

   ```sh
   git status --porcelain && git fetch origin && git log --oneline origin/main..HEAD
   ```

   A tag on a commit not on `origin/main` publishes a release nobody can check out.

2. Choose the version: semver, `v`-prefixed in the tag, unprefixed in `CHANGELOG.md`.
   While the major version is `0`, a minor release may change the surface half in ways a script must follow; a patch release may not.
   Choose from what is under `## [Unreleased]`, not from the commit log.
   The current release:

   ```sh
   gh release view --repo socrates-tools/socrates --json tagName --jq .tagName
   ```

3. Write the changelog entry.
   `CHANGELOG.md` is hand-written and is what a person reads to decide whether to upgrade: describe what the release means to somebody on the previous one, not what the commits did.

   - Move the `## [Unreleased]` content into a new `## [X.Y.Z] - YYYY-MM-DD` section, dated the publishing day, and leave `## [Unreleased]` above it empty.
   - Group under `### Added`, `### Changed`, `### Fixed`, `### Removed` and `### Notes`, per the [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format the file states.
   - One sentence per line, no em dashes.
   - Update the link definitions at the bottom: `[Unreleased]` points at `compare/vX.Y.Z...HEAD`, and a new `[X.Y.Z]` points at `releases/tag/vX.Y.Z`.

   The suite fails on an empty section, a non-semver version or an undated entry.

4. Verify, and prove the archives build before any tag exists:

   ```sh
   make fmt
   make verify
   make release-snapshot
   ```

   `make release-snapshot` runs the release path's releaser without publishing, signing or the bill of materials, and leaves the archives under `dist/`.
   Extract one and check it holds exactly `socrates`, `LICENSE` and `NOTICE`.
   Never run `make release` locally: publishing is the workflow's.

5. Commit the changelog and push it:

   ```sh
   git commit -am 'Record vX.Y.Z in the changelog'
   git push origin main
   ```

## Tag and push

Push the commit first and the tag second, because the tag starts everything:

```sh
git tag -a vX.Y.Z -m 'vX.Y.Z'
git push origin vX.Y.Z
```

The binary's version comes from `git describe --tags --exact-match` at build time, so the tag must be on the commit being built.
A build not at a tag reports itself as a development build.

## Watch it through

```sh
gh run list --repo socrates-tools/socrates --workflow release.yml --limit 1
gh run watch --repo socrates-tools/socrates <run-id>
```

The run has two jobs:

- **`verification` failed**: nothing was published, and the tag names a failing commit.
  Fix it on `main`, retire the tag, and tag the new commit.
- **`publication` failed**: fix the cause; whether the version can be reused depends on what was published before the failure.

Either way, ask the person before touching the tag.

## Retiring a tag

1. Establish that the version is unspent:

   ```sh
   gh release view vX.Y.Z --repo socrates-tools/socrates --json tagName,isDraft,assets
   ```

   A tag with a published release is spent: never delete it, re-tag it or edit the release by hand, because somebody may have installed it and a moved tag breaks their checksum.
   Cut the next patch version instead.
   Only a "release not found" failure means the version can be tagged again.

2. Ask the person, then delete.
   Name the tag and what step 1 found, and wait for their yes:

   ```sh
   git tag -d vX.Y.Z && git push origin :refs/tags/vX.Y.Z
   ```

   One named tag per invocation: never a pattern, glob or loop, and never a tag you were not asked about.

## Confirm what shipped

```sh
tag=$(gh release view --repo socrates-tools/socrates --json tagName --jq .tagName)
gh release view "$tag" --repo socrates-tools/socrates
```

The release carries one `tar.gz` per supported platform, `install.sh`, `checksums.txt`, its signature `checksums.txt.sigstore.json`, the build provenance `socrates.intoto.jsonl`, and a bill of materials per archive.
Download one, run the verification the release footer states, and check the binary names the tag:

```sh
socrates version
```

It must read `socrates vX.Y.Z, built from <commit>`.
A development-build line means the archive was not built at the tag: throw the release away rather than explain it.

Finally, fix the `## [Unreleased]` links if the compare range changed, and tell the person what the release means, not that the workflow went green.

## Out of scope

- Choosing the version when the person has not said what the release is for and minor versus patch is genuinely arguable: ask.
- Writing the changelog from `git log`.
- Editing a released section of `CHANGELOG.md`: a past release is what somebody already installed.
- Publishing, signing or attaching anything by hand: a release needing something the workflow does not produce is a change to `.goreleaser.yaml` or `.github/workflows/release.yml`, and starts as a spec.
- Deleting a tag, a release or an asset without the person's say-so.
