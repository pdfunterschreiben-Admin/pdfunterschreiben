//go:build windows

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

// Entwürfe aus dem Programm „Ladegeräte-Prüfung“: Dort wird das Prüfprotokoll schon am Ladegerät ausgefüllt
// und als Datei in %APPDATA%\Ladegeraete-Pruefung\uebergabe bereitgelegt (Format „LPE1“, gleiche Schlüssel wie
// hier: Zelle -> Text, „#Check Box n“ -> an/aus). Die Service-Mappe holt sie ins Formular „Prüfung elektr. Geräte“.
func uebergabeOrdner() string {
	if a := os.Getenv("APPDATA"); a != "" {
		return filepath.Join(a, "Ladegeraete-Pruefung", "uebergabe")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".ladegeraete-pruefung", "uebergabe")
}

var uebergabeIDRe = regexp.MustCompile(`^[a-f0-9]{16}$`)

type uebergabeDatei struct {
	Format   string         `json:"format"`
	Formular string         `json:"formular"`
	ID       string         `json:"id"`
	Titel    string         `json:"titel"`
	Zeit     int64          `json:"zeit"`
	Von      string         `json:"von"`
	Werte    map[string]any `json:"werte"`
	// nur für die Anzeige: Entwurf wurde schon übernommen (liegt noch als Sicherung im Ordner „uebernommen“)
	Uebernommen bool `json:"uebernommen,omitempty"`
}

func uebergabeLesen(p string) (uebergabeDatei, bool) {
	var u uebergabeDatei
	b, err := os.ReadFile(p)
	if err != nil || json.Unmarshal(b, &u) != nil || u.Format != "LPE1" || u.Formular != "pruefung" || !uebergabeIDRe.MatchString(u.ID) {
		return u, false
	}
	return u, true
}

// GET: Liste der bereitliegenden Entwürfe (neueste zuerst). POST {"id": …}: Entwurf als übernommen ablegen.
func (a *app) handleFormularUebergabe(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	ordner := uebergabeOrdner()
	if r.Method == http.MethodPost {
		var req struct{ ID string }
		if json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req) != nil || !uebergabeIDRe.MatchString(req.ID) {
			json.NewEncoder(w).Encode(map[string]any{"ok": false})
			return
		}
		ziel := filepath.Join(ordner, "uebernommen")
		_ = os.MkdirAll(ziel, 0o755)
		quelle := filepath.Join(ordner, req.ID+".json")
		_ = os.Remove(filepath.Join(ziel, req.ID+".json"))
		json.NewEncoder(w).Encode(map[string]any{"ok": os.Rename(quelle, filepath.Join(ziel, req.ID+".json")) == nil})
		return
	}
	// Handy: erst abholen, was dort bereitliegt (Koppelung vorausgesetzt)
	handyFehler := ""
	if err := handyAbholen(); err != nil {
		handyFehler = err.Error()
	}
	var liste []uebergabeDatei
	dateien, _ := filepath.Glob(filepath.Join(ordner, "*.json"))
	for _, f := range dateien {
		if u, ok := uebergabeLesen(f); ok {
			liste = append(liste, u)
		}
	}
	sort.Slice(liste, func(i, j int) bool { return liste[i].Zeit > liste[j].Zeit })
	// Sicherung: schon übernommene Entwürfe (die letzten 8) bleiben abrufbar, falls bei der Übernahme etwas schiefging
	var alt []uebergabeDatei
	dateien, _ = filepath.Glob(filepath.Join(ordner, "uebernommen", "*.json"))
	for _, f := range dateien {
		if u, ok := uebergabeLesen(f); ok {
			offen := false
			for _, o := range liste {
				if o.ID == u.ID {
					offen = true // neuere Fassung desselben Entwurfs liegt schon offen bereit
				}
			}
			if !offen {
				u.Uebernommen = true
				alt = append(alt, u)
			}
		}
	}
	sort.Slice(alt, func(i, j int) bool { return alt[i].Zeit > alt[j].Zeit })
	if len(alt) > 8 {
		for _, u := range alt[8:] {
			_ = os.Remove(filepath.Join(ordner, "uebernommen", u.ID+".json"))
		}
		alt = alt[:8]
	}
	liste = append(liste, alt...)
	if liste == nil {
		liste = []uebergabeDatei{}
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "liste": liste, "handyFehler": handyFehler})
}

// ---------- Handy: Koppelung und Abholen ----------
// Die Handy-Seite (service-mappe.github.io/pruefung) legt Entwürfe verschlüsselt in einem Postfach auf dem Server ab.
// Postfach-Kennung und Schlüssel entstehen hier und gelangen nur per QR-Code ins Handy. Format der Entwürfe: „LPV1“ =
// 4 Byte Kennung | 12 Byte IV | AES-256-GCM(JSON im Format „LPE1“).
type handyKoppelung struct {
	PID string `json:"pid"` // 32 Hexzeichen, Postfach auf dem Server
	Key string `json:"key"` // 32 Byte, Base64 (URL-sicher, ohne Auffüllung)
}

func handyKoppelungDatei() string { return filepath.Join(dataDir(), "handy-pruefung.json") }

func handyKoppelungLesen(neu bool) (handyKoppelung, bool, error) {
	var k handyKoppelung
	if !neu {
		if b, err := os.ReadFile(handyKoppelungDatei()); err == nil && json.Unmarshal(b, &k) == nil && len(k.PID) == 32 && len(k.Key) == 43 {
			return k, true, nil
		}
	}
	p, s := make([]byte, 16), make([]byte, 32)
	if _, err := rand.Read(p); err != nil {
		return k, false, err
	}
	if _, err := rand.Read(s); err != nil {
		return k, false, err
	}
	k = handyKoppelung{PID: hex.EncodeToString(p), Key: base64.RawURLEncoding.EncodeToString(s)}
	b, _ := json.Marshal(k)
	return k, false, os.WriteFile(handyKoppelungDatei(), b, 0o600)
}

const handyPruefungURL = "https://service-mappe.github.io/pruefung/"

// GET: Koppelung (QR-Code) anzeigen; POST {"neu":true}: neue Koppelung (altes Handy ist dann abgekoppelt)
func (a *app) handleFormularHandyKoppeln(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	var req struct{ Neu bool }
	if r.Method == http.MethodPost {
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<12)).Decode(&req)
	}
	k, _, err := handyKoppelungLesen(req.Neu)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "Koppelung nicht möglich: " + err.Error()})
		return
	}
	u := handyPruefungURL + "#p=" + k.PID + "&k=" + k.Key
	png, err := qrcode.Encode(u, qrcode.Medium, 360)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "QR-Code nicht möglich."})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "url": u, "qr": "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)})
}

func entwurfEntschluesseln(key string, blob string) ([]byte, error) {
	k, err := base64.RawURLEncoding.DecodeString(key)
	if err != nil || len(k) != 32 {
		return nil, errors.New("Schlüssel ungültig")
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(blob))
	if err != nil || len(b) < 4+12+16 || string(b[:4]) != "LPV1" {
		return nil, errors.New("Entwurf unlesbar")
	}
	blk, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, b[4:16], b[16:], nil)
}

// Holt die Entwürfe aus dem Postfach, legt sie im Übergabeordner ab und räumt sie danach (erst dann) auf dem Server weg.
func handyAbholen() error {
	k, da, _ := handyKoppelungLesen(false)
	if !da || ReportURL == "" {
		return nil
	}
	t, err := serverText(map[string]any{"key": ReportKey, "event": "p_holen", "pid": k.PID}, 20*time.Second)
	if err != nil {
		return errors.New("Keine Verbindung zum Server – die Handy-Entwürfe konnten nicht geprüft werden.")
	}
	t = strings.ReplaceAll(t, "\r", "")
	if !strings.HasPrefix(t, "OK\n") && t != "OK" {
		return errors.New("Der Server hat die Handy-Entwürfe nicht herausgegeben.")
	}
	t = strings.TrimPrefix(strings.TrimPrefix(t, "OK"), "\n")
	ordner := uebergabeOrdner()
	_ = os.MkdirAll(ordner, 0o755)
	var erledigt []string
	fehler := 0
	for _, z := range strings.Split(t, "\n") {
		c := strings.SplitN(z, "\t", 3)
		if len(c) != 3 || !uebergabeIDRe.MatchString(c[0]) {
			continue
		}
		klar, err := entwurfEntschluesseln(k.Key, c[2])
		var u uebergabeDatei
		if err != nil || json.Unmarshal(klar, &u) != nil || u.Format != "LPE1" || u.Formular != "pruefung" || u.ID != c[0] {
			fehler++ // bleibt auf dem Server liegen
			continue
		}
		// schon in genau dieser Fassung übernommen? Dann nichts mehr ablegen
		if alt, ok := uebergabeLesen(filepath.Join(ordner, "uebernommen", u.ID+".json")); ok && alt.Zeit >= u.Zeit {
			erledigt = append(erledigt, u.ID)
			continue
		}
		b, _ := json.MarshalIndent(u, "", " ")
		tmp := filepath.Join(ordner, u.ID+".tmp")
		if os.WriteFile(tmp, b, 0o644) != nil || os.Rename(tmp, filepath.Join(ordner, u.ID+".json")) != nil {
			fehler++
			continue
		}
		erledigt = append(erledigt, u.ID)
	}
	if len(erledigt) > 0 {
		_, _ = serverText(map[string]any{"key": ReportKey, "event": "p_erledigt", "pid": k.PID, "ids": erledigt}, 20*time.Second)
	}
	if fehler > 0 {
		return errors.New("Ein Handy-Entwurf war nicht lesbar (Handy neu koppeln?).")
	}
	return nil
}
