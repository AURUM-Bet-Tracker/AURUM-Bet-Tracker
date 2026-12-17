# CSV import / CSV-Import

AURUM `0.1.0-beta.15`. Open **Settings → Import CSV**. Files are read locally. Nothing is imported until the preview is accepted and the native journal save succeeds.

## Supported input

- A header row and one wager per data row, up to 50,000 rows and 12 MB. CSV/TSV text, not Excel workbooks or PDFs.
- Comma, semicolon or tab; standard quoted cells, doubled quotes and embedded line breaks. UTF-8, Windows-1252 or UTF-16 LE can be selected. An Excel `sep=` preamble is supported.
- Explicit ISO year-month-day, day/month/year or month/day/year. Dates are not guessed. Timestamps retain their written calendar date; there is no timezone conversion.
- Explicit decimal separator for money, including validated thousands groups. Money must have at most two decimal places. Decimal or American file odds (positive prices may omit +) are selected independently of the app’s display preference.
- Required mappings: bet date, event/player, selection, stake and odds. Sport and status can be mapped; an unmapped sport defaults to the chosen category, an unmapped result to Open.
- Common English/German headings are suggested. Unknown result/sport values can be mapped explicitly. “Football” is intentionally ambiguous; select Soccer/Fußball or another supported category yourself.
- Optional mappings include net profit, return, bookmaker, notes, source ID and the existing AURUM structured accumulator fields. This retains imported details without adding bookmaker/note controls to the bet form.

An external accumulator can be imported with structured legs in the mapped JSON column. AURUM exports include this information. A platform CSV containing only a combined text description, or several rows per ticket without structured legs, needs a specific adapter; AURUM does not invent selections or silently turn it into a single. No named platform’s proprietary format is certified without a real sample.

## Review and safety

The preview shows valid rows, errors with line numbers, skipped duplicates and the first 20 interpreted bets. Any invalid row blocks the whole import. Correct the file or mapping before continuing; there is no silent partial import. Return and profit columns must agree if both are mapped. A different currency blocks the row; there is no exchange-rate conversion. Zero-stake/free-bet rows need an explicitly supported accounting model and are rejected rather than assigned a fabricated stake.

Existing IDs are never overwritten. Similar wagers are skipped by default using date, event, selection, price and stake. This may also flag legitimate repeated wagers; inspect the preview and explicitly allow similar additional wagers if intended. Duplicate IDs with conflicting details remain an error. Reimporting a newer result does not update an existing bet automatically.

All accepted rows are appended in one journal save. A failed save keeps the preview available for retry and leaves existing bets intact. The journal’s existing revision checks and native backups still apply. Import does not change language, currency, odds preference or existing dates.

## Deutsch

**Einstellungen → CSV importieren** öffnen, Datei wählen und die vorgeschlagene Spaltenzuordnung prüfen. Datumsformat, Dezimalzeichen, Zeichenkodierung und Quotenformat der Datei ausdrücklich auswählen. Nicht erkannte Sport-/Ergebniswerte zuordnen. Weitere Felder liegen unter **Weitere Spalten (optional)**.

Die Vorschau zeigt Fehler und übersprungene Dubletten. Erst eine fehlerfreie Vorschau lässt sich gemeinsam übernehmen. Bestehende Wetten werden nicht überschrieben; abweichende Währungen werden nicht umgerechnet. Bei fehlgeschlagener Speicherung kann derselbe Import erneut versucht werden.

Unterstützt werden tabellarische CSV-/TSV-Dateien mit einer Wette pro Zeile. Kombis brauchen strukturierte einzelne Tipps. Reine Sammeltexte und plattformspezifische Mehrzeilen-Scheine lassen sich ohne konkreten Adapter nicht zuverlässig zerlegen. Für eine verbindliche Prüfung eines bestimmten Plattformexports ist eine echte Beispieldatei erforderlich.
