# Leiter · Ladder

[Deutsch](#deutsch) · [English](#english)

## Deutsch

Der Reiter **Leiter** ist ein eigenständiger Planer mit manuell abgehaktem Fortschritt. Er enthält keine Partien und verändert weder Wetten noch Kennzahlen, Kalender, Profitchart, CSV oder Studio des Journals. Es werden keine Wetten platziert und keine Buchmacher-Auszahlungen ausgelöst.

1. Wähle die Vorlage **1,30** oder **1,50**.
2. Gib einen Namen, Startbetrag und deine geplante Quote ein. Das Ziel und die Checkpoint-Beträge skalieren zunächst mit dem Startbetrag.
3. Unter **Checkpoints anpassen** kannst du Auszahlungsschwellen und die jeweils beiseitezulegenden Beträge ändern. Die Vorschau zeigt die neu berechnete Stufenzahl.
4. Speichere den Plan. Die nächste Stufe zeigt Einsatz, rechnerische Auszahlung und den nächsten Checkpoint.
5. Hake eine Stufe erst nach ihrem Abschluss ab. An Checkpoints bestätigt derselbe Button auch das Beiseitelegen. **Letzte Stufe zurück** korrigiert versehentliche Klicks.

### Einzelne Stufen mit abweichender Quote

Klicke in der Stufenliste auf die **Quote**. Im ausklappenden Editor kannst du die tatsächliche Quote dieser Stufe eingeben, etwa 1,42 statt 1,50. Die Vorschau zeigt Auszahlung, Folgeeinsatz und Stufenzahl. Erst **Quote speichern** übernimmt die Änderung. **Standardquote verwenden** entfernt die einzelne Abweichung wieder.

Alle nachfolgenden Einsätze und Kapital-Checkpoints werden neu berechnet. Frühere Stufen bleiben gleich, wenn du eine spätere Stufe änderst. Auch abgehakte Stufen sind korrigierbar; dabei verändern sich gegebenenfalls das aktuelle Guthaben und die als gesichert markierten Beträge. Die Anzahl abgehakter Stufen wird nicht stillschweigend gekürzt. Würde eine Korrektur den Plan vor bereits abgehakten Stufen beenden, musst du zuerst die betroffenen letzten Stufen zurücknehmen. Entfällt durch ein früher erreichtes Ziel eine spätere Einzelquote, zeigt die Vorschau das vor dem Speichern an.

Abweichende Quoten bleiben beim Zurücknehmen einer Stufe erhalten. Auch beim Export, Import und Neustart bleiben sie gespeichert. Bisherige Leiterdateien werden automatisch eingelesen; Änderungen werden im neuen Leiterformat 2 gespeichert. Die vorherige Datei wird vor dem Schreiben gesichert. Die erste Leiter-Testversion kann Format 2 nicht bearbeiten.

Änderungen an Startbetrag, Grundquote und Checkpoints erfordern weiterhin das Zurücksetzen des Fortschritts. Mehrere getrennte Leitern sind möglich. Eine gescheiterte oder beendete Leiter lässt sich löschen oder zurücksetzen; es wird kein Gewinn oder Verlust im Journal erzeugt.

### Vorlagen und Rechnung

Beide Varianten verwenden dieselben Kapital-Schwellen relativ zum Startbetrag. Die Quote bestimmt, auf welchen Stufen diese erreicht werden. Der 1,30-Plan ist eine abgeleitete Vorlage, keine offizielle Spielregel oder Gewinnprognose.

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
%LOCALAPPDATA%\AURUM . Wettjournal\Leiter\leitern.json
```

Die eigene Leiterdatei wird nach jeder bestätigten Änderung gespeichert. Ein fehlgeschlagener Schreibvorgang wird angezeigt und übernimmt den Fortschritt nicht. Vorige Stände liegen im Unterordner `Backups`. Die Datei ist lokal und unverschlüsselt, wie das Journal.

**Leiter-Backup** exportiert nur Leitern. **Backup einlesen** ersetzt nur Leitern; Journal-Backups und Leiter-Backups sind absichtlich verschiedene Formate. Sichere beide separat, wenn du beides erhalten möchtest. Die Demo speichert Leiteränderungen nur für die aktuelle Demo-Sitzung.

Zum Testen: bestehendes AURUM vollständig schließen, Test-EXE entpacken und starten. Sie verwendet denselben AURUM-Journalordner. Die neue Leiterdatei ist davon getrennt. Es handelt sich nicht um ein zweites privates Journal. LowkeyPicks bleibt unverändert.

## English

The **Ladder** tab is a separate planner with manually checked progress. It contains no fixtures and does not affect journal bets, statistics, calendar, profit chart, CSV or Studio. It does not place bets or transfer money.

Choose the **1.30** or **1.50** template, enter a name, starting stake and planned odds, then save. The goal and checkpoint amounts initially scale with your starting stake. Expand **Adjust checkpoints** to customize them. The next-stage panel shows the stake, projected payout and next amount to set aside. Check off completed stages; at a checkpoint the same action also marks the reserve as set aside. Undo reverses the last step. Reset progress before editing a saved plan.

**Custom odds per stage:** click the odds in a row to open its inline editor. Enter the actual odds, preview the payout and next stake, then save. **Use default odds** removes that stage’s override. Later stakes and checkpoints update automatically. Completed stages can also be corrected, including amounts marked as set aside; the completed-stage count is never silently shortened. If a change would end the plan before completed stages, undo those last stages first. The preview also flags later custom odds removed by reaching the target sooner. Undo retains the stage’s custom odds. Backups and restarts retain all saved odds.

Existing version-1 ladder files are read automatically; saves now use ladder format 2, which the first test build cannot edit. The original file is backed up before saving. General plan changes still require progress to be reset.

Both templates use the same capital thresholds relative to the starting stake. Odds determine when those levels are reached. For a €5 start, the threshold/reserve pairs are €25.30/€5, €45.67/€5, €137.25/€7.25, €195/€15, €270/€20 and €375/€41. At 1.50 these occur on stages 4, 6, 9, 10, 11 and 12; at 1.30 on stages 7, 10, 14, 16, 17 and 19. The default goal is 100.2 times the starting stake after reserves. Each payout is rounded **down** to whole cents before the reserve is deducted. The €5 examples take 13 stages at 1.50 or 20 at 1.30. This is a planning template, not a prediction or a safety guarantee.

Plans and progress are stored separately in `%LOCALAPPDATA%\AURUM . Wettjournal\Leiter\leitern.json`, with local previous snapshots in `Leiter\Backups`. The file is not encrypted. **Ladder backup** exports only ladders; importing it replaces only ladders. Export a journal backup separately. Demo changes are temporary. Failed writes preserve the previous accepted progress.

Close the existing AURUM process before starting the test executable. The test uses the existing AURUM journal folder plus the separate ladder file. It is not a second private journal. LowkeyPicks is unchanged. This test has not been published to GitHub.
