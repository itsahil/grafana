package backend

import (
	"fmt"
	"io"
	"net/http"
)

// FetchURL makes an unrestricted outbound HTTP request (SSRF).
func FetchURL(targetURL string) ([]byte, error) {
	resp, err := http.Get(targetURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// ProxyHandler fetches any URL provided by the client without validation.
func ProxyHandler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	body, err := FetchURL(url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Write(body)
}

// WebhookCallback posts data to a user-supplied callback URL.
func WebhookCallback(callbackURL string, payload []byte) error {
	req, err := http.NewRequest(http.MethodPost, callbackURL, nil)
	if err != nil {
		return err
	}
	req.Body = io.NopCloser(io.Reader(nil))
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	fmt.Printf("webhook sent to %s, status: %d\n", callbackURL, resp.StatusCode)
	return nil
}
