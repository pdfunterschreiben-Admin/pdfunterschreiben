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
	"strconv"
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
	// Fotos vom Handy (Typenschild, Messgerät …), nur für die Anzeige – liegen als <id>.foto<nr>.<art>.jpg daneben
	Fotos []uebergabeFoto `json:"fotos,omitempty"`
	// nur für die Anzeige: Entwurf wurde schon übernommen (liegt noch als Sicherung im Ordner „uebernommen“)
	Uebernommen bool `json:"uebernommen,omitempty"`
}

type uebergabeFoto struct {
	Nr  int    `json:"nr"`
	Art string `json:"art"` // typenschild | messung | sonst
}

var uebergabeFotoRe = regexp.MustCompile(`^([a-f0-9]{16})\.foto(\d{1,2})\.(typenschild|messung|sonst)\.jpg$`)

// Fotos eines Entwurfs aus den angegebenen Ordnern (Duplikate je Nummer nur einmal)
func uebergabeFotos(id string, ordner ...string) []uebergabeFoto {
	var l []uebergabeFoto
	seen := map[int]bool{}
	for _, o := range ordner {
		dateien, _ := filepath.Glob(filepath.Join(o, id+".foto*.jpg"))
		for _, f := range dateien {
			m := uebergabeFotoRe.FindStringSubmatch(filepath.Base(f))
			if m == nil {
				continue
			}
			n, _ := strconv.Atoi(m[2])
			if !seen[n] {
				seen[n] = true
				l = append(l, uebergabeFoto{Nr: n, Art: m[3]})
			}
		}
	}
	sort.Slice(l, func(i, j int) bool { return l[i].Nr < l[j].Nr })
	return l
}

func uebergabeFotoDatei(id string, nr int, ordner ...string) string {
	for _, f := range uebergabeFotos(id, ordner...) {
		if f.Nr == nr {
			for _, o := range ordner {
				g, _ := filepath.Glob(filepath.Join(o, id+".foto"+strconv.Itoa(nr)+".*.jpg"))
				if len(g) > 0 {
					return g[0]
				}
			}
		}
	}
	return ""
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
		if fs, _ := filepath.Glob(filepath.Join(ordner, req.ID+".foto*.jpg")); len(fs) > 0 {
			for _, f := range fs {
				_ = os.Rename(f, filepath.Join(ziel, filepath.Base(f)))
			}
		}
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
			u.Fotos = uebergabeFotos(u.ID, ordner, filepath.Join(ordner, "uebernommen"))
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
				u.Fotos = uebergabeFotos(u.ID, filepath.Join(ordner, "uebernommen"))
				alt = append(alt, u)
			}
		}
	}
	sort.Slice(alt, func(i, j int) bool { return alt[i].Zeit > alt[j].Zeit })
	if len(alt) > 8 {
		for _, u := range alt[8:] {
			_ = os.Remove(filepath.Join(ordner, "uebernommen", u.ID+".json"))
			if fs, _ := filepath.Glob(filepath.Join(ordner, "uebernommen", u.ID+".foto*.jpg")); len(fs) > 0 {
				for _, f := range fs {
					_ = os.Remove(f)
				}
			}
		}
		alt = alt[:8]
	}
	liste = append(liste, alt...)
	if liste == nil {
		liste = []uebergabeDatei{}
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "liste": liste, "handyFehler": handyFehler})
}

// GET ?id=…&nr=…: ein Foto eines Entwurfs (JPEG)
func (a *app) handleFormularUebergabeFoto(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	nr, err := strconv.Atoi(r.URL.Query().Get("nr"))
	if !uebergabeIDRe.MatchString(id) || err != nil || nr < 0 || nr > 99 {
		http.NotFound(w, r)
		return
	}
	ordner := uebergabeOrdner()
	f := uebergabeFotoDatei(id, nr, ordner, filepath.Join(ordner, "uebernommen"))
	if f == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, f)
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
	alt := ""
	if req.Neu {
		if k0, _, err := handyKoppelungLesen(false); err == nil {
			alt = k0.PID
		}
	}
	k, _, err := handyKoppelungLesen(req.Neu)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "Koppelung nicht möglich: " + err.Error()})
		return
	}
	// Server: dieses Handy darf Fotos lesen lassen (Texterkennung); das alte Handy verliert das Recht
	go func(neu, alt string) {
		if ReportURL == "" {
			return
		}
		if alt != "" && alt != neu {
			_, _ = serverText(map[string]any{"key": ReportKey, "event": "p_abmelden", "pid": alt}, 30*time.Second)
		}
		_, _ = serverText(map[string]any{"key": ReportKey, "event": "p_anmelden", "pid": neu}, 30*time.Second)
	}(k.PID, alt)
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
		var kopf struct {
			Format string `json:"format"`
		}
		if err == nil && json.Unmarshal(klar, &kopf) == nil && kopf.Format == "LPF1" {
			// Foto-Teilstück: erst lokal sichern, dann gilt es als abgeholt; fertige Fotos werden unten zusammengesetzt
			if fotoTeilAblegen(ordner, klar) {
				erledigt = append(erledigt, c[0])
			} else {
				fehler++
			}
			continue
		}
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
	fotosZusammensetzen(ordner)
	if len(erledigt) > 0 {
		_, _ = serverText(map[string]any{"key": ReportKey, "event": "p_erledigt", "pid": k.PID, "ids": erledigt}, 20*time.Second)
	}
	if fehler > 0 {
		return errors.New("Ein Handy-Entwurf war nicht lesbar (Handy neu koppeln?).")
	}
	return nil
}

// ---------- Fotos: Teilstücke (Format „LPF1“) ----------
// Ein Foto (JPEG, Base64) ist zu groß für einen Postfach-Eintrag und kommt in Teilstücken:
// {"format":"LPF1","e":<Entwurf>,"nr":0-29,"art":"typenschild|messung|sonst","teil":0..,"von":n,"d":<Base64-Teil>}
type fotoTeil struct {
	Format string `json:"format"`
	E      string `json:"e"`
	Nr     int    `json:"nr"`
	Art    string `json:"art"`
	Teil   int    `json:"teil"`
	Von    int    `json:"von"`
	D      string `json:"d"`
}

var fotoBase64Re = regexp.MustCompile(`^[A-Za-z0-9+/=]*$`)

func fotoTeilAblegen(ordner string, klar []byte) bool {
	var t fotoTeil
	if json.Unmarshal(klar, &t) != nil || t.Format != "LPF1" || !uebergabeIDRe.MatchString(t.E) || t.Nr < 0 || t.Nr > 29 ||
		(t.Art != "typenschild" && t.Art != "messung" && t.Art != "sonst") || t.Von < 1 || t.Von > 60 || t.Teil < 0 || t.Teil >= t.Von ||
		t.D == "" || len(t.D) > 40000 || !fotoBase64Re.MatchString(t.D) {
		return false
	}
	// war dieses Foto schon fertig? Dann nichts neu anlegen (Handy hat es doppelt gesendet)
	if fs, _ := filepath.Glob(filepath.Join(ordner, t.E+".foto"+strconv.Itoa(t.Nr)+".*.jpg")); len(fs) > 0 {
		return true
	}
	if fs, _ := filepath.Glob(filepath.Join(ordner, "uebernommen", t.E+".foto"+strconv.Itoa(t.Nr)+".*.jpg")); len(fs) > 0 {
		return true
	}
	_ = os.MkdirAll(ordner, 0o755)
	name := filepath.Join(ordner, t.E+".teil"+strconv.Itoa(t.Nr)+"."+strconv.Itoa(t.Teil)+".lpf")
	tmp := name + ".tmp"
	if os.WriteFile(tmp, klar, 0o644) != nil {
		return false
	}
	return os.Rename(tmp, name) == nil
}

// Sind alle Teile eines Fotos da, wird daraus <id>.foto<nr>.<art>.jpg; die Teilstücke werden danach gelöscht.
// Alte, nie vollständig gewordene Teilstücke (über 30 Tage) werden aufgeräumt.
func fotosZusammensetzen(ordner string) {
	dateien, _ := filepath.Glob(filepath.Join(ordner, "*.teil*.lpf"))
	gruppen := map[string][]fotoTeil{}
	pfade := map[string][]string{}
	for _, f := range dateien {
		b, err := os.ReadFile(f)
		var t fotoTeil
		if err != nil || json.Unmarshal(b, &t) != nil || t.Format != "LPF1" {
			continue
		}
		if st, err := os.Stat(f); err == nil && time.Since(st.ModTime()) > 30*24*time.Hour {
			_ = os.Remove(f)
			continue
		}
		k := t.E + "|" + strconv.Itoa(t.Nr)
		gruppen[k] = append(gruppen[k], t)
		pfade[k] = append(pfade[k], f)
	}
	for k, teile := range gruppen {
		von := teile[0].Von
		have := map[int]string{}
		for _, t := range teile {
			if t.Von == von {
				have[t.Teil] = t.D
			}
		}
		if len(have) != von {
			continue
		}
		var sb strings.Builder
		for i := 0; i < von; i++ {
			sb.WriteString(have[i])
		}
		jpg, err := base64.StdEncoding.DecodeString(sb.String())
		if err != nil || len(jpg) < 4 || jpg[0] != 0xFF || jpg[1] != 0xD8 {
			for _, p := range pfade[k] {
				_ = os.Remove(p) // kaputt: verwerfen, das Handy sendet bei Bedarf neu
			}
			continue
		}
		t := teile[0]
		ziel := filepath.Join(ordner, t.E+".foto"+strconv.Itoa(t.Nr)+"."+t.Art+".jpg")
		tmp := ziel + ".tmp"
		if os.WriteFile(tmp, jpg, 0o644) != nil || os.Rename(tmp, ziel) != nil {
			continue
		}
		for _, p := range pfade[k] {
			_ = os.Remove(p)
		}
	}
}
