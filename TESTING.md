# Testing Guide - PM Backend Fiber

## 🧪 Testing User API

Dokumentasi lengkap untuk testing REST API endpoints.

---

## ⚙️ Prerequisites

Pastikan sudah mengikuti setup guide di [API_GUIDE.md](API_GUIDE.md):

1. ✅ PostgreSQL running
2. ✅ Database created
3. ✅ Migrations applied
4. ✅ Application running on http://localhost:3000

---

## 📋 Step-by-Step Testing

### STEP 1: Health Check (No Auth Required)

Verifikasi API sudah berjalan:

```bash
curl -X GET http://localhost:3000/health
```

**Expected Response (200 OK)**:

```json
{
  "status": "ok",
  "message": "PM Backend Fiber is running"
}
```

---

### STEP 2: Insert Test Data (Manual Database)

Karena belum ada login endpoint, kita insert test user langsung ke database.

Open PostgreSQL:

```bash
psql -h localhost -U postgres -d pm_db
```

Execute SQL commands (generate password hash SHA256):

#### Insert Admin User:

```sql
--Admin user
INSERT INTO users (name, email, password, role, is_active, created_at, updated_at)
VALUES (
    'Admin User',
    'admin@example.com',
    -- Password: admin123 (SHA256 hashed)
    '240be518fabd2724ddb6f04eeb1da5967448d7e831c08c8fa822809f1979c67f',
    'admin',
    true,
    NOW(),
    NOW()
);

-- Regular user
INSERT INTO users (name, email, password, role, is_active, created_at, updated_at)
VALUES (
    'Regular User',
    'user@example.com',
    -- Password: user1234 (SHA256 hashed)
    '6324d4ab036837856361f54d94dd1406842842c314d3cdfc1c16041f0381e8e5',
    'user',
    true,
    NOW(),
    NOW()
);

-- Verify data inserted
SELECT * FROM users;

-- Exit psql
\q
```

---

### STEP 3: Generate JWT Token

Karena belum ada login endpoint, generate token secara manual.

**Token Generation Script**: Buat file `test_token_generator.go`

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func main() {
	secret := "your-secret-key" // Sesuai dengan JWT_SECRET di .env

	// User 1 (Admin)
	claims1 := Claims{
		UserID: 1,
		Email:  "admin@example.com",
		Role:   "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token1 := jwt.NewWithClaims(jwt.SigningMethodHS256, claims1)
	tokenString1, err := token1.SignedString([]byte(secret))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== Admin User Token ===")
	fmt.Println("Token:", tokenString1)
	fmt.Println()

	// User 2 (Regular User)
	claims2 := Claims{
		UserID: 2,
		Email:  "user@example.com",
		Role:   "user",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token2 := jwt.NewWithClaims(jwt.SigningMethodHS256, claims2)
	tokenString2, err := token2.SignedString([]byte(secret))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== Regular User Token ===")
	fmt.Println("Token:", tokenString2)
}
```

Run script:

```bash
go run test_token_generator.go
```

Copy tokens untuk testing berikutnya.

---

### STEP 4: Test API Endpoints

#### Test 1: Get Current User (GET /users/me)

```bash
# Set token dari step sebelumnya
TOKEN="<paste_admin_token_here>"

curl -X GET http://localhost:3000/api/v1/users/me \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json"
```

**Expected Response (200 OK)**:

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

#### Test 2: Get User by ID (GET /users/:id)

```bash
TOKEN="<paste_admin_token_here>"

# Get user ID 2
curl -X GET http://localhost:3000/api/v1/users/2 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json"
```

**Expected Response (200 OK)**:

```json
{
  "status": "success",
  "data": {
    "id": 2,
    "name": "Regular User",
    "email": "user@example.com",
    "role": "user",
    "is_active": true,
    "created_at": "2024-03-11T10:31:00Z",
    "updated_at": "2024-03-11T10:31:00Z"
  }
}
```

---

#### Test 3: List All Users (GET /users)

```bash
TOKEN="<paste_admin_token_here>"

curl -X GET "http://localhost:3000/api/v1/users?page=1&page_size=10" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json"
```

**Expected Response (200 OK)**:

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

#### Test 4: Create User (POST /users)

```bash
TOKEN="<paste_admin_token_here>"

curl -X POST http://localhost:3000/api/v1/users \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "New User",
    "email": "newuser@example.com",
    "password": "password123",
    "role": "user"
  }'
```

**Expected Response (201 Created)**:

```json
{
  "status": "success",
  "data": {
    "id": 3,
    "name": "New User",
    "email": "newuser@example.com",
    "role": "user",
    "is_active": true,
    "created_at": "2024-03-11T10:35:00Z",
    "updated_at": "2024-03-11T10:35:00Z"
  }
}
```

---

#### Test 5: Update User (PATCH /users/:id)

```bash
TOKEN="<paste_admin_token_here>"

curl -X PATCH http://localhost:3000/api/v1/users/3 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated User Name",
    "role": "moderator"
  }'
```

**Expected Response (200 OK)**:

```json
{
  "status": "success",
  "data": {
    "id": 3,
    "name": "Updated User Name",
    "email": "newuser@example.com",
    "role": "moderator",
    "is_active": true,
    "created_at": "2024-03-11T10:35:00Z",
    "updated_at": "2024-03-11T10:37:00Z"
  }
}
```

---

#### Test 6: Delete User (DELETE /users/:id)

```bash
TOKEN="<paste_admin_token_here>"

curl -X DELETE http://localhost:3000/api/v1/users/3 \
  -H "Authorization: Bearer $TOKEN"
```

**Expected Response (200 OK)**:

```json
{
  "status": "success",
  "data": {
    "message": "user deleted successfully"
  }
}
```

---

### STEP 5: Test Error Cases

#### Test: Missing Authorization Header

```bash
# No Authorization header
curl -X GET http://localhost:3000/api/v1/users/me \
  -H "Content-Type: application/json"
```

**Expected Response (401 Unauthorized)**:

```json
{
  "status": "error",
  "message": "missing authorization header"
}
```

---

#### Test: Invalid Token

```bash
curl -X GET http://localhost:3000/api/v1/users/me \
  -H "Authorization: Bearer invalid_token_xyz" \
  -H "Content-Type: application/json"
```

**Expected Response (401 Unauthorized)**:

```json
{
  "status": "error",
  "message": "invalid or expired token"
}
```

---

#### Test: Not Found User

```bash
TOKEN="<paste_admin_token_here>"

# Get non-existent user ID 999
curl -X GET http://localhost:3000/api/v1/users/999 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json"
```

**Expected Response (404 Not Found)**:

```json
{
  "status": "error",
  "message": "user not found",
  "type": "not_found_error"
}
```

---

#### Test: Invalid Request Body

```bash
TOKEN="<paste_admin_token_here>"

curl -X POST http://localhost:3000/api/v1/users \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test",
    "email": "invalid-email",
    "password": "123"
  }'
```

**Expected Response (400 Bad Request)**:

```json
{
  "status": "error",
  "message": "invalid request body",
  "type": "bad_request_error"
}
```

---

## 🛠️ Using Postman (More Convenient)

### Setup Postman Collection

1. **Create new Collection**: "PM Backend API"
2. **Create Environment**:
   - `base_url` = `http://localhost:3000/api/v1`
   - `admin_token` = `<generated_admin_token>`
   - `user_token` = `<generated_user_token>`

3. **Create Requests**:

**Health Check**:

```
GET {{base_url}}/health
```

**Get Current User**:

```
GET {{base_url}}/users/me
Headers: Authorization: Bearer {{admin_token}}
```

**Get User by ID**:

```
GET {{base_url}}/users/2
Headers: Authorization: Bearer {{admin_token}}
```

**List Users**:

```
GET {{base_url}}/users?page=1&page_size=10
Headers: Authorization: Bearer {{admin_token}}
```

**Create User**:

```
POST {{base_url}}/users
Headers: Authorization: Bearer {{admin_token}}
Body (raw JSON):
{
  "name": "New User",
  "email": "new@example.com",
  "password": "password123",
  "role": "user"
}
```

**Update User**:

```
PATCH {{base_url}}/users/3
Headers: Authorization: Bearer {{admin_token}}
Body (raw JSON):
{
  "name": "Updated Name",
  "role": "moderator"
}
```

**Delete User**:

```
DELETE {{base_url}}/users/3
Headers: Authorization: Bearer {{admin_token}}
```

---

## 🎯 Test Checklist

- [ ] Health check endpoint works
- [ ] Get current user returns correct data
- [ ] Get user by ID works for existing user
- [ ] Get user by ID returns 404 for non-existent user
- [ ] List users returns paginated results
- [ ] Create user with valid data succeeds
- [ ] Create user with duplicate email fails
- [ ] Create user with invalid email fails
- [ ] Update user succeeds with valid data
- [ ] Delete user succeeds
- [ ] Delete user returns 404 for non-existent user
- [ ] Missing auth token returns 401
- [ ] Invalid token returns 401
- [ ] Invalid request body returns 400

---

## 📊 Load Testing

### Using Apache Bench

```bash
# Install ab if not available
# Mac: brew install httpd
# Linux: sudo apt-get install apache2-utils

# Simple load test
ab -n 100 -c 10 -H "Authorization: Bearer $TOKEN" http://localhost:3000/api/v1/users/me

# Results akan menunjukkan:
# Requests per second
# Time per request
# Failed requests (if any)
```

### Using hey

```bash
# Install: go install github.com/rakyll/hey@latest

hey -n 100 -c 10 -H "Authorization: Bearer $TOKEN" http://localhost:3000/api/v1/users/me
```

---

## 🐛 Debugging

### Enable Debug Logging

Edit `.env`:

```
APP_DEBUG=true
LOG_LEVEL=debug
```

Restart application dan lihat detail logs.

### View Database Logs

```bash
make docker-logs
```

### Connect to Database Directly

```bash
# Using psql
psql -h localhost -U postgres -d pm_db

# View users table
SELECT * FROM users;

# View specific user
SELECT * FROM users WHERE email = 'admin@example.com';

# Exit
\q
```

---

## 🚀 Next Steps

Implementasi yang masih diperlukan:

1. **Login Endpoint**: Autentikasi dengan email/password
2. **Refresh Token**: Token refresh mechanism
3. **Password Reset**: Reset password functionality
4. **User Roles & Permissions**: RBAC implementation
5. **Email Verification**: Verifikasi email untuk signup
6. **API Documentation**: Swagger/OpenAPI spec

---

Happy Testing! 🎉
