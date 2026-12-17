package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Todo struct {
	ID    int
	Title string
	Done  bool
}

var (
	db   *sql.DB
	tmpl = template.Must(template.ParseFiles("templates/index.html"))
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func connect() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?parseTime=true",
		env("DB_USER", "root"), os.Getenv("DB_PASS"),
		env("DB_HOST", "db"), env("DB_NAME", "todos"))

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	// Cadangan di luar healthcheck compose: coba ulang sampai DB siap.
	for i := 1; i <= 15; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		log.Printf("menunggu DB (%d/15): %v", i, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS todos (
		id INT AUTO_INCREMENT PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		done BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		log.Fatal(err)
	}
}

func index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	rows, err := db.Query("SELECT id, title, done FROM todos ORDER BY id DESC")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Done); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		todos = append(todos, t)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.Execute(w, todos)
}

// post membungkus handler: hanya POST, jalankan aksi DB, lalu redirect.
func post(action func(r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := action(r); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func id(r *http.Request) int {
	n, _ := strconv.Atoi(r.FormValue("id"))
	return n
}

func main() {
	connect()

	http.HandleFunc("/", index)
	http.HandleFunc("/add", post(func(r *http.Request) error {
		if t := strings.TrimSpace(r.FormValue("title")); t != "" {
			_, err := db.Exec("INSERT INTO todos (title) VALUES (?)", t)
			return err
		}
		return nil
	}))
	http.HandleFunc("/toggle", post(func(r *http.Request) error {
		_, err := db.Exec("UPDATE todos SET done = NOT done WHERE id = ?", id(r))
		return err
	}))
	http.HandleFunc("/edit", post(func(r *http.Request) error {
		if t := strings.TrimSpace(r.FormValue("title")); t != "" {
			_, err := db.Exec("UPDATE todos SET title = ? WHERE id = ?", t, id(r))
			return err
		}
		return nil
	}))
	http.HandleFunc("/delete", post(func(r *http.Request) error {
		_, err := db.Exec("DELETE FROM todos WHERE id = ?", id(r))
		return err
	}))

	addr := ":" + env("PORT", "8080")
	log.Println("listen", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
