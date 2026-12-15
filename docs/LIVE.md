# Player Prop Tracker

[Deutsch](#deutsch) · [English](#english)

## Deutsch

Der Reiter **Player Props** zeigt offene Basketball-Spielerwetten aus dem Journal, einschließlich offener Tipps aus Kombiwetten. Es gibt keinen automatischen Datenfeed und keine automatische Abrechnung. Die Zähler sind manuelle Zwischenstände, keine bestätigten Ergebnisse.

- **+ / −** verändert einen Wert um eins. Die Zahl lässt sich auch direkt eintippen und mit Enter oder beim Verlassen des Felds übernehmen.
- Punkte, Rebounds, Assists, Dreier, Steals, Blocks und Ballverluste haben passende Zähler. **PTS+REB+AST** addiert Punkte, Rebounds und Assists; **Assists + Rebounds** addiert diese beiden Werte.
- Der Fortschrittsbalken zeigt den Abstand zur Linie. „Linie erreicht“ bedeutet nicht, dass die Wette bereits endgültig gewonnen ist. Korrekturen und weitere Spielzeit sind möglich.
- Jeder Tipp hat eigene Zähler. Bei demselben Spieler in mehreren Tipps führst du diese getrennt. Es wird kein gemeinsames Spiel oder Match anhand des Namens geraten.
- **Alle offenen Tipps / Heute** filtert nur diese Ansicht. Die Trackerfilter und Statistiken bleiben unabhängig.
- **Trikotnummer anpassen** speichert eine eigene Nummer, einschließlich `0` und `00`. Alternativ lässt sich beim Erfassen ` #0` an den Spielernamen anhängen. Ohne Nummer zeigt das selbst gezeichnete Jersey Initialen. Es enthält keine Teamlogos und keine Spielerfotos.
- Basketball-Spielerwetten erhalten auch beim Teilen/PNG-Export das Jersey. Die ursprünglichen Wettdaten und Geldbeträge werden nicht verändert. Manuelle Live-Zähler erscheinen nicht als offizielles Ergebnis auf dem Wettschein.

### Speicherung

```text
%LOCALAPPDATA%\AURUM . Wettjournal\Live\live.json
```

Jede Zähleränderung wird automatisch in einer eigenen lokalen Datei gespeichert. Schnelle Klicks werden der Reihe nach gespeichert, ohne die letzten Eingaben zu verlieren. Währenddessen steht dort „Live-Zähler werden gespeichert …“. Schlägt das Schreiben fehl, wird der letzte bestätigte Stand wieder angezeigt und eine Fehlermeldung eingeblendet. Vorige Dateistände liegen in `Live\Backups`. Die Datei ist unverschlüsselt, wie das Journal.

**Player Prop hinzufügen** legt einen eigenen Eintrag ausschließlich im Player Prop Tracker an. Spieler, Datum, Wettmarkt, Über/Unter und Linie genügen; Einsatz und Quote werden nicht benötigt. Der Eintrag verändert keine Journalwette, Statistik, Bilanz, Gewinnkurve oder Leiter. Er lässt sich über × wieder entfernen; dabei werden nur seine eigenen Zähler entfernt. Laufende Journalwetten und offene Kombi-Tipps werden weiterhin automatisch angezeigt. Die zusätzlichen Backup-Buttons und der allgemeine Button zum Hinzufügen einer Journalwette entfallen in dieser Ansicht. Eine Demo verwendet eigene temporäre Live-Zähler; dein tatsächlicher Live-Datenstand bleibt unverändert. Daten nicht mehr sichtbarer Tipps werden für spätere Korrekturen aufbewahrt.

### NBA-Spielervorschläge

Bei Basketball-Spielerwetten schlägt AURUM während der Namenseingabe passende NBA-Kaderspieler mit Team und Trikotnummer vor. Das funktioniert in Einzelwetten, in jedem Spieler-Tipp einer Kombiwette und beim Bearbeiten. Die Auswahl ist freiwillig: Freie Namen und Spieler anderer Ligen bleiben möglich.

Die Liste enthält **525 Kaderspieler aller 30 Teams**, einschließlich Two-Way-Spielern und verletzten Kaderspielern. Unterschriebene Rookies sind enthalten; freie Spieler, entlassene Spieler und ununterschriebene Draftrechte gehören nicht zum Kader. **Stand: 14.12.2026.** Das ist ein geprüfter, datierter Kaderstand, keine Echtzeit-Spielerliste und keine Aussage über die Spielbereitschaft am heutigen Abend.

- Mit Maus oder Pfeiltasten auswählen; **Enter** übernimmt den Spieler. **Escape** schließt zuerst die Vorschläge und lässt das Bearbeitungsfenster offen. **Tab** übernimmt keinen Vorschlag automatisch.
- Namen ohne Akzente funktionieren, z. B. `Jokic`, `Doncic` oder `Poeltl`. Namen wie `V. J.` lassen sich auch als `VJ` suchen.
- Die Auswahl übernimmt beispielsweise `Jayson Tatum #0`. Dadurch erscheinen Name und Nummer auch im Live-Reiter und auf den vorhandenen PNG-Wettscheinen. `0` und `00` bleiben verschieden.
- Bestehende Wetten werden nicht im Hintergrund anhand neuer Kaderdaten umbenannt oder umnummeriert. Eine gespeicherte Auswahl bleibt Teil deines Journals, bis du sie ausdrücklich bearbeitest.

Der Katalog wurde aus den frei lizenzierten Wikipedia-Kaderlisten erstellt und mit weiteren Quellen abgeglichen. Es wurde keine NBA-Datenbank oder NBA-API zur Erstellung benutzt. Die Suche läuft vollständig offline; Eingaben werden nicht an Wikipedia oder einen anderen Anbieter gesendet. Es werden keine Spielerfotos oder Teamlogos mitgeliefert.

Der separat gekennzeichnete Datensatz steht unter **CC BY-SA 4.0**, die ursprüngliche AURUM-Software weiterhin unter MIT. [Quellen, Autorenangaben und Abgleich](ROSTER-SOURCES.md) · [Lizenz](../licenses/NBA-Roster-CC-BY-SA-4.0.txt). Der Katalog wird mit künftigen Programmversionen aktualisiert; AURUM besitzt keinen automatischen Kader-Update-Dienst.

## English

**Player Props** displays open basketball player props from the journal, including open accumulator legs. Counters are **manual**, with no live feed or automatic settlement. Use +/− or enter a whole number directly. PTS+REB+AST sums points, rebounds and assists; assists + rebounds sums those two stats. Other supported markets have their own counters. Reaching a line is an in-progress indicator, not a confirmed betting result.

Each pick keeps independent counters, even when the same player appears in several picks. No game identity is inferred from a name. The All open picks / Today filter is independent of tracker filters. Set a jersey number on a card, or append ` #0` to a basketball player name when entering the bet. Both `0` and `00` are preserved. The original, team-coloured jersey artwork appears on the live card and player pick/result PNGs. No team marks or player photographs are included. Live counter values never become official settlement results on exported slips.

Data lives separately in `%LOCALAPPDATA%\AURUM . Wettjournal\Live\live.json`, with prior snapshots under `Live\Backups`. The local file is unencrypted. Rapid taps are saved in order; an unsuccessful write restores the last acknowledged state and displays an error. **Add player prop** creates a custom entry only in Player Prop Tracker. Enter a player, date, market, Over/Under and line, without odds or stake. It never creates or settles a journal bet, and has no effect on statistics, profit charts or ladders. Remove a custom card with × to delete only that entry and its own counters. Pending journal bets and accumulator legs still appear automatically. The redundant backup controls and general add-bet action have been removed from this view. Demo counters are temporary and do not write to the real live file.

**NBA suggestions are included** for basketball player inputs in singles, accumulator legs and the edit dialog. The offline snapshot covers 525 roster players across all 30 teams, checked on 14 December 2026. It includes signed rookies, two-way players and injured roster members, and excludes free agents, waived players and unsigned draft rights. Roster membership is not game-day availability.

Choose with a click or arrow keys and Enter. Escape closes suggestions before the editor; Tab keeps the typed value. Accent-insensitive and compact-name searches are supported. Selecting a result uses the existing name field, e.g. `Jayson Tatum #0`; that saved number appears on Live cards and PNG exports. Existing saved bets are never silently renamed or renumbered when the catalogue changes. You can still type any player manually.

The dataset is adapted from Wikipedia’s freely licensed current-roster templates and cross-checked against other sources. No NBA database/API was used to generate it. Typing requires no network calls, API key or subscription. No player photos or team logos are included. The separate roster dataset is CC BY-SA 4.0; original application code remains MIT. See [sources and attribution](ROSTER-SOURCES.md). This is a dated snapshot updated with future app versions, not an automatic live roster feed.

## Team jerseys / Team-Trikots

Team colours and simple patterns now appear in suggestions, Live and player pick/result PNGs. Unknown or ambiguous names keep a neutral jersey. See [Team jerseys](TEAM-JERSEYS.md) for matching rules, sources and limitations.

## Navigation

The tab is labelled **Player Props**, and its page title is **Player Prop Tracker**. It contains manual counters, not a live-data service.

Der Reiter heißt **Player Props**, die Seite **Player Prop Tracker**. Werte werden weiterhin manuell nachgeführt; es werden keine Live-Daten automatisch abgerufen.

## Beta 8: file compatibility / Dateikompatibilität

Release `0.1.0-beta.8`. Existing version-1 counter files are read without changing their values. New writes use `AURUM.Live` version 2, adding a separate `props` list to the existing `entries`. Existing journals keep their original schema and location. Automatic previous snapshots remain available in `Live\Backups`. Older builds cannot read the version-2 tracker file; this does not change the journal format.

Eigene Props bleiben bis zum Entfernen sichtbar; sie werden nicht automatisch als gewonnen oder verloren abgerechnet. „Heute“ berücksichtigt ihr eingetragenes Datum. Die Demo besitzt eigene temporäre Props und Zähler. Ein fehlgeschlagener Speichervorgang stellt den letzten bestätigten Stand wieder her.


Beta 8 liest sowohl die ursprünglichen Beta-7-Zählerdateien (Format 1) als auch Dateien der Player-Prop-Testversion (Format 2). Die Übernahme benötigt kein Zurücksetzen und keine Wiederherstellung älterer Zähler. Beta 7 kann eine Format-2-Datei fälschlich als beschädigt melden; öffne denselben Datenordner mit Beta 8, statt die Datei zu löschen. Echte beschädigte oder unbekannte Dateien werden weiterhin nicht stillschweigend ersetzt. Für eine zusätzliche Sicherung AURUM vollständig schließen und den Ordner `Live` kopieren.

Beta 8 reads original Beta-7 counter files (format 1) and Player Prop test-build files (format 2). Existing values and manual jersey overrides are retained without a reset or restoring older counters. Beta 7 can incorrectly label a format-2 file as damaged; open the same data folder with Beta 8 rather than deleting the file. Actually damaged or unknown files are not silently replaced. For an extra backup, fully close AURUM and copy its `Live` folder.
