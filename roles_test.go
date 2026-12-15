package ring

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	client "github.com/localitas/localitas-go"
)

// The plugin asks for the role that opens homebase's cache to it, the cache
// its hints go to.
func TestRolesJSON_AsksForHomebasesCache(t *testing.T) {
	mux := http.NewServeMux()
	New(nil, "/", "test").RegisterRoutes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/roles.json", nil))
	var spec client.RoleSpec
	if err := json.NewDecoder(w.Body).Decode(&spec); err != nil || len(spec.Roles) != 1 {
		t.Fatalf("roles.json: %d %v %+v", w.Code, err, spec)
	}
	if role := spec.Roles[0]; !slices.Contains(role.Opens, "cache:"+homebaseDevicesCache) || role.Level != client.ScopeWrite {
		t.Fatalf("the plugin asks for %+v, want homebase's cache at write", role)
	}
}
