// Package mapui:
//
//	maps := mapui.New(mapui.Config{Router: r})
//	err := maps.Init()
//
// Browser: const { pick } = await import("/map/pin.js"); const point = await pick()
// Routes: GET /map/:file
// Custom: Config{Lat: 13.36, Lng: 103.86, Style: "https://tiles.example.com/style.json"}
package mapui

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed web
var web embed.FS

// Config [Public]: settings.
type Config struct {
	Router gin.IRouter                  // required
	Prefix string                       // "/map" (default)
	Style  string                       // "https://tiles.openfreemap.org/styles/liberty" (default), a MapLibre style
	Lat    float64                      // 11.5564 (default), the first place on the map
	Lng    float64                      // 104.9282 (default)
	CSS    string                       // ":host{--primary:#a30}"
	Texts  map[string]map[string]string // {"km": {"Cancel": "ឈប់"}}, language -> English text -> your text
}

// Module [Public]: a window to choose a place on a map.
type Module struct{ config Config }

// New [Public]: creates the module.
func New(config Config) *Module {
	if config.Prefix == "" {
		config.Prefix = "/map"
	}
	if config.Style == "" {
		config.Style = "https://tiles.openfreemap.org/styles/liberty"
	}
	if config.Lat == 0 && config.Lng == 0 {
		config.Lat, config.Lng = 11.5564, 104.9282
	}
	return &Module{config}
}

// Init [Public]: mounts the files.
func (m *Module) Init() error {
	c := m.config
	if c.Router == nil {
		return errors.New("map-ui: Router is required")
	}
	texts := map[string]map[string]string{}
	for _, lang := range []string{"km", "vi", "zh"} {
		source, err := web.ReadFile("web/" + lang + ".json")
		if err != nil {
			return fmt.Errorf("map-ui: %w", err)
		}
		words := map[string]string{}
		if err := json.Unmarshal(source, &words); err != nil {
			return fmt.Errorf("map-ui: %s: %w", lang, err)
		}
		texts[lang] = words
	}
	for lang, own := range c.Texts {
		if texts[lang] == nil {
			texts[lang] = map[string]string{}
		}
		maps.Copy(texts[lang], own)
	}
	settings := gin.H{"style": c.Style, "lat": c.Lat, "lng": c.Lng, "css": c.CSS, "texts": texts}
	c.Router.GET(c.Prefix+"/:file", func(g *gin.Context) {
		if g.Param("file") == "settings.json" {
			g.Header("Cache-Control", "no-cache")
			g.JSON(http.StatusOK, settings)
			return
		}
		serveFile(g)
	})
	return nil
}

// serveFile [Route]: GET /map/:file
func serveFile(c *gin.Context) {
	name, kind := c.Param("file"), "text/javascript; charset=utf-8"
	if strings.HasSuffix(name, ".css") {
		kind = "text/css; charset=utf-8"
	}
	c.Header("X-Content-Type-Options", "nosniff")
	if data, err := web.ReadFile("web/" + name + ".gz"); err == nil {
		c.Header("Content-Encoding", "gzip")
		c.Header("Cache-Control", "public, max-age=604800")
		c.Data(http.StatusOK, kind, data)
		return
	}
	if name != "pin.js" && name != "pin.css" {
		c.Status(http.StatusNotFound)
		return
	}
	data, err := web.ReadFile("web/" + name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, kind, data)
}
