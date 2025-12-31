package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Kullanım: go run main.go targets.yaml")
		return
	}

	inputFile := os.Args[1]

	reportFile, err := os.OpenFile("scan_report.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("[ERR] Log dosyası oluşturulamadı: %v", err)
	}
	defer reportFile.Close()

	file, err := os.Open(inputFile)
	if err != nil {
		log.Fatalf("[ERR] Giriş dosyası açılamadı: %v", err)
	}
	defer file.Close()

	dialer, err := proxy.SOCKS5("tcp", "127.0.0.1:9150", nil, proxy.Direct)
	if err != nil {
		log.Fatalf("[ERR] Tor proxy bağlantısı kurulamadı: %v", err)
	}

	transport := &http.Transport{
		Dial: dialer.Dial,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   120 * time.Second,
	}

	scanner := bufio.NewScanner(file)
	fmt.Println("[INFO] Tor Scraper başlatıldı.")

	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "- "))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fmt.Printf("[INFO] Scanning: %s -> ", line)

		req, _ := http.NewRequest("GET", line, nil)
		req.Header.Set("User-Agent", "Mozilla/5.0 (TorScraper CTI)")
		resp, err := client.Do(req)

		if err != nil {
			msg := fmt.Sprintf("[ERR] %s -> %v\n", line, err)
			fmt.Println("FAIL")
			fmt.Println("ERROR: ", err)

			reportFile.WriteString(msg)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		safeName := strings.NewReplacer(
			"http://", "",
			"https://", "",
			"/", "_",
			".", "_",
		).Replace(line)

		os.WriteFile("data_"+safeName+".html", body, 0644)

		if strings.Contains(string(body), "Congratulations") {
			reportFile.WriteString("[INFO] Tor IP doğrulandı\n")
		}

		fmt.Print("SUCCESS\n")
		reportFile.WriteString("[INFO] " + line + " -> SUCCESS\n")
	}
}
