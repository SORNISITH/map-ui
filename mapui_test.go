package mapui

import (
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestFiles(t *testing.T) {
	gin.SetMode(gin.TestMode)
	if New(Config{}).Init() == nil {
		t.Error("no Router accepted")
	}
	r := gin.New()
	if err := New(Config{Router: r.Group("/x"), Lat: 13.36, Lng: 103.86, Texts: map[string]map[string]string{"km": {"Cancel": "Stop"}, "fr": {"Cancel": "Annuler"}}}).Init(); err != nil {
		t.Fatal(err)
	}
	get := func(name string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		if r.ServeHTTP(w, httptest.NewRequest("GET", "/x/map/"+name, nil)); w.Code != want {
			t.Errorf("%s: %d", name, w.Code)
		}
		return w.Body.String()
	}
	var settings struct {
		Lat   float64
		Texts map[string]map[string]string
	}
	if err := json.Unmarshal([]byte(get("settings.json", 200)), &settings); err != nil || settings.Lat != 13.36 || settings.Texts["km"]["Cancel"] != "Stop" || settings.Texts["fr"]["Cancel"] != "Annuler" {
		t.Error(settings, err)
	}
	for _, name := range []string{"maplibre-gl.mjs", "maplibre-gl-worker.mjs", "maplibre-gl.css", "pin.css"} {
		if len(get(name, 200)) < 1000 {
			t.Error(name, " is empty")
		}
	}
	get("km.json", 404)
	get("none.js", 404)
	for _, found := range regexp.MustCompile(`(?:\bt|say)\("([^"]+)"\)|[?:] "([A-Z][^"]+)"`).FindAllStringSubmatch(get("pin.js", 200), -1) {
		for _, lang := range []string{"km", "vi", "zh"} {
			if text := found[1] + found[2]; settings.Texts[lang][text] == "" {
				t.Errorf("%s: %q is missing", lang, text)
			}
		}
	}
	if !strings.Contains(get("pin.js", 200), "export function pick") {
		t.Error("no pick")
	}
}
