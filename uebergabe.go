//go:build windows

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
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
			u.Uebernommen = true
			alt = append(alt, u)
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
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "liste": liste})
}
