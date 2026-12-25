# WortWiese: Verbindlicher Coding-Agent-Auftrag (Version 2)

**Leitsatz:** Lesen lernen, Wort für Wort.  
**Projekt/Repository/Executable:** `wortwiese`  
**Technologie:** Go-Backend, lokale browserbasierte Benutzeroberfläche, druckfertige DIN-A4-PDFs in Grundschrift.  
**Zielgruppe:** Lehrkräfte der Grundschule, insbesondere Klasse 1.

## 1. Ziel und feste Vorgaben

Entwickle eine offline nutzbare Go-Anwendung, in der Lehrkräfte aus einer **austauschbaren Wortliste** gezielt Wörter auswählen, Einstellungen für ein Übungsblatt vornehmen, eine echte PDF-Vorschau sehen und die Druckfassung herunterladen können. Die Browseroberfläche ist **MVP-Pflicht**, eine reine CLI reicht nicht aus.

**Leserichtung im MVP:** Buchstaben innerhalb eines Wortes links nach rechts, Wörter innerhalb einer Zeile links nach rechts, Zeilen von oben nach unten. Keine gespiegelten, rückwärts geschriebenen, vertikalen oder diagonalen Wörter im einfachen Übungsmodus.

**Wichtige neue Vorgabe: Die ausgewählten Wörter werden für jedes neu erzeugte Übungsblatt standardmäßig in zufälliger Reihenfolge angeordnet.** Die Lehrkraft bestimmt die **Menge**, der Generator die **Reihenfolge**. Die ursprüngliche Reihenfolge der Quelldatei ist niemals die standardmäßige Druckreihenfolge. Die Zufallsauswahl darf keine Wörter hinzufügen oder entfernen. Details zur Reproduzierbarkeit stehen in Abschnitt 4.

## 2. Austauschbarer Wortschatz: keine hartcodierte Liste

Als **erste Referenz** wird die zuvor ausgewählte Liste der 100 häufig gebrauchten Wörter des Bildungsservers Berlin-Brandenburg verwendet:

- Quelle: https://bildungsserver.berlin-brandenburg.de/rechtschreibrahmen/rechtschreibschwerpunkt-100woerter
- Sie ist eine offizielle Grundschul-Häufigkeitswortliste, **keine statistische Rangliste nach Häufigkeit** und keine didaktische Reihenfolge für den Schulanfang.
- Die erste importierte CSV ist alphabetisch sortiert; ihre Nummern sind **Listenpositionen, keine Häufigkeitsränge**.
- Der Quellen-Eintrag `die Zeit` ist als solcher zu dokumentieren. Er enthält zwei Wörter; nicht stillschweigend in ein einzelnes Wort umdeuten. Für die Anwendung entweder einen expliziten Ausdruckseintrag `die Zeit` als Phrase kennzeichnen oder eine nachvollziehbare, separat dokumentierte Normalisierung `Zeit` vorsehen. Die **Originalreferenz unverändert archivieren** und die Entscheidung dokumentieren.

**Architekturvorgabe:**

1. Wortlisten ausschließlich über ein austauschbares Datenformat (CSV und/oder JSON) laden, niemals als Go-Konstanten, Arrays oder feste UI-Checkboxen kodieren.
2. Quelle, Version, Lizenz/Attribution, Sprache und Eintrags-IDs in Metadaten dokumentieren. Die Verwendung der Quelle und Weitergabe bearbeiteter Datensätze lizenzrechtlich prüfen.
3. Wortlisten-Datei per Konfiguration auswählbar machen; spätere weitere Listen und Aktualisierungen müssen ohne Neuübersetzung des Programms möglich sein.
4. Importvalidierung: UTF-8, leere Einträge, Duplikate, eindeutige IDs, ungültige Zeilen, Wort/Phrase, deutsche Sonderzeichen. Die Referenzliste wird auf erwartete 100 Einträge geprüft, **andere Listen dürfen beliebige sinnvolle Größen haben**.
5. Keine automatische Löschung, Umbenennung oder Umsortierung von Originaldaten. Originaldatei und aufbereitete Nutzdaten getrennt halten.
6. Die UI zeigt immer die aktuell geladene Liste, nicht eine fest eingebaute 100er-Auswahl. Die Anzeige darf alphabetisch sein, unabhängig von der zufälligen Druckreihenfolge.

### Pädagogische Einordnung

Eine Häufigkeitsliste ist nicht automatisch für alle Kinder zu Schulbeginn gleich gut lesbar. Ergänze ein **separates optionales Metadatenmodell** für Lesestufen (z. B. 1/2/3, zunächst nur vorläufige Einstufungen) und später Filter danach. Keine pädagogische Einstufung in die Originalquelle schreiben. Die Lehrkraft darf jedes Wort unabhängig von der Einstufung wählen. Die Lesestufenfilterung ist eine Erweiterung nach dem MVP, sofern nicht ohne Risiko früher realisierbar.

## 3. Grafisches Frontend (MVP)

Responsive, deutschsprachige und tastaturbedienbare Browseroberfläche ohne externe CDNs oder Cloud-Dienste.

- Geladene Wortliste anzeigen, mit Checkbox je Eintrag, Suchfeld, „Alle auswählen“, „Auswahl aufheben“ und Zähler.
- Auswahl bleibt bei Suche, Filtern und Einstellungsänderungen erhalten. Sammelaktionen müssen klar zwischen allen und gefilterten Einträgen unterscheiden.
- Die Auswahl ist die alleinige Grundlage des Übungsblatts. Bei leerer Auswahl PDF-Erstellung verhindern und einen verständlichen Hinweis anzeigen.
- Einstellbar: Titel, Namens-/Datumsfeld, Schriftgröße, Wort- und Zeilenabstand, Seitenränder, DIN-A4-Hoch-/Querformat, optionale Schreiblinien und optionale maximale Wörterzahl pro Seite.
- Sichtbarer Hinweis: „Wörter werden zufällig angeordnet“. Aktion **„Neu mischen“** erzeugt eine neue Reihenfolge; die Vorschau zeigt exakt diese Reihenfolge.
- Aktionen **„Vorschau aktualisieren“** und **„PDF herunterladen“**. Ladezustände und Fehler verständlich darstellen.
- Vorschau und Download müssen **dieselbe erzeugte PDF-Fassung** nutzen. Nicht bei jedem Download unbemerkt erneut mischen.

## 4. Zufallsreihenfolge: verbindliches Verhalten

1. Nach der Wortauswahl wird eine **Permutation ausschließlich der ausgewählten Einträge** erzeugt. Jedes ausgewählte Wort erscheint im MVP genau einmal, sofern eine spätere Wiederholungsoption nicht ausdrücklich aktiviert wurde.
2. Standard: zufällige Reihenfolge bei der erstmaligen Generierung eines Blatts. **Nicht** automatisch bei jeder UI-Aktualisierung oder beim Download neu mischen.
3. Die Aktion „Neu mischen“ erstellt bewusst eine neue Permutation und aktualisiert anschließend die Vorschau.
4. Verwende einen geeigneten Pseudozufallszahlengenerator und einen dokumentierten Shuffle-Algorithmus, z. B. Fisher-Yates. Der Seed muss für Tests und Reproduktion explizit setzbar sein. Für normale Nutzung darf ein neuer Seed erzeugt werden.
5. Bewahre den Seed **und die tatsächlich erzeugte Reihenfolge** in einem Generierungsmodell auf; diese Reihenfolge ist maßgeblich für Vorschau und Download. Eine identische Konfiguration mit identischem Seed und gleicher Wortauswahl muss dieselbe Reihenfolge ergeben.
6. Die Reihenfolge wird **vor** Zeilen- und Seitenumbruch berechnet; das Layout platziert diese Wörter weiterhin strikt links nach rechts und oben nach unten.
7. Mehrseitige Blätter: Die zufällige Gesamtreihenfolge wird ohne Verlust oder Verdopplung auf Seiten verteilt. Keine implizite Wiederholung, wenn die ausgewählten Wörter nicht die gewünschte Seitenzahl füllen.
8. Wenn nur null oder ein Wort ausgewählt ist, klar definierte Behandlung: null = keine Generierung; eins = unveränderte Reihenfolge.

## 5. Grundschrift, Layout und PDF

- Eine **echte geeignete Grundschrift** auswählen und konkrete Glyphenformen, Unicode-Abdeckung, Nutzungsrecht und PDF-Einbettung prüfen. Keine stillschweigende Ersetzung durch Arial oder andere Standardschriften. Schriftdatei konfigurierbar.
- DIN A4 (210 × 297 mm), Hochformat als Standard, Querformat optional, Seitenrand zunächst 15 mm.
- Vektorbasierter PDF-Text mit eingebetteter Schrift; Unterstützung für `ä ö ü Ä Ö Ü ß`.
- Ausgangswerte zur Prüfung: 16 pt Schriftgröße, 12 mm Wortabstand, 18 mm Zeilenabstand. Diese Werte anhand realer Fontmetriken und Drucktests validieren.
- Wortbreiten aus Schriftmetriken ermitteln, nicht anhand der Zeichenanzahl schätzen. Automatische Zeilen- und Seitenumbrüche; keine Überlappung, keine abgeschnittenen Wörter.
- Optionaler Kopfbereich und Grundschul-Schreiblinien mit korrekter Grundlinienausrichtung.
- Vorschau **aus dem tatsächlichen PDF** rendern, nicht als unabhängig nachgebautes HTML-Layout. Für Druck 100 % Skalierung empfehlen.

## 6. Architektur

Go mit `net/http`, `html/template`, lokalem CSS und Vanilla-JavaScript bevorzugen. PDF-Bibliothek nach nachgewiesener Unterstützung für Unicode, TrueType/OpenType, Font-Einbettung und exakte Metriken auswählen. Lokal standardmäßig an `127.0.0.1` binden; Requests serverseitig validieren und begrenzen.

```text
wortwiese/
  cmd/wortwiese/main.go
  internal/config/
  internal/vocabulary/       # austauschbare Loader, Validatoren, Metadaten
  internal/selection/        # ausgewählte IDs
  internal/exercises/        # Shuffle, Seed, erzeugte Reihenfolge
  internal/layout/           # Positionen, Zeilen-/Seitenumbrüche
  internal/rendering/        # PDF und Fonts
  internal/web/              # HTTP und UI
  web/templates/
  web/static/css/
  web/static/js/
  assets/fonts/
  assets/vocabulary/         # Referenz und Metadaten
  configs/default.yaml
  go.mod
  README.md
```

Der tatsächliche Go-Modulpfad ist anhand des Repository-Hosts festzulegen, nicht zu erfinden.

**Modulgrenzen:** Wortschatz laden/validieren; Auswahl als IDs modellieren; Übung erzeugt zufällige **stabile** Reihenfolge; Layout berechnet Koordinaten unabhängig von PDF/HTTP; Renderer zeichnet das Layout; Webschicht koordiniert Vorschau/Download. Keine Geschäftslogik doppelt im JavaScript implementieren.

Mögliche Endpunkte: `GET /`, `GET /api/vocabularies`, `GET /api/vocabulary`, `POST /api/preview`, `POST /api/pdf`. Vorschau und Download beziehen sich auf denselben Generierungszustand. Keine beliebigen Dateipfade aus Nutzereingaben akzeptieren.

Beispielkonfiguration:

```yaml
application:
  name: WortWiese
vocabulary:
  file: assets/vocabulary/de-top100.csv
  metadata_file: assets/vocabulary/de-top100.meta.json
page:
  format: A4
  orientation: portrait
  margin_mm: 15
font:
  file: assets/fonts/grundschrift.ttf
  size_pt: 28
  embed: true
layout:
  mode: lines
  word_direction: ltr
  placement_direction: ltr
  row_direction: top_down
  word_spacing_mm: 12
  line_spacing_mm: 18
exercise:
  order: random
  seed: auto
  repeat: 1
  show_guidelines: false
```

## 7. Erweiterungen nach dem MVP

- Zusätzliche Wortlisten, Lesestufenfilter und Lehrkraft-Vorlagen („Woche 1“ etc.).
- Wortwiederholungen, Schwierigkeitsprofile, kurze Sätze mit Kontext.
- Wortgitter mit horizontalen, vertikalen und vier diagonalen Richtungen; Richtungen sind **Buchstabenpositionen im Raster**, nicht die Leserichtung des MVP.
- Wortsuchrätsel mit Füllbuchstaben, Schnittpunktprüfung, reproduzierbarem Seed und Lösungsblatt.

## 8. Tests und Abnahme

**Automatisierte Tests:**
- Austauschbare Listen: verschiedene Größen/Dateien ohne Codeänderung, Originalquelle unverändert, UTF-8, Duplikate, fehlerhafte Daten, Wort/Phrase.
- Wortauswahl: einzelne/alle/keine Wörter, Filter ohne Auswahlverlust; PDF enthält nur ausgewählte Wörter.
- Zufall: Shuffle ergibt echte Permutation ohne Verlust/Duplikat; identischer Seed + identische Auswahl = identische Reihenfolge; „Neu mischen“ erzeugt neue Fassung; Vorschau und Download haben dieselbe Reihenfolge.
- Layout: links nach rechts, oben nach unten; Fontmetriken, lange Wörter, Randgrenzen, Zeilen-/Seitenumbrüche.
- PDF: gültiges A4, eingebettete Grundschrift, Umlaute/ß, Mehrseitenfälle.
- HTTP/UI: leere Auswahl, ungültige Requests, Such-/Checkbox-Funktionen, Tastaturbedienung, Preview-/Download-Übereinstimmung.

**Visuelle Abnahme:** Beispiel-PDFs rendern, alle Seiten prüfen und einen realen DIN-A4-Testdruck bei 100 % durchführen. Tests dürfen nicht als bestanden behauptet werden, wenn sie nicht ausgeführt wurden.

**MVP fertig, wenn:**
- [ ] Go-Server lokal unter Linux und Windows startet.
- [ ] Lehrkräfte die geladene, austauschbare Liste im Browser durchsuchen und Wörter auswählen können.
- [ ] Die ausgewählten Wörter standardmäßig zufällig, aber reproduzierbar und ohne Verlust angeordnet werden.
- [ ] „Neu mischen“ funktioniert; Vorschau und Download sind identisch.
- [ ] Leserichtung links → rechts, Zeilen oben → unten eingehalten wird.
- [ ] Echte Grundschrift im DIN-A4-PDF eingebettet ist und keine Wörter abgeschnitten werden.
- [ ] Tests, Beispiel-PDF, README sowie Quellen-/Lizenzdokumentation vorliegen.

## 9. Verbindliche Arbeitsweise und Lieferumfang

1. Repository prüfen; keine Dateien blind überschreiben.
2. Referenzwortliste und deren Lizenz, Grundschrift und PDF-Bibliothek prüfen; Entscheidungen dokumentieren.
3. Austauschbaren Wortlisten-Loader, Validierung und Auswahlmodell implementieren.
4. Zufallsgenerator/Shuffle mit Seed und stabilem Generierungszustand implementieren und testen.
5. PDF-Prototyp mit echter Grundschrift und korrekter LTR-Platzierung erstellen und visuell prüfen.
6. Browser-Frontend für Wortauswahl, Einstellungen, „Neu mischen“, Vorschau und Download bauen.
7. Integration, Mehrseitenfälle, Fehlerbehandlung, Tests und Dokumentation abschließen.
8. Erst danach zusätzliche Übungsmodi beginnen.

Liefern: vollständigen Go-Quellcode, `go.mod`/ggf. `go.sum`, Web-Frontend, austauschbare Wortlisten mit Quellenmetadaten, Konfiguration, README für Linux/Windows, Tests/Testbericht, Beispiel-PDF und offene Punkte. Keine erfundenen Quellen, Lizenzfreigaben oder Testergebnisse.

**Startanweisung:** Entwickle das vollständige WortWiese-MVP. Die Brandenburger Liste ist die **erste austauschbare Referenz**, nicht fest eingebaut. Die Lehrkraft wählt Wörter; **WortWiese mischt sie für die Druckfassung zufällig** und hält diese Reihenfolge zwischen Vorschau und Download stabil.
