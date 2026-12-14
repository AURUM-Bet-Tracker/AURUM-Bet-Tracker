# Player Prop Tracker Player Props

[Deutsch](#deutsch) · [English](#english)

## Deutsch

Der Reiter **Live** zeigt offene Basketball-Spielerwetten aus dem Journal, einschließlich offener Tipps aus Kombiwetten. Es gibt keinen automatischen Datenfeed und keine automatische Abrechnung. Die Zähler sind manuelle Zwischenstände, keine bestätigten Ergebnisse.

- **+ / −** verändert einen Wert um eins. Die Zahl lässt sich auch direkt eintippen und mit Enter oder beim Verlassen des Felds übernehmen.
- Punkte, Rebounds, Assists, Dreier, Steals, Blocks und Ballverluste haben passende Zähler. **PAR** addiert Punkte, Assists und Rebounds; **Assists + Rebounds** addiert diese beiden Werte.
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

**Live-Backup** und **Backup einlesen** exportieren bzw. ersetzen nur die Live-Zähler und manuell hinterlegten Trikotnummern. Das normale Journal-Backup und die Leiter-Sicherung sind getrennt. Eine Demo verwendet eigene temporäre Live-Zähler; dein tatsächlicher Live-Datenstand bleibt unverändert. Daten nicht mehr sichtbarer Tipps werden für spätere Korrekturen aufbewahrt.

### NBA-Spielervorschläge

Bei Basketball-Spielerwetten schlägt AURUM während der Namenseingabe passende NBA-Kaderspieler mit Team und Trikotnummer vor. Das funktioniert in Einzelwetten, in jedem Spieler-Tipp einer Kombiwette und beim Bearbeiten. Die Auswahl ist freiwillig: Freie Namen und Spieler anderer Ligen bleiben möglich.

Die Liste enthält **525 Kaderspieler aller 30 Teams**, einschließlich Two-Way-Spielern und verletzten Kaderspielern. Unterschriebene Rookies sind enthalten; freie Spieler, entlassene Spieler und ununterschriebene Draftrechte gehören nicht zum Kader. **Stand: 14.12.2026.** Das ist ein geprüfter, datierter Kaderstand, keine Echtzeit-Spielerliste und keine Aussage über die Spielbereitschaft am heutigen Abend.

- Mit Maus oder Pfeiltasten auswählen; **Enter** übernimmt den Spieler. **Escape** schließt zuerst die Vorschläge und lässt das Bearbeitungsfenster offen. **Tab** übernimmt keinen Vorschlag automatisch.
- Namen ohne Akzente funktionieren, z. B. `Jokic`, `Doncic` oder `Poeltl`. Namen wie `V. J.` lassen sich auch als `VJ` suchen.
- Die Auswahl übernimmt beispielsweise `Jayson Tatum #0`. Dadurch erscheinen Name und Nummer auch im Live-Reiter und auf den vorhandenen PNG-Wettscheinen. `0` und `00` bleiben verschieden.
- Bestehende Wetten werden nicht im Hintergrund anhand neuer Kaderdaten umbenannt oder umnummeriert. Eine gespeicherte Auswahl bleibt Teil deines Journals, bis du sie ausdrücklich bearbeitest.

Der Katalog wurde aus den frei lizenzierten Wikipedia-Kaderlisten erstellt und mit weiteren Quellen abgeglichen. Es wurde keine NBA-Datenbank oder NBA-API zur Erstellung benutzt. Die Suche läuft vollständig offline; Eingaben werden nicht an Wikipedia oder einen anderen Anbieter gesendet. Es werden keine Spielerfotos oder Teamlogos mitgeliefert.

Der separat gekennzeichnete Datensatz steht unter **CC BY-SA 4.0**, die ursprüngliche AURUM-Software weiterhin unter MIT. [Quellen, Autorenangaben und Abgleich](ROSTER-SOURCES.md) · [Lizenz](../Lizenzen/NBA-Roster-CC-BY-SA-4.0.txt). Der Katalog wird mit künftigen Programmversionen aktualisiert; diese Testversion besitzt keinen automatischen Kader-Update-Dienst.

## English

**Live** displays open basketball player props from the journal, including open accumulator legs. Counters are **manual**, with no live feed or automatic settlement. Use +/− or enter a whole number directly. PAR sums points, assists and rebounds; assists + rebounds sums those two stats. Other supported markets have their own counters. Reaching a line is an in-progress indicator, not a confirmed betting result.

Each pick keeps independent counters, even when the same player appears in several picks. No game identity is inferred from a name. The All open picks / Today filter is independent of tracker filters. Set a jersey number on a card, or append ` #0` to a basketball player name when entering the bet. Both `0` and `00` are preserved. The original, team-coloured jersey artwork appears on the live card and player pick/result PNGs. No team marks or player photographs are included. Live counter values never become official settlement results on exported slips.

Data lives separately in `%LOCALAPPDATA%\AURUM . Wettjournal\Live\live.json`, with prior snapshots under `Live\Backups`. The local file is unencrypted. Rapid taps are saved in order; an unsuccessful write restores the last acknowledged state and displays an error. Live backup export/import affects only counters and manual jersey numbers. Export a separate journal and ladder backup to preserve those too. Demo counters are temporary and do not write to the real live file.

**NBA suggestions are included** for basketball player inputs in singles, accumulator legs and the edit dialog. The offline snapshot covers 525 roster players across all 30 teams, checked on 14 December 2026. It includes signed rookies, two-way players and injured roster members, and excludes free agents, waived players and unsigned draft rights. Roster membership is not game-day availability.

Choose with a click or arrow keys and Enter. Escape closes suggestions before the editor; Tab keeps the typed value. Accent-insensitive and compact-name searches are supported. Selecting a result uses the existing name field, e.g. `Jayson Tatum #0`; that saved number appears on Live cards and PNG exports. Existing saved bets are never silently renamed or renumbered when the catalogue changes. You can still type any player manually.

The dataset is adapted from Wikipedia’s freely licensed current-roster templates and cross-checked against other sources. No NBA database/API was used to generate it. Typing requires no network calls, API key or subscription. No player photos or team logos are included. The separate roster dataset is CC BY-SA 4.0; original application code remains MIT. See [sources and attribution](ROSTER-SOURCES.md). This is a dated snapshot updated with future app versions, not an automatic live roster feed.

## Team jerseys / Team-Trikots

Team colours and simple patterns now appear in suggestions, Live and player pick/result PNGs. Unknown or ambiguous names keep a neutral jersey. See [Team jerseys](TEAM-JERSEYS.md) for matching rules, sources and limitations.

## Navigation

The tab is labelled **Player Props**, and its page title is **Player Prop Tracker**. It contains manual counters, not a live-data service.

Der Reiter heißt **Player Props**, die Seite **Player Prop Tracker**. Werte werden weiterhin manuell nachgeführt; es werden keine Live-Daten automatisch abgerufen.
