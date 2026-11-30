# Fragen an die IT (zum Ausdrucken oder Weiterleiten)

Zweck: Die Service-Mappe (Windows-Programm für Servicetechniker) und das Büro-Programm „Kundendienst Montageberichte“ sollen
Daten in SharePoint statt auf einem privaten Google-Server speichern. Alle Daten bleiben Ende-zu-Ende verschlüsselt, wo sie es heute sind.

## Brauchen wir (Entscheidung durch die IT)
1. **Eine SharePoint-Website** (z. B. „Service-Mappe“) mit Listen und einer Dokumentbibliothek; Zugriff nur für die Nutzergruppe.
2. **Eine App-Registrierung in Entra ID** (Öffentlicher Client, „Authorization Code mit PKCE“ für das Windows-Programm).
   Berechtigungen, delegiert: `Sites.Selected` (nur diese Website) und `User.Read`. Kein Zugriff auf andere Daten.
3. **Ein Testkonto/Test-Mandant**, mit dem ich die Anmeldung ausprobieren kann, ohne echte Daten zu berühren.

## Zu klären
4. Auf welchen Geräten funktioniert der Testzugang (Firmen-Laptop ja – privater Laptop? Bedingter Zugriff, Intune?).
5. Darf eine **Azure-Funktion** (oder Ähnliches) einen öffentlichen Endpunkt für die Handy-Seite bereitstellen (Kunden unterschreiben dort ohne Anmeldung)? Alternativ bleibt diese Funktion vorerst auf dem alten Server.
6. Soll es einen **Texterkennungs-Dienst** (Azure AI Document Intelligence) geben (Typenschilder, Visitenkarten)? Kosten?
7. Aufbewahrungsrichtlinie: Montageberichte 12 Monate – kann die IT diese Regel für die Bibliothek einrichten?
8. Wer verwaltet die Gruppe der Nutzer künftig (statt der Admin-App)?
9. Datenschutz: Muss die Datenschutzerklärung / das Verzeichnis der Verarbeitungstätigkeiten angepasst werden? Wer ist Ansprechpartner?

## Was die IT nicht tun muss
- Keine Passwörter oder Geheimnisse an mich oder in den Chat geben. Die Einrichtung der Anmeldung erledigt der Administrator selbst.
