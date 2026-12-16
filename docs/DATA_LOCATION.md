# Data location · Beta 13

The normal Windows data root is:

```text
%LOCALAPPDATA%\AURUM-Bet-Tracker
```

The journal remains `Daten\journal.json` inside it. Player Props, ladders,
settings, entry drafts/favourite markets, research bookmarks, local backups,
restore markers, logs and browser profiles remain in their existing relative
subfolders. This is a directory-name migration, not a financial recalculation.

## Automatic migration

Close every AURUM window before updating. Keep a copy of the entire existing
folder, then replace the executable. At first startup the app holds the same
instance mutex as older public versions, inspects all known roots and renames
one complete old directory before opening logs, data or WebView2 profiles:

- `AURUM . Wettjournal` → `AURUM-Bet-Tracker`.
- Older `AURUM-Desktop` → `AURUM-Bet-Tracker`.

The move stays on the same volume. It preserves the complete tree rather than
copying selected files, including unknown user files and empty subfolders. A
confirmed empty destination can be removed; a directory gaining files meanwhile
cannot be recursively deleted. Failed moves preserve the original data and stop
startup instead of opening an empty journal. File locks may require closing all
AURUM/WebView2 processes and trying again.

| Existing folders | Behaviour |
| --- | --- |
| None, or only empty folders | Use/create the clean root |
| Only the new root contains data | Reuse it |
| Exactly one old root contains data | Rename the whole root; ignore empty siblings |
| Several roots contain data | Stop and list the paths; change none of them |
| A known root is a file or symbolic link | Stop without following/moving it |

After migration keep using the new executable. Older versions do not know the
new path and may create an independent old folder. Conflicting histories are
never selected by modification date or merged automatically.

Private test directories, such as `AURUM Testlabor Eingabe`, are not adopted.
Portable EXEs may live anywhere convenient; the data location is independent of
the program folder. The manual complete-backup format uses relative domain IDs,
so existing backups and interrupted-restore markers remain usable after the move.
A complete backup deliberately excludes website logins; directory migration moves
browser profiles locally as part of the complete tree. Provider session expiry
and authentication rules still apply.

## Deutsch

Der normale Datenordner heißt ab dieser Fassung
`%LOCALAPPDATA%\AURUM-Bet-Tracker`. Vorhandene Daten aus `AURUM . Wettjournal`
oder dem älteren `AURUM-Desktop` ziehen beim ersten Start vollständig um. Dazu
gehören Wetten, Backups, Zähler, Leiterpläne, Entwürfe, Einstellungen,
Analyseseiten und Browserprofile. Das Journalformat und die Berechnungen bleiben
unverändert. Vorher AURUM schließen und den gesamten bisherigen Ordner kopieren.

Bei mehreren gefüllten Beständen stoppt die App und nennt die Pfade; sie rät
keinen vermeintlich neueren Stand und überschreibt nichts. Auch ein fehlgeschlagenes
Umbenennen startet kein leeres Journal. Leere alte Nebenordner stören einen
eindeutigen Bestand nicht. Nach dem Umzug die neue EXE verwenden. Private
Testordner bleiben getrennt. Website-Anmeldungen können wegen der Regeln der
jeweiligen Anbieter unabhängig vom Ordnerumzug erneut erforderlich sein.
