package qbittorrent

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	config "helperr/Services/Config"
	"helperr/types"
)

func TestListOnlyCleansMatchingTorrents(t *testing.T) {
	previous := config.Env.UndesiredExtentions
	config.Env.UndesiredExtentions = map[string]bool{".exe": true}
	defer func() { config.Env.UndesiredExtentions = previous }()
	var deleted, inspected []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/torrents/info":
			json.NewEncoder(w).Encode([]types.Torrent{
				{Hash: "wanted", Category: "radarr", SavePath: "/downloads/radarr"},
				{Hash: "other", Category: "tv-sonarr", SavePath: "/downloads/tv-sonarr"},
				{Hash: "elsewhere", Category: "radarr", SavePath: "/elsewhere"},
			})
		case "/api/v2/torrents/files":
			r.ParseForm()
			hash := r.Form.Get("hash")
			inspected = append(inspected, hash)
			json.NewEncoder(w).Encode([]types.TorrentContent{{Name: "bad.exe"}})
		case "/api/v2/torrents/delete":
			r.ParseForm()
			deleted = append(deleted, r.Form.Get("hashes"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	q := QBittorrentClient(types.QBittorrentClient{BaseURL: srv.URL, Client: srv.Client(), Cookie: &http.Cookie{}})
	if _, err := q.List(types.Filter{Category: types.Radarr, Path: "/downloads/radarr"}); err != nil {
		t.Fatal(err)
	}
	if len(inspected) != 1 || inspected[0] != "wanted" {
		t.Errorf("inspected %v", inspected)
	}
	if len(deleted) != 1 || deleted[0] != "wanted" {
		t.Errorf("deleted %v", deleted)
	}
}
