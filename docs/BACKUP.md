# Complete backups · Beta 13

Available from AURUM v0.1.0-beta.13. Earlier executables retain their journal-only
JSON export; the new complete format is not read by Beta 12 and earlier.

In Settings, **Backup exportieren / Export backup** creates one JSON file.
**Backup hochladen / Import backup** reads it and asks for confirmation before
replacing the saved state. A complete restore replaces all included areas; it
does not merge records. Existing journal-only files retain the legacy
merge/replace choice and show that the other areas are unaffected.

| Included | Contents |
| --- | --- |
| Journal | Bets, accumulator legs, results, net corrections, currency, language, accent, design and stake favourites |
| Player Props | Custom tracker entries, counter values and entered jersey numbers |
| Ladder | Plans, checkpoints, completed stages and individual stage odds |
| Research | Saved sites, descriptions and ordering |
| Updates | Automatic-check choice and skipped release |
| Entry workflow | Favourite/recent markets and an unfinished editor draft |

Website credentials, cookies and login sessions are deliberately excluded.
Browser cache, logs, bundled roster data and historical recovery files are not
portable journal data. Keep exported files somewhere outside the app data
folder for protection against device loss. JSON backups are not encrypted.

## Restore guarantees and limits

Every included area must be valid; a damaged section prevents the entire import.
The confirmation identifies record counts and currency. Unsaved editor drafts
are discarded after confirmation. No current data is changed by a canceled
preview. A changed destination after preview requires a new preview.

Before replacing fixed files, the native host writes the exact prior file bytes
and existence flags to `Sicherungen/vor-wiederherstellung.json` and a durable
active transaction record. A failed write rolls all six areas back. A remaining
active transaction blocks further writes; the next startup rolls it back before
creating data stores or browser/update services. If startup cannot recover, it
reports the error and does not continue with a mixed state. A failed rollback
allows closing the app so startup recovery can run; it does not trap the user
behind the restore write lock.

The native host drains updater activity before replacing data. Research callbacks
from the old view cannot modify restored settings. A trusted document reload
reinitializes UI models and native revisions. **Vorigen Stand retten / Recover
previous state** can use the prior complete snapshot; if none exists, the older
journal-only recovery copy remains available and is labeled accordingly.

The bundle is `AURUM.Backup`, version 1, bounded to 48 MiB. It includes the source
app version, export time and a demo flag. Imported paths are never used; each
section maps to a fixed local file. Current domain schema validators are reused.
Update network caches and cached release/download URLs are not exported. The
skipped-release version uses the same validator as the update checker.

Demo exports use only demo journal/tracker/ladder state, no real research
bookmarks or updater preferences. They are labeled DEMO. Restore into the real
journal requires leaving demo mode and confirming the demo warning.

Older complete backups without an entry-workflow section preserve current
entry preferences. Older five-area undo markers remain recoverable.

## Manual net settlement

**Gewinn / Verlust selbst festlegen / Set profit / loss manually** is unchecked
by default. Check it for cashout or an actual settlement that differs from the
usual calculation. Enter net profit/loss after subtracting the stake:

- 50 staked and 65 returned → +15.
- 50 staked and 40 returned → −10.
- 50 staked and 50 returned → 0.

Choose Won or Lost first. An empty or invalid active amount cannot be saved.
Uncheck it to restore automatic calculation. The stored accounting schema and
legacy accumulator `settlementMode: cashout` key remain compatible. Older stored
manual amounts, including zero, load with the checkbox checked.

## Validation

Native tests cover complete roundtrip/restart, preferences and counters,
previous-state restore, corrupt and missing sections, invalid URLs, destination
changes, export with damaged source data, interrupted transactions and simulated
write/rollback failures. UI tests cover validation/confirmation/cancellation,
legacy import scope, complete export, manual settlement and reload. Real Chromium
checks the inline native bridge and fresh-document restore flow plus Classic/Court
layouts and German/English. These do not replace testing the actual Windows app.
