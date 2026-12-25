# Paket 6: Generierung und stabiler Shuffle

## Auftrag

Implementiere die zufällige, reproduzierbare und stabile Reihenfolge in
`internal/exercises`.

## Generierungsmodell

Mindestens:

- ausgewählte Eintrags-IDs;
- Seed;
- tatsächlich erzeugte Reihenfolge;
- Konfigurationswerte, die die Generierung beeinflussen.

Der Seed muss für Tests explizit setzbar sein.

## Shuffle

- Fisher-Yates oder begründeter gleichwertiger Algorithmus.
- Nur die ausgewählten Einträge permutieren.
- Kein Verlust, keine Verdopplung und keine zusätzlichen Einträge.
- Erstgenerierung zufällig.
- Keine automatische Neumischung bei Vorschau-Aktualisierung oder Download.
- „Neu mischen“ erzeugt eine bewusst neue Permutation.
- Null Wörter: keine Generierung.
- Ein Wort: unveränderte Reihenfolge.

## Abnahmekriterien

- Identischer Seed plus identische Auswahl ergibt dieselbe Reihenfolge.
- Tatsächliche Reihenfolge ist maßgeblich für Vorschau und PDF.
- Reihenfolge wird vor Layout und Seitenumbruch festgelegt.
- Mehrseitenlayout darf die Reihenfolge nicht verändern.

## Tests

- Permutation ohne Verlust oder Duplikate;
- Seed-Reproduzierbarkeit;
- „Neu mischen“;
- Null-Auswahl;
- Einzelauswahl;
- Mehrere ausgewählte Einträge;
- automatische UI-Aktualisierung mischt nicht erneut.
