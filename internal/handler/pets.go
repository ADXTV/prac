package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type PetHandler struct {
	DB *sql.DB
}

func (h *PetHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`SELECT p.pet_id, p.client_id, p.name, p.species, COALESCE(p.breed,''),
		COALESCE(p.birth_date,'1970-01-01'), COALESCE(p.weight_kg,0), p.is_aggressive, COALESCE(p.special_notes,''),
		COALESCE(p.photo_url,'') FROM pets p ORDER BY p.pet_id`)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var pets []map[string]interface{}
	for rows.Next() {
		var id, cid int
		var name, species, breed, birthDate, notes, photo string
		var weight float64
		var aggressive int
		rows.Scan(&id, &cid, &name, &species, &breed, &birthDate, &weight, &aggressive, &notes, &photo)
		pets = append(pets, map[string]interface{}{
			"pet_id":         id,
			"client_id":      cid,
			"name":           name,
			"species":        species,
			"breed":          breed,
			"birth_date":     birthDate[:10],
			"weight_kg":      weight,
			"is_aggressive":  aggressive == 1,
			"special_notes":  notes,
			"photo_url":      photo,
		})
	}
	if pets == nil {
		pets = []map[string]interface{}{}
	}
	json.NewEncoder(w).Encode(pets)
}

func (h *PetHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var cid int
	var name, species, breed, birthDate, notes, photo string
	var weight float64
	var aggressive int
	err := h.DB.QueryRow(`SELECT client_id, name, species, COALESCE(breed,''), COALESCE(birth_date,'1970-01-01'),
		COALESCE(weight_kg,0), is_aggressive, COALESCE(special_notes,''), COALESCE(photo_url,'') FROM pets WHERE pet_id=?`, id).
		Scan(&cid, &name, &species, &breed, &birthDate, &weight, &aggressive, &notes, &photo)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"питомец не найден"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pet_id":        id,
		"client_id":     cid,
		"name":          name,
		"species":       species,
		"breed":         breed,
		"birth_date":    birthDate[:10],
		"weight_kg":     weight,
		"is_aggressive": aggressive == 1,
		"special_notes": notes,
		"photo_url":     photo,
	})
}

func (h *PetHandler) Create(w http.ResponseWriter, r *http.Request) {
	var p map[string]interface{}
	json.NewDecoder(r.Body).Decode(&p)
	result, err := h.DB.Exec(`INSERT INTO pets (client_id, name, species, breed, birth_date, weight_kg, is_aggressive, special_notes, photo_url) VALUES (?,?,?,?,?,?,?,?,?)`,
		p["client_id"], p["name"], p["species"], p["breed"], p["birth_date"], p["weight_kg"], p["is_aggressive"], p["special_notes"], p["photo_url"])
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	id, _ := result.LastInsertId()
	p["pet_id"] = id
	json.NewEncoder(w).Encode(p)
}

func (h *PetHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var p map[string]interface{}
	json.NewDecoder(r.Body).Decode(&p)
	_, err := h.DB.Exec(`UPDATE pets SET client_id=?, name=?, species=?, breed=?, birth_date=?, weight_kg=?, is_aggressive=?, special_notes=?, photo_url=? WHERE pet_id=?`,
		p["client_id"], p["name"], p["species"], p["breed"], p["birth_date"], p["weight_kg"], p["is_aggressive"], p["special_notes"], p["photo_url"], id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	p["pet_id"] = id
	json.NewEncoder(w).Encode(p)
}

func (h *PetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	_, err := h.DB.Exec("DELETE FROM pets WHERE pet_id=?", id)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
