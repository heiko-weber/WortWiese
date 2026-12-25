# Paket 4: Austauschbarer Wortlisten-Lader

## Auftrag

Implementiere Laden und Validierung austauschbarer Wortlisten in
`internal/vocabulary`.

## Unterstützte Daten

CSV und/oder JSON nach der in der Konfiguration festgelegten Datei.
Metadaten können getrennt geladen werden.

## Validierung

- Datei muss UTF-8 sein.
- Keine leeren Wörter oder Pflichtmetadaten.
- Keine Duplikate auf Wort- und/oder ID-Ebene.
- Eindeutige IDs.
- Ungültige Zeilen und fehlende Spalten erkennen.
- Wörter/Phrasen zulässig kennzeichnen.
- Deutsche Sonderzeichen erhalten.
- Die Referenzliste wird auf erwartete 100 Einträge geprüft.
- Andere Listen dürfen beliebige sinnvolle Größen haben.
- Keine automatische Normalisierung oder Umsortierung.

## Schnittstelle

Der Loader liefert Daten plus Metadaten in einem klar typisierten Modell.
Fehler müssen verständliche Feld- und Zeilenangaben enthalten.

## Abnahmekriterien

- Verschiedene Dateien ohne Codeänderung ladbar.
- Originaldaten werden nicht verändert.
- Die geladene Liste bestimmt die UI vollständig.
- Referenzprüfung und allgemeine Listenprüfung sind korrekt getrennt.

## Tests

- gültige Referenzliste;
- andere gültige Liste mit anderer Größe;
- UTF-8 und Sonderzeichen;
- leere Einträge;
- Duplikate;
- ungültige IDs;
- fehlerhafte CSV-/JSON-Zeilen;
- fehlende Metadaten;
- Wort/Phrase.
