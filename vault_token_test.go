package ring

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	client "github.com/localitas/localitas-go"
)

// Ring hands out a new refresh token each time the plugin signs in and the
// old one stops working: the new one is written back to the credential in
// the vault, the credential's other secrets kept, so the plugin signs in
// after a restart. It was put in a map and dropped, with "updated refresh
// token in vault" logged.
func TestUpdateVaultToken_WritesTheRotatedTokenBack(t *testing.T) {
	written := make(chan map[string]string, 1)
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /apps/vault/api/credentials/cred-1/secrets":
			json.NewEncoder(w).Encode(map[string]string{"ring_refresh_token": "used-up", "email": "me@example.com"})
		case "PUT /apps/vault/api/credentials/cred-1/secrets":
			var body struct {
				Data map[string]string `json:"data"`
			}
			json.NewDecoder(r.Body).Decode(&body)
			written <- body.Data
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer core.Close()

	auth := NewRingAuth(client.New(core.URL).WithToken("lt_ring"), "cred-1", "", "hw")
	if err := auth.updateVaultToken("fresh"); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-written:
		if got["ring_refresh_token"] != "fresh" || got["email"] != "me@example.com" {
			t.Fatalf("the vault was written %v, want the fresh token beside the other secrets", got)
		}
	default:
		t.Fatal("the rotated token was never written to the vault")
	}
}
