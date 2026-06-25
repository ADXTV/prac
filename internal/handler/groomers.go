package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type GroomerHandler struct {
	DB *sql.DB
}

func (h *GroomerHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query("SELECT groomer_id, full_name, COALESCE(phone,''), hire_date, COALESCE(specialization,''), experience_years, is_active FROM groomers ORDER BY groomer_id")
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var gs []map[string]interface{}
	for rows.Next() {
		var id, exp, active int
		var name, phone, hireDate, spec string
		rows.Scan(&id, &name, &phone, &hireDate, &spec, &exp, &active)
		gs = append(gs, map[string]interface{}{
			"groomer_id":       id,
			"full_name":        name,
			"phone":            phone,
			"hire_date":        hireDate[:10],
			"specialization":   spec,
			"experience_years": exp,
			"is_active":        active == 1,
		})
	}
	if gs == nil {
		gs = []map[string]interface{}{}
	}
	json.NewEncoder(w).Encode(gs)
}

func (h *GroomerHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var name, phone, hireDate, spec string
	var exp, active int
	err := h.DB.QueryRow("SELECT full_name, COALESCE(phone,''), hire_date, COALESCE(specialization,''), experience_years, is_active FROM groomers WHERE groomer_id=?", id).
		Scan(&name, &phone, &hireDate, &spec, &exp, &active)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"сотрудник не найден"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"groomer_id":       id,
		"full_name":        name,
		"phone":            phone,
		"hire_date":        hireDate[:10],
		"specialization":   spec,
		"experience_years": exp,
		"is_active":        active == 1,
	})
}

func (h *GroomerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var g map[string]interface{}
	json.NewDecoder(r.Body).Decode(&g)
	result, err := h.DB.Exec("INSERT INTO groomers (full_name, phone, hire_date, specialization, experience_years, is_active) VALUES (?,?,?,?,?,?)",
		g["full_name"], g["phone"], g["hire_date"], g["specialization"], g["experience_years"], g["is_active"])
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	id, _ := result.LastInsertId()
	g["groomer_id"] = id
	json.NewEncoder(w).Encode(g)
}

func (h *GroomerHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var g map[string]interface{}
	json.NewDecoder(r.Body).Decode(&g)
	_, err := h.DB.Exec("UPDATE groomers SET full_name=?, phone=?, hire_date=?, specialization=?, experience_years=?, is_active=? WHERE groomer_id=?",
		g["full_name"], g["phone"], g["hire_date"], g["specialization"], g["experience_years"], g["is_active"], id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	g["groomer_id"] = id
	json.NewEncoder(w).Encode(g)
}

func (h *GroomerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	_, err := h.DB.Exec("DELETE FROM groomers WHERE groomer_id=?", id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
