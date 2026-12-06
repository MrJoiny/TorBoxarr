package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestQBitPreferences_ReportsDHT(t *testing.T) {
	env := newTestEnv(t)
	sid := env.loginQBit(t)

	rec := env.qbitRequest(t, "GET", "/api/v2/app/preferences", nil, "", sid)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var prefs map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&prefs); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	// Arr apps refuse magnets without trackers unless DHT is reported.
	if prefs["dht"] != true {
		t.Errorf("dht = %v, want true", prefs["dht"])
	}
}
