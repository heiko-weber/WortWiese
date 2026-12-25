# Paket 12: Tests und visuelle Abnahme

## Auftrag

Führe die vollständige MVP-Prüfung aus und dokumentiere echte Ergebnisse.
Behaupte keinen bestandenen Test ohne Ausführung.

## Automatisierte Testbereiche

### Wortlisten

- verschiedene Größen und Dateien;
- Originalquelle getrennt;
- UTF-8;
- Duplikate;
- fehlerhafte Daten;
- Wort/Phrase;
- erwartete Referenzgröße.

### Auswahl

- einzeln, alle, keine;
- Filter ohne Auswahlverlust;
- PDF enthält nur ausgewählte Einträge.

### Zufall

- echte Permutation;
- identischer Seed;
- Neu mischen;
- Vorschau und Download identisch.

### Layout

- LTR und oben nach unten;
- Fontmetriken;
- lange Wörter;
- Randgrenzen;
- Zeilen-/Seitenumbrüche.

### PDF

- DIN-A4;
- eingebettete Grundschrift;
- Sonderzeichen;
- Mehrseitenfälle.

### HTTP/UI

- leere Auswahl;
- ungültige Requests;
- Suche und Checkboxen;
- Tastaturbedienung;
- Preview-/Download-Übereinstimmung.

## Visuelle Abnahme

- Beispiel-PDF erzeugen.
- Alle Seiten rendern.
- Grundschriftformen und Glyphen prüfen.
- Wort- und Zeilenabstände prüfen.
- Ränder und Umbrüche prüfen.
- Optionalen Kopfbereich und Schreiblinien prüfen.
- Einen realen DIN-A4-Testdruck bei 100 %-Skalierung durchführen.

## Abnahmekriterien

- `go test ./...` erfolgreich.
- Frontend- und HTTP-Prüfungen dokumentiert.
- Beispiel-PDF vorhanden.
- Kein abgeschnittenes oder überlaufendes Wort.
- Visueller Druckbericht dokumentiert den tatsächlich geprüften Stand.
