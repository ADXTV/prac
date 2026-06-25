package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type SupplyHandler struct {
	DB *sql.DB
}

func (h *SupplyHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query("SELECT supply_id, supply_name, quantity, COALESCE(unit,''), COALESCE(price_per_unit,0) FROM supplies ORDER BY supply_id")
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var ss []map[string]interface{}
	for rows.Next() {
		var id, qty int
		var name, unit string
		var price float64
		rows.Scan(&id, &name, &qty, &unit, &price)
		ss = append(ss, map[string]interface{}{
			"supply_id":      id,
			"supply_name":    name,
			"quantity":       qty,
			"unit":           unit,
			"price_per_unit": price,
		})
	}
	if ss == nil {
		ss = []map[string]interface{}{}
	}
	json.NewEncoder(w).Encode(ss)
}

func (h *SupplyHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var name, unit string
	var qty int
	var price float64
	err := h.DB.QueryRow("SELECT supply_name, quantity, COALESCE(unit,''), COALESCE(price_per_unit,0) FROM supplies WHERE supply_id=?", id).
		Scan(&name, &qty, &unit, &price)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"расходник не найден"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"supply_id":      id,
		"supply_name":    name,
		"quantity":       qty,
		"unit":           unit,
		"price_per_unit": price,
	})
}

func (h *SupplyHandler) Create(w http.ResponseWriter, r *http.Request) {
	var s map[string]interface{}
	json.NewDecoder(r.Body).Decode(&s)
	result, err := h.DB.Exec("INSERT INTO supplies (supply_name, quantity, unit, price_per_unit) VALUES (?,?,?,?)",
		s["supply_name"], s["quantity"], s["unit"], s["price_per_unit"])
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	id, _ := result.LastInsertId()
	s["supply_id"] = id
	json.NewEncoder(w).Encode(s)
}

func (h *SupplyHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var s map[string]interface{}
	json.NewDecoder(r.Body).Decode(&s)
	_, err := h.DB.Exec("UPDATE supplies SET supply_name=?, quantity=?, unit=?, price_per_unit=? WHERE supply_id=?",
		s["supply_name"], s["quantity"], s["unit"], s["price_per_unit"], id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	s["supply_id"] = id
	json.NewEncoder(w).Encode(s)
}

func (h *SupplyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	_, err := h.DB.Exec("DELETE FROM supplies WHERE supply_id=?", id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
