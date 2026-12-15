Update checks repaired after the GitHub account rename, with clearer documentation and verified downloads.

## Fixed and improved

- **Update checks:** use the current LowkeyPicks/AURUM-Bet-Tracker repository directly. Only the exact official AURUM.exe asset is offered; unexpected redirects and other download addresses remain blocked.
- **Old cache handling:** refresh metadata, ETag and retry timestamps from the former address. Automatic-check preferences and skipped versions are kept.
- **README:** highlight Player Props, Ladder Planner and sharing tools. Add startup guidance beside the download and correct the author link to LowkeyPicks in both languages.
- **Consistent structure:** repository notices now live in licenses/. The portable app retains its existing Lizenzen/ folder.
- **Download verification:** SHA256SUMS.txt accompanies the executable and portable ZIP. A matching checksum confirms file identity, not proof of safety.

Classic/Court designs, the smooth theme transition, Player Props, ladders, exports and all betting functions are retained. Your journal folder, data formats and financial calculations remain unchanged.

**Important for Beta 10 users:** install Beta 11 manually once. Export a backup, fully close AURUM and replace AURUM.exe. The old checker cannot discover this fix after the account rename. Future checks use the corrected repository; installation remains manual.

Windows 10/11 · 64-bit · Microsoft Edge WebView2 Runtime · No installer · v0.1.0-beta.11

## Download verification

AURUM.exe · SHA-256:

```text
ec338b0fccbb3105fdb4fda24b09a5d1ec2c191c2e076f7171bd53e8c171dbf2
```

In PowerShell: `Get-FileHash .\AURUM.exe -Algorithm SHA256`. The attached SHA256SUMS.txt also covers the portable ZIP.

<details>
<summary>Deutsch</summary>

## Behoben und verbessert

- **Updateprüfung:** verwendet direkt das aktuelle Repository LowkeyPicks/AURUM-Bet-Tracker. Angeboten wird nur die exakte offizielle AURUM.exe; unerwartete Weiterleitungen und andere Downloadadressen bleiben gesperrt.
- **Alte Cache-Daten:** Metadaten, ETag und Wartezeiten der früheren Adresse werden erneuert. Einstellung zur Startprüfung und übersprungene Versionen bleiben erhalten.
- **README:** Player Props, Leiter und Teilen-Funktion stehen im Vordergrund. Starthilfe direkt beim Download und korrekter Autorenlink zu LowkeyPicks in beiden Sprachen.
- **Einheitliche Struktur:** Lizenzhinweise liegen im Repository unter licenses/. Die portable App behält ihren bisherigen Ordner Lizenzen/.
- **Downloadprüfung:** SHA256SUMS.txt begleitet EXE und portable ZIP. Eine passende Prüfsumme bestätigt die Dateigleichheit, nicht die Sicherheit.

Classic/Court, der fließende Themewechsel, Player Props, Leiter, Exporte und Wettfunktionen bleiben erhalten. Journalordner, Datenformate und Berechnungen ändern sich nicht.

**Wichtig für Beta-10-Nutzer:** Beta 11 einmal manuell installieren. Backup exportieren, AURUM vollständig schließen und AURUM.exe ersetzen. Die alte Prüfung kann diese Korrektur nach der Kontoumbenennung nicht finden. Künftige Prüfungen verwenden das korrigierte Repository; die Installation bleibt manuell.

Windows 10/11 · 64 Bit · Microsoft Edge WebView2 Runtime · Ohne Setup · v0.1.0-beta.11

## Download prüfen

AURUM.exe · SHA-256:

```text
ec338b0fccbb3105fdb4fda24b09a5d1ec2c191c2e076f7171bd53e8c171dbf2
```

In PowerShell: `Get-FileHash .\AURUM.exe -Algorithm SHA256`. SHA256SUMS.txt enthält auch die Prüfsumme der portablen ZIP.

</details>
