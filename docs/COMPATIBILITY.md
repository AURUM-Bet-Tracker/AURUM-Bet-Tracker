# Beta 15 compatibility / Kompatibilität

AURUM v0.1.0-beta.15 reads journal formats 1–6 and writes format 6. The public data folder remains `%LOCALAPPDATA%\AURUM-Bet-Tracker`. Existing bet amounts, IDs and canonical decimal odds are preserved. On the first native save that upgrades an older journal format, the original bytes are retained in a migration snapshot; a failed snapshot aborts the write.

Export and keep a complete backup before updating. Beta 14 and older reject format 6. Do not copy a new journal back into an older app; restore the original complete backup if you need to return to the older version.

Entry and all reports use the bet date. No separate settlement-date field or reporting-date setting is shown. Optional date metadata from the private Beta 15 test remains readable in JSON backups, but does not affect reporting or hide records. New results do not generate that metadata. Copies clear it with the other outcome fields.

A fresh installation starts setup in English and offers decimal/American odds. Saved languages remain unchanged. The preference affects odds input and display; canonical decimal prices and cash results are unchanged. Importing a complete backup restores its settings; importing CSV only appends the previewed bets.

The private test folder `AURUM Testlabor Beta15` stays separate. This production build uses the public journal; it does not automatically move private test data. Export a complete backup from the private test and explicitly import it only if you intend to use that entire test state. Research-site login sessions are excluded from backups.

## Deutsch

Vor dem Update eine vollständige Sicherung exportieren und behalten. Beta 15 liest die bisherigen Datenformate und schreibt Format 6. Beta 14 und ältere Versionen können neue Speicherstände nicht öffnen. Für eine Rückkehr die ursprüngliche vollständige Sicherung verwenden.

Der Datenordner bleibt `%LOCALAPPDATA%\AURUM-Bet-Tracker`. Eingabe und Auswertung richten sich nach dem Wettdatum. Es gibt kein separates Abrechnungsdatum und keine zweite Datumsbasis. Eventuell vorhandene Datumsmetadaten aus der privaten Testversion bleiben in JSON lesbar, blenden aber keine Wetten aus.

Die Ersteinrichtung beginnt auf Englisch; gespeicherte Spracheinstellungen bleiben erhalten. Dezimal- oder amerikanische Quoten bei der Einrichtung oder später in den Einstellungen wählen. Gespeicherte Dezimalquoten und Geldbeträge werden durch den Formatwechsel nicht verändert.
