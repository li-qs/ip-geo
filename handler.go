package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type IPResponse struct {
	IP          string `json:"ip"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
	Region      string `json:"region"`
	City        string `json:"city"`
	Spend       string `json:"spend"`
}

func (m *DBManager) HandleQuery(w http.ResponseWriter, r *http.Request) {
	startT := time.Now()

	ip := r.URL.Query().Get("ip")

	if ip == "" {
		ip = r.Header.Get("X-Real-IP")
	}

	if ip == "" {
		ip = r.Header.Get("x-real-ip")
	}

	if ip == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing ip parameter"})
		return
	}

	result, err := m.Query(ip)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	resp := IPResponse{
		IP:          ip,
		CountryCode: result.Country_short,
		Country:     result.Country_long,
		Region:      result.Region,
		City:        result.City,
	}

	resp.Spend = fmt.Sprintf("%.3f ms", float64(time.Since(startT))/float64(time.Millisecond))

	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}
