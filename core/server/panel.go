package server

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/yulunwang/orrery/core/state"
	"github.com/yulunwang/orrery/core/words"
)

// The panel's parts.
var (
	//go:embed panel.html
	panelHTML string
	//go:embed tokens.css
	tokensCSS string
	//go:embed panel.css
	panelCSS string
	//go:embed panel.js
	panelJS string
	//go:embed icon.png
	iconPNG []byte
)

// panelTemplate is the panel before PanelPage adds the owner's settings.
var panelTemplate = strings.NewReplacer(
	"/*STYLE*/", tokensCSS+panelCSS,
	"/*ICON*/", base64.StdEncoding.EncodeToString(iconPNG),
	"/*SCRIPT*/", panelJS,
).Replace(panelHTML)

// PanelPage is the owner panel as the owner set it up, a self-contained page.
// Inside the desktop app it reaches the API through the app's
// window.orreryStart bridge; served over the tailnet it uses same-origin
// requests. With openSettings it starts on the settings page.
func PanelPage(settings state.Settings, openSettings bool) string {
	setup, err := json.Marshal(map[string]any{"settings": settings.WithDefaults(), "openSettings": openSettings, "languages": words.Languages(), "words": words.All})
	if err != nil {
		panic(err) // it holds only text
	}
	return strings.Replace(panelTemplate, "/*SETUP*/", string(setup), 1)
}

const panelCSP = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

func (s *Server) getPanel(w http.ResponseWriter, _ *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", panelCSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
	io.WriteString(w, PanelPage(s.state().Settings, false))
}

// getIcon serves the icon browsers and phone home screens show for the panel.
func getIcon(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	w.Write(iconPNG)
}
