# AURUM release workflow

Prepared version: **v0.1.0-beta.15**. Verified repository baseline: `c74100b58df0645b346beb526f01a0cb37968e93` (public Beta 14). The owner uploads manually. This preparation does not publish to GitHub or enable a website.

## Package

- `GitHub/` contains the complete repository source at its actual paths, with unpacked code under `app/`. Copy its contents into the repository checkout; never upload `GitHub/` as an extra top-level folder.
- `Release/` contains AURUM.exe, the portable Windows ZIP and SHA256SUMS.txt. Do not commit these binaries into the source tree.
- No setup installer, source ZIP in the repository root, extra instruction text files, previews or test reports are shipped.

## Owner upload

1. Export a complete backup. Check the final EXE on Windows/WebView2. Build/source use the normal public data folder, not the private test profile. The public build must omit `-X main.TestBuild=1`.
2. Copy the contents of `GitHub/` into the repository checkout, review and commit as `v0.1.0-beta.15`. Do not delete unrelated existing files or re-enable GitHub Pages.
3. Create a GitHub pre-release with tag **v0.1.0-beta.15**, title **AURUM v0.1.0-beta.15**, targeting that commit. Paste RELEASE_NOTES.md and attach the three files from `Release/`.
4. Publish only after all assets are uploaded. English/German README download links pin Beta 15 and become usable when the release is public. Verify both links and the complete SHA-256 values.

Never replace an older release asset or reuse an existing tag. Do not upload the enclosing handover ZIP as a release asset. Use AURUM.exe exactly: the updater accepts only that named asset from the fixed official repository, with the published size and a valid GitHub SHA-256 digest.

## Data and checks

New journal saves use format 6; Beta 14 and older cannot open them. Keep the original complete backup. The native first-save migration snapshot also retains the old journal bytes. The data folder remains `%LOCALAPPDATA%\AURUM-Bet-Tracker`.

Use the actual final EXE and portable ZIP for SHA256SUMS.txt and the executable hash in both guides. The portable ZIP retains `Lizenzen/` alongside AURUM.exe and LICENSE. Keep MIT/OFL/data licences and vendor change notices.

From Beta 14, official releases can be downloaded inside AURUM and installed after explicit Restart now. Older versions require manual EXE replacement. Check native saves, real Windows startup, update helper/restart, previous-EXE retention and failure recovery before describing the end-to-end updater as verified. No website deployment is part of this release.
