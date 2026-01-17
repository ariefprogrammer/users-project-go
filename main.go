package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var db *sql.DB

func main() {
	var err error
	// Format DSN: user:password@tcp(127.0.0.1:3306)/nama_db
	// Sesuaikan dengan data di file .env Laravel Anda
	dsn := "root:@tcp(127.0.0.1:3306)/users_project"
	
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	// --- BEST PRACTICE UNTUK STRESS TEST ---
	// Mengatur jumlah koneksi maksimal ke database
	db.SetMaxOpenConns(100)           
	db.SetMaxIdleConns(10)            
	db.SetConnMaxLifetime(time.Minute * 5)

	// Cek koneksi
	if err := db.Ping(); err != nil {
		log.Fatal("Gagal konek ke MySQL:", err)
	}

	http.HandleFunc("/users", getUsersHandler)

	fmt.Println("Server Go berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Query data (Gunakan kolom yang sama dengan Laravel)
	rows, err := db.Query("SELECT id, name, email FROM users LIMIT 50")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			log.Println(err)
			continue
		}
		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)

	// Cetak durasi proses di terminal server
	fmt.Printf("Request Selesai: %s | Durasi: %v\n", r.URL.Path, time.Since(start))
}