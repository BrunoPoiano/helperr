package qbittorrent

import (
	"net/http"
	"net/http/httptest"
	"testing"

	config "helperr/Services/Config"
	"helperr/types"
)

func TestListRequestsOnlySelectedCategory(t *testing.T) {
	previous := config.Env.UndesiredExtentions
	config.Env.UndesiredExtentions = nil
	defer func() { config.Env.UndesiredExtentions = previous }()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/torrents/info" || r.URL.Query().Get("category") != "tv-sonarr" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		// Keep local filtering even if a server returns extra entries.
		w.Write([]byte(`[{"hash":"one","category":"tv-sonarr","save_path":"/downloads/tv-sonarr"},{"hash":"two","category":"radarr","save_path":"/downloads/radarr"}]`))
	}))
	defer srv.Close()
	q := QBittorrentClient(types.QBittorrentClient{BaseURL: srv.URL, Client: srv.Client(), Cookie: &http.Cookie{}})
	got, err := q.List(types.Filter{Category: types.Sonarr})
	if err != nil || len(got) != 1 || got[0].Hash != "one" {
		t.Fatalf("got %v, error %v", got, err)
	}
	if calls != 1 {
		t.Fatalf("expected one request, got %d", calls)
	}
	if _, err := q.List(types.Filter{Category: "unknown"}); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatal("invalid category triggered an unfiltered request")
	}
}
