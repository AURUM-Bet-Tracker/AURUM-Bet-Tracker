# Updates in AURUM · Beta 14

## English

Install Beta 14 manually once. Later updates download in AURUM and install after an explicit Restart now. The official release must include an uploaded asset named exactly **AURUM.exe** in **LowkeyPicks/AURUM-Bet-Tracker**, with size and a valid `sha256:` digest in GitHub’s API. Upload assets completely before publishing. Missing or invalid digests block installation. A matching checksum confirms file identity, not malware-free code or a publisher signature. The app remains unsigned.

The downloader accepts only the official release URL and HTTPS redirects to GitHub’s release asset hosts. It enforces metadata size, a 256 MiB ceiling, exact SHA-256, Windows x64 GUI format and rejects DLLs. Partial files are removed. A verified cached file can be reused. No journal contents or credentials are sent. Downloads start only on a click and support progress, cancellation and retry.

Before restart, journal writes must finish and draft/counter saves must succeed. A helper copy uses an OS process handle to wait for the old process to exit, verifies the unchanged original and the new file again, preserves the old EXE, swaps files within the application folder and relaunches. Failed swaps or immediate launch failure restore/restart the original when possible. A running new process is not force-killed merely because startup acknowledgement is slow; the old EXE is kept. The helper waits for the new UI’s app-ready acknowledgement before removing the old copy. The program folder must be writable. No elevation or shell script is used.

The payload updates AURUM.exe; this release’s runtime license notices are unchanged. Future releases that change required runtime notices must arrange their distribution before publication. Download/helper cache files are not included in journal backups.

## Deutsch

**Beta 14 einmal manuell installieren.** Ab dieser Version zukünftige Updates in AURUM herunterladen und per „Jetzt neu starten“ installieren. Vor dem Schließen werden die Daten gespeichert. Scheitert das Speichern, bleibt die App geöffnet. Größe, SHA-256 und Windows-x64-Dateiformat werden vorab geprüft. Der Helfer wartet auf das tatsächliche Prozessende und bewahrt die bisherige EXE. Bei fehlgeschlagenem Austausch/Start wird sie soweit möglich wiederhergestellt. Erst nach Startbestätigung der neuen Oberfläche wird die vorherige EXE entfernt. Bei langsamer Startbestätigung wird kein laufendes neues Programm erzwungen beendet.

Der Programmordner muss beschreibbar sein. Bei Fehlern sind Wiederholen und der manuelle Download möglich. Daten bleiben im bestehenden lokalen Ordner. Passende Prüfsummen belegen Dateigleichheit, keine Virenfreiheit oder digitale Herausgebersignatur.

Source: [GitHub release asset metadata](https://docs.github.com/en/rest/releases/assets) documents asset size, digest and official download URLs. The checker compares semantic versions, including pre-releases, instead of relying on the latest-release alias.
