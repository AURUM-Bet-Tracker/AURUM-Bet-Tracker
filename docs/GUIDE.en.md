**English** · [Deutsch](GUIDE.de.md) · [Back to overview](../README.md)

# AURUM · User guide

**Your private betting journal.**
Every bet. Every result.

Windows 10/11 · 64-bit · Deutsch / English · Free · Open source (MIT)

**Version v0.1.0-beta.15** · [Release notes](../RELEASE_NOTES.md)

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
3. Choose your language, currency, odds format and accent, then start your journal.

Microsoft Edge WebView2 Runtime must be installed. It is the Microsoft component that displays the app interface. If it is missing, use the [official Microsoft download page](https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download-section). New users start setup in English and choose their language, currency, odds format and accent. Demo mode in Settings uses separate example data. The journal works offline; external research websites require internet access. This beta is unsigned.

<details>
<summary>Setup and first-bet screenshots</summary>

![AURUM first-run preferences](assets/start-setup.png)

![AURUM match entry with separate home and away teams](assets/start-entry.png)

These are example screens from the app interface, not Windows security dialogs.

</details>

### Windows messages and checksums

AURUM Beta 14 is **unsigned**. SmartScreen can warn when an app has little download or publisher reputation. That warning alone does not determine whether a file is safe. [Microsoft’s explanation](https://learn.microsoft.com/en-us/windows/security/operating-system-security/virus-and-threat-protection/microsoft-defender-smartscreen/).

1. Download **AURUM.exe** from the [official Beta 15 release](https://github.com/LowkeyPicks/AURUM-Bet-Tracker/releases/tag/v0.1.0-beta.15). Check the repository and version before opening it.
2. If Windows shows an unrecognised-app warning, choose **More info** to inspect the file details. If you have checked where the download came from, trust it and choose to proceed, **Run anyway** may be available. Do not disable your security software.
3. If antivirus software names a specific threat, stop and [report the exact detection](https://github.com/LowkeyPicks/AURUM-Bet-Tracker/issues) rather than assuming it is a reputation warning.

#### Verify your download

The release includes **SHA256SUMS.txt**. In the folder containing your download, open PowerShell and run:

```powershell
Get-FileHash .\AURUM.exe -Algorithm SHA256
```

Compare the entire hash with the release checksum. For **v0.1.0-beta.15 / AURUM.exe**, it is:

```text
c7a9a8c6608ae6e491acf88ce3198de35ff9b97d34472f371877ee83becc87b9
```

A matching hash confirms that your file has the published bytes. It is not a digital signature or a malware-free certificate. If the hash differs, do not run that file; download it again from the official release.

## Data and updates

The normal journal is stored separately from the executable:

```text
%LOCALAPPDATA%\AURUM-Bet-Tracker\Daten\journal.json
```

Before updating, fully close AURUM and copy your existing data folder as a precaution. Beta 13 moves the complete previous `AURUM . Wettjournal` folder, or the older `AURUM-Desktop`, to `%LOCALAPPDATA%\AURUM-Bet-Tracker` before opening data files. Bets, backups, counters, ladders, drafts, settings, research bookmarks and browser profiles remain together. There is no file-by-file merge. If several nonempty roots exist, startup lists the paths and changes none of them. A failed rename preserves the original folder and does not start a fresh empty journal. Empty older siblings do not block a single real data folder.

After migration, use the new EXE: older executables still look in their old directory. New journal saves use format 6, which Beta 14 and older cannot open. Keep the original full backup. No currency conversion occurs. Complete JSON backups are available in Settings from Beta 13. See [data-folder migration](DATA_LOCATION.md) for all cases. Studio previews and PNG exports do not write bets. Demo exports are labeled as example data.

Private test folders, including `%LOCALAPPDATA%\AURUM Testlabor Eingabe`, remain separate. This public build does not automatically adopt their data. If needed, export a complete backup in the test build and deliberately import it into the normal app; preview the replacement scope first.

The local file is not encrypted. Automatic local backups and JSON export/import are available. There is no cloud synchronization or dedicated AURUM account. The selected currency labels the amounts; changing currency does not convert numeric values.

## Development and license

The full source and included dependencies are available under [app/](../app). See [DEVELOPMENT.md](../app/DEVELOPMENT.md) for build and verification details. Windows x64 builds and automated checks do not replace practical acceptance on your Windows/WebView2 system.

Original AURUM code: [MIT license](../LICENSE). Third-party components and local changes: [Licenses](../licenses) and [vendor](../app/vendor). Research websites are operated by independent providers.

## Screenshots

The updated documentation images show the Beta 5 interface with historical December 2024 fixtures and illustrative picks and stakes. [Details and sources](EXAMPLE_DATA.md). They were captured in a browser preview with an isolated in-memory bridge, not by running the Windows executable. No personal journal was read.


## Player Props and Ladder

The Player Props tab contains manually updated basketball counters; see [the guide](LIVE.md). The Ladder tab is a separate bankroll/checkpoint planner; see [the guide](LEITER.md). The Ladder Planner offers optional 1.30/1.50 starting templates and a free odds field. Its full stage table is expandable. Manual ladder export/import controls have been removed; automatic local saves and recovery snapshots remain. Player Props adds custom tracker-only entries, with NBA suggestions and automatic local saving. Settings now exports both areas together with the journal and other included data in one complete JSON backup. Neither area changes the journal record or profit statistics.


## Searchable markets in Beta 12

Choose the sport and match/player context first, then type in the market field.
Suggestions filter immediately and recognise German/English names and common
aliases such as BTTS, Moneyline and PRA. Arrow keys move the highlight; Enter
selects. Escape cancels the search. Enter selects; Tab accepts a highlighted typed search and advances. Choosing a market does not save a bet.
Choose **Use as a custom market** to copy your search into **Your selection**,
then complete the participant, period and pick. This works for singles and each
accumulator leg. Favourite and recently saved markets stay local and are scoped by sport and match/player context; no odds feed is added.

Football, basketball, handball, ice hockey, tennis, darts and esports have
separate match/player catalogues. Other provides custom entry. Esports statistics
are grouped by game. Yes/No, totals and handicap inputs follow the selected
category. See the [market catalogue and sources](../app/MARKET_CATALOG.md).

Results are entered manually; original bookmaker rules still determine settlement.
For a nonstandard settlement, enable **Set profit / loss manually** and enter net profit/loss after subtracting the stake. With 50 staked and 65 returned enter +15; with 40 returned enter −10. A Won/Lost result and an explicit amount are required; 0 is valid.
Existing records remain readable. Older AURUM versions may reject new market
types, particularly in accumulators; retain a pre-update copy before downgrading.


## Beta 10 updates and appearance

Classic and Court are selected beside the AURUM logo. Each remembers its accent.
Theme transitions respect reduced-motion preferences. Settings, Profit chart
and Studio also close with a click outside; an open selection menu is dismissed
first. The journal and exports retain their existing accounting.

Settings offers optional automatic and manual update checks. In Beta 14, downloads and restart installation happen inside AURUM. Earlier versions still open the browser. Install Beta 14 manually once. [Update guide](UPDATES.md).


## Update checks after the account rename

Beta 11 and later use the current GitHub repository directly. On the first run,
old update metadata is refreshed while automatic-check and skip preferences are
retained. Beta 13 keeps that correction.

Beta 13 and earlier can offer Beta 14, but still use a browser download and manual replacement. Install Beta 14 manually once; later releases can use the integrated updater.

## Faster entry and drafts in Beta 13

For new bets, **Save & next bet** waits for confirmed storage, then opens a fresh
form with the same date and sport/market context. Actual selections, lines, odds,
results and manual settlements are cleared; stake uses your saved default.

Use the star in a market menu, or F2 for its highlighted option, to manage
favourites. Up to five recently saved markets are shown for that sport/context.
Tab/Shift+Tab move between fields; arrows/Enter choose suggestions.
Ctrl+Shift+Enter adds an accumulator leg. Invalid inputs in singles and
accumulators get their own red border and inline explanation; correcting the
value clears the mark. The entire leg is not outlined.

Closing an unfinished entry preserves a local draft. Resume or Discard appears
above the entry area. Nothing becomes a journal bet until you save it. A changed
source record cannot be overwritten by an old edit draft. See [entry details](ENTRY_WORKFLOW.md)
and [complete backup details](BACKUP.md) for included data and restore behaviour.

## Beta 14 statistics and Studio

The Statistics button has independent periods and sport/bet-type filters. Share in Studio keeps that selection. Studio offers explicit date controls, immediate previews and a statistics template. [Definitions](STATISTICS.md). New bets show today without selecting an input.

For later updates choose Download update, then Restart now. The program folder must be writable. Saving must succeed before restart. [Full flow and recovery](UPDATES.md).
