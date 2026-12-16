# AURUM update checks · Beta 13

Prepared for v0.1.0-beta.13 on 15 December 2026. Publication is performed by the owner.

## Behaviour

- Automatic checking is enabled by default and can be disabled in Settings.
- Two seconds after the journal UI starts, the Windows host requests public
  release metadata from the fixed official GitHub repository. The network work
  runs outside the WebView callback. The journal and editor remain usable.
- Checks are limited to one network attempt per minute across restarts. Recent
  successful metadata is reused. ETags allow unchanged replies to return 304.
- Public beta releases are included. Numeric version comparison makes beta.10
  newer than beta.9; release-list ordering and GitHub's full-release-only latest
  shortcut are not used to determine the newest beta.
- Only a published, newer semantic version with an uploaded, nonempty asset
  named AURUM.exe and its exact official GitHub asset URL can be offered.
- Automatic notifications wait until onboarding, dialogs and bet entry close.
  They also wait while the user is typing. The manual check can open the update
  from Settings. Closing/Later dismisses it for the running session. Skip version
  persists; a manual check can display a skipped version again. A higher version
  is not skipped by an older skip preference.
- EN/DE release notes are selected from the existing English-first / Deutsch
  details format. Notes are rendered with text nodes and a small set of local
  headings/lists; remote HTML, scripts, images and links are never executed.
- Download opens the validated official AURUM.exe URL in the user's browser.
  AURUM neither downloads bytes itself nor executes, installs or overwrites the
  executable. Export a complete backup in Beta 13 or later, close AURUM and replace the EXE manually.
- Offline, rate-limited and malformed responses do not block journal use.
  Settings shows the result; automatic network failure does not open a popup.
  Timeout is eight seconds. Exiting cancels pending requests.

## Local storage and privacy

Update preferences/cache are separate from bets, Player Props and ladders:

```text
%LOCALAPPDATA%\AURUM-Bet-Tracker\Updates\preferences.json
```

This file contains automatic-check preference, skipped release, request times,
ETag and cached public release metadata. No journal records, profile paths,
credentials, machine identifiers or analytics are sent. The request sends a
normal GitHub API GET, including an AURUM/version User-Agent. As with other
internet requests, GitHub can see the connection's IP address. No GitHub token,
login or developer API key is embedded. The journal file format/path are unchanged.
The browser-only HTML does not perform native update checks.

## Publishing later

Old EXEs cannot receive this new behaviour retroactively: users must install a
build containing it once. The prepared package contains the final Beta 13 version, matching executable,
source, README links and release notes. Follow the existing release workflow. The exact release asset
must be called AURUM.exe. A draft, a tag with no release, a different product's
EXE, or an unfinished upload is not an update notification.

## Verification

Native tests cover semantic versions, asset/URL validation, cache, ETag, skip,
manual checks, auto-off, restart, network errors, rate limits, oversized data,
timeout/cancellation, redirects, preferences and journal isolation. Browser
integration exercises the actual native bridge contract and safe DE/EN notes,
queued notification while entering a bet, manual actions and responsive layouts.
Actual execution on Windows remains a manual acceptance step.


## Manual check feedback

Manual checks immediately show a short spinner and Checking label. The feedback
is visible for at least 450 ms; the request starts at once, so requests that take
longer receive no additional artificial delay. Only a successful current-version
response produces a green checkmark and an up-to-date confirmation. Network
errors and rate limits keep their own messages. The button width stays stable,
repeated clicks are disabled while checking, and reduced-motion preferences are
respected. Automatic checks have no artificial delay. Both languages are supported.


## Beta 11 repository correction

The fixed metadata endpoint is
https://api.github.com/repos/LowkeyPicks/AURUM-Bet-Tracker/releases?per_page=30.
Official offers must use the exact corresponding GitHub release asset path.
The client continues to reject redirects; it no longer needs the old account's
redirect. The previous address is not accepted as a download source.

The update-preference file now records its repository scope. On loading an
unscoped Beta 10 file or a different scope, only cached metadata, ETag and request
timestamps are cleared. Enabled/disabled and a valid skipped version remain.
No startup write is forced. The next check/preference save records the scope;
subsequent restarts reuse only matching cache. Journal, Live and ladder files
are never read or changed by this migration. Beta 10 needs one manual update.
