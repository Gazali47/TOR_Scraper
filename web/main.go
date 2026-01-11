package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

// Veri Modelleri
type PageData struct {
	ID          int
	URL         string
	Title       string
	Content     string
	Criticality int
	ScrapedAt   time.Time
}

type DashboardView struct {
	Data          []PageData
	TotalCount    int
	HighRiskCount int
}

type LoginData struct {
	Error string
}

// Global DB değişkeni
var db *sql.DB

func main() {
	// 1. Veritabanı Bağlantısı
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}

	connStr := fmt.Sprintf("user=admin password=password123 dbname=darkweb_db sslmode=disable host=%s port=5432", dbHost)
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 2. Rotalar (Sayfa Yönlendirmeleri)
	// "/login" -> Giriş Sayfası
	http.HandleFunc("/login", loginHandler)

	// "/logout" -> Çıkış Yapma
	http.HandleFunc("/logout", logoutHandler)

	// "/" -> Dashboard (Koruma Kalkanı ile sarmalandı)
	http.HandleFunc("/", authMiddleware(dashboardHandler))

	fmt.Println("[INFO] Web Sunucusu Başlatıldı: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// --- HANDLERS (İş Mantığı) ---

// Giriş İşlemleri
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl, _ := template.ParseFiles("templates/login.html")
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == "POST" {
		user := r.FormValue("username")
		pass := r.FormValue("password")

		// Basit Kullanıcı Kontrolü
		if user == "admin" && pass == "admin123" {
			// Başarılı: Tarayıcıya "logged_in" çerezi veriyoruz
			http.SetCookie(w, &http.Cookie{
				Name:  "session_token",
				Value: "authorized",
				Path:  "/",
			})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Başarısız: Hata göster
		tmpl, _ := template.ParseFiles("templates/login.html")
		tmpl.Execute(w, LoginData{Error: "Hatalı kullanıcı adı veya şifre!"})
	}
}

// Çıkış İşlemi
func logoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   "session_token",
		Value:  "",
		Path:   "/",
		MaxAge: -1, // Çerezi siler
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// Dashboard Görüntüleme
func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, url, title, criticality, scraped_at FROM scanned_data ORDER BY id DESC")
	if err != nil {
		http.Error(w, "Veri hatası", 500)
		return
	}
	defer rows.Close()

	var viewData DashboardView
	var pages []PageData

	for rows.Next() {
		var p PageData
		rows.Scan(&p.ID, &p.URL, &p.Title, &p.Criticality, &p.ScrapedAt)
		pages = append(pages, p)
		if p.Criticality >= 7 {
			viewData.HighRiskCount++
		}
	}
	viewData.Data = pages
	viewData.TotalCount = len(pages)

	tmpl, err := template.ParseFiles("templates/dashboard.html")
	if err != nil {
		http.Error(w, "Template yüklenemedi: "+err.Error(), 500)
		return
	}
	tmpl.Execute(w, viewData)
}

// --- MIDDLEWARE (Güvenlik Kalkanı) ---
// Dashboard'a girmeden önce "Giriş yapmış mı?" diye bakar.
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		// Çerez yoksa veya değeri yanlışsa -> Login'e at
		if err != nil || cookie.Value != "authorized" {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		// Sorun yoksa -> Dashboard'u göster
		next(w, r)
	}
}
