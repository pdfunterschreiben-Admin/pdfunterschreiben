# Umzug auf Microsoft 365 – Bestandsaufnahme (Stand 30.11.2026)

Ziel: Der Apps-Script-Server (privates Google-Konto) wird durch SharePoint ersetzt, die Anmeldung läuft über das Firmenkonto.
Diese Liste zeigt, was der Server heute alles tut. Sie ist die Arbeitsgrundlage für den Umbau.

## Umfang (Entscheidung 30.11.2026)
Umziehen sollen nur die **Service-Mappe** (mit Handy-Seite) und **Kundendienst Montageberichte**. Kundendienstfahrzeug, PDF zu PowerPoint und die Admin-App bleiben zunächst auf dem bisherigen Server.
Folgen, die noch zu klären sind:
- Der alte Server bleibt in Betrieb, solange diese Programme ihn nutzen. Das private Google-Konto entfällt dadurch noch nicht ganz.
- Die Admin-App steuert die Benutzerliste des alten Servers. Zieht die Service-Mappe um, muss geklärt werden, wo die Admin-Schalter (Kundendienst-Freigabe, Farbe, Sperren) künftig gesetzt werden.

## Wer den Server benutzt
| Programm | Hinweis |
| --- | --- |
| Service-Mappe (Windows, dieses Repository) | Hauptnutzer: `formular.go`, `kundenkrypto.go`, `mbkrypto.go`, `fotos.go`, `web/index.html` |
| Handy-Seite (Fotos, Kunden-Unterschrift) | `pages/handy`, Repository service-mappe.github.io; Ereignisse `h_*` |
| Admin-App (Android) | `adminlist`, `adminblock`, `admindelete`, `adminuserdelete`, `adminkd`, `adminfarbe` |
| Kundendienst Montageberichte (Büro-Programm) | anderes Repository; Ereignisse `mb_*` (`server/Montageberichte.js`) |
| Kundendienstfahrzeug | Ereignisse `wl_*`, `admin/Kundendienstfahrzeug.js` – wird in einem anderen Chat betreut, vorher abstimmen |
| PDF zu PowerPoint | `pptx/report.go`: `register`, `verify`, `resend`, `update` |

## Funktionen des Servers und Ersatz in Microsoft 365
| Bereich | Ereignisse | Heute | Künftig |
| --- | --- | --- | --- |
| Anmeldung, Benutzer | `register`, `verify`, `resend`, `update`, `farbe` | E-Mail-Code an Firmenadresse (`MailApp`), Blatt „Nutzer“, Protokoll 12 Monate | Anmeldung über das Firmenkonto (Entra ID); Benutzerliste als SharePoint-Liste |
| Admin-Schalter | `adminlist`, `adminblock`, `admindelete`, `adminuserdelete`, `adminkd`, `adminfarbe` | Spalten im Blatt „Nutzer“ (Kundendienst-Freigabe, Farbe, Kundendaten) | Spalten der SharePoint-Liste oder Gruppen |
| Kundendaten (Visitenkarten) | `kd_holen(2)`, `kd_speichern(2)`, `kd_loeschen`, `kd_krypto*`, `kd_scan*` | Blatt „Kundendaten“, verschlüsselt (SKD1), Geräteschlüssel in „Nutzer“, `kd_fp` | SharePoint-Liste, weiter verschlüsselt; Export/Import beim Umzug |
| Gemeinsame Kundenliste | `k_holen`, `k_speichern` | Google-Tabelle | SharePoint-Liste, Export/Import |
| Gerätelisten, Batterie | `geraete`, `batterie` | Blätter „Gerätelisten“, „Vorlage-Nutzung“ | SharePoint-Liste, Export/Import |
| Montageberichte | `mb_hoch`, `mb_pubkey`, `mb_*` | Blatt + Drive-Ordner, SMB1-Verschlüsselung, 12 Monate Aufbewahrung | SharePoint-Bibliothek, Aufbewahrungsregel; nichts zu migrieren (noch nicht im Einsatz) |
| Handy-Seite | `h_foto`, `h_check`, `h_vorschau`, `h_vorschaubild`, `h_vk`, `h_ts`, `h_sig` | Zwischenablage im Drive-Ordner, Sitzung 30 Minuten, danach Löschung; öffentlich ohne Anmeldung | **Offen:** braucht eine öffentlich erreichbare Zwischenablage, siehe unten |
| Texterkennung | `ocr`, `wl_ocr` | Google Drive OCR (`ocrAnfrage`, `googleOcr`) für Typenschilder und Visitenkarten | **Offen:** Ersatz nötig (Azure-Dienst oder lokale Erkennung) |
| Ideen/Feedback | `feedback`, Blatt „Vorschläge“ | Mail an Admin (`MailApp`) | SharePoint-Liste oder Mail über Outlook |
| Allgemeine Vorlagen (Register) | `register_liste`, `register_holen` | Bereits abgeschaltet (`VORLAGEN_AUS = true`) | entfällt |
| Aufräumen | `zaehlerLoeschen`, `protokollKuerzen`, `fotoAufraeumen`, `mbAufraeumen` | Zeitgesteuert im Server | Aufbewahrungsregeln in SharePoint bzw. kleiner Zeitplan |

## Offene Punkte (brauchen eine Entscheidung)
1. **Handy-Seite:** Kunden öffnen sie ohne Anmeldung. Ohne eigenen öffentlichen Endpunkt (z. B. kleine Azure-Funktion) geht das nicht. Bis die IT zustimmt, bleibt diese Funktion auf dem bisherigen Weg.
2. **Texterkennung:** Die bisherige Erkennung nutzt Google. Ersatz klären (Azure-Dienst mit Kosten und IT-Freigabe, oder lokal, wobei die Windows-Erkennung als zu schlecht galt).
3. **E-Mail-Versand:** Anmeldecodes und Feedback-Mails entfallen bzw. laufen über Outlook, wenn die Anmeldung über das Firmenkonto geschieht.
4. **Kundendienstfahrzeug und PDF zu PowerPoint:** teilen denselben Server und müssen mit umgestellt werden.
5. **Datenschutz-Dokument:** nach dem Umzug aktualisieren.

## Vorbereitung ohne Zugang (kann sofort geschehen)
- Alle Serveraufrufe der Service-Mappe hinter eine einzige Schicht im Programm legen, damit das Umschalten an einer Stelle passiert.
- Export- und Importfunktion für Kundendaten, Kundenliste und Gerätelisten bauen (nützlich auch ohne Umzug als Datensicherung).
- Antworten der IT auf die Fragenliste im Konzept einholen.
