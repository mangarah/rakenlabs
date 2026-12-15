package svc

import (
	"errors"
	"strings"
)

// ErrNoPrice means the kind is not billed here, or the chosen option has no price yet.
var ErrNoPrice = errors.New("harga belum tersedia")

// Prices are rupiah per month. Keys are the option text before " · Rp" in
// frontend/src/pages/resources.ts: the server decides the price, never the client.
var (
	vpsPrice = map[string]int64{
		"2 vCPU · 2 GB RAM · 40 GB": 36000, "2 vCPU · 2 GB RAM · 50 GB": 45000,
		"2 vCPU · 4 GB RAM · 60 GB": 54000, "2 vCPU · 4 GB RAM · 70 GB": 75000,
		"2 vCPU · 8 GB RAM · 80 GB": 90000, "2 vCPU · 8 GB RAM · 100 GB": 111000,
		"4 vCPU · 8 GB RAM · 180 GB": 336000, "4 vCPU · 16 GB RAM · 220 GB": 513000,
		"8 vCPU · 16 GB RAM · 300 GB": 735000, "8 vCPU · 32 GB RAM · 380 GB": 990000,
		"16 vCPU · 32 GB RAM · 450 GB": 1473000, "16 vCPU · 64 GB RAM · 540 GB": 1944000,
	}
	natPrice = map[string]int64{
		"1C1G · 1 vCPU · 1 GB · 10 GB": 20000, "1C2G · 1 vCPU · 2 GB · 10 GB": 25000,
		"2C2G · 2 vCPU · 2 GB · 10 GB": 30000, "2C4G · 2 vCPU · 4 GB · 15 GB": 50000,
		"2C8G · 2 vCPU · 8 GB · 20 GB": 90000, "4C8G · 4 vCPU · 8 GB · 25 GB": 120000,
	}
	storagePrice = map[string]int64{
		"10 GB": 6500, "20 GB": 13000, "50 GB": 32500, "100 GB": 65000,
		"200 GB": 130000, "500 GB": 325000, "1 TB": 650000, "2 TB": 1300000,
	}
	dbPerGB = map[string]int64{
		"PostgreSQL 16": 10000, "MySQL 8": 10000, "MariaDB 11": 10000,
		"PostgreSQL 16 + PostGIS": 12500, "PostgreSQL 16 + pgvector": 12500,
		"PostgreSQL 16 + PostGIS + pgvector": 15000,
	}
	dbGB = map[string]int64{"1 GB": 1, "5 GB": 5, "10 GB": 10, "20 GB": 20}
)

func optionKey(s string) string {
	key, _, _ := strings.Cut(s, " · Rp")
	return key
}

// Price returns the first-month charge for a request. A zero price with a nil
// error means the kind is not billed yet (domain, keamanan, ...).
func Price(kind string, f map[string]string) (int64, error) {
	switch kind {
	case "vps":
		return lookup(vpsPrice, f["plan"])
	case "vps-nat":
		return lookup(natPrice, f["plan"])
	case "penyimpanan":
		return lookup(storagePrice, f["size"])
	case "database":
		per, err := lookup(dbPerGB, f["engine"])
		if err != nil {
			return 0, err
		}
		gb, err := lookup(dbGB, f["size"])
		if err != nil {
			return 0, err
		}
		return per * gb, nil
	}
	return 0, nil
}

func lookup(m map[string]int64, option string) (int64, error) {
	if v, ok := m[optionKey(option)]; ok {
		return v, nil
	}
	return 0, ErrNoPrice
}
