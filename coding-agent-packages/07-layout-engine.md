# Paket 7: Layout-Engine

## Auftrag

Implementiere ein PDF-unabhängiges Layoutmodell in `internal/layout`.

## Seiten

- DIN A4 210 × 297 mm.
- Hochformat Standard, Querformat optional.
- Seitenrand zunächst 15 mm.
- Dokumentierte Einheiten, bevorzugt Millimeter.
- Mehrseitige Blätter unterstützen.

## Platzierung

- Buchstaben links nach rechts.
- Wörter innerhalb einer Zeile links nach rechts.
- Zeilen von oben nach unten.
- Die Reihenfolge kommt vollständig aus dem Generierungsmodell.
- Keine zufällige, vertikale oder diagonale Platzierung im MVP.

## Typometrie

- Wortbreiten aus tatsächlichen Fontmetriken.
- Schriftgröße 16 pt und Abstände 12 mm beziehungsweise 18 mm als
  initiale Testwerte.
- Überlange Wörter kontrolliert und nachvollziehbar behandeln.
- Zeilen- und Seitenumbrüche ohne Überlappung.
- Kein Abschneiden an Rand oder Seitengrenze.

## Abnahmekriterien

- Gleiche Eingabe erzeugt identische Koordinaten.
- Layout entscheidet nicht über Wortauswahl oder Reihenfolge.
- Mehrere Seiten enthalten jede Ordnung exakt einmal.
- Header und optionale Schreiblinien beeinflussen Layoutgrenzen korrekt.

## Tests

- LTR, oben nach unten;
- kurze und lange Wörter;
- Fontmetriken;
- Randgrenzen;
- verschiedene Seiteneinstellungen;
- ein- und mehrseitige Umbrüche;
- identische Eingaben reproduzieren identische Positionen.
