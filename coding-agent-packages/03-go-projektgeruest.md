# Paket 3: Go-Projektgerüst

## Auftrag

Richte das Go-Projekt nach der vorgegebenen Architektur ein. Bestehende Dateien
vorhanden sind zu prüfen und zu erhalten. Nichts blind überschreiben.

## Struktur

Mindestens:

```text
wortwiese/
  cmd/wortwiese/main.go
  internal/config/
  internal/vocabulary/
  internal/selection/
  internal/exercises/
  internal/layout/
  internal/rendering/
  internal/web/
  web/templates/
  web/static/css/
  web/static/js/
  assets/fonts/
  assets/vocabulary/
  configs/default.yaml
  go.mod
  README.md
```

## Vorgaben

- Go-Modulpfad aus dem tatsächlichen Repository ableiten.
- Keine erfundenen externen Cloud-Abhängigkeiten.
- Standardbindadresse `127.0.0.1`.
- Lokale Konfiguration für Wortliste, Metadaten, Schrift und Seite.
- Keine Geschäftslogik in festen HTML-, CSS- oder JavaScript-Dateien.

## Abnahmekriterien

- Das Projekt baut.
- Der Server startet lokal.
- Grundstruktur bildet die Modulgrenzen sauber ab.
- Konfigurationswerte sind zentral und austauschbar.

## Tests

- `go test ./...`
- lokaler Startbefehl
- prüfbarer Fehlerzustand bei fehlender Konfigurationsdatei
