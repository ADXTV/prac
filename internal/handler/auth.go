package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	DB        *sql.DB
	JWTSecret string
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type authResponse struct {
	Token    string `json:"token"`
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"неверный формат запроса"}`, http.StatusBadRequest)
		return
	}

	var userID int
	var username, passwordHash, role string
	err := h.DB.QueryRow("SELECT user_id, username, password, role FROM users WHERE username = ?", req.Username).
		Scan(&userID, &username, &passwordHash, &role)
	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"неверный логин или пароль"}`, http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"внутренняя ошибка сервера"}`, http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		http.Error(w, `{"error":"неверный логин или пароль"}`, http.StatusUnauthorized)
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	})
	tokenString, err := token.SignedString([]byte(h.JWTSecret))
	if err != nil {
		http.Error(w, `{"error":"не удалось создать токен"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(authResponse{
		Token:    tokenString,
		UserID:   userID,
		Username: username,
		Role:     role,
	})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"неверный формат запроса"}`, http.StatusBadRequest)
		return
	}
	if req.Username == "" || req.Password == "" {
		http.Error(w, `{"error":"требуются имя пользователя и пароль"}`, http.StatusBadRequest)
		return
	}
	if req.Role == "" {
		req.Role = "user"
	}
	if req.Role != "admin" && req.Role != "user" {
		http.Error(w, `{"error":"роль должна быть admin или user"}`, http.StatusBadRequest)
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, `{"error":"внутренняя ошибка сервера"}`, http.StatusInternalServerError)
		return
	}

	result, err := h.DB.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", req.Username, string(hashed), req.Role)
	if err != nil {
		http.Error(w, `{"error":"пользователь уже существует"}`, http.StatusConflict)
		return
	}

	id, _ := result.LastInsertId()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":  id,
		"username": req.Username,
		"role":     req.Role,
	})
}
