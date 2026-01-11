package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/net/proxy"
)

// Veri Modeli
type PageData struct {
	URL         string
	Title       string
	Content     string
	Criticality int
	ScrapedAt   time.Time
}

func main() {
	// Docker içindeki DB'nin uyanması için 5 saniye bekle (Race Condition Önlemi)
	fmt.Println("[INFO] Sistem başlatılıyor, DB bekleniyor (5sn)...")
	time.Sleep(5 * time.Second)

	if len(os.Args) < 2 {
		fmt.Println("Kullanım: go run main.go targets.yaml")
		return
	}

	// 1. Veritabanı Bağlantısı (Düzeltilen Kısım)
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost" // Docker değilse localhost
	}

	connStr := fmt.Sprintf("user=admin password=password123 dbname=darkweb_db sslmode=disable host=%s port=5432", dbHost)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("[DB ERR] Bağlantı nesnesi hatası: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("[DB ERR] Veritabanına bağlanılamadı. Host: %s, Hata: %v", dbHost, err)
	}
	fmt.Println("[INFO] Veritabanı bağlantısı başarılı!")

	// 2. Tablo Oluşturma
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS scanned_data (
		id SERIAL PRIMARY KEY,
		url TEXT NOT NULL,
		title TEXT,
		content TEXT,
		criticality INT,
		scraped_at TIMESTAMP
	);`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatalf("[DB ERR] Tablo hatası: %v", err)
	}

	// 3. Tor ve Dosya İşlemleri
	inputFile := os.Args[1]
	file, err := os.Open(inputFile)
	if err != nil {
		log.Fatalf("[ERR] Dosya açılamadı: %v", err)
	}
	defer file.Close()

	// Tor Bağlantısı (Environment Variable veya Local)
	torHost := os.Getenv("TOR_HOST")
	if torHost == "" {
		torHost = "127.0.0.1:9150"
	}

	dialer, err := proxy.SOCKS5("tcp", torHost, nil, proxy.Direct)
	if err != nil {
		log.Printf("[WARN] Tor Proxy hatası (%s): %v. (Tor kapalıysa normal internetten dener)", torHost, err)
	}

	transport := &http.Transport{}
	if dialer != nil {
		transport.Dial = dialer.Dial
	}

	client := &http.Client{Transport: transport, Timeout: 60 * time.Second}
	scanner := bufio.NewScanner(file)

	fmt.Println("[INFO] Tarama Başladı...")

	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "- "))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fmt.Printf("[SCAN] %s -> ", line)

		req, _ := http.NewRequest("GET", line, nil)
		req.Header.Set("User-Agent", "Mozilla/5.0 (TorScraper CTI)")

		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("FAIL (Timeout/Error)")
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		htmlStr := string(body)

		safeContent := htmlStr
		if len(htmlStr) > 500 {
			safeContent = htmlStr[:500]
		}

		data := PageData{
			URL:         line,
			Title:       extractTitle(htmlStr),
			Content:     safeContent,
			Criticality: calculateCriticality(htmlStr),
			ScrapedAt:   time.Now(),
		}

		_, err = db.Exec(`INSERT INTO scanned_data (url, title, content, criticality, scraped_at) VALUES ($1, $2, $3, $4, $5)`,
			data.URL, data.Title, data.Content, data.Criticality, data.ScrapedAt)

		if err != nil {
			fmt.Printf("DB ERROR: %v\n", err)
		} else {
			fmt.Println("DB SAVED ✓")
		}
	}
}

func extractTitle(content string) string {
	start := strings.Index(content, "<title>")
	if start == -1 {
		return "No Title"
	}
	start += 7
	end := strings.Index(content, "</title>")
	if end == -1 {
		return "Unknown"
	}
	return content[start:end]
}

func calculateCriticality(content string) int {
	score := 0
	lower := strings.ToLower(content)
	keywords := map[string]int{"leak": 3, "database": 2, "admin": 2, "password": 3, "hacked": 3, "sql": 2, "confidential": 2, "market": 1}
	for k, v := range keywords {
		if strings.Contains(lower, k) {
			score += v
		}
	}
	if score > 10 {
		score = 10
	}
	return score
}
