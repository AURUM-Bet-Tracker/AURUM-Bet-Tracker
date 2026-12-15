**English** · [Deutsch](GUIDE.de.md) · [Back to overview](../README.md)

# AURUM · User guide

**Your private betting journal.**
Every bet. Every result.

Windows 10/11 · 64-bit · Deutsch / English · Free · Open source (MIT)

**Version v0.1.0-beta.12** · [Release notes](../RELEASE_NOTES.md)

AURUM is a local journal for singles and accumulators. Record your selections, review your results and use the calendar to see how individual days, months and the year have developed.

## AURUM Studio

Open **Studio** below the overview metrics to design a shareable result graphic:

| Setting | Options |
| :--- | :--- |
| Template | Calendar, profit curve or record summary |
| Period | Day, Monday–Sunday week or month; independent of overview filters |
| Format | Square post at 1080 × 1080 or story at 1080 × 1920 |
| Appearance | Journal accent, green W / red L / yellow P; optional hidden monetary amounts |
| Export | Local PNG file with AURUM branding always included |

The story templates use dedicated layouts, large metrics, readable cards and a bounded chart area. Weekly ranges are localized, for example **07/12/2026 – 13/12/2026** in English. The curve ends at the last recorded result in the selected period rather than extending artificially through the rest of the month. “Fit” and “100 %” help you inspect the preview.

The record template also displays the existing ROI calculation: net profit relative to settled stake. It shows a dash when there is no settled stake. Graphics represent manually recorded results, not independently verified performance or a prediction.

## Match and player entry

Choose **Match bet** to enter home and away teams separately. AURUM builds `Home - Away`; exported cards align the separator above the selection. Choose **Player bet** for one name and the available player statistics for that sport. Enter Over/Under and a line for statistical picks. Match-result markets are labeled **1x2**.

Each accumulator leg has its own match/player setting. Compatible picks survive sport changes, and separate drafts are restored on role changes. The automatic accumulator quote is rounded to two decimal places for new slips. AURUM retains historical precision when an old slip is left unchanged.

Use the Share action in a bet row for a PNG of the individual pick. Settled bets use a distinct result layout with net profit or loss. The action exports the recorded data; it does not change the journal or post to a social account.

## Bet slip preview · Beta 6

Click a match, player or accumulator title in the tracker to preview its exact
shareable card, then choose **Download PNG**. Pending and settled slips retain
their separate designs. The pencil edits; the share icon saves directly; the
separate tips button expands accumulators. Close with the button, Escape or the
background to restore your scroll position and focus. Preview/export do not
modify your bets. Save the PNG and upload it yourself to your channel or feed.

## Features

- **Overview:** Bet count, W–L record, win rate, net profit and pending bets. Metrics follow your bet-list filters.
- **Singles and accumulators:** Add, edit, share and settle entries. Accumulators support 2–20 legs and automatic total odds.
- **Calendar:** Daily results, monthly record, winning days and annual summary. Select a day to open its bets.
- **Profit history:** Interactive curve with its own date filter and daily hover values.
- **Studio:** Create result graphics as PNG files.
- **Personalization:** German/English, accent colors, journal currency and custom stake favorites.
- **Research:** Personal websites with descriptions, retained tabs and adjustable order.
- **Exports and backups:** Calendar PNG/PDF, CSV export and JSON backup/restore.

## Get started

1. Open **[Releases](https://github.com/LowkeyPicks/AURUM-Bet-Tracker/releases)**, select a version and download **AURUM.exe**. If supplied as a ZIP, extract it first.
2. Run **AURUM.exe**; no installer is needed.
3. Choose your language, accent and currency, then start your journal.

Microsoft Edge WebView2 Runtime must be installed. It is the Microsoft component that displays the app interface. If it is missing, use the [official Microsoft download page](https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download-section). New users see onboarding. Demo mode in Settings uses separate example data. The journal works offline; external research websites require internet access. This beta is unsigned.

<details>
<summary>Setup and first-bet screenshots</summary>

![AURUM first-run preferences](assets/start-setup.png)

![AURUM match entry with separate home and away teams](assets/start-entry.png)

These are example screens from the app interface, not Windows security dialogs.

</details>

### Windows messages and checksums

AURUM Beta 12 is **unsigned**. SmartScreen can warn when an app has little download or publisher reputation. That warning alone does not determine whether a file is safe. [Microsoft’s explanation](https://learn.microsoft.com/en-us/windows/security/operating-system-security/virus-and-threat-protection/microsoft-defender-smartscreen/).

1. Download **AURUM.exe** from the [official Beta 12 release](https://github.com/LowkeyPicks/AURUM-Bet-Tracker/releases/tag/v0.1.0-beta.12). Check the repository and version before opening it.
2. If Windows shows an unrecognised-app warning, choose **More info** to inspect the file details. If you have checked where the download came from, trust it and choose to proceed, **Run anyway** may be available. Do not disable your security software.
3. If antivirus software names a specific threat, stop and [report the exact detection](https://github.com/LowkeyPicks/AURUM-Bet-Tracker/issues) rather than assuming it is a reputation warning.

#### Verify your download

The release includes **SHA256SUMS.txt**. In the folder containing your download, open PowerShell and run:

```powershell
Get-FileHash .\AURUM.exe -Algorithm SHA256
```

Compare the entire hash with the release checksum. For **v0.1.0-beta.12 / AURUM.exe**, it is:

```text
8f0a3ef86ffcf6eff0e072eafd657c3bdb608f133e0b54ab3c5cd34276251fe0
```

A matching hash confirms that your file has the published bytes. It is not a digital signature or a malware-free certificate. If the hash differs, do not run that file; download it again from the official release.

## Data and updates

The normal journal is stored separately from the executable:

```text
%LOCALAPPDATA%\AURUM . Wettjournal\Daten\journal.json
```

Export a JSON backup and close AURUM before replacing the executable. **Beta 12 retains the existing data folder and version-5 journal format.** Existing entries remain readable; ambiguous legacy descriptions are not blindly split. Studio previews and PNG exports do not write bets. Exports from demo mode are labeled as example data.

Previous test-lab data under `%LOCALAPPDATA%\AURUM Testlabor` remains separate. This build does not automatically adopt it. If needed, export a JSON backup there and deliberately import it into the normal journal.

The local file is not encrypted. Automatic local backups and JSON export/import are available. There is no cloud synchronization or dedicated AURUM account. The selected currency labels the amounts; changing currency does not convert numeric values.

## Development and license

The full source and included dependencies are available under [app/](../app). See [DEVELOPMENT.md](../app/DEVELOPMENT.md) for build and verification details. Windows x64 builds and automated checks do not replace practical acceptance on your Windows/WebView2 system.

Original AURUM code: [MIT license](../LICENSE). Third-party components and local changes: [Licenses](../licenses) and [vendor](../app/vendor). Research websites are operated by independent providers.

## Screenshots

The updated documentation images show the Beta 5 interface with historical December 2024 fixtures and illustrative picks and stakes. [Details and sources](EXAMPLE_DATA.md). They were captured in a browser preview with an isolated in-memory bridge, not by running the Windows executable. No personal journal was read.


## Player Props and Ladder

The Player Props tab contains manually updated basketball counters; see [the guide](LIVE.md). The Ladder tab is a separate bankroll/checkpoint planner; see [the guide](LEITER.md). The Ladder Planner offers optional 1.30/1.50 starting templates and a free odds field. Its full stage table is expandable. Manual ladder export/import controls have been removed; automatic local saves and recovery snapshots remain. Player Props adds custom tracker-only entries, with NBA suggestions and automatic local saving. To keep an additional copy, close AURUM and copy the `Live` and `Leiter` folders under `%LOCALAPPDATA%\AURUM . Wettjournal`. Journal JSON backup does not include these separate files. Neither area changes the journal record or profit statistics.


## Searchable markets in Beta 12

Choose the sport and match/player context first, then type in the market field.
Suggestions filter immediately and recognise German/English names and common
aliases such as BTTS, Moneyline and PRA. Arrow keys move the highlight; Enter
selects. Escape or leaving the field restores the current market without saving.
Choose **Use as a custom market** to copy your search into **Your selection**,
then complete the participant, period and pick. This works for singles and each
accumulator leg. No personal market-history collection or odds feed is added.

Football, basketball, handball, ice hockey, tennis, darts and esports have
separate match/player catalogues. Other provides custom entry. Esports statistics
are grouped by game. Yes/No, totals and handicap inputs follow the selected
category. See the [market catalogue and sources](../app/MARKET_CATALOG.md).

Results are entered manually; original bookmaker rules still determine settlement.
Use the existing net-profit override for nonstandard financial settlements.
Existing records remain readable. Older AURUM versions may reject new market
types, particularly in accumulators; retain a pre-update copy before downgrading.


## Beta 10 updates and appearance

Classic and Court are selected beside the AURUM logo. Each remembers its accent.
Theme transitions respect reduced-motion preferences. Settings, Profit chart
and Studio also close with a click outside; an open selection menu is dismissed
first. The journal and exports retain their existing accounting.

Settings offers an optional startup update check and a manual check. New-version
notes can be read in AURUM; downloading opens the official GitHub file in your
browser. Close AURUM before replacing the EXE. This is not an automatic installer.
The check sends no journal records. Beta 9 and earlier must be updated manually
once before they can show future update notices.


## Update checks after the account rename

Beta 11 and later use the current GitHub repository directly. On the first run,
old update metadata is refreshed while automatic-check and skip preferences are
retained. Beta 12 keeps that correction.

Beta 11 can offer this release through its update check. **Beta 10 and earlier
need a manual download of the current version once.** Close AURUM and replace
the executable. Downloads open your browser; installation remains manual.
