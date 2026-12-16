package qbittorrent

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"helperr/types"
)

func TestLoginNoContentAndReferer(t *testing.T) {
	var serverURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Referer") != serverURL {
			t.Errorf("unexpected Referer %q", r.Header.Get("Referer"))
		}
		switch r.URL.Path {
		case "/api/v2/auth/login":
			http.SetCookie(w, &http.Cookie{Name: "SID", Value: "session", Path: "/"})
			w.WriteHeader(http.StatusNoContent)
		case "/api/v2/app/webapiVersion":
			cookie, err := r.Cookie("SID")
			if err != nil || cookie.Value != "session" {
				t.Error("missing session cookie")
			}
			w.Write([]byte("2.14.1"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	serverURL = srv.URL
	q := QBittorrentClient(types.QBittorrentClient{BaseURL: srv.URL, Client: srv.Client()}).Login("admin", "pass")
	if version, err := q.GetAPIVersion(); err != nil || version != "2.14.1" {
		t.Fatalf("version %q, error %v", version, err)
	}
}
