# Entry workflow · Beta 13

Available in AURUM v0.1.0-beta.13. It uses the normal application data directory.
Private entry-test folders remain separate and are not adopted automatically.

## Deutsch

- **Speichern & nächste Wette:** erst nach bestätigter Speicherung erscheint
  eine neue, leere Eingabe. Datum, Sportart und passender Wettmarkt bleiben als
  Kontext erhalten. Partie/Spieler, Tipp, Linie, Quote, Ergebnis und manuelle
  Abrechnung werden zurückgesetzt. Der Einsatz verwendet deine normale
  Voreinstellung. Bei Kombis starten zwei leere Tipps mit passendem Kontext.
  Bearbeiten bietet weiterhin nur Speichern, damit keine Kopie entsteht.
- **Favoriten und letzte Märkte:** Stern im geöffneten Wettmarktmenü, alternativ
  F2 für den hervorgehobenen Eintrag. Favoriten stehen oben, danach bis zu fünf
  zuletzt erfolgreich gespeicherte Märkte pro Sportart und Wettbezug. Die Suche
  bleibt verfügbar. Favoriten wählen keinen Tipp und speichern keine Wette.
- **Entwürfe:** unvollständige Eingaben werden lokal, getrennt von Wetten,
  gesichert. Nach Schließen des Formulars oder einem Neustart erscheinen
  Fortsetzen und Verwerfen. Schließen/Abbrechen des Formulars bewahrt den
  Entwurf; Verwerfen entfernt ihn ausdrücklich. Änderungen an bestehenden
  Wetten werden erst beim normalen Speichern wirksam. Wurde die gespeicherte
  Wette inzwischen geändert, überschreibt ein alter Entwurf sie nicht.
- **Kombi und Tastatur:** Tab/Shift+Tab wechseln Felder. Pfeile und Enter wählen
  Vorschläge; getippte Marktsuchen werden mit Tab übernommen. Gruppen aus
  Richtung-/Ergebnis-Buttons sind je ein Tab-Stopp mit Pfeiltastenbedienung.
  Strg+Umschalt+Enter ergänzt einen Tipp. Beim Entfernen bleiben die anderen
  Eingaben erhalten. Bei Einzelwetten und Kombis wird ausschließlich das fehlerhafte Eingabefeld rot markiert. Die konkrete Meldung steht direkt darunter; nach gültiger Korrektur verschwindet sie.

Zum Ausprobieren zwei Wetten nacheinander erfassen, einen Markt favorisieren und
eine unvollständige Kombi nach einem App-Neustart fortsetzen. Die Demo bleibt von
den echten Daten getrennt; Demo-Entwürfe sind nur für die laufende Sitzung.

## English

Save & next bet waits for the journal write acknowledgement before opening a
fresh form. Only date and sport/market context are retained; actual selections,
quotes, results and manual settlements are cleared. Stake follows the normal
saved default. Editing cannot create an accidental copy.

Market favourites use the star or F2. Context-specific recent markets update only
after a successful journal save. Drafts are local non-bet data. Resume/discard
controls preserve unfinished single and accumulator entries across app restarts.
A reserved new-record ID prevents duplicate creation if the app stops between a
successful journal write and clearing its old draft. Conflicting edit drafts
cannot overwrite a record that changed after the draft was made.

All new entry preferences and the draft are included in complete backups.
Older complete backups without this area preserve current entry preferences.
Demo activity has its own transient state. A native close handshake flushes the
latest draft before ordinary window teardown; a failed write keeps the window
open, with an explicit native force-close option after a failed or delayed response.

## Validation and limits

UI scenarios and real Chromium cover save/rejected writes, context and fresh
fields, favourites/recent markets, keyboard selection and traversal, field-level
errors, draft persistence/resumption/discard and close flush. Native tests use an
actual UI-generated fixture and cover revisions, damaged files, validation and
complete-backup inclusion. Windows x64 cross-build/static resource checks do not
claim an actual Windows launch. No screenshot import is included.

## Field-level validation correction

Validation errors carry a field key and, for accumulator legs, the owning leg ID.
The UI marks the actual input, including custom select/date controls, and adds a
local accessible explanation. Whole-leg error borders are removed. A corrected
input clears without saving; a filesystem error remains a general save error.
The same single-bet assembly is used for submitting and checking corrections.
Bet accounting, schemas and the separate test data directory are unchanged.

## Private Test 15

A saved entry remembers its sport and match/player context for the next normal New bet action, as well as Save & next. **Copy as a new bet** creates a fresh ID, uses today’s bet date, clears settlement date/manual outcome, and keeps prices/selections available for review. A copied accumulator has new leg IDs and open leg results. No reusable input-template feature is added.

Linked Player Props open their exact journal bet; for accumulator legs the matching leg is focused. A tracker-only prop can prefill a new incomplete journal entry. This does not automatically create a journal bet, remove the original observation, or settle a counter.
