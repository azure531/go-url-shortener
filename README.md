# Distributed URL Shortener (Golang + Redis)

A high-performance, containerized URL shortener built with Go and Redis.

## 🚀 Features
- **Base62 Encoding**: Custom algorithm for compact, URL-safe short codes.
- **Distributed ID Generation**: Uses Redis `INCR` for atomic, thread-safe counter management.
- **Rate Limiting**: Custom middleware to prevent DoS attacks (5 req/min per IP).
- **Dockerized**: Easy deployment using Docker and Docker Compose.

## 🛠 Tech Stack
- **Language**: Go (Golang)
- **Framework**: Gin Gonic
- **Database**: Redis
- **DevOps**: Docker

## 🚦 How to Run
1. Clone the repo.
2. Run `docker-compose up`.
3. Access API at `localhost:8080`.