package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type AppointmentHandler struct {
	DB *sql.DB
}

func (h *AppointmentHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`SELECT a.appointment_id, a.pet_id, a.groomer_id, a.service_id,
		a.appointment_date, a.appointment_time, a.status, COALESCE(a.total_price,0), COALESCE(a.notes,'')
		FROM appointments a ORDER BY a.appointment_id`)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var apps []map[string]interface{}
	for rows.Next() {
		var id, pid, gid, sid int
		var date, time, status, notes string
		var price float64
		rows.Scan(&id, &pid, &gid, &sid, &date, &time, &status, &price, &notes)
		apps = append(apps, map[string]interface{}{
			"appointment_id":   id,
			"pet_id":           pid,
			"groomer_id":       gid,
			"service_id":       sid,
			"appointment_date": date[:10],
			"appointment_time": time,
			"status":           status,
			"total_price":      price,
			"notes":            notes,
		})
	}
	if apps == nil {
		apps = []map[string]interface{}{}
	}
	json.NewEncoder(w).Encode(apps)
}

func (h *AppointmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var pid, gid, sid int
	var date, time, status, notes string
	var price float64
	err := h.DB.QueryRow(`SELECT pet_id, groomer_id, service_id, appointment_date, appointment_time, status, COALESCE(total_price,0), COALESCE(notes,'') FROM appointments WHERE appointment_id=?`, id).
		Scan(&pid, &gid, &sid, &date, &time, &status, &price, &notes)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"запись не найдена"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"appointment_id":   id,
		"pet_id":           pid,
		"groomer_id":       gid,
		"service_id":       sid,
		"appointment_date": date[:10],
		"appointment_time": time,
		"status":           status,
		"total_price":      price,
		"notes":            notes,
	})
}

func (h *AppointmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var a map[string]interface{}
	json.NewDecoder(r.Body).Decode(&a)
	result, err := h.DB.Exec(`INSERT INTO appointments (pet_id, groomer_id, service_id, appointment_date, appointment_time, status, total_price, notes) VALUES (?,?,?,?,?,?,?,?)`,
		a["pet_id"], a["groomer_id"], a["service_id"], a["appointment_date"], a["appointment_time"], a["status"], a["total_price"], a["notes"])
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	id, _ := result.LastInsertId()
	a["appointment_id"] = id
	json.NewEncoder(w).Encode(a)
}

func (h *AppointmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var a map[string]interface{}
	json.NewDecoder(r.Body).Decode(&a)
	_, err := h.DB.Exec(`UPDATE appointments SET pet_id=?, groomer_id=?, service_id=?, appointment_date=?, appointment_time=?, status=?, total_price=?, notes=? WHERE appointment_id=?`,
		a["pet_id"], a["groomer_id"], a["service_id"], a["appointment_date"], a["appointment_time"], a["status"], a["total_price"], a["notes"], id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	a["appointment_id"] = id
	json.NewEncoder(w).Encode(a)
}

func (h *AppointmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	_, err := h.DB.Exec("DELETE FROM appointments WHERE appointment_id=?", id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
