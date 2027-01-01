// Medo | Mohammad Salem

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMedoStop(t *testing.T) {
	h := medoShield(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for _, c := range []struct {
		off  bool
		from string
		code int
	}{{false, "192.168.1.5:1", 200}, {true, "192.168.1.5:1", 503}, {true, "127.0.0.1:1", 200}} {
		msOff.Store(c.off)
		r := httptest.NewRequest("GET", "http://192.168.1.3:47800/", nil)
		r.RemoteAddr = c.from
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.code {
			t.Fatal(c, w.Code)
		}
	}
	if !medoNewer("0.10", "0.5") || medoNewer("0.5", "0.5") {
		t.Fatal("version")
	}
}
