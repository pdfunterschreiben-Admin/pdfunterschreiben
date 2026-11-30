# Datenmodell für SharePoint (Entwurf, Stand 30.11.2026)

Abgeleitet aus den Blättern des Apps-Script-Servers (`admin/Vorlagen.js`, `admin/Code.gs`). Gilt für den Umfang
„Service-Mappe + Kundendienst Montageberichte“. Alle Listen liegen in **einer** SharePoint-Website (Vorschlag: „Service-Mappe“),
Zugriff nur für die Gruppe der Service-Mappe-Nutzer.

## Listen
| SharePoint-Liste | Heute (Blatt) | Spalten | Schlüssel (Doppelte vermeiden) |
| --- | --- | --- | --- |
| **Kunden** (gemeinsam) | Kunden | Kunde (Titel), Straße, PLZ/Ort, Ansprechpartner, Telefon, E-Mail, Stand (ms), Von | Kunde + PLZ/Ort, normalisiert (`vNorm`) |
| **Geräte** (gemeinsam) | Geräteliste (Vorlagen) | Fabr. Nr. (Titel), Hersteller, Typenbezeichnung, Baujahr, Schutzklasse, Nennleistung, Einheit, Nennspannung (V), Nennstrom (A), Geräteart, Prüflingsnr., Stand (ms), Von | Fabr. Nr., normalisiert, mind. 4 Zeichen |
| **Batterieprüfungen** (gemeinsam) | Batterieprüfungen | Batterie-Nr. (Titel), Prüfdatum, Kunde, Fahrzeug, Hersteller, Zellen, Zellentype, Mittel Volt, Mittel Säure, Auffällig, Zellwerte (Text), Stand (ms), Von | Batterie-Nr. + Prüfdatum |
| **Eigene Daten** (je Nutzer) | Meine Daten | E-Mail (Titel), Daten (JSON, bis ca. 49 000 Zeichen → Spalte „Mehrzeilig, Nur-Text“ oder Anlage), Stand (ms), Name | E-Mail |
| **Einstellungen** (firmenweit) | Meine Daten, Zeile „*alle*“ | Schlüssel, Wert, Stand, Von; Schreibrecht nur für die in `A_SCHLUESSEL` genannten Personen | Schlüssel |
| **Kundendaten** (Visitenkarten, je Nutzer) | Kundendaten | Angelegt von, Firma, Name, E-Mail, Telefon, ID, Zuletzt, Straße, Ort, Geändert von, Daten (verschlüsselt, SKD1) | ID |
| **Nutzer / Admin-Schalter** | Nutzer | E-Mail, Name, Kundendienst-Freigabe, Farbe, Gerätenummer/-schlüssel, Sperre | E-Mail – entfällt teilweise, wenn Entra ID die Anmeldung übernimmt |

## Dokumentbibliothek
| Bibliothek | Inhalt | Regel |
| --- | --- | --- |
| **Montageberichte** | SMB1-verschlüsselte PDFs je Auftrag | Aufbewahrung 12 Monate (Aufbewahrungsrichtlinie statt `mbAufraeumen`) |
| **Handy-Zwischenablage** (nur falls die Handy-Seite umzieht) | SMV1-verschlüsselte Fotos/Unterschriften | Löschung nach 30 Minuten (kleiner Zeitplan nötig) |

## Regeln, die beim Umzug erhalten bleiben müssen
1. **Verschlüsselung bleibt Ende-zu-Ende** (SMV1, SMB1, SMK1, SKD1). SharePoint speichert nur Chiffretext; Formate nicht ändern.
2. **Zusammenführen statt Überschreiben:** Leere Felder löschen nichts (Kunden); je Eintrag gewinnt der neueste Stand (Eigene Daten, `t`).
3. **Größen:** Anfragen des Programms bis 1 MB, Geräte in Paketen zu 100 (Server nimmt höchstens 500 je Aufruf).
4. **Schreibrechte:** Einstellungen (Batterie-Grenzwerte) nur für Jannik Niemann und den Administrator.
5. **Offline:** Das Programm arbeitet bei fehlender Verbindung weiter und gleicht später ab (`offline: true`); das muss die neue Schicht genauso melden.

## Ablauf der Umstellung (Zielbild)
1. Datensicherung aus dem alten System erstellen (Knopf „💾 Datensicherung“, Branch `m365-vorbereitung`).
2. Listen und Bibliothek in SharePoint anlegen (Skript folgt, sobald die IT die Website bereitstellt).
3. `serverFetch` (Programm) bzw. `handleFormularGeraete` (Go-Proxy) auf Microsoft Graph umstellen.
4. Datensicherung mit „📂 Einspielen“ in den neuen Speicher übernehmen.
5. Testphase im Admin-Kanal, danach Freigabe für alle.
