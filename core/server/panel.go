package server

import (
	_ "embed"
	"io"
	"net/http"
	"strings"
)

//go:embed panel.html
var panelHTML string

//go:embed tokens.css
var tokensCSS string

//go:embed icon.png
var iconPNG []byte

// PanelPage is the owner panel, a self-contained page. Inside the desktop app
// it reaches the API through the app's window.orreryStart bridge; served over
// the tailnet it uses same-origin requests.
var PanelPage = strings.Replace(panelHTML, "/*TOKENS*/", tokensCSS, 1)

const panelCSP = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

func getPanel(w http.ResponseWriter, _ *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", panelCSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
	io.WriteString(w, PanelPage)
}

// getIcon serves the icon browsers and phone home screens show for the panel.
func getIcon(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	w.Write(iconPNG)
}
