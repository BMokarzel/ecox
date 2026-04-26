package controller_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func decodeJSON(t *testing.T, w *httptest.ResponseRecorder, dest any) error {
	t.Helper()
	return json.NewDecoder(w.Body).Decode(dest)
}

func newBadBodyRequest(method, path string) *http.Request {
	req := httptest.NewRequest(method, path, bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func recordRequest(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}
