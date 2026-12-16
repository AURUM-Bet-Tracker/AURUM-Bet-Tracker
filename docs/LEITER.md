# Leiter · Ladder

[Deutsch](#deutsch) · [English](#english)

Beta 12 · [Versionshinweise / Release notes](../RELEASE_NOTES.md)

## Deutsch

Der Reiter **Leiter** ist ein eigenständiger Planer mit manuell abgehaktem Fortschritt. Er enthält keine Partien und verändert weder Wetten noch Kennzahlen, Kalender, Profitchart, CSV oder Studio des Journals. Es werden keine Wetten platziert und keine Buchmacher-Auszahlungen ausgelöst.

1. Wähle eine Startvorlage **1,30** oder **1,50**, oder gib in der langen Zeile darunter deine eigene Quote ein und klicke **Mit eigener Quote starten**. Die Vorlagen legen keine feste Variante fest.
2. Gib einen Namen, Startbetrag und Zielbetrag ein. **Deine Quote pro Stufe** ist frei wählbar (1,01 bis 10; bis zu vier Nachkommastellen). Sie ist die Standardquote des Plans; abweichende Einzelquoten bleiben möglich. Das Ziel und die Checkpoint-Beträge skalieren zunächst mit dem Startbetrag.
3. Unter **Wann etwas beiseitelegen? Checkpoints anpassen** kannst du Auszahlungsschwellen und die jeweils beiseitezulegenden Beträge ändern. Die Vorschau zeigt die neu berechnete Stufenzahl.
4. Klicke **Plan speichern**. Der nächste Schritt zeigt **Nächster Einsatz**, **Nach Gewinn · inkl. Einsatz** und **Davon beiseitelegen**. Die vollständige Tabelle liegt unter **Alle Stufen und Checkpoints ansehen**.
5. Hake eine Stufe erst nach einem tatsächlichen Gewinn ab. An Checkpoints bestätigt derselbe Button auch das Beiseitelegen. **Letzte Stufe zurück** korrigiert versehentliche Klicks.

### Einzelne Stufen mit abweichender Quote

Klicke in der Stufenliste auf die **Quote**. Im ausklappenden Editor kannst du die tatsächliche Quote dieser Stufe eingeben, etwa 1,42 statt 1,50. Die Vorschau zeigt Auszahlung, Folgeeinsatz und Stufenzahl. Erst **Quote speichern** übernimmt die Änderung. **Standardquote verwenden** entfernt die einzelne Abweichung wieder.

Alle nachfolgenden Einsätze und Kapital-Checkpoints werden neu berechnet. Frühere Stufen bleiben gleich, wenn du eine spätere Stufe änderst. Auch abgehakte Stufen sind korrigierbar; dabei verändern sich gegebenenfalls das aktuelle Guthaben und die als gesichert markierten Beträge. Die Anzahl abgehakter Stufen wird nicht stillschweigend gekürzt. Würde eine Korrektur den Plan vor bereits abgehakten Stufen beenden, musst du zuerst die betroffenen letzten Stufen zurücknehmen. Entfällt durch ein früher erreichtes Ziel eine spätere Einzelquote, zeigt die Vorschau das vor dem Speichern an.

Abweichende Quoten bleiben beim Zurücknehmen einer Stufe erhalten. Beim Neustart bleiben alle gespeicherten Einzelquoten erhalten. Bisherige Leiterdateien werden automatisch eingelesen; Änderungen werden im neuen Leiterformat 2 gespeichert. Die vorherige Datei wird vor dem Schreiben gesichert. Die erste Leiter-Testversion kann Format 2 nicht bearbeiten.

Änderungen an Startbetrag, Grundquote und Checkpoints erfordern weiterhin das Zurücksetzen des Fortschritts. Mehrere getrennte Leitern sind möglich. Eine gescheiterte oder beendete Leiter lässt sich löschen oder zurücksetzen; es wird kein Gewinn oder Verlust im Journal erzeugt.

### Vorlagen und Rechnung

Die Startvorlagen 1,30 und 1,50 verwenden dieselben Kapital-Schwellen relativ zum Startbetrag. Eigene Quoten ändern die Rechnung, ohne eine Variante auswählen zu müssen. Die Quote bestimmt, auf welchen Stufen diese erreicht werden. Der 1,30-Plan ist eine abgeleitete Vorlage, keine offizielle Spielregel oder Gewinnprognose.

Bei **5 € Start** und unveränderter Quote:

| Auszahlung ab | Beiseitelegen | Stufe bei 1,50 | Stufe bei 1,30 |
| ---: | ---: | ---: | ---: |
| 25,30 € | 5,00 € | 4 | 7 |
| 45,67 € | 5,00 € | 6 | 10 |
| 137,25 € | 7,25 € | 9 | 14 |
| 195,00 € | 15,00 € | 10 | 16 |
| 270,00 € | 20,00 € | 11 | 17 |
| 375,00 € | 41,00 € | 12 | 19 |

Das Ziel ist standardmäßig das 100,2-Fache des Startbetrags **nach** dem Beiseitelegen. Jede Stufe berechnet `Einsatz × Quote`, abgerundet auf volle Cent. Checkpoint-Beträge werden danach abgezogen. Dadurch bleiben bei 1,50 nach 13 erfolgreich abgehakten Stufen 501,00 € in der Leiter, bei 1,30 nach 20 Stufen 553,41 €. Jeweils 93,25 € sind dann als beiseitegelegt markiert. Tatsächliche Quoten, Ergebnisse und Auszahlungen werden nicht automatisch geprüft.

### Speicherung und Backups

```text
%LOCALAPPDATA%\AURUM-Bet-Tracker\Leiter\leitern.json
```

Die eigene Leiterdatei wird nach jeder bestätigten Änderung gespeichert. Ein fehlgeschlagener Schreibvorgang wird angezeigt und übernimmt den Fortschritt nicht. Vorige Stände liegen im Unterordner `Backups`. Die Datei ist lokal und unverschlüsselt, wie das Journal.

Die separaten Export-/Import-Buttons entfallen aus der Leiteransicht. Die automatische lokale Speicherung und die vorherigen Dateistände bleiben erhalten; bei einem Ladefehler ist weiterhin eine Wiederherstellung des vorherigen Leiterstands möglich. Ein Journal-JSON-Backup enthält keine Leiterpläne. Für einen manuellen Umzug kann der separate Leiterordner bei geschlossenem AURUM mitkopiert werden. Die Demo speichert Leiteränderungen nur für die aktuelle Demo-Sitzung.

Beta 12 behält die Leiterdatei, ihre Rechnung und die Trennung vom Journal bei.

## English

The **Ladder** tab is a separate planner with manually checked progress. It contains no fixtures and does not affect journal bets, statistics, calendar, profit chart, CSV or Studio. It does not place bets or transfer money.

Choose a **1.30** or **1.50** starting template, or enter any supported odds in the full-width row below and select **Start with my odds**. Templates are shortcuts, not fixed variants. In the editor, **Your odds per stage** is freely editable (1.01 to 10, up to four decimal places). Enter a name, starting stake and target, then select **Save plan**. The goal and checkpoint amounts initially scale with your starting stake. Expand **When to set money aside · adjust checkpoints** to customize them. The next-stage panel separates the next stake, return including stake after a win, and amount to set aside. Expand **View all stages and checkpoints** for the full table and individual odds. Only check off stages after an actual win; at a checkpoint the same action also marks the reserve as set aside. Undo reverses the last step. Reset progress before editing a saved plan.

**Custom odds per stage:** click the odds in a row to open its inline editor. Enter the actual odds, preview the payout and next stake, then save. **Use default odds** removes that stage’s override. Later stakes and checkpoints update automatically. Completed stages can also be corrected, including amounts marked as set aside; the completed-stage count is never silently shortened. If a change would end the plan before completed stages, undo those last stages first. The preview also flags later custom odds removed by reaching the target sooner. Undo retains the stage’s custom odds. Restarts retain all saved odds.

Existing version-1 ladder files are read automatically; saves now use ladder format 2, which the first test build cannot edit. The original file is backed up before saving. General plan changes still require progress to be reset.

Both templates use the same capital thresholds relative to the starting stake. Odds determine when those levels are reached. For a €5 start, the threshold/reserve pairs are €25.30/€5, €45.67/€5, €137.25/€7.25, €195/€15, €270/€20 and €375/€41. At 1.50 these occur on stages 4, 6, 9, 10, 11 and 12; at 1.30 on stages 7, 10, 14, 16, 17 and 19. The default goal is 100.2 times the starting stake after reserves. Each payout is rounded **down** to whole cents before the reserve is deducted. The €5 examples take 13 stages at 1.50 or 20 at 1.30. This is a planning template, not a prediction or a safety guarantee.

Plans and progress are stored separately in `%LOCALAPPDATA%\AURUM-Bet-Tracker\Leiter\leitern.json`, with local previous snapshots in `Leiter\Backups`. The file is not encrypted. Manual ladder export/import controls have been removed from the planner. Automatic local saves and recovery snapshots remain. From Beta 13 the complete backup in Settings includes ladders, journal and other supported areas in one file. Older journal-only backups do not contain ladders. Demo changes are temporary. Failed writes preserve the previous accepted progress.

Beta 12 retains existing ladder files, arithmetic and separation from journal accounting.
