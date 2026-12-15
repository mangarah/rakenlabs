package svc

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestParseFields(t *testing.T) {
	long := strings.Repeat("a", maxValueRunes+1)
	cases := []struct {
		name string
		in   map[string]any
		ok   bool
	}{
		{"valid", map[string]any{"name": "server-saya", "plan": "1C1G"}, true},
		{"empty", map[string]any{}, false},
		{"non-string value", map[string]any{"name": 5}, false},
		{"reserved key", map[string]any{"status": "aktif"}, false},
		{"bad key", map[string]any{"Name": "x"}, false},
		{"value too long", map[string]any{"name": long}, false},
	}
	for _, tc := range cases {
		_, err := parseFields(tc.in)
		if (err == nil) != tc.ok {
			t.Errorf("%s: err=%v, want ok=%v", tc.name, err, tc.ok)
		}
	}
}

func TestResourceJSONIsFlat(t *testing.T) {
	r := Resource{ID: "1", Status: "aktif", CreatedAt: time.Unix(0, 0).UTC(), Fields: map[string]string{"name": "x", "id": "spoofed"}}
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["name"] != "x" || got["id"] != "1" || got["status"] != "aktif" {
		t.Errorf("unexpected json: %s", raw)
	}
}

func TestKindsMatchFrontend(t *testing.T) {
	for _, k := range []string{"vps", "vps-nat", "database", "penyimpanan", "domain", "layanan-api", "pembayaran", "keamanan", "tagihan-cloud"} {
		if !Kinds[k] {
			t.Errorf("kind %q missing", k)
		}
	}
}

func TestPrice(t *testing.T) {
	cases := []struct {
		kind   string
		f      map[string]string
		want   int64
		wantOK bool
	}{
		{"vps", map[string]string{"plan": "2 vCPU · 2 GB RAM · 40 GB · Rp 36.000/bln"}, 36000, true},
		{"vps", map[string]string{"plan": "2 vCPU · 2 GB RAM · 40 GB · Rp 1/bln"}, 36000, true}, // label price is ignored
		{"vps", map[string]string{"plan": "palsu"}, 0, false},
		{"vps-nat", map[string]string{"plan": "4C8G · 4 vCPU · 8 GB · 25 GB · Rp 120.000/bln"}, 120000, true},
		{"penyimpanan", map[string]string{"size": "1 TB · Rp 650.000/bln"}, 650000, true},
		{"database", map[string]string{"engine": "PostgreSQL 16 + PostGIS · Rp 12.500/GB", "size": "5 GB"}, 62500, true},
		{"database", map[string]string{"engine": "Redis 7 · harga menyusul", "size": "1 GB"}, 0, false},
		{"domain", map[string]string{"domain": "a.com"}, 0, true},
	}
	for _, tc := range cases {
		got, err := Price(tc.kind, tc.f)
		if (err == nil) != tc.wantOK || got != tc.want {
			t.Errorf("%s %v: got %d, %v; want %d ok=%v", tc.kind, tc.f, got, err, tc.want, tc.wantOK)
		}
	}
}
