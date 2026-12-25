# Paket 8: PDF-Renderer mit Grundschrift

## Auftrag

Implementiere in `internal/rendering` die Erzeugung eines vektorbasierten A4-PDF
aus dem layoutberechneten Dokumentmodell.

## Vorgaben

- Echte geeignete Grundschrift einbetten.
- Unicode für `ä ö ü Ä Ö Ü ß` unterstützen.
- Keine stillschweigende Ersetzung durch Arial oder eine Systemschrift.
- PDF-Text vektorisiert erzeugen.
- Schriftdatei konfigurierbar halten.
- Genaues A4-Format und gewählte Ausrichtung.
- Optionalen Kopfbereich und Grundschul-Schreiblinien korrekt zeichnen.
- Nur Layoutpositionen zeichnen, keine Auswahl- oder Shuffle-Logik enthalten.

## Abnahmekriterien

- Gültiges PDF.
- A4-Maße sind korrekt.
- Grundschrift ist eingebettet und nutzbar.
- Sonderzeichen bleiben korrekt.
- Mehrere Seiten werden vollständig erzeugt.
- Vorschau und Download stammen aus derselben Erzeugungsfunktion.

## Tests

- PDF-Metadaten beziehungsweise Seitenmaße prüfen;
- Sonderzeichen prüfen;
- eingebettete Schrift prüfen;
- Mehrseitenfall;
- kein Überlauf oder abgeschnittener Text;
- identische Eingaben erzeugen reproduzierbar identische Darstellung.
