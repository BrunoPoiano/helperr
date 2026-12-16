package qbittorrent

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"helperr/types"
)

func TestTorrentContentsUsesGET(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/torrents/files" || r.URL.Query().Get("hash") != "abc" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Write([]byte(`[{"name":"movie.mkv"}]`))
	}))
	defer srv.Close()
	q := QBittorrentClient(types.QBittorrentClient{BaseURL: srv.URL, Client: srv.Client()})
	files, err := q.TorrentsContents("abc")
	if err != nil || len(files) != 1 || files[0].Name != "movie.mkv" {
		t.Fatalf("files %v, error %v", files, err)
	}
}

func TestHTTPFailureIsReported(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "denied", http.StatusForbidden) }))
	defer srv.Close()
	q := QBittorrentClient(types.QBittorrentClient{BaseURL: srv.URL, Client: srv.Client()})
	if err := q.RelocateTorrent("abc", "/library"); err == nil {
		t.Fatal("expected HTTP error")
	}
}

func TestLoginWithoutCookie(t *testing.T) {
	for _, tc := range []struct {
		body    string
		success bool
	}{{"Fails.", false}, {"Ok.", true}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(tc.body)) }))
		q := QBittorrentClient(types.QBittorrentClient{BaseURL: srv.URL, Client: srv.Client()}).Login("user", "pass")
		if (q.loginErr == nil) != tc.success {
			t.Errorf("login %q: %v", tc.body, q.loginErr)
		}
		srv.Close()
	}
}
