#  Interactive CTI Scraper (Dark Web Threat Intelligence)

Bu proje, Siber Tehdit İstihbaratı (CTI) süreçlerini otomatize etmek amacıyla geliştirilmiş Docker tabanlı bir araçtır. Dark Web (.onion) ve Surface Web kaynaklarını tarar, verileri analiz eder, anlamlandırır ve bir yönetim paneli (Dashboard) üzerinden görselleştirir.

##  Proje Amacı
Bir CTI analistinin manuel olarak binlerce siteyi gezmesi ve analiz etmesi imkansızdır. Bu proje, "Toplama (Collection)" ve "İşleme (Processing)" aşamalarını otomatize ederek analistin sadece "Analiz ve Karar" aşamasına odaklanmasını sağlar.

##  Mimari ve Teknolojiler
Proje **Go (Golang)** dili ile geliştirilmiş olup, mikroservis mimarisine uygun olarak **Docker** üzerinde çalışmaktadır.

| Bileşen | Teknoloji | Açıklama |
|---|---|---|
| **Backend & Scraper** | Go 1.23 | Tor ağı üzerinden veri toplar ve işler. |
| **Frontend & Server** | Go Templates + Bootstrap 5 | Verileri görselleştiren web arayüzü. |
| **Veritabanı** | PostgreSQL 15 | Toplanan istihbarat verilerinin saklandığı yer. |
| **Anonimlik** | Tor Proxy (SOCKS5) | IP gizliliği ve .onion erişimi sağlar. |
| **Altyapı** | Docker Compose | Tüm sistemi tek komutla ayağa kaldırır. |

## Kurulum ve Çalıştırma

Sistemi çalıştırmak için bilgisayarınızda **Docker** ve **Docker Desktop** kurulu olmalıdır.

1. Terminali proje dizininde açın.
2. Aşağıdaki komutu çalıştırarak tüm servisleri başlatın:
   ```bash
   docker-compose up --build