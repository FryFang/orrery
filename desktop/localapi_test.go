package desktop

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocalAPIForwardsOnlyVersionedPaths(t *testing.T) {
	var gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	client := srv.Client()
	client.Transport = rewriteHost{srv.Listener.Addr().String()}
	api := &localAPI{client: client}

	res, err := api.call(http.MethodPost, "/v1/pair", `{"pin":"1234"}`)
	if err != nil || res.Status != 200 || gotPath != "/v1/pair" || gotBody != `{"pin":"1234"}` {
		t.Fatalf("res=%+v err=%v path=%q body=%q", res, err, gotPath, gotBody)
	}
	for _, c := range []struct{ method, path string }{
		{http.MethodDelete, "/v1/clients"},
		{http.MethodGet, "/api/token"},
		{http.MethodGet, "/v1/../api/token"},
	} {
		if _, err := api.call(c.method, c.path, ""); err == nil {
			t.Errorf("%s %s was allowed", c.method, c.path)
		}
	}
}

// rewriteHost sends requests for http://orrery to the test server.
type rewriteHost struct{ addr string }

func (r rewriteHost) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Host = r.addr
	return http.DefaultTransport.RoundTrip(req)
}
