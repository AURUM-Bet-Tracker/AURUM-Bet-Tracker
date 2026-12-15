[English](GUIDE.en.md) · **Deutsch** · [Zur Startseite](README.de.md)

# AURUM · Anleitung

**Dein privates Wettjournal.**
Jede Wette. Jedes Ergebnis.

Windows 10/11 · 64 Bit · Deutsch / English · Kostenlos · Open Source (MIT)

**Version v0.1.0-beta.12** · [Versionshinweise](../RELEASE_NOTES.md)

AURUM ist ein lokales Wettjournal für Einzel- und Kombiwetten. Erfasse deine Tipps, behalte die Bilanz im Blick und sieh im Kalender, wie sich Tage, Monate und dein Jahr entwickelt haben.

## AURUM Studio

Mit **Studio** unter den Kennzahlen gestaltest du eine teilbare Ergebnisgrafik:

| Auswahl | Möglichkeiten |
| :--- | :--- |
| Vorlage | Kalender, Profitkurve oder Bilanz |
| Zeitraum | Tag, Montag–Sonntag oder Monat; unabhängig von den Filtern der Übersicht |
| Format | Beitrag 1080 × 1080 oder Story 1080 × 1920 |
| Darstellung | Journal-Akzent, W grün / L rot / P gelb; Geldbeträge auf Wunsch ausgeblendet |
| Export | Lokale PNG-Datei mit festem AURUM-Branding |

Die Story-Vorlagen haben eigene Layouts mit großen Kennzahlen, lesbaren Karten und einem begrenzten Diagrammbereich. Die Wochenansicht zeigt vollständige deutsche Datumsbereiche, z. B. **07.12.2026 – 13.12.2026**. Die Kurve endet am letzten erfassten Ergebnis im gewählten Zeitraum; der übrige Monat wird nicht künstlich verlängert. „Einpassen“ und „100 %“ helfen beim Prüfen der Vorschau.

Die Bilanzvorlage zeigt zusätzlich die bereits vorhandene ROI-Berechnung: Nettoprofit im Verhältnis zum entschiedenen Einsatz. Ohne entschiedenen Einsatz steht dort ein Strich. Die Grafiken enthalten manuell erfasste Ergebnisse, keinen unabhängigen Leistungsnachweis und keine Prognose.

## Spiel- und Spielerwetten erfassen

Bei **Spielwette** trägst du Heim- und Auswärtsmannschaft getrennt ein. AURUM setzt `Heim - Auswärts` zusammen; auf Exportbildern steht der Bindestrich mittig über dem Tipp. Bei **Spielerwette** gibt es ein einzelnes Namensfeld und passende Spielerstatistiken je Sportart. Für statistische Tipps wählst du Über/Unter und eine Linie. Ergebniswetten heißen **1x2**.

Jeder Tipp einer Kombi hat seine eigene Spiel-/Spielerauswahl. Kompatible Tipps bleiben beim Sportwechsel bestehen; getrennte Entwürfe werden beim Wechsel des Wettbezugs wiederhergestellt. Neue automatische Kombiquoten werden auf zwei Nachkommastellen gerundet. Bei unveränderten alten Scheinen bleibt die historische Genauigkeit erhalten.

Mit der Teilen-Aktion an einer Wette exportierst du einen einzelnen Tipp als PNG. Ausgewertete Wetten haben ein eigenes Ergebnisdesign mit Nettoprofit oder Nettoverlust. Der Export verändert dein Journal nicht und veröffentlicht nichts auf einem sozialen Konto.

## Wettschein-Vorschau · Beta 6

Ein Klick auf Spiel-, Spielername oder Kombititel in der Übersicht öffnet die
teilbare Grafik. **PNG herunterladen** speichert genau dieses Bild. Offene und
abgerechnete Wetten behalten ihre jeweiligen Designs. Der Stift öffnet die
Bearbeitung, das Teilen-Symbol speichert direkt und der separate Tipps-Button
klappt Kombis auf. Schließen per Button, Escape oder Hintergrundklick erhält
Scrollposition und Fokus. Vorschau und Bildexport ändern keine Wettdaten.
Das gespeicherte PNG kannst du selbst in deinem Kanal oder Feed hochladen.

## Funktionen

- **Übersicht:** Wetten, W–L-Bilanz, Trefferquote, Nettoprofit und offene Wetten. Die Kennzahlen folgen deinen Wettfiltern.
- **Einzel- und Kombiwetten:** Erfassen, bearbeiten, teilen und Ergebnisse eintragen. Kombis mit 2–20 Tipps und automatischer Gesamtquote.
- **Kalender:** Tagesergebnisse, Monatsbilanz, Gewinntage und Jahresübersicht. Ein Klick öffnet die Wetten des Tages.
- **Profitverlauf:** Interaktive Kurve mit eigenem Zeitraumfilter und Tageswerten beim Überfahren.
- **Studio:** Eigene Ergebnisgrafiken als PNG erstellen.
- **Personalisierung:** Deutsch/Englisch, Akzentfarben, Journalwährung und eigene Einsatzfavoriten.
- **Analysen:** Eigene Webseiten mit Beschreibung, Tabs und anpassbarer Reihenfolge.
- **Exporte und Sicherungen:** Kalender als PNG/PDF, CSV-Export sowie JSON-Backups und Wiederherstellung.

## Starten

1. Unter **[Releases](https://github.com/LowkeyPicks/AURUM-Bet-Tracker/releases)** eine Version auswählen und **AURUM.exe** herunterladen. Ein gegebenenfalls angebotenes ZIP zuerst entpacken.
2. **AURUM.exe** starten; ein Setup ist nicht erforderlich.
3. Sprache, Akzent und Währung wählen und dein Journal beginnen.

Microsoft Edge WebView2 Runtime muss installiert sein. Diese Microsoft-Komponente stellt die Programmoberfläche dar. Falls sie fehlt, verwende die [offizielle Microsoft-Downloadseite](https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download-section). Ohne Journal erscheint die Ersteinrichtung. Die Demo in den Einstellungen verwendet getrennte Beispieldaten. Das Journal funktioniert offline; externe Analyseseiten benötigen Internet. Die Beta ist nicht digital signiert.

<details>
<summary>Abbildungen zur Einrichtung und ersten Wette</summary>

![AURUM-Ersteinrichtung mit Sprache, Währung und Akzent](assets/start-setup.png)

![AURUM-Wettformular mit getrennten Mannschaftsfeldern](assets/start-entry.png)

Die Beispiele zeigen die englische Programmoberfläche, keine Windows-Sicherheitsdialoge.

</details>

### Windows-Meldungen und Prüfsummen

AURUM Beta 12 ist **nicht digital signiert**. SmartScreen kann bei wenig verbreiteten Dateien oder noch unbekannten Herausgebern warnen. Eine solche Warnung allein entscheidet nicht, ob eine Datei sicher ist. [Erklärung von Microsoft](https://learn.microsoft.com/en-us/windows/security/operating-system-security/virus-and-threat-protection/microsoft-defender-smartscreen/).

1. **AURUM.exe** aus dem [offiziellen Beta-12-Release](https://github.com/LowkeyPicks/AURUM-Bet-Tracker/releases/tag/v0.1.0-beta.12) herunterladen. Repository und Version vor dem Öffnen prüfen.
2. Zeigt Windows eine Warnung wegen einer unbekannten App, öffnet **Weitere Informationen** die Dateidetails. Wenn du die Quelle geprüft hast und fortfahren möchtest, ist gegebenenfalls **Trotzdem ausführen** verfügbar. Sicherheitssoftware nicht deaktivieren.
3. Nennt ein Virenscanner eine konkrete Bedrohung, zunächst stoppen und [die genaue Erkennung melden](https://github.com/LowkeyPicks/AURUM-Bet-Tracker/issues), statt einen reinen Bekanntheits-Hinweis anzunehmen.

#### Download prüfen

Im Release liegt **SHA256SUMS.txt**. Im Ordner mit der heruntergeladenen Datei PowerShell öffnen und ausführen:

```powershell
Get-FileHash .\AURUM.exe -Algorithm SHA256
```

Den vollständigen Hash mit der Release-Prüfsumme vergleichen. Für **v0.1.0-beta.12 / AURUM.exe** lautet er:

```text
8f0a3ef86ffcf6eff0e072eafd657c3bdb608f133e0b54ab3c5cd34276251fe0
```

Ein passender Hash bestätigt, dass die Datei den veröffentlichten Bytes entspricht. Er ist keine digitale Signatur und kein Nachweis von Schadsoftwarefreiheit. Bei einer Abweichung die Datei nicht starten, sondern erneut aus dem offiziellen Release herunterladen.

## Daten und Updates

Das normale Journal liegt getrennt von der EXE unter:

```text
%LOCALAPPDATA%\AURUM . Wettjournal\Daten\journal.json
```

Vor dem Austausch der EXE ein JSON-Backup exportieren und AURUM schließen. **Beta 12 verwendet den bisherigen Datenordner und das Journalformat 5 weiter.** Bestehende Einträge bleiben lesbar; uneindeutige alte Beschreibungen werden nicht blind aufgeteilt. Studio-Vorschau und PNG-Export schreiben keine Wetten. Exporte aus dem Demo-Modus werden als Beispieldaten gekennzeichnet.

Bisherige Testlabor-Daten unter `%LOCALAPPDATA%\AURUM Testlabor` bleiben getrennt. Diese Fassung übernimmt sie nicht automatisch. Bei Bedarf dort eine JSON-Sicherung exportieren und bewusst in das normale Journal einlesen.

Die Datei ist lokal und nicht verschlüsselt. Automatische lokale Sicherungen sowie JSON-Export/-Import sind vorhanden. Es gibt keine Cloud-Synchronisierung und kein eigenes AURUM-Konto. Die Journalwährung bezeichnet die Beträge; ein Währungswechsel rechnet Zahlenwerte nicht um.

## Entwicklung und Lizenz

Der vollständige Quellcode mit verwendeten Abhängigkeiten liegt unter [app/](../app). Bau- und Prüfhinweise stehen in [DEVELOPMENT.md](../app/DEVELOPMENT.md). Der Windows-x64-Build und automatisierte Prüfungen ersetzen keine praktische Abnahme auf deinem Windows-/WebView2-System.

AURUM-Code: [MIT-Lizenz](../LICENSE). Fremdkomponenten und lokale Anpassungen: [Lizenzen](../licenses) und [vendor](../app/vendor). Externe Analyseseiten werden von unabhängigen Anbietern betrieben.

## Abbildungen

Die aktualisierten Dokumentationsbilder zeigen die Oberfläche der Beta 5 mit historischen Spielen aus Dezember 2024 und beispielhaften Tipps und Einsätzen. [Details und Quellen](EXAMPLE_DATA.md). Aufgenommen wurde eine Browservorschau mit isolierter Schnittstelle im Arbeitsspeicher, keine Ausführung der Windows-EXE. Es wurde kein persönliches Journal gelesen.


## Player Props und Leiter

Der Reiter Player Props enthält manuell gepflegte Basketball-Zähler; siehe [Anleitung](LIVE.md). Die Leiter ist ein getrennter Stufen-/Checkpoint-Planer; siehe [Anleitung](LEITER.md). Die Leiter bietet optionale Startvorlagen 1,30/1,50 und ein freies Quotenfeld. Die vollständige Stufenliste ist aufklappbar. Die manuellen Leiter-Export-/Import-Buttons entfallen; automatische lokale Speicherung und vorherige Dateistände bleiben erhalten. Im Player Prop Tracker kannst du eigene Einträge mit NBA-Spielervorschlägen nur dort ergänzen; sie werden automatisch lokal gespeichert. Für eine zusätzliche Kopie AURUM schließen und die Ordner `Live` und `Leiter` unter `%LOCALAPPDATA%\AURUM . Wettjournal` kopieren. Beide Bereiche sind nicht in der Journal-Sicherung enthalten und verändern keine Wettstatistik.


## Wettmärkte suchen in Beta 12

Zuerst Sportart und Spiel-/Spielerwette wählen, dann direkt im Wettmarkt-Feld
tippen. Vorschläge filtern sofort und erkennen deutsche/englische Namen sowie
übliche Begriffe wie BTTS, Moneyline und PRA. Pfeiltasten bewegen die Markierung,
Enter wählt aus. Escape oder Verlassen des Felds stellt den bisherigen Markt
wieder her; die Suche speichert nichts.

Über **Als eigenen Wettmarkt erfassen** den Suchtext in **Dein Tipp** übernehmen
und Teilnehmer, Zeitraum und Auswahl ergänzen. Das funktioniert bei Einzelwetten
und jedem Kombi-Tipp. Es gibt keine Sammlung eigener Marktsuchverläufe und keinen
neuen Quotenabruf. Fußball, Basketball, Handball, Eishockey, Tennis, Darts und
E-Sport haben getrennte Spiel-/Spielermärkte. Sonstiges bietet eine eigene Eingabe.
E-Sport-Statistiken sind nach Spiel getrennt. Eingaben für Ja/Nein, Über/Unter und
Handicap richten sich nach dem Markt. Siehe [Katalog und Quellen](../app/MARKET_CATALOG.md).

Ergebnisse werden manuell erfasst; maßgeblich bleiben die Regeln des Buchmachers.
Bei abweichender finanzieller Abrechnung den vorhandenen Profit Override nutzen.
Bestehende Wetten bleiben lesbar. Ältere AURUM-Versionen unterstützen neue Märkte
gegebenenfalls nicht, insbesondere in Kombis. Vor einem Downgrade einen Stand
vor dem Update aufbewahren.


## Beta 10: Updates und Design

Classic und Court wählst du neben dem AURUM-Logo. Jedes Design merkt sich seine
Akzentfarbe. Reduzierte Bewegung wird berücksichtigt. Einstellungen,
Profitverlauf und Studio schließen auch per Klick außerhalb; eine offene
Auswahlliste wird zuerst geschlossen. Die bisherigen Berechnungen bleiben erhalten.

Die Einstellungen bieten eine optionale Startprüfung und eine manuelle Prüfung
auf neue Versionen. Patchnotes erscheinen direkt in AURUM. Der Download öffnet
die offizielle GitHub-Datei im Browser; vor dem Austausch der EXE AURUM schließen.
Es gibt keine automatische Installation. Die Prüfung überträgt keine Wetten.
Beta 9 und ältere Versionen müssen einmal manuell aktualisiert werden, damit
künftige Updatehinweise erscheinen können.


## Updateprüfung nach der Kontoumbenennung

Beta 11 und neuer verwenden direkt das aktuelle GitHub-Repository. Alte
Update-Metadaten werden beim ersten Start erneuert; Einstellung zur Startprüfung
und übersprungene Versionen bleiben erhalten. Beta 12 behält diese Korrektur.

Beta 11 kann dieses Release über die Updateprüfung anbieten. **Beta 10 und ältere
Versionen müssen die aktuelle Version einmal manuell herunterladen.** AURUM
schließen und die EXE ersetzen. Downloads öffnen den Browser; die Installation
bleibt manuell.
