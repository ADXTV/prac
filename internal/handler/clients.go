package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type ClientHandler struct {
	DB *sql.DB
}

func (h *ClientHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query("SELECT client_id, full_name, phone, COALESCE(email,''), COALESCE(address,''), registration_date, discount_card FROM clients ORDER BY client_id")
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var clients []map[string]interface{}
	for rows.Next() {
		var id int
		var name, phone, email, address, regDate string
		var dc int
		rows.Scan(&id, &name, &phone, &email, &address, &regDate, &dc)
		clients = append(clients, map[string]interface{}{
			"client_id":         id,
			"full_name":         name,
			"phone":             phone,
			"email":             email,
			"address":           address,
			"registration_date": regDate[:10],
			"discount_card":     dc == 1,
		})
	}
	if clients == nil {
		clients = []map[string]interface{}{}
	}
	json.NewEncoder(w).Encode(clients)
}

func (h *ClientHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var name, phone, email, address, regDate string
	var dc int
	err := h.DB.QueryRow("SELECT full_name, phone, COALESCE(email,''), COALESCE(address,''), registration_date, discount_card FROM clients WHERE client_id=?", id).
		Scan(&name, &phone, &email, &address, &regDate, &dc)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"клиент не найден"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"client_id":         id,
		"full_name":         name,
		"phone":             phone,
		"email":             email,
		"address":           address,
		"registration_date": regDate[:10],
		"discount_card":     dc == 1,
	})
}

func (h *ClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var c map[string]interface{}
	json.NewDecoder(r.Body).Decode(&c)
	result, err := h.DB.Exec("INSERT INTO clients (full_name, phone, email, address, registration_date, discount_card) VALUES (?,?,?,?,?,?)",
		c["full_name"], c["phone"], c["email"], c["address"], c["registration_date"], c["discount_card"])
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	id, _ := result.LastInsertId()
	c["client_id"] = id
	json.NewEncoder(w).Encode(c)
}

func (h *ClientHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var c map[string]interface{}
	json.NewDecoder(r.Body).Decode(&c)
	_, err := h.DB.Exec("UPDATE clients SET full_name=?, phone=?, email=?, address=?, registration_date=?, discount_card=? WHERE client_id=?",
		c["full_name"], c["phone"], c["email"], c["address"], c["registration_date"], c["discount_card"], id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	c["client_id"] = id
	json.NewEncoder(w).Encode(c)
}

func (h *ClientHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	_, err := h.DB.Exec("DELETE FROM clients WHERE client_id=?", id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
