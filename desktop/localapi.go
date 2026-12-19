package desktop

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// localAPI forwards the panel page's requests to the service's local API.
type localAPI struct {
	client *http.Client
}

// apiResponse is what the page receives for each call.
type apiResponse struct {
	Status int `json:"status"`
	Body   any `json:"body"`
}

// call performs one request. Only the service's versioned API is reachable.
func (a *localAPI) call(method, path, body string) (apiResponse, error) {
	if method != http.MethodGet && method != http.MethodPost {
		return apiResponse{}, errors.New("unsupported method")
	}
	if !strings.HasPrefix(path, "/v1/") || strings.Contains(path, "..") {
		return apiResponse{}, errors.New("unsupported path")
	}
	req, err := http.NewRequest(method, "http://orrery"+path, bytes.NewReader([]byte(body)))
	if err != nil {
		return apiResponse{}, err
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return apiResponse{}, errors.New("the Orrery service is not running")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return apiResponse{}, err
	}
	out := apiResponse{Status: resp.StatusCode}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &out.Body); err != nil {
			return apiResponse{}, err
		}
	}
	return out, nil
}
