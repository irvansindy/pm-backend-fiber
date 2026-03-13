# PM Backend Fiber 🚀

RESTful API backend untuk sistem manajemen partner menggunakan Go Fiber framework dengan Clean Architecture pattern.

## 📋 Daftar Isi

- [Fitur](#-fitur)
- [Tech Stack](#-tech-stack)
- [Prasyarat](#-prasyarat)
- [Setup & Running](#-setup--running)
- [Project Structure](#-project-structure)
- [API Documentation](#-api-documentation)
- [Development Guide](#-development-guide)
- [Database Migrations](#-database-migrations)
- [Testing](#-testing)
- [Contributing](#-contributing)
- [License](#-license)

---

## ✨ Fitur

- ✅ Clean Architecture pattern
- ✅ RESTful API dengan Fiber v3
- ✅ JWT Authentication & RBAC
- ✅ PostgreSQL database
- ✅ Database migrations
- ✅ Structured logging
- ✅ Error handling
- ✅ CORS support
- ✅ Docker support

---

## 🛠️ Tech Stack

- **Framework**: [Fiber v3](https://gofiber.io/)
- **Language**: Go 1.25+
- **Database**: PostgreSQL 16
- **Authentication**: JWT
- **Logging**: Zap (structured logging)
- **Validation**: go-playground/validator
- **Database Driver**: lib/pq
- **Config**: godotenv

---

## 📝 Prasyarat

Pastikan Anda sudah menginstal:

- **Go** `1.25+` - [Download](https://golang.org/dl/)
- **PostgreSQL** `16+` - [Download](https://www.postgresql.org/download/)
- **Docker & Docker Compose** (Optional) - [Download](https://www.docker.com/products/docker-desktop)
- **Make** (Optional, untuk mempermudah commands)

### Verifikasi Instalasi

```bash
# Check Go version
go version

# Check PostgreSQL version (jika sudah install)
psql --version

# Check Docker (jika sudah install)
docker version
docker-compose version
```

---

## 🚀 Setup & Running

### Option 1: Menggunakan Docker (Recommended)

#### Step 1: Clone Repository

```bash
git clone https://github.com/irvansindy/pm-backend-fiber.git
cd pm-backend-fiber
```

#### Step 2: Setup Environment Variables

```bash
# Copy .env.example ke .env
cp .env.example .env

# Edit .env sesuai kebutuhan Anda (optional, default sudah cukup)
# nano .env  atau gunakan editor favorit Anda
```

#### Step 3: Start PostgreSQL dengan Docker

```bash
# Start PostgreSQL container
make docker-up

# Verify PostgreSQL is running
make docker-logs

# Output: "database system is ready to accept connections"
```

**Alternatif tanpa Make:**

```bash
docker-compose up -d
docker-compose logs -f postgres
```

#### Step 4: Download Dependencies & Build

```bash
# Download dependencies
make deps

# Build application
make build
```

**Alternatif tanpa Make:**

```bash
go mod download
go mod tidy
go build -o bin/pm-api ./cmd/api
```

#### Step 5: Setup Database

```bash
# Create database
psql -h localhost -U postgres -c "CREATE DATABASE pm_db;"

# Install migrate CLI (jika belum ada)
# Windows: Download dari https://github.com/golang-migrate/migrate/releases
# atau gunakan: scoop install migrate
# Mac: brew install golang-migrate
# Linux: curl -L https://github.com/golang-migrate/migrate/releases/download/v4.16.2/migrate.linux-amd64.tar.gz | tar xvz

# Run migrations
make migrate-up

# atau tanpa Make:
# migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/pm_db?sslmode=disable" up
```

#### Step 6: Run Application

```bash
# Mode development (dengan hot-reload)
make dev

# atau run langsung:
make run

# atau tanpa Make:
./bin/pm-api
```

**Output yang diharapkan:**

```
┌───────────────────────────────────────────────────────┐
│                   Fiber v3.0.0                       │
│              https://gofiber.io/                     │
└───────────────────────────────────────────────────────┘
🚀 Start listening on http://localhost:3000
```

---

### Option 2: Setup Manual (Tanpa Docker)

#### Step 1: Clone Repository

```bash
git clone https://github.com/irvansindy/pm-backend-fiber.git
cd pm-backend-fiber
```

#### Step 2: Setup PostgreSQL Lokal

```bash
# Windows: buka psql atau pgAdmin
# Mac/Linux:
psql -U postgres

# Jalankan di psql command prompt:
CREATE DATABASE pm_db;
\q
```

#### Step 3: Setup Environment Variables

```bash
cp .env.example .env

# Edit .env, ubah DB_HOST ke localhost jika perlu
nano .env
```

#### Step 4: Download Dependencies

```bash
go mod download
go mod tidy
```

#### Step 5: Run Migrations

```bash
# Install migrate CLI terlebih dahulu, lalu:
migrate -path ./migrations -database "postgres://postgres:your_password@localhost:5432/pm_db?sslmode=disable" up
```

#### Step 6: Run Application

```bash
go run ./cmd/api/main.go

# atau build dulu:
go build -o bin/pm-api ./cmd/api
./bin/pm-api
```

---

## 🧪 Testing API

Gunakan tools seperti Postman, Insomnia, atau curl.

### 1. Login dulu untuk mendapatkan JWT Token

```bash
# Endpoint akan dibuat di step berikutnya, placeholder untuk sekarang
curl -X POST http://localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"password123"}'

# Response:
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_in": 86400
}
```

### 2. Fetch User yang Sudah Login

```bash
# Gunakan token dari login di atas
curl -X GET http://localhost:3000/api/v1/users/me \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."

# Response:
{
  "status": "success",
  "data": {
    "id": 1,
    "name": "Admin User",
    "email": "admin@example.com",
    "role": "admin"
  }
}
```

---

## 📁 Project Structure

```
pm-backend-fiber/
├── cmd/api/                     # Application entry point
│   └── main.go                  # Main application
│
├── internal/
│   ├── config/                  # Configuration
│   │   ├── config.go           # Config struct & loader
│   │   └── validate.go         # Config validation
│   │
│   ├── delivery/                # HTTP Layer (Presentation)
│   │   └── http/
│   │       ├── handler/        # Request handlers
│   │       │   ├── user_handler.go
│   │       │   └── partner_handler.go
│   │       └── route/          # Route definitions
│   │           ├── user_route.go
│   │           └── partner_route.go
│   │
│   ├── domain/                  # Business Domain Layer
│   │   ├── user/
│   │   │   ├── user.go         # User entity
│   │   │   ├── repository.go   # Repository interface
│   │   │   └── service.go      # Service interface
│   │   ├── partner/
│   │   ├── errors.go           # Custom errors
│   │   └── types.go            # Common types
│   │
│   ├── infrastructure/          # Infrastructure Layer
│   │   ├── database/
│   │   │   ├── postgres.go     # PostgreSQL connection
│   │   │   └── migration.go    # Migration runner
│   │   └── repository/
│   │       ├── user_repository.go
│   │       └── partner_repository.go
│   │
│   ├── shared/                  # Shared Utilities
│   │   ├── auth/
│   │   │   ├── jwt_service.go
│   │   │   └── token_service.go
│   │   ├── middleware/
│   │   │   ├── auth_middleware.go
│   │   │   └── cors_middleware.go
│   │   ├── rbac/
│   │   │   └── rbac_service.go
│   │   ├── response/
│   │   │   ├── response.go     # Response formatter
│   │   │   └── error.go        # Error response
│   │   ├── logger/
│   │   │   └── logger.go       # Logging utility
│   │   └── util/
│   │       ├── validators.go
│   │       └── helpers.go
│   │
│   ├── usecase/                 # Business Logic Layer
│   │   ├── user/
│   │   │   ├── get_current_user.go
│   │   │   ├── create_user.go
│   │   │   └── update_user.go
│   │   └── partner/
│   │
│   └── error.go                 # Global error definitions
│
├── migrations/                  # Database migrations (SQL)
│   ├── 000001_create_users_table.up.sql
│   ├── 000001_create_users_table.down.sql
│   └── ...
│
├── tests/                       # Test files
│   ├── unit/
│   ├── integration/
│   └── fixtures/
│
├── docs/                        # Documentation
│   ├── API.md                   # API documentation
│   ├── SETUP.md
│   └── ARCHITECTURE.md
│
├── .env.example                 # Environment variables template
├── .env                         # Environment variables (git ignored)
├── docker-compose.yml           # Docker compose configuration
├── Makefile                     # Build & run commands
├── go.mod                       # Go module definition
├── go.sum                       # Go dependencies hash
├── README.md                    # Project documentation
└── LICENSE                      # MIT License
```

---

## 📚 API Documentation

### Base URL

```
http://localhost:3000/api/v1
```

### Authentication

Semua endpoint (kecuali login/register) memerlukan JWT token di header:

```
Authorization: Bearer <token>
```

### User Endpoints

#### Get Current User Profile

**Endpoint:**

```
GET /users/me
```

**Headers:**

```
Authorization: Bearer <your_jwt_token>
Content-Type: application/json
```

**Response Success (200):**

```json
{
  "status": "success",
  "data": {
    "id": 1,
    "name": "Admin User",
    "email": "admin@example.com",
    "role": "admin",
    "created_at": "2024-03-11T10:30:00Z"
  }
}
```

**Response Error (401 Unauthorized):**

```json
{
  "status": "error",
  "message": "invalid or expired token"
}
```

**Response Error (500 Internal Server Error):**

```json
{
  "status": "error",
  "message": "internal server error"
}
```

---

## 🔧 Development Guide

### Common Make Commands

```bash
# Development
make dev              # Run dengan hot-reload
make build            # Build application
make run              # Run built binary

# Testing
make test             # Run all tests
make test-unit        # Run unit tests only
make test-coverage    # Run tests with coverage report

# Code Quality
make lint             # Run linter
make format           # Format code
make vet              # Run go vet

# Database
make migrate-up       # Run migrations up
make migrate-down     # Run migrations down
make migrate-version  # Check migration version

# Docker
make docker-up        # Start Docker services
make docker-down      # Stop Docker services
make docker-logs      # View Docker logs

# Cleanup
make clean            # Remove build artifacts
make clean-all        # Clean everything + Docker
```

### Hot Reload Development

Untuk development dengan auto-reload, gunakan `air`:

```bash
# Install air
go install github.com/cosmtrek/air@latest

# Run dengan air
make dev

# Konfigurasi air ada di .air.toml (jika ada)
```

---

## 🗄️ Database Migrations

### Understanding Migrations

Migrations ada di folder `migrations/` dengan format:

- `000001_create_users_table.up.sql` - Create (up)
- `000001_create_users_table.down.sql` - Rollback (down)

### Running Migrations

```bash
# Run all pending migrations
make migrate-up

# Rollback last migration
make migrate-down

# Check current version
make migrate-version

# Run specific number of migrations
migrate -path ./migrations -database "postgres://..." up 1

# Rollback specific number
migrate -path ./migrations -database "postgres://..." down 2
```

### Creating New Migration

```bash
# Install migrate CLI (jika belum ada)

# Create new migration
migrate create -ext sql -dir migrations -seq create_table_name

# Edit file yang baru dibuat:
# migrations/000XXX_create_table_name.up.sql
# migrations/000XXX_create_table_name.down.sql
```

---

## 🧪 Testing

### Run Tests

```bash
# Run all tests dengan coverage
make test

# Run unit tests only
make test-unit

# Generate coverage report (HTML)
make test-coverage
```

### Test Structure

```
tests/
├── unit/
│   ├── handler/
│   │   └── user_handler_test.go
│   ├── usecase/
│   │   └── get_current_user_test.go
│   └── repository/
│       └── user_repository_test.go
├── integration/
│   └── user_api_test.go
└── fixtures/
    └── user_fixtures.go
```

---

## 📌 Troubleshooting

### PostgreSQL Connection Error

**Error:** `FATAL: database does not exist`

**Solution:**

```bash
# Buat database
psql -h localhost -U postgres -c "CREATE DATABASE pm_db;"
```

### Port 5432 Already in Use

**Error:** `Error starting postgresql: port is already allocated`

**Solution:**

```bash
# Option 1: Ubah port di .env
# DB_PORT=5433

# Option 2: Kill process yang menggunakan port 5432
# Windows: netstat -ano | findstr :5432
# Mac/Linux: lsof -i :5432
```

### JWT Token Expired

**Error:** `invalid or expired token`

**Solution:**

```bash
# Login ulang untuk mendapatkan token baru
curl -X POST http://localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"password123"}'
```

### Migrations Failed

**Error:** `database is locked` atau migration error

**Solution:**

```bash
# Cek status migration
make migrate-version

# Jika perlu reset (hati-hati, akan menghapus data):
# Rollback semua
make migrate-down

# Run lagi
make migrate-up
```

---

## 📝 Environment Variables

Lihat `.env.example` untuk konfigurasi lengkap:

### Database

```
DB_HOST=localhost          # Host PostgreSQL
DB_PORT=5432              # Port PostgreSQL
DB_USER=postgres          # Username PostgreSQL
DB_PASSWORD=postgres      # Password PostgreSQL
DB_NAME=pm_db             # Nama database
DB_SSLMODE=disable        # SSL mode (disable untuk dev)
```

### Application

```
APP_NAME=PM Backend Fiber
APP_ENV=development       # development|staging|production
APP_PORT=3000             # Application port
APP_DEBUG=true            # Debug mode
```

### JWT

```
JWT_SECRET=your_super_secret_jwt_key_change_this
JWT_EXPIRATION_HOURS=24
JWT_REFRESH_EXPIRATION_HOURS=168
```

### CORS

```
CORS_ALLOWED_ORIGINS=http://localhost:3000
CORS_ALLOWED_HEADERS=Content-Type,Authorization
CORS_ALLOWED_METHODS=GET,POST,PUT,DELETE,PATCH,OPTIONS
```

---

## 🐛 Debugging

### Enable Debug Mode

Edit `.env`:

```
APP_DEBUG=true
LOG_LEVEL=debug
```

### View Logs

Pada development mode dengan Fiber, logs akan otomatis ditampilkan di terminal.

---

## 🤝 Contributing

1. Create branch baru (`git checkout -b feature/AmazingFeature`)
2. Commit changes (`git commit -m 'Add some AmazingFeature'`)
3. Push ke branch (`git push origin feature/AmazingFeature`)
4. Open Pull Request

---

## 📄 License

Project ini licensed di bawah MIT License - lihat file [LICENSE](LICENSE) untuk detail.

---

## 📞 Contact & Support

- GitHub: [@irvansindy](https://github.com/irvansindy)
- Issues: [GitHub Issues](https://github.com/irvansindy/pm-backend-fiber/issues)

---

## 🎯 Roadmap

### v1.0 (Current)

- [x] Setup project structure
- [x] Database setup (PostgreSQL)
- [x] JWT Authentication
- [x] User API endpoints
- [ ] Partner API endpoints
- [ ] RBAC implementation
- [ ] API documentation

### v1.1 (Future)

- [ ] Unit tests coverage
- [ ] Integration tests
- [ ] API rate limiting
- [ ] Caching layer (Redis)
- [ ] Swagger/OpenAPI documentation
- [ ] Docker Kubernetes support

---

**Last Updated:** March 2024
**Version:** 1.0.0
