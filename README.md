<div align="center">

# Refundly
### Real-Time Return Fraud Detection for E-Commerce Platforms

[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=flat-square&logo=go)](https://go.dev)
[![C++](https://img.shields.io/badge/C++-17-00599C?style=flat-square&logo=cplusplus)](https://isocpp.org)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-336791?style=flat-square&logo=postgresql)](https://www.postgresql.org)
[![Redis](https://img.shields.io/badge/Redis-7-DC382D?style=flat-square&logo=redis)](https://redis.io)
[![Docker](https://img.shields.io/badge/Docker-Containerized-2496ED?style=flat-square&logo=docker)](https://www.docker.com)

</div>

---

## About

Refundly is a real-time return fraud detection platform built for modern e-commerce systems. The platform evaluates return requests using behavioral analytics and risk-scoring signals to identify suspicious activity before refunds are approved.

The system is designed using a microservice architecture with a Go-based fraud scoring API, a C++ administrative dashboard, PostgreSQL for persistent storage, Redis for caching, and Docker for containerized deployment.

---

## Features

- **Real-Time Fraud Scoring** — evaluates return requests instantly
- **Behavioral Risk Analysis** — detects suspicious return patterns
- **Concurrent Signal Processing** — goroutine-powered scoring engine
- **Administrative Dashboard** — approve or reject flagged returns
- **Redis Caching** — optimized performance with cached fraud scores
- **API Security** — API key authentication, rate limiting, and security headers
- **Containerized Deployment** — fully Dockerized development environment
- **Analytics Endpoints** — fraud summaries and return history reporting

---

## Architecture

```text
┌─────────────────────────────────────────────────────┐
│                   Refundly System                   │
│                                                     │
│  External Store         Go Microservice             │
│  (E-Commerce App) ──►  :8080                        │
│                         ├── Scoring Engine          │
│                         ├── PostgreSQL              │
│                         └── Redis Cache             │
│                              │                      │
│                              ▼                      │
│                    C++ Admin Dashboard              │
│                         :8081                       │
│                    (Drogon Framework)               │
└─────────────────────────────────────────────────────┘
```

---

## Tech Stack

### Backend Services

| Technology | Purpose |
|---|---|
| Go 1.25 + Gin | Fraud scoring API and concurrent processing |
| C++17 + Drogon | Administrative dashboard and proxy layer |
| PostgreSQL 16 | Persistent relational database |
| Redis 7 | Caching and rate limiting |
| Docker + Docker Compose | Containerized deployment |

---

## Services

| Service | Port | Description |
|---|---|---|
| `go-service` | 8080 | Fraud scoring API and analytics |
| `cpp-dashboard` | 8081 | Administrative dashboard |
| `postgres` | 5432 | PostgreSQL database |
| `redis` | 6379 | Redis cache |

---

## Quick Start

### Clone Repository

```bash
git clone https://github.com/ShrutiTokekar/Refundly.git
cd Refundly
```

### Start Services

```bash
docker-compose up --build
```

### Seed Database

```bash
DB_HOST=localhost DB_PORT=5432 DB_USER=refundly \
DB_PASSWORD=refundly_secret DB_NAME=refundly_db \
go run go-service/seed/seed.go
```

---

## Fraud Scoring Signals

Refundly evaluates multiple behavioral indicators to determine fraud risk.

| Signal | Weight | Description |
|---|---|---|
| 30-Day Return Ratio | +30 pts | High return frequency within 30 days |
| Lifetime Return Rate | +20 pts | Excessive historical returns |
| Time Since Purchase | +20 pts | Returns submitted too quickly or too late |
| High-Value Items | +15 pts | Expensive item returns |
| New Account Activity | +20 pts | Returns from recently created accounts |
| Prior Flagged History | +10 pts each | Previously flagged return requests |

### Decision Thresholds

| Score Range | Decision |
|---|---|
| 0–44 | Approved |
| 45–74 | Flagged |
| 75–100 | Rejected |

---

## Security

| Feature | Description |
|---|---|
| API Key Authentication | Secure access using `X-API-Key` |
| Rate Limiting | 60 requests per minute per IP |
| IDOR Protection | Purchase ownership validation |
| Request Size Limiting | Maximum request size enforcement |
| Security Headers | XSS and clickjacking protection |

---

## API Reference

### Returns

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/returns/score` | Score a return request |
| POST | `/api/v1/returns/:id/approve` | Approve a flagged return |
| POST | `/api/v1/returns/:id/reject` | Reject a flagged return |

### Analytics

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/v1/analytics/summary` | Fraud analytics summary |
| GET | `/api/v1/analytics/flagged` | Retrieve flagged returns |

### Users

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/v1/users/:id/history` | User return history |

---

## Example API Response

### `GET /api/v1/analytics/summary`

```json
{
  "total_returns": 15,
  "flagged_count": 12,
  "approved_count": 3,
  "rejected_count": 5,
  "avg_fraud_score": 58.07,
  "fraud_rate": 80
}
```

### `GET /api/v1/users/3/history`

```json
{
  "user": {
    "email": "fraud.suspect@example.com",
    "account_age": 180
  },
  "total_purchases": 6,
  "total_returns": 5,
  "flagged_returns": 5,
  "return_rate": 83.33
}
```

---

## Testing

Run unit tests for the fraud scoring engine:

```bash
go test ./scoring/... -v
```

---

## Project Structure

```text
Refundly/
├── go-service/
│   ├── handlers/              # HTTP handlers
│   ├── scoring/               # Fraud scoring engine
│   ├── middleware/            # Security and rate limiting
│   ├── models/                # Data models
│   ├── db/                    # Database initialization
│   ├── seed/                  # Seed scripts
│   ├── main.go
│   └── Dockerfile
│
├── cpp-dashboard/
│   ├── controllers/           # Dashboard controllers
│   ├── main.cc
│   ├── CMakeLists.txt
│   └── Dockerfile
│
├── docs/
│   └── screenshots/
│
├── docker-compose.yml
└── README.md
```

## Author

**Shruti Tokekar**  
B.S. Computer Science — East Stroudsburg University

Email: shrutitokekar@gmail.com  
GitHub: https://github.com/ShrutiTokekar  
LinkedIn: https://linkedin.com/in/shruti-tokekar

---

<p align="center">
  <sub>© 2026 Shruti Tokekar · Refundly · All rights reserved.</sub>
</p>
