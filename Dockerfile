# 1. Build Aşaması: Golang imajını kullan
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Gerekli dosyaları kopyala
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# İki uygulamayı da derle (build et)
RUN go build -o scraper_app scraper/main.go
RUN go build -o web_app web/main.go

# 2. Çalışma Aşaması: Minimal Alpine Linux kullan
FROM alpine:latest

WORKDIR /root/

# Build aşamasından çıkan dosyaları al
COPY --from=builder /app/scraper_app .
COPY --from=builder /app/web_app .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/targets.yaml .

# Gerekli portları aç (Web için)
EXPOSE 8080

# Varsayılan komut (Bu docker-compose ile ezilecek)
CMD ["./web_app"]