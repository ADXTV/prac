package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type ServiceHandler struct {
	DB *sql.DB
}

func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query("SELECT service_id, service_name, COALESCE(description,''), duration_minutes, price, COALESCE(category,'') FROM services ORDER BY service_id")
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var ss []map[string]interface{}
	for rows.Next() {
		var id, dur int
		var name, desc, cat string
		var price float64
		rows.Scan(&id, &name, &desc, &dur, &price, &cat)
		ss = append(ss, map[string]interface{}{
			"service_id":       id,
			"service_name":     name,
			"description":      desc,
			"duration_minutes": dur,
			"price":            price,
			"category":         cat,
		})
	}
	if ss == nil {
		ss = []map[string]interface{}{}
	}
	json.NewEncoder(w).Encode(ss)
}

func (h *ServiceHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var name, desc, cat string
	var dur int
	var price float64
	err := h.DB.QueryRow("SELECT service_name, COALESCE(description,''), duration_minutes, price, COALESCE(category,'') FROM services WHERE service_id=?", id).
		Scan(&name, &desc, &dur, &price, &cat)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"услуга не найдена"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"service_id":       id,
		"service_name":     name,
		"description":      desc,
		"duration_minutes": dur,
		"price":            price,
		"category":         cat,
	})
}

func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var s map[string]interface{}
	json.NewDecoder(r.Body).Decode(&s)
	result, err := h.DB.Exec("INSERT INTO services (service_name, description, duration_minutes, price, category) VALUES (?,?,?,?,?)",
		s["service_name"], s["description"], s["duration_minutes"], s["price"], s["category"])
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	id, _ := result.LastInsertId()
	s["service_id"] = id
	json.NewEncoder(w).Encode(s)
}

func (h *ServiceHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var s map[string]interface{}
	json.NewDecoder(r.Body).Decode(&s)
	_, err := h.DB.Exec("UPDATE services SET service_name=?, description=?, duration_minutes=?, price=?, category=? WHERE service_id=?",
		s["service_name"], s["description"], s["duration_minutes"], s["price"], s["category"], id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	s["service_id"] = id
	json.NewEncoder(w).Encode(s)
}

func (h *ServiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	_, err := h.DB.Exec("DELETE FROM services WHERE service_id=?", id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
