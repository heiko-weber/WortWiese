# Paket 9: HTTP-API

## Auftrag

Implementiere den lokalen `net/http`-Server in `internal/web` und die verbindenden
HTTP-Endpunkte.

## Endpunkte

- `GET /`
- `GET /api/vocabularies`
- `GET /api/vocabulary`
- `POST /api/preview`
- `POST /api/pdf`

## Sicherheit und Validierung

- Standardmäßig nur `127.0.0.1` binden.
- Requestgröße begrenzen.
- Keine beliebigen Dateipfade aus Requests akzeptieren.
- Wort-ID-Existenz und Layoutwerte validieren.
- Unicode und deutsche Sonderzeichen korrekt verarbeiten.
- Verstehbare HTTP-Fehler mit deutscher UI-Meldung ermöglichen.

## Vorschau und Download

Die Vorschau muss dieselbe PDF-Erzeugungsfunktion wie der Download verwenden.
Preview und PDF beziehen sich auf denselben Generierungszustand.

## Abnahmekriterien

- Keine Geschäftslogik doppelt in JavaScript implementieren.
- Leere Auswahl wird abgewiesen.
- PDF-Download hat sinnvollen Dateinamen und Content-Disposition.
- Ungültige Requestdaten werden eindeutig abgelehnt.
- Konfigurierbare Wortliste wird nicht fest eingebaut.

## Tests

- alle Endpunkte;
- leere Auswahl;
- ungültige IDs;
- ungültige Layoutwerte;
- Requestgrößenlimit;
- Content-Type;
- Download-Header;
- Vorschau- und Download-Inhalt stimmen überein.
