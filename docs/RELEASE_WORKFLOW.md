# AURUM · Repository and release workflow

Owner's current preferences · updated 15 December 2026 · [path metadata](release-layout.json)

## Public entry: the repository README

The owner has discontinued the public website. README.md is now the product
introduction, with docs/README.de.md as its German translation. Keep the compact
black/gold design, a clear benefit statement, a real screenshot and a prominent
working AURUM.exe download button. GitHub controls document styling: branded
headers/buttons are local SVG images linked from ordinary HTML/Markdown.
No custom scripts, CSS, external image generators or badge services are required.

Do not build, upload or re-enable GitHub Pages as part of an app or documentation
update. The repository may still contain an older index.html; its presence does
not authorize deployment. Deleting that file or changing Pages settings is a
separate task. Do not promise that using GitHub alone resolves legal duties.

## Repository structure

| Path | Purpose |
| --- | --- |
| README.md | Compact English introduction and direct public EXE download |
| docs/README.de.md | German translation, with paths resolved from docs/ |
| app/ | Unpacked source, build inputs, tests and vendored dependencies |
| docs/ | Guides, screenshots, example evidence and workflow |
| RELEASE_NOTES.md | English-first patchnotes, German in an expandable section |
| LICENSE and licenses/ | Project and dependency licensing |

Keep EXEs and source ZIPs out of the repository root. No third public README or
README.en.md redirect is needed. Retain dependency licences and vendor READMEs.
Keep developer documentation distinct from the two public introductions.

## Download button and version updates

Verified public baseline: **v0.1.0-beta.11**. The download asset is:

https://github.com/LowkeyPicks/AURUM-Bet-Tracker/releases/download/v0.1.0-beta.11/AURUM.exe

The root README and German README have both a linked button image and a normal
text download link. Both link to the same public asset. Keep the separate release
list link for older versions and patchnotes. The SVG button labels are version
independent; the version appears as ordinary text beneath the button.

All observed releases are prereleases. Do not assume a latest/download shortcut
resolves to the newest beta. Check the actual release and AURUM.exe asset first.
Final release packages contain both languages' new download URLs and visible
version labels. The new links work once the owner publishes the matching asset.
The release tag must point to the matching application source commit; keep
manual publishing steps and any README-link transition short and explicit.

Beta 6 and its AURUM.exe asset have been observed publicly. The owner has
superseded the former two-step README delivery: future packages contain one
final version of each README directly in GitHub/. There is no Nach-Release/
overlay and no separate instruction file. See the minimal handover policy below.

## Sharing as a visible product benefit

Keep the dedicated post-ready bet-card section prominent in both README
languages. Show the difference between a pending pick and a settled result with
net profit/loss. Name Telegram, X and Instagram as places users can upload the
exported PNG; do not imply automatic posting or platform integrations. The share
icon is already in public Beta 5. The click-on-title preview is included in public Beta 6.
Use the actual public exporter for example images and retain example labels.

## Content standard

- English is the default, with German one click away. Verify language, guide and
  image paths separately from each file's directory.
- Explain what AURUM does: manual bet entry and settlement, automatic profit/loss
  and daily records, shareable graphics. Avoid repetitive marketing slogans.
- State free Windows use, no AURUM account, no subscription and local storage
  near the beginning. Research websites retain their own accounts and rules.
- Keep extra screenshots and data details collapsed. Include first-use steps and
  link to understandable WebView2/Windows startup help.
- Keep the data path, backup behavior and unencrypted-file status accurate.
  AURUM's normal journal path remains
  %LOCALAPPDATA%\AURUM . Wettjournal\Daten\journal.json.
- Preserve the existing journal, currencies, schema and financial calculations
  unless the user specifically authorizes a change.
- Screenshots share one clearly illustrative journal with losing days. The current
  images use December 2024 historical fixtures/archived odds and illustrative
  stakes of EUR 25–50. Preserve the evidence note and modest example results.
- Show only released capabilities in the public README. No rejected video demo,
  profit guarantees or claims that a checksum/antivirus check certifies safety.
- Future patchnotes remain English first, with German in a details block.

## Minimal handover · owner instruction of 11 December 2026

Deliver only files that the owner will upload, in two direct folders:

- GitHub/: actual repository paths: unpacked app/ source, final README.md,
  docs/README.de.md, required assets/docs, RELEASE_NOTES.md and licences.
- Release/: only assets intended for upload to the GitHub release.

No GITHUB-ANLEITUNG.txt, START_HIER.txt, TESTBERICHT.txt, separate PATCHNOTES.txt,
preview folders/screenshots, generated test reports, or Nach-Release/ overlay.
Do not add helper documents just to explain the package. Keep build and test
logs locally. Required licences, vendored code and meaningful source tests stay.
Do not add a website or enable Pages. Do not copy obsolete helper TXT documents
from prior handovers into the next delivered source folder; preserve licences.

Both README files in GitHub/ must already show the final new version and
its exact release-asset URL. No second README variant, staged README, or extra
post-publication folder: the owner wants a single obvious final file set.

Put concise numbered upload instructions and copyable bilingual patchnotes in
the chat response. Root RELEASE_NOTES.md remains a repository file. Explain any
necessary publishing order in chat; do not make a second upload package. Do
not publish GitHub changes automatically. Check live releases before selecting
a version; the observed published version is v0.1.0-beta.11.

Before handover, build from the matching source, run appropriate checks, confirm
versions/assets/source match and preserve the existing journal. State actual
Windows acceptance limits in chat. Do not change old releases. This packaging
preference does not authorize deleting files on GitHub or altering the app.

## Archived website preferences

If the owner explicitly resumes a website later, the prior self-contained entry
was index.html at the repository root. Coordinate Pages configuration and entry
location at that time; do not infer them from the docs/ folder name.

The owner's former Google verification value is retained in release-layout.json
for that possible future task:

<meta name="google-site-verification" content="yZgQfOm5jO4ZYuJ9Ro0FM-AKBmCt2PpL2_QqNV_PsUg" />

Preserving this record does not require publishing a page and is not evidence
of Google indexing or verification. The website remains discontinued.

## Carrying these preferences forward

This file and release-layout.json are durable project instructions. Keep them
with the repository and refer to them during future work; they are not a promise
of permanent chat memory. app/NEXT_RELEASE.md points future work to this workflow.


## Prepared Beta 11 patch

Canonical repository: LowkeyPicks/AURUM-Bet-Tracker. The owner publishes manually.
This package combines the README refresh and the repaired update checker in one
new release. Public Beta 10 binaries and tags remain unchanged. Set tag
v0.1.0-beta.11 on the matching source commit, upload AURUM.exe, the portable ZIP
and SHA256SUMS.txt, then publish as prerelease. Apply the final README files and
release-layout.json from the same GitHub/ folder after the assets exist.

Rename the repository folder Lizenzen to licenses before applying the package.
Source helpers and links use licenses/. Portable archives retain Lizenzen/ beside
the executable, matching the runtime UI. Retain all notices and dataset bytes.

Generate SHA256SUMS.txt from the exact final executable and portable ZIP after
building. Embed the executable hash in the guides and release notes; documentation
is not embedded in the EXE, so this does not require rebuilding. Never reuse an
older build's checksum. A checksum confirms bytes, not security.

Beta 10's checker cannot discover the corrective patch because it uses the old
address and rejects redirects. Tell those users to install Beta 11 manually once.
The new checker uses the canonical endpoint with repository-scoped cache and
continues to reject unexpected download addresses and redirects.
