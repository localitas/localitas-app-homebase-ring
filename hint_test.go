package ring

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	client "github.com/localitas/localitas-go"
)

// The hint that devices changed goes to the cache homebase made as itself,
// which core keeps as homebase's and names homebase:homebase: a plugin
// naming it "homebase" alone would name a cache of its own, or one no app
// owns, which homebase never watches.
func TestHint_GoesToHomebasesOwnCache(t *testing.T) {
	paths := make(chan string, 1)
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.URL.EscapedPath()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"result":{"seq":1}}`))
	}))
	defer core.Close()
	New(client.New(core.URL).WithToken("lt_app"), "/", "test").hintDevicesChanged(context.Background())
	if got, want := <-paths, "/apps/cache/api/caches/homebase:homebase/pubsub/devices/publish"; got != want {
		t.Fatalf("the hint went to %s, want %s", got, want)
	}
}
