# Paket 1: Recherche und Freigaben

## Auftrag

Prüfe vor jeder produktiven Implementierung die Brandenburger Referenzquelle,
die Nutzungsrechte, eine geeignete Grundschrift und eine Go-PDF-Bibliothek.
Treffe keine ungeprüften Annahmen und erfinde keine Lizenzen.

## Zu prüfen

1. Quelle der Brandenburger Liste:
   `https://bildungsserver.berlin-brandenburg.de/rechtschreibrahmen/rechtschreibschwerpunkt-100woerter`
2. Veröffentlichtes Format, Versions- beziehungsweise Abrufstand und Lizenz
   oder erkennbare Attribution.
3. Die Verarbeitung von `die Zeit`: Originaleintrag darf nicht stillschweigend
   verändert werden.
4. Eine echte Grundschrift für Grundschulkinder mit Unicode-Unterstützung für
   `ä ö ü Ä Ö Ü ß`, dokumentierter Lizenz und PDF-Einbettungsrecht.
5. Eine Go-PDF-Bibliothek mit TrueType/OpenType-Unterstützung, eingebetteter
   Schrift, Fontmetriken und Vektortext.

## Ergebnisse

- Entscheidungskurztext für Wortliste und Quellenbehandlung.
- Entscheidungskurztext für Grundschrift und Lizenz.
- Entscheidungskurztext für PDF-Bibliothek.
- Klare Blockaden für nicht verifizierbare Punkte.
- Keine erfundenen oder als geprüft behaupteten Angaben.

## Abnahmekriterien

- Entscheidungen sind begründet und reproduzierbar.
- Mindestens ein sinnvoller Funktionsstand bleibt möglich, wenn eine Ressource
  nicht rechtlich oder technisch verfügbar ist.
- Die spätere Implementierung kann Konfigurationspfade ohne Codeänderung nutzen.

## Tests

Es sind noch keine Programmschnittstellen zu testen. Dokumentiere stattdessen:

- geprüfte URLs und Dokumente;
- Abruf- oder Veröffentlichungsdatum;
- Lizenzbelege oder konkrete offene Lizenzfrage;
- Erkenntnisse zur PDF-Font-Einbettung.
