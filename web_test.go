package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["agente"] != "ara1316" || health["porta"] != float64(13160) {
		t.Fatalf("health: %v", health)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var demo Result
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if demo.Count != 8 {
		t.Fatalf("demo count %d", demo.Count)
	}
	resp, _ = http.Get(srv.URL + "/")
	body := make([]byte, 200000)
	n, _ := resp.Body.Read(body)
	resp.Body.Close()
	if !strings.Contains(string(body[:n]), `data-lang="es"`) {
		t.Fatal("page missing selector")
	}
	resp, _ = http.Post(srv.URL+"/api/guide", "application/json",
		strings.NewReader(`{"items":[{"title":"A","year":2000,"emotion":5}]}`))
	if resp.StatusCode != 200 {
		t.Fatalf("guide status %d", resp.StatusCode)
	}
	resp.Body.Close()
	resp, _ = http.Post(srv.URL+"/api/guide", "application/json", strings.NewReader(`{}`))
	if resp.StatusCode != 400 {
		t.Fatalf("bad guide status %d", resp.StatusCode)
	}
	resp.Body.Close()
}
