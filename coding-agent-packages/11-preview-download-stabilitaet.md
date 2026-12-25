# Paket 11: Vorschau-/Download-Stabilität

## Auftrag

Verbinde Vorschau und Download mit demselben Server-Generierungszustand.
Die erzeugte Reihenfolge darf nicht unbemerkt beim Download erneut gemischt werden.

## Ablauf

1. Auswahl auf Server validieren.
2. Bei erster Generierung Permutation erzeugen und Seed speichern.
3. Tatsächliche Reihenfolge im Generierungsmodell speichern.
4. Vorschau aus dieser Reihenfolge erzeugen.
5. Download aus derselben PDF-Fassung beziehungsweise denselben Daten erzeugen.
6. „Neu mischen“ ersetzt Zustand und erzeugte Reihenfolge bewusst.

## Abnahmekriterien

- Vorschau und Download enthalten identische Reihenfolge.
- Vorschau-Aktualisierung mischt nicht automatisch.
- Download mischt nicht automatisch.
- Neue Einstellungen erzeugen keine heimliche Permutation.
- „Neu mischen“ aktualisiert Vorschau und Downloadstatus.
- Leere Auswahl verhindert Vorschau und PDF.

## Tests

- Vorschau einmal, Download mehrfach mit identischem Zustand;
- Einstellungen ändern;
- Neu mischen;
- identischer Seed;
- Mehrseiten-PDF;
- leere Auswahl.
