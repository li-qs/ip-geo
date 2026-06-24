package main

import (
	"encoding/json"
	"net/http"
)

type IPResponse struct {
	IP          string  `json:"ip"`
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Region      string  `json:"region"`
	City        string  `json:"city"`
	ISP         string  `json:"isp"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Timezone    string  `json:"timezone"`
}

func (m *DBManager) HandleQuery(w http.ResponseWriter, r *http.Request) {
	ip := r.URL.Query().Get("ip")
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
		ISP:         result.Isp,
		Latitude:    float64(result.Latitude),
		Longitude:   float64(result.Longitude),
		Timezone:    result.Timezone,
	}

	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}
