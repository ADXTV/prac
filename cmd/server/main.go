package main

import (
	"database/sql"
	"log"
	"net/http"

	"grooming-salon/internal/config"
	"grooming-salon/internal/handler"
	"grooming-salon/internal/middleware"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		log.Fatalf("ошибка подключения к БД: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("БД не отвечает: %v", err)
	}
	log.Println("подключение к БД установлено")

	if err := seedUsers(db); err != nil {
		log.Fatalf("ошибка создания пользователей: %v", err)
	}

	authH := &handler.AuthHandler{DB: db, JWTSecret: cfg.JWTSecret}
	clientH := &handler.ClientHandler{DB: db}
	petH := &handler.PetHandler{DB: db}
	groomerH := &handler.GroomerHandler{DB: db}
	serviceH := &handler.ServiceHandler{DB: db}
	apptH := &handler.AppointmentHandler{DB: db}
	supplyH := &handler.SupplyHandler{DB: db}

	r := mux.NewRouter()

	r.Use(middleware.JSON)

	r.HandleFunc("/api/auth/login", authH.Login).Methods("POST")
	r.HandleFunc("/api/auth/register", authH.Register).Methods("POST")

	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.Auth(cfg.JWTSecret))

	api.HandleFunc("/clients", clientH.List).Methods("GET")
	api.HandleFunc("/clients/{id}", clientH.Get).Methods("GET")
	api.Handle("/clients", middleware.Role("admin")(http.HandlerFunc(clientH.Create))).Methods("POST")
	api.Handle("/clients/{id}", middleware.Role("admin")(http.HandlerFunc(clientH.Update))).Methods("PUT")
	api.Handle("/clients/{id}", middleware.Role("admin")(http.HandlerFunc(clientH.Delete))).Methods("DELETE")

	api.HandleFunc("/pets", petH.List).Methods("GET")
	api.HandleFunc("/pets/{id}", petH.Get).Methods("GET")
	api.Handle("/pets", middleware.Role("admin")(http.HandlerFunc(petH.Create))).Methods("POST")
	api.Handle("/pets/{id}", middleware.Role("admin")(http.HandlerFunc(petH.Update))).Methods("PUT")
	api.Handle("/pets/{id}", middleware.Role("admin")(http.HandlerFunc(petH.Delete))).Methods("DELETE")

	api.HandleFunc("/groomers", groomerH.List).Methods("GET")
	api.HandleFunc("/groomers/{id}", groomerH.Get).Methods("GET")
	api.Handle("/groomers", middleware.Role("admin")(http.HandlerFunc(groomerH.Create))).Methods("POST")
	api.Handle("/groomers/{id}", middleware.Role("admin")(http.HandlerFunc(groomerH.Update))).Methods("PUT")
	api.Handle("/groomers/{id}", middleware.Role("admin")(http.HandlerFunc(groomerH.Delete))).Methods("DELETE")

	api.HandleFunc("/services", serviceH.List).Methods("GET")
	api.HandleFunc("/services/{id}", serviceH.Get).Methods("GET")
	api.Handle("/services", middleware.Role("admin")(http.HandlerFunc(serviceH.Create))).Methods("POST")
	api.Handle("/services/{id}", middleware.Role("admin")(http.HandlerFunc(serviceH.Update))).Methods("PUT")
	api.Handle("/services/{id}", middleware.Role("admin")(http.HandlerFunc(serviceH.Delete))).Methods("DELETE")

	api.HandleFunc("/appointments", apptH.List).Methods("GET")
	api.HandleFunc("/appointments/{id}", apptH.Get).Methods("GET")
	api.Handle("/appointments", middleware.Role("admin")(http.HandlerFunc(apptH.Create))).Methods("POST")
	api.Handle("/appointments/{id}", middleware.Role("admin")(http.HandlerFunc(apptH.Update))).Methods("PUT")
	api.Handle("/appointments/{id}", middleware.Role("admin")(http.HandlerFunc(apptH.Delete))).Methods("DELETE")

	api.HandleFunc("/supplies", supplyH.List).Methods("GET")
	api.HandleFunc("/supplies/{id}", supplyH.Get).Methods("GET")
	api.Handle("/supplies", middleware.Role("admin")(http.HandlerFunc(supplyH.Create))).Methods("POST")
	api.Handle("/supplies/{id}", middleware.Role("admin")(http.HandlerFunc(supplyH.Update))).Methods("PUT")
	api.Handle("/supplies/{id}", middleware.Role("admin")(http.HandlerFunc(supplyH.Delete))).Methods("DELETE")

	log.Printf("сервер запущен на порту :%s", cfg.ServerPort)
	if err := http.ListenAndServe(":"+cfg.ServerPort, r); err != nil {
		log.Fatal(err)
	}
}

func seedUsers(db *sql.DB) error {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count > 0 {
		log.Println("пользователи уже существуют, пропускаем")
		return nil
	}

	users := []struct {
		username string
		password string
		role     string
	}{
		{"admin", "password", "admin"},
		{"user", "password", "user"},
	}

	for _, u := range users {
		hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		_, err = db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", u.username, string(hash), u.role)
		if err != nil {
			return err
		}
		log.Printf("создан пользователь: %s (роль: %s)", u.username, u.role)
	}
	return nil
}
