# WortWiese

WortWiese ist eine lokale Go-Anwendung für druckfertige Grundschul-Materialien:
Wortsuchblätter, Wörtergitter und Wortkarten.

![WortWiese-Oberfläche mit Wortauswahl und Wörtergitter in der PDF-Vorschau](assets/oberflaeche.png)

## Fertige Version

Unter [Releases](https://github.com/heiko-weber/WortWiese/releases) stehen
eigenständige Programme für Windows und Linux (jeweils 64-Bit-PCs) bereit.
Die passende Datei herunterladen und starten; Entpacken ist nicht erforderlich.
Unter Linux die Datei bei Bedarf mit `chmod +x DATEINAME` ausführbar machen.
Die beim Start angezeigte lokale Adresse in Chrome oder Edge öffnen.
Die Standardkonfiguration, Schrift und Wortliste sind im Programm enthalten;
eigene und bearbeitete Wortlisten liegen im Benutzerdatenordner.
Die Programme sind nicht digital signiert; Windows kann deshalb eine Warnung anzeigen.
Lizenzhinweise lassen sich im Terminal mit `DATEINAME -licenses` anzeigen.

## Docker

Docker-Images werden zusammen mit den getaggten Releases nach
[GitHub Container Registry](https://github.com/heiko-weber/WortWiese/pkgs/container/wortwiese)
veröffentlicht. Die Images unterstützen Linux auf amd64 und arm64. Docker Engine
mit dem Compose-Plugin wird benötigt. GitHub legt neue Pakete zunächst eventuell
privat an. Damit der unten gezeigte Abruf ohne Anmeldung funktioniert, das Paket
nach dem ersten Release in den Paketeinstellungen auf „Public“ stellen.

Zum Starten wird nur die Datei [compose.yaml](compose.yaml) benötigt, nicht das
gesamte Repository. Die Datei in ein eigenes Verzeichnis herunterladen und dort
ausführen:

```sh
docker compose up -d
```

Danach `http://localhost:8181` im Browser öffnen; von einem anderen Rechner
aus `http://SERVER-IP:8181` verwenden. Gegebenenfalls muss der Port in der
Firewall freigegeben werden. Zum Beenden:

```sh
docker compose down
```

Die Wortlisten bleiben im benannten Volume `wortwiese-data` auch nach dem
Beenden oder Aktualisieren des Containers erhalten. `docker compose down -v`
löscht dieses Volume und damit die darin gespeicherten Wortlisten. Für eine
Sicherung lässt sich das Volume in einen lokalen Ordner kopieren:

```sh
mkdir -p wortwiese-sicherung
docker compose cp wortwiese:/data/. wortwiese-sicherung/
```

Zum Aktualisieren des veröffentlichten Images:

```sh
docker compose pull
docker compose up -d
```

Alternativ kann mit dem vollständigen Quellcode ein lokales Image gebaut und
gestartet werden:

```sh
docker build -t wortwiese:local .
WORTWIESE_IMAGE=wortwiese:local docker compose up -d
```

Alternativ lässt sich das Image direkt starten; der Docker-Datenordner wird
dabei ebenfalls dauerhaft in einem benannten Volume gespeichert:

```sh
docker run --detach --name wortwiese \
  --publish 127.0.0.1:8181:8181 \
  --volume wortwiese-data:/data \
  ghcr.io/heiko-weber/wortwiese:latest \
  -listen-host 0.0.0.0 -data-dir /data
```

Der Container bindet intern an `0.0.0.0`, damit Docker den Webserver erreichen
kann. Compose veröffentlicht Port 8181 auf allen Host-Adressen. WortWiese hat
keine Anmeldung; den Zugriff auf vertrauenswürdige Rechner beschränken und den
Port nicht ungeschützt im Internet veröffentlichen. Für ausschließlich lokalen
Zugriff in `compose.yaml` stattdessen `"127.0.0.1:8181:8181"` verwenden. Das
obige `docker run`-Beispiel ist ebenfalls auf lokalen Zugriff beschränkt.
Dateidialoge können beim entfernten Zugriff über HTTP eingeschränkt sein; ein
SSH-Tunnel auf `localhost` ermöglicht die lokale Nutzung im entfernten Browser.
Beim Start außerhalb von Docker bleibt die Bind-Adresse standardmäßig
`127.0.0.1`; mit `-listen-host` kann sie bewusst geändert werden.

## Start aus dem Quellcode

```sh
go run ./cmd/wortwiese -config configs/default.yaml
```

Die Anwendung bindet auf `127.0.0.1` und den in der Konfiguration angegebenen
Port. Die beim Start ausgegebene Adresse im Browser öffnen.

## Wortkarten erstellen

Im Tab „Wortkarten“ Wörter oder Ausdrücke unabhängig von der Wortauswahl für
Arbeitsblätter eingeben: ein Eintrag pro Zeile. Alternativ eine UTF-8-CSV-Datei
auswählen. Dabei wird das erste Feld jeder Zeile verwendet; zusätzliche Felder
werden ignoriert. Leere Einträge werden übersprungen, eine Kopfzeile wird nicht
erkannt. Reihenfolge und doppelte Einträge bleiben erhalten.

Spalten, Zeilen, Schriftgröße, Mindestschriftgröße, Seitenrand und Linienstärke
sind einstellbar. Standardmäßig entstehen 4 × 7 Karten auf einer A4-Seite mit
5 mm Rand. Die konfigurierte WortWiese-Schrift wird verwendet. Zu breite Wörter
werden bis zur Mindestschriftgröße verkleinert; passen sie dann nicht oder gibt
es mehr Wörter als Karten, zeigt die Anwendung einen Fehler. Die PDF-Vorschau
und „PDF speichern …“ verwenden dieselbe Datei. Das Raster dient als
Schneidelinie; bei Rand 0 kann die Außenlinie abgeschnitten werden.

Die Funktion basiert auf [wortkarten](https://github.com/heiko-weber/wortkarten)
(GPL-3.0, Stand `7165963815b3822306123da44ac57ddb6381bc36`).

## Arbeitsblatt erstellen

Wortlisten liegen lokal im Benutzerdatenordner unter `WortWiese/Wortlisten`
(unter Linux normalerweise `~/.local/share/WortWiese/Wortlisten`). Weitere
CSV- oder JSON-Dateien können dort abgelegt und über „Listen aktualisieren“
in der Oberfläche ausgewählt werden. Über „Datei öffnen …“ lässt sich auch
eine Wortliste an einem anderen Ort auswählen. Diese wird zur Verarbeitung
temporär im Speicher gehalten und nach einem Serverneustart nicht automatisch
wieder geöffnet. Die zuletzt gewählte Liste aus dem Wortlisten-Ordner bleibt
hingegen nach einem Neustart aktiv. Beim Wechsel wird die aktuelle Wortauswahl zurückgesetzt.
Beim ersten Start wird die Standardwortliste dorthin kopiert. Bei Verwendung
einer externen Konfiguration wird stattdessen deren Wortliste einschließlich
einer gegebenenfalls vorhandenen bearbeiteten Fassung kopiert; die ursprünglichen
Dateien bleiben erhalten.
Der Ordner lässt sich beim Start mit `-data-dir PFAD` überschreiben.

Wörter einzeln, nach zwei bis fünf Buchstaben oder aus der gesamten Wortliste
auswählen. Die Wortlängen-Buttons wählen alle passenden Wörter aus und entfernen
sie bei erneutem Klick wieder. Sie gelten auch bei aktiver Suche für die gesamte
Liste. Das Suchfeld filtert nur die Anzeige; die Auswahl bleibt erhalten.
Die Wortauswahl ist nach Buchstabenanzahl und innerhalb gleicher Länge
alphabetisch sortiert.
In Schritt 2 die Ausgabevariante „Wortsuchblatt“ oder „Wörtergitter“ wählen.
Für beide Varianten kann eine Suchwortliste auf dem Arbeitsblatt angezeigt werden.
„Vorschau erstellen“
mischt die ausgewählten Wörter und erzeugt ein einseitiges PDF. „Neu mischen“
erstellt eine neue Fassung. „PDF speichern …“ öffnet, je nach Browser, einen
Dateidialog oder startet einen Download. Gespeichert wird genau das angezeigte
PDF. Die PDF-Vorschau und der Download funktionieren auch ohne
File System Access API, etwa auf Android oder bei Zugriff über HTTP.
Wird die Auswahl geändert, muss die Vorschau neu erstellt werden. Passen die
Wörter nicht auf eine Seite, weniger Wörter auswählen und erneut versuchen.
Nach dem Namens- und Datumsfeld bleibt eine Zeile frei.
Für die Füllbuchstaben lassen sich zufällig gemischte Groß- und Kleinbuchstaben,
nur Großbuchstaben oder nur Kleinbuchstaben auswählen. Auch die letzte Zeile
wird mit Buchstaben aufgefüllt.
Die Suchwörter können wie in der Wortliste, komplett groß oder komplett klein
geschrieben werden. Die Originalschreibweise wird nicht automatisch korrigiert.
Der Buchstabenabstand lässt sich für Suchwörter und Füllbuchstaben auf normal,
weit oder extra weit einstellen. Die Kopfzeile bleibt unverändert.
Optional kann die Liste der Suchwörter unter dem Wortsuchblatt angezeigt werden.
Sie benötigt zusätzlich Platz auf derselben Seite; falls nötig, weniger Wörter
auswählen.

Als Ausgabevariante kann auch „Wörtergitter“ gewählt werden. Dabei stehen die
Suchwörter waagerecht von links nach rechts in einem mit Füllbuchstaben gefüllten
Kästchengitter auf der oberen Hälfte einer A4-Seite. Die untere Hälfte bleibt frei.
Die Kästchengröße ist normal (10 mm), weit (12 mm) oder extra weit (14 mm); die
Zeilen- und Spaltenzahl ergibt sich aus dem Platz. Eine Suchwortliste kann
zusätzlich eingeblendet werden und benötigt Platz innerhalb der oberen Hälfte.
Für das Gitter sind nur einzelne Wörter aus Buchstaben geeignet, keine Ausdrücke
mit Leerzeichen oder Satzzeichen. Passen die Wörter nicht, weniger Wörter oder
kleinere Kästchen wählen. Rückwärts und diagonal platzierte Wörter sind noch
nicht vorgesehen.

Über „Wortliste bearbeiten“ können Einträge hinzugefügt, geändert oder entfernt
werden. Beim Speichern öffnet sich ein Dateidialog für Speicherort und Namen
einer CSV-Datei. Die ursprüngliche Datei wird nur überschrieben, wenn sie im
Dialog als Ziel ausgewählt wird. Die gespeicherte Datei ist anschließend aktiv;
ihre Einträge werden alphabetisch sortiert.
Um sie später wieder zu öffnen, „Datei öffnen …“ verwenden oder sie im
Wortlisten-Ordner ablegen. Die Dialoge benötigen einen Browser mit File System
Access API, etwa Chrome oder Edge, und die lokale Adresse `localhost` oder
`127.0.0.1`. Die CSV enthält die Spalten `id`, `word` und `kind`; Metadaten der
ursprünglichen Liste werden nicht übernommen. CSV-Listen mit weiteren Spalten
können im Editor nicht gespeichert werden; die Quelldatei bleibt unangetastet.
Ungespeicherte Änderungen gehen beim Schließen des Editors nach Bestätigung
verloren. Ändert eine andere Anwendung die Liste zwischenzeitlich, muss der
Editor erneut geöffnet werden. Nahezu gleichzeitige externe Schreibzugriffe
lassen sich nicht vollständig erkennen; paralleles Bearbeiten vermeiden.

Die Oberfläche arbeitet lokal ohne externe Dienste. Schriftdatei, Schriftgröße,
Seitenformat, Ausrichtung, Rand und Zeilenabstand werden aus der Konfiguration
verwendet. Weitere Einstellmöglichkeiten in der Oberfläche und Schreiblinien stehen
noch aus. Für den Druck 100 % Skalierung verwenden.

## Konfiguration

Die Standardkonfiguration ist im Programm enthalten und liegt im Quellcode in
`configs/default.yaml`. Für Kompatibilität werden externe Standardkonfigurationen
neben dem Programm oder im Arbeitsverzeichnis bevorzugt, falls vorhanden.
Bei einer Konfiguration neben dem Programm sind relative Ressourcenpfade zu
dessen Verzeichnis relativ; bei `go run` oder einer explizit mit `-config`
angegebenen Datei zum aktuellen Arbeitsverzeichnis. Wortlisten werden über
`vocabulary.file` und optional über `vocabulary.metadata_file` konfiguriert.
Die konfigurierte Wortliste und optionale Metadaten dienen beim ersten Start
zur Initialisierung des lokalen Wortlisten-Ordners. Die konfigurierten Pfade
richten sich nach der genannten Pfadauflösung. Danach werden die Dateien im
Wortlisten-Ordner verwendet. Ein Ladefehler verhindert den Serverstart.

Die CSV benötigt die Spalten `id`, `word` und `kind`; `kind` ist `word` oder
`phrase`. Das Auswahlmodell verwaltet gültige Wortlisten-IDs und unterstützt
Einzel- und Sammelauswahl.

Das Generierungsmodell mischt ausgewählte IDs mit Fisher-Yates und einem
expliziten Seed. Für die normale Nutzung wird ein zufälliger Seed erzeugt.
Auswahl, Seed und erzeugte Reihenfolge bleiben im Modell gespeichert; beim
erneuten Mischen entsteht eine neue Fassung. Für die Wortsuchübung werden
zufällige Füllbuchstaben in derselben Schrift verwendet. Die Zeilen werden bis
auf den Platz, der für keinen weiteren passenden Buchstaben reicht, aufgefüllt.
Zwischen Wörtern können mehr als neun Füllbuchstaben stehen. Bei einem
Zeilenumbruch kann eine Füllgruppe am Zeilenanfang stehen; bei einer Zeile mit
einem Wort wird am Ende aufgefüllt. Der Seed, die Auswahl, die Buchstabenart,
die Schrift und die Layout-Einstellungen bestimmen das Ergebnis. Bei nur einem
Wort bleibt die Reihenfolge unverändert. Eine Wortsuchübung umfasst genau eine
Seite; passen die Wörter nicht darauf, muss die Auswahl verkleinert werden.
Vorschau und Download verwenden dieselbe erzeugte PDF-Datei.

Die Layout-Engine berechnet A4-Seiten in Millimetern anhand von TrueType- oder
OpenType-Schriftmetriken, einschließlich Glyphenüberhängen. Sie übernimmt eine
vorgegebene Wortreihenfolge und meldet Wörter, die nicht auf eine Seite passen.
Der Kopfbereich wird auf jeder Seite reserviert; optionale Schreiblinien werden
als Abstände zur Grundlinie berücksichtigt. Der PDF-Renderer verwendet dieselbe
Schrift und dieselben Metriken; auf Kerning wird in beiden Schichten verzichtet.
Als Grundschrift wird Playwrite Deutschland
Grundschrift mitgeliefert; Einzelheiten stehen in `assets/fonts/README.md`.
Ein realer Testdruck steht noch aus.
Für die PDF-Erzeugung wird `github.com/signintech/gopdf` (MIT) verwendet;
derzeit unterstützt der Renderer TrueType-Schriftdateien.
Die PDF-Vorschau verwendet das lokal mitgelieferte PDF.js (Apache-2.0).
Zum Aktualisieren der eingebundenen PDF.js-Dateien werden Node.js und npm
benötigt: `npm ci --omit=optional --ignore-scripts` und anschließend
`npm run vendor:pdfjs`. Für den normalen Build sind sie nicht erforderlich.

## Tests

```sh
go test ./...
```

Für die JavaScript-Tests wird zusätzlich Node.js benötigt:

```sh
npm test
```

## Releases erstellen

Ein gepushtes Versions-Tag wie `v0.1.0` startet den Release-Workflow. Nach
Tests auf Linux und Windows baut er beide eigenständigen Programme, prüft deren Start und
veröffentlicht sie zusammen mit `SHA256SUMS.txt` als GitHub-Release.
Im Repository müssen GitHub Actions Releases erstellen dürfen.

```sh
git tag v0.1.0
git push origin v0.1.0
```

Zum lokalen Bauen wird Go benötigt:

```sh
sh scripts/package-release.sh v0.1.0 /tmp/wortwiese-release
```
