# AURUM release workflow

Verified public baseline: **v0.1.0-beta.13**, checked on 16 December 2026.
Prepared version: **v0.1.0-beta.14**. The owner uploads manually. This preparation
must not mutate GitHub, older releases, test profiles or the discontinued website.

## Upload package

- `GitHub/` contains only changed repository files at their actual repository
  paths. Copy its contents into the current checkout; do not create a GitHub/
  directory in the repository. English README at root, German under docs/.
- `Release/` contains AURUM.exe, the portable Windows ZIP and SHA256SUMS.txt.
  They are release assets, not repository-root files.
- No setup, additional English README, source ZIP at root, website file,
  START_HIER/ANLEITUNG text file, preview or test report is included.

## Publish

1. Fetch/pull the current main branch, then copy `GitHub/` contents into the
   checkout. Commit and push with `Release v0.1.0-beta.14`.
2. Create a new GitHub release, using a new tag **v0.1.0-beta.14** targeting main.
   Title: **AURUM v0.1.0-beta.14**. Mark it as a pre-release.
3. Paste RELEASE_NOTES.md and attach the three files from `Release/`.
4. Publish the release, then check the English/German download buttons and asset
   hashes. The readmes pin the new beta asset, so publish immediately after the
   source update; those links become usable when the release is public.

Do not replace an old release's executable, reuse a tag or upload the enclosing
handover ZIP as a release asset. Use AURUM.exe exactly: the update checker accepts
only that named asset from the fixed official repository.

## Data and checks

The production build has no private `main.TestBuild=1` linker flag and uses
`%LOCALAPPDATA%\AURUM-Bet-Tracker`, with whole-folder migration from the two
previous public roots. Private entry-test folders remain separate.
Before updating from Beta 12 or earlier, close the app and copy the entire existing data
folder at its previous location. Beta 13 provides a single complete JSON export for future updates.

Build the manifest/UI/resources and executable together. Test the final embedded
UI and native bridge, accounting, complete restore/rollback, local drafts and
update selection. Use the actual final EXE/portable ZIP for SHA256SUMS.txt and the
executable hash in release notes/guides. A hash confirms bytes, not security.

Keep required MIT/OFL/data licences and vendor change notices. Repository paths
use licenses/; the portable archive retains Lizenzen/ next to AURUM.exe.

Source and final readme/download version live in a single repository-update
folder. Do not prepare duplicate after-release readme folders. Preserve historical
assets and do not enable GitHub Pages as part of this app release.

Beta 14 is installed manually once. Future official AURUM.exe assets must expose size and a valid SHA-256 digest in the GitHub API. Upload assets completely before publication. No website deployment. See [UPDATES.md](UPDATES.md).
