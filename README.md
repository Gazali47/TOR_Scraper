TOR Scraper – Go Tabanlı CTI Otomasyon Aracı

Proje Özeti
Go dili kullanılarak geliştirilen bu araç, Tor ağı üzerinden .onion ve açık internet hedeflerini otomatik tarayarak veri toplar. Fail durumları loglanır ve program kesintisiz çalışır. Amaç: CTI süreçlerinde Collection ve Automation yetkinliği kazandırmak.

Kullanılan Teknolojiler: 
- Go (Golang)
- net/http + golang.org/x/net/proxy (SOCKS5)
- os, bufio (dosya işlemleri)
- Tor Service (SOCKS5 Proxy)

Çalışma Mantığı
- targets.yaml dosyasındaki URL’ler okunur
- Tor proxy üzerinden HTTP istekleri gönderilir
- Başarılı hedeflerden HTML içerik toplanır
- Erişilemeyen hedefler FAIL olarak loglanır
- Tüm sonuçlar scan_report.log ve HTML dosyalarında saklanır

Kurulum ve Çalıştırma: Tor çalışıyor olmalı (127.0.0.1:9150)

Go modülü kurulumu:
- go mod init tor-scraper
- go get golang.org/x/net/proxy

Programı çalıştır: go run main.go targets.yaml

Örnek targets.yaml
- http://check.torproject.org
- http://duckduckgogg42xjoc72x3sjasowoarfbgcmvfimaftt6twagswzczad.onion
- https://www.sibervatan.org