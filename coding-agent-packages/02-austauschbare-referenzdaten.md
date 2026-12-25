# Paket 2: Austauschbare Referenzdaten

## Auftrag

Bereite die erste Brandenburger Wortliste als austauschbares Referenzpaket vor.
Das Original bleibt unverändert erhalten; die Nutzdaten werden separat
aufbereitet.

## Dateien

Lege mindestens an:

- `assets/vocabulary/original/` für die unveränderte Originalquelle;
- `assets/vocabulary/de-top100.csv`;
- `assets/vocabulary/de-top100.meta.json`;
- Dokumentation der Quelle und Bearbeitungsentscheidung.

Die tatsächlichen Dateinamen können begründet angepasst werden, dürfen jedoch
keine hartcodierte Wortliste ersetzen.

## Metadaten

Die Metadaten sollen mindestens enthalten:

- Quellenname und URL;
- Sprache;
- Version oder Abrufdatum;
- Lizenz oder klare Attribution;
- Bearbeiterstatus;
- Eintrag-ID-Schema;
- Anzahl der Referenzeinträge.

## Behandlung von „die Zeit“

Entweder:

- als einzelnes dokumentiertes Phrasenelement `die Zeit` kennzeichnen, oder
- eine separat dokumentierte Normalisierung zu `Zeit` vornehmen.

Das Original darf nicht stillschweigend umgeschrieben werden.

## Abnahmekriterien

- Die Referenz enthält nachvollziehbar erwartete 100 Einträge.
- Die Einträge haben eindeutige stabile IDs.
- Die erste Datei ist nachweislich ein Import-Artefakt, nicht die
  Programmlogik.
- Andere Listen können später andere Größen besitzen.
- Keine stillschweigende Löschung, Umbenennung oder Umsortierung.

## Tests

- Original und aufbereitete Datei sind byteweise bzw. editorgestützt unterscheidbar.
- CSV ist UTF-8 und enthält keine leeren Pflichtfelder.
- „die Zeit“ wird laut dokumentierter Entscheidung behandelt.
