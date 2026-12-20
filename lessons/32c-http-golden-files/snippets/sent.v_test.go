package sent

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWhatIsSent(t *testing.T) {
	rec := httptest.NewRecorder()
	Hello(rec, httptest.NewRequest("GET", "/", nil))
	show(t, "recorder", rec.Result())

	srv := httptest.NewTestServer(t, http.HandlerFunc(Hello))
	res, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	show(t, "server", res)
}

func show(t *testing.T, from string, res *http.Response) {
	t.Logf("%-8s Content-Type %q, Content-Length %q, has Date: %v, ContentLength %d",
		from, res.Header.Get("Content-Type"), res.Header.Get("Content-Length"),
		res.Header.Get("Date") != "", res.ContentLength)
}
