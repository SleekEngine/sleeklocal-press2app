package wpbridge

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Regression test for insecure TLS skip is strictly limited to.test/loopback
// and redirects to remote HTTPS hosts are rejected by the insecure local client.
func TestDoctorRedirectKeepsTLSVerification(t *testing.T) {
	if isLocalDevHost("https://printer.local/") {
		t.Fatal(".local mDNS host must NOT disable TLS verification")
	}
	if isLocalDevHost("https://192.168.1.10/") {
		t.Fatal("LAN private IP must NOT disable TLS verification")
	}
	if !isLocalDevHost("https://shop.test/") || !isLocalDevHost("http://127.0.0.1:18000") || !isLocalDevHost("http://localhost:8080") {
		t.Fatal("expected.test, 127.0.0.1, and localhost to remain recognized as local dev hosts")
	}

	redirSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://example.com/wp-json/", http.StatusFound)
	}))
	defer redirSrv.Close()

	client := newHTTPClient(redirSrv.URL, 5*time.Second)
	resp, err := client.Get(redirSrv.URL + "/wp-json/")
	if resp != nil {
		_ = resp.Body.Close()
	}
	if err == nil {
		t.Fatal("local insecure client followed redirect to remote HTTPS host")
	}
}
