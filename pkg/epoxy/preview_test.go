package epoxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestPreview(t *testing.T) {
	echo := func(name string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, name+" "+r.Host+r.URL.Path)
		}))
	}
	preview := echo("preview")
	defer preview.Close()
	api := echo("api")
	defer api.Close()
	public := fstest.MapFS{"index.html": {Data: []byte("staging")}}

	get := func(e Epoxy, path string, cookie bool) string {
		r := httptest.NewRequest(http.MethodGet, "https://admin.test"+path, nil)
		if cookie {
			r.AddCookie(&http.Cookie{Name: previewCookie, Value: "x"})
		}
		w := httptest.NewRecorder()
		e.(*epoxy).ServeHTTP(w, r)
		return w.Body.String()
	}

	e, err := New(public, "/", preview.URL, Route{Prefix: "/api/x", Target: api.URL})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		path   string
		cookie bool
		want   string
	}{
		{"/", false, "staging"},
		{"/companies/1", false, "staging"},
		{"/_preview/open", false, "preview admin.test/_preview/open"},
		{"/", true, "preview admin.test/"},
		{"/companies/1", true, "preview admin.test/companies/1"},
		{"/api/x/y", true, "api admin.test/api/x/y"},
		{"/api/x/y", false, "api admin.test/api/x/y"},
	} {
		if got := get(e, c.path, c.cookie); got != c.want {
			t.Errorf("%s cookie=%v: got %q, want %q", c.path, c.cookie, got, c.want)
		}
	}

	prefixed, err := New(public, "/admin", preview.URL)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"/admin/":        "preview admin.test/",
		"/admin/main.js": "preview admin.test/main.js",
		"/_preview/open": "preview admin.test/_preview/open",
	} {
		if got := get(prefixed, path, true); got != want {
			t.Errorf("prefixed %s: got %q, want %q", path, got, want)
		}
	}

	off, err := New(public, "/", "", Route{Prefix: "/api/x", Target: api.URL})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", "/_preview/open"} {
		if got := get(off, path, true); got != "staging" {
			t.Errorf("off %s: got %q, want staging", path, got)
		}
	}
}
