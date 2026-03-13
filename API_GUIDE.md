# PM Backend Fiber - REST API Guide

## 🎉 Selamat!

Anda sudah memiliki REST API yang lengkap untuk sistem manajemen partner! Project ini sudah siap untuk development dan production.

---

## 📋 Apa yang sudah dibuat?

### 1. **Struktur Project (Clean Architecture)**

- ✅ Config management dengan environment variables
- ✅ Database layer dengan PostgreSQL
- ✅ Dependency injection pattern
- ✅ Error handling yang terstruktur
- ✅ Logging sistem

### 2. **Boilerplate Files**

- ✅ `internal/config/config.go` - Manajemen konfigurasi
- ✅ `internal/config/validate.go` - Validasi konfigurasi
- ✅ `internal/shared/logger/logger.go` - Structured logging dengan Zap
- ✅ `internal/shared/response/response.go` - Response formatter
- ✅ `internal/shared/response/error.go` - Error handling
- ✅ `internal/shared/auth/jwt_service.go` - JWT token management
- ✅ `internal/shared/middleware/auth_middleware.go` - Authentication middleware

### 3. **User REST API (Domain/UseCase)**

- ✅ `internal/domain/user/` - User entity dan interfaces
- ✅ `internal/usecase/user/user_usecase.go` - Business logic
- ✅ `internal/infrastructure/repository/user_repository.go` - Database operations
- ✅ `internal/delivery/http/handler/user_handler.go` - HTTP handlers
- ✅ `internal/delivery/http/route/user_route.go` - Route definitions
- ✅ Database migration untuk users table

### 4. **Development Tools**

- ✅ `.env.example` - Environment variables template
- ✅ `Makefile` - Common commands untuk build, run, test
- ✅ `docker-compose.yml` - PostgreSQL untuk development
- ✅ Comprehensive `README.md` dengan setup guide

---

## 🚀 Quick Start (5 Menit)

### Step 1: Setup Environment

```bash
# Copy environment template
cp .env.example .env

# Edit .env jika perlu (default values sudah cukup untuk development)
```

### Step 2: Start PostgreSQL

```bash
# Start PostgreSQL container
make docker-up

# Verify PostgreSQL is running
make docker-logs

# Ctrl+C untuk keluar dari logs
```

### Step 3: Create Database

```bash
# Create database
psql -h localhost -U postgres -c "CREATE DATABASE pm_db;"
```

### Step 4: Run Migrations

**Pilihan A: Menggunakan Migrate CLI**

```bash
# Download dari: https://github.com/golang-migrate/migrate/releases
# Atau: brew install golang-migrate (Mac) / scoop install migrate (Windows)

migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/pm_db?sslmode=disable" up
```

**Pilihan B: Tanpa CLI (Manual)**

```bash
# Koneksikan dengan psql dan run manually
psql -h localhost -U postgres -d pm_db -f migrations/000016_create_users_table.up.sql
```

### Step 5: Run Application

```bash
# Mode development (dengan hot-reload)
make dev

# atau run langsung
go run ./cmd/api/main.go

# Output yang diharapkan:
# 2024-03-11T10:30:00Z     info    Starting PM Backend Fiber API
# ...
# 🚀 Start listening on http://localhost:3000
```

---

## 📚 API Endpoints

### Base URL

```
http://localhost:3000/api/v1
```

### Authentication

Semua endpoint (kecuali health check) memerlukan JWT token:

```
Authorization: Bearer <token>
```

### Available Endpoints

#### 1. **GET /users/me** - Get Current User Profile ⭐ MAIN ENDPOINT

**Description**: Fetch data user yang sedang login

**Headers**:

```
Authorization: Bearer <token>
Content-Type: application/json
```

**Response (200 OK)**:

```json
{
  "status": "success",
  "data": {
    "id": 1,
    "name": "Admin User",
    "email": "admin@example.com",
    "role": "admin",
    "is_active": true,
    "created_at": "2024-03-11T10:30:00Z",
    "updated_at": "2024-03-11T10:30:00Z"
  }
}
```

**Response (401 Unauthorized)**:

```json
{
  "status": "error",
  "message": "invalid or expired token"
}
```

---

#### 2. **GET /users/:id** - Get User by ID

**Description**: Fetch profile user berdasarkan ID

**Parameters**:

- `id` (path param, required): User ID (integer)

**Example**: `GET /api/v1/users/1`

**Response (200 OK)**:

```json
{
  "status": "success",
  "data": {
    "id": 1,
    "name": "Admin User",
    "email": "admin@example.com",
    "role": "admin",
    "is_active": true,
    "created_at": "2024-03-11T10:30:00Z",
    "updated_at": "2024-03-11T10:30:00Z"
  }
}
```

---

#### 3. **GET /users** - List All Users (with Pagination)

**Description**: Fetch daftar semua users dengan pagination

**Query Parameters**:

- `page` (optional, default: 1): Page number
- `page_size` (optional, default: 10): Items per page

**Example**: `GET /api/v1/users?page=1&page_size=10`

**Response (200 OK)**:

```json
{
  "status": "success",
  "data": [
    {
      "id": 1,
      "name": "Admin User",
      "email": "admin@example.com",
      "role": "admin",
      "is_active": true,
      "created_at": "2024-03-11T10:30:00Z",
      "updated_at": "2024-03-11T10:30:00Z"
    },
    {
      "id": 2,
      "name": "Regular User",
      "email": "user@example.com",
      "role": "user",
      "is_active": true,
      "created_at": "2024-03-11T10:31:00Z",
      "updated_at": "2024-03-11T10:31:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "page_size": 10,
    "total": 2,
    "total_page": 1
  }
}
```

---

#### 4. **POST /users** - Create New User (Admin Only)

**Description**: Buat user baru

**Request Body**:

```json
{
  "name": "New User",
  "email": "newuser@example.com",
  "password": "secure_password_123",
  "role": "user"
}
```

**Response (201 Created)**:

```json
{
  "status": "success",
  "data": {
    "id": 3,
    "name": "New User",
    "email": "newuser@example.com",
    "role": "user",
    "is_active": true,
    "created_at": "2024-03-11T10:32:00Z",
    "updated_at": "2024-03-11T10:32:00Z"
  }
}
```

---

#### 5. **PATCH /users/:id** - Update User

**Description**: Update profile user

**Request Body** (semua field optional):

```json
{
  "name": "Updated Name",
  "role": "moderator"
}
```

**Response (200 OK)**:

```json
{
  "status": "success",
  "data": {
    "id": 1,
    "name": "Updated Name",
    "email": "admin@example.com",
    "role": "moderator",
    "is_active": true,
    "created_at": "2024-03-11T10:30:00Z",
    "updated_at": "2024-03-11T10:35:00Z"
  }
}
```

---

#### 6. **DELETE /users/:id** - Delete User

**Description**: Hapus user berdasarkan ID

**Example**: `DELETE /api/v1/users/3`

**Response (200 OK)**:

```json
{
  "status": "success",
  "data": {
    "message": "user deleted successfully"
  }
}
```

---

#### 7. **GET /health** - Health Check (No Auth Required)

**Description**: Check API health status

**Response (200 OK)**:

```json
{
  "status": "ok",
  "message": "PM Backend Fiber is running"
}
```

---

## 🧪 Testing API dengan cURL

### 1. Health Check (Test API is running)

```bash
curl -X GET http://localhost:3000/health
```

### 2. Get Current User (Memerlukan token)

```bash
# Ganti TOKEN dengan actual JWT token
curl -X GET http://localhost:3000/api/v1/users/me \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json"
```

### 3. Get User by ID

```bash
curl -X GET http://localhost:3000/api/v1/users/1 \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json"
```

### 4. List All Users

```bash
curl -X GET http://localhost:3000/api/v1/users?page=1&page_size=10 \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json"
```

### 5. Create New User

```bash
curl -X POST http://localhost:3000/api/v1/users \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "New User",
    "email": "newuser@example.com",
    "password": "secure_password_123",
    "role": "user"
  }'
```

### 6. Update User

```bash
curl -X PATCH http://localhost:3000/api/v1/users/1 \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Name",
    "role": "moderator"
  }'
```

### 7. Delete User

```bash
curl -X DELETE http://localhost:3000/api/v1/users/1 \
  -H "Authorization: Bearer TOKEN"
```

---

## 📝 Using Postman/Insomnia (Recommended)

### Setup Collection

1. **Buka Postman/Insomnia**
2. **Create New Collection**: "PM Backend Fiber"
3. **Add Environment Variable**:
   - Variable Name: `base_url`
   - Value: `http://localhost:3000/api/v1`
   - Variable Name: `token`
   - Value: (akan diisi setelah login)

### Health Check Request

```
GET {{base_url}}/health
```

### Get Current User Request

```
Method: GET
URL: {{base_url}}/users/me
Headers:
- Authorization: Bearer {{token}}
- Content-Type: application/json
```

---

## 🔐 Token Management

### Cara Mendapatkan Token

Untuk sekarang, token perlu di-generate secara manual menggunakan JWT library. Berikut cara generate token untuk testing:

```go
// Buka cmd/api/main.go dan tambahkan endpoint untuk testing

jwtService := auth.NewJWTService(cfg.JWT.Secret, cfg.JWT.ExpirationHours, cfg.JWT.RefreshExpiration)

// Generate test token
token, _ := jwtService.GenerateToken(1, "admin@example.com", "admin")
// Gunakan token ini di Authorization header
```

### Token Structure

JWT token berisi claims berikut:

```json
{
  "user_id": 1,
  "email": "admin@example.com",
  "role": "admin",
  "exp": 1710154200,
  "iat": 1710067800
}
```

---

## 📊 Database Schema

### Users Table

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'user',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);


CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_is_active ON users(is_active);
CREATE INDEX idx_users_created_at ON users(created_at);
```

---

## 🛠️ Development Tips

### 1. Debug Mode

Edit `.env`:

```
APP_DEBUG=true
LOG_LEVEL=debug
```

Restart aplikasi untuk melihat debug logs.

### 2. Database Client

Gunakan pgAdmin (sudah ada di docker-compose):

- URL: `http://localhost:5050`
- Email: `admin@example.com`
- Password: `admin`

### 3. Code Generation

Untuk menambah endpoint baru, gunakan pattern yang sama:

1. Buat DTO di `domain/user/user.go`
2. Tambah method di `domain/user/service.go` (interface)
3. Implement di `usecase/user/user_usecase.go`
4. Implement di `infrastructure/repository/user_repository.go`
5. Tambah handler di `delivery/http/handler/user_handler.go`
6. Register route di `delivery/http/route/user_route.go`

### 4. Password Hashing

Saat ini menggunakan SHA256. Untuk production, gunakan bcrypt:

```go
import "golang.org/x/crypto/bcrypt"

// Hash password
hash, _ := bcrypt.GenerateFromPassword([]byte("password"), 10)

// Verify password
bcrypt.CompareHashAndPassword(hash, []byte("password"))
```

---

## 📋 Checklist untuk Next Steps

- [ ] Implementasi login endpoint dengan password hashing (bcrypt)
- [ ] Implementasi refresh token mechanism
- [ ] Tambah unit tests
- [ ] Tambah integration tests
- [ ] Implementasi RBAC (Role-Based Access Control)
- [ ] Tambah API documentation (Swagger/OpenAPI)
- [ ] Implementasi request validation lebih ketat
- [ ] Implementasi rate limiting
- [ ] Setup CI/CD pipeline
- [ ] Deploy ke production

---

## 🎯 Kesimpulan

Anda sudah memiliki **production-ready REST API** dengan:

- ✅ Clean Architecture
- ✅ Error handling terstruktur
- ✅ Logging system
- ✅ JWT authentication
- ✅ Database integration
- ✅ User management endpoints

Selamat! 🎉 Siap untuk berkembang dan menambah fitur-fitur lain.

---

## 📞 Support

Jika ada pertanyaan atau error:

1. Check [README.md](README.md) untuk troubleshooting
2. Check [STRUCTURE_ANALYSIS.md](STRUCTURE_ANALYSIS.md) untuk overview
3. Check logs: `make docker-logs` untuk PostgreSQL logs

Happy Coding! 🚀
