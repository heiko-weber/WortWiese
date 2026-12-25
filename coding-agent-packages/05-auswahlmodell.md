# Paket 5: Auswahlmodell

## Auftrag

Implementiere die Auswahl ausschließlich als stabile Liste oder Menge von
Eintrags-IDs in `internal/selection`.

## Vorgaben

- Einzelne Auswahl und Auswahlaufhebung.
- Alle Einträge auswählen.
- Gefilterte Einträge auswählen oder aufheben.
- Auswahlzähler.
- Suche darf die Auswahl nicht zurücksetzen.
- Einstellungen dürfen die Auswahl nicht zurücksetzen.
- Das PDF darf nur ausgewählte Einträge enthalten.
- Keine zusatzgewählten oder stillschweigend ergänzten Wörter.

## UI-Koordination

Sammelaktionen müssen klar kennzeichnen, ob sie alle Einträge oder nur gefilterte
Einträge betreffen.

## Abnahmekriterien

- Auswahl funktioniert unabhängig von der angezeigten Reihenfolge.
- Filteränderung verändert die Auswahl nicht.
- Null, ein und mehrere Einträge sind klar behandelt.
- Reproduzierbare und deterministische Auswahloperationen.

## Tests

- einzeln auswählen und abwählen;
- alle auswählen;
- keine auswählen;
- gefilterte Auswahl;
- Filter zurücksetzen;
- Ausgabe enthält nur ausgewählte IDs.
