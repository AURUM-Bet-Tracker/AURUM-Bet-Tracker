Faster bet entry, resumable drafts and one complete backup.

## New and improved

- **Save & next bet:** open a fresh entry after a confirmed save, retaining the date and sport/market context. Picks, lines, odds, results and manual settlements are cleared; stake follows your saved default.
- **Favourite and recent markets:** use the star or F2 to manage favourites. Find up to five recently saved markets for each sport and match/player context.
- **Resume or discard drafts:** unfinished single and accumulator entries are stored locally across restarts. Closing the form keeps the draft; Discard removes it. Old edit drafts cannot overwrite a record that changed in the meantime.
- **Keyboard entry and precise errors:** Tab/Shift+Tab, arrows/Enter and Ctrl+Shift+Enter for another accumulator leg. Only the invalid input is marked red, with an inline explanation and focus on the affected field.
- **Cleaner data path:** `%LOCALAPPDATA%\AURUM-Bet-Tracker` replaces the previous public folder names. The complete existing folder moves automatically before files are opened; multiple nonempty roots stop without merging or overwriting.
- **One complete backup:** bets, Player Props/counters, ladders, settings, research bookmarks and entry preferences/drafts in one JSON file. Restore validates all included areas and keeps a local previous-state copy. Website logins/browser sessions are excluded. Older journal-only backups remain importable with a scope notice.
- **Clearer manual settlement:** enable “Set profit / loss manually” and enter the actual net amount after deducting the stake. For example, 50 staked and 65 returned means +15. Zero is accepted; uncheck to use automatic calculation.

Journal accounting is unchanged. Existing files move together to the new data folder. Results and Player Prop counters are still entered manually. Private test-build data stays separate.

**Updating from Beta 12 or earlier:** fully close AURUM, keep a copy of your existing data folder (`AURUM . Wettjournal` or the older `AURUM-Desktop` under LocalAppData), then replace AURUM.exe. The first start migrates it automatically to `AURUM-Bet-Tracker`. After migration, keep using the new EXE. From Beta 13 onward, Settings can export all included areas in one complete backup. New complete backups require Beta 13 or later; keep a pre-update copy before downgrading.

Windows 10/11 · 64-bit · WebView2 Runtime · No installer · v0.1.0-beta.13

## Download verification

AURUM.exe · SHA-256:

```text
1560ddb05ccdc82a03a1b34c242a0ebabe2c0bb9356efb485371917f809ca59e
```

SHA256SUMS.txt also covers the portable ZIP. A matching checksum confirms file identity, not proof of safety.

<details>
<summary>Deutsch</summary>

## Neu und verbessert

- **Speichern & nächste Wette:** nach bestätigter Speicherung direkt eine frische Eingabe öffnen. Datum und Sport-/Marktkontext bleiben erhalten. Tipp, Linie, Quote, Ergebnis und manuelle Abrechnung werden zurückgesetzt; der Einsatz verwendet deine gespeicherte Voreinstellung.
- **Favoriten und letzte Märkte:** Favoriten per Stern oder F2 verwalten. Bis zu fünf zuletzt gespeicherte Märkte je Sportart und Spiel-/Spielerwette direkt finden.
- **Entwürfe fortsetzen oder verwerfen:** unvollständige Einzelwetten und Kombis bleiben über Neustarts lokal erhalten. Formular schließen bewahrt den Entwurf; Verwerfen entfernt ihn. Veraltete Bearbeitungsentwürfe überschreiben keine inzwischen geänderten Wetten.
- **Tastatur und präzise Feldfehler:** Tab/Shift+Tab, Pfeile/Enter und Strg+Umschalt+Enter für einen weiteren Kombi-Tipp. Nur das ungültige Feld wird rot markiert, mit Erklärung direkt darunter und Fokus am betroffenen Feld.
- **Klarer Datenpfad:** `%LOCALAPPDATA%\AURUM-Bet-Tracker` ersetzt die bisherigen öffentlichen Ordnernamen. Der gesamte vorhandene Ordner zieht vor dem Öffnen der Dateien automatisch um. Mehrere gefüllte Bestände werden nicht zusammengeführt oder überschrieben.
- **Eine vollständige Sicherung:** Wetten, Player Props/Zähler, Leiter, Einstellungen, Analyseseiten und Eingabefavoriten/Entwürfe gemeinsam als JSON sichern. Beim Wiederherstellen werden alle enthaltenen Bereiche geprüft und der vorige Gesamtstand lokal gesichert. Website-Anmeldungen/Browser-Sitzungen sind ausgenommen. Ältere Journal-Sicherungen bleiben mit einem Hinweis auf ihren Umfang einlesbar.
- **Klare manuelle Abrechnung:** „Gewinn / Verlust selbst festlegen“ aktivieren und den tatsächlichen Nettobetrag nach Einsatzabzug eintragen. Beispiel: 50 Einsatz und 65 Auszahlung ergeben +15. Auch 0 ist möglich; ohne Haken rechnet AURUM automatisch.

Die Berechnungen bleiben erhalten. Vorhandene Dateien ziehen gemeinsam an den neuen Speicherort um. Ergebnisse und Player-Prop-Zähler werden weiterhin manuell gepflegt. Private Testdaten bleiben getrennt.

**Update von Beta 12 oder älter:** AURUM vollständig schließen, den gesamten bisherigen Datenordner (`AURUM . Wettjournal` oder das ältere `AURUM-Desktop` unter LocalAppData) kopieren und AURUM.exe ersetzen. Beim ersten Start zieht er automatisch nach `AURUM-Bet-Tracker` um. Danach die neue EXE weiterverwenden. Ab Beta 13 lassen sich alle enthaltenen Bereiche gemeinsam über die Einstellungen sichern. Neue Gesamtsicherungen benötigen Beta 13 oder neuer; vor einem Downgrade einen Stand vor dem Update aufbewahren.

Windows 10/11 · 64 Bit · WebView2 Runtime · Ohne Setup · v0.1.0-beta.13

Die SHA-256-Prüfsumme steht oben; SHA256SUMS.txt enthält auch die portable ZIP. Eine passende Prüfsumme bestätigt die Dateigleichheit, nicht die Sicherheit.

</details>
