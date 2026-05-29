# Love Expense Tracker Go ❤️

REST API backend application for tracking couple expenses built with Golang, Gin, GORM, and MySQL.

This project was created as a portfolio backend project to learn:
- JWT Authentication
- REST API Development
- Clean Architecture
- MySQL Relational Database
- Docker
- Middleware
- Analytics & Filtering

---

# Features

## Authentication
- Register
- Login
- JWT Authentication
- Protected Routes
- Password Hashing (bcrypt)

---

## Expense Management
- Create Expense
- Get Expenses
- Update Expense
- Delete Expense

---

## Filtering & Analytics
- Filter by Category
- Filter by Month
- Expense Summary
- Spending Analytics
- Pagination
- Sorting

---

## Middleware & Utilities
- JWT Middleware
- Logging Middleware
- Standardized Response
- Validation Formatter
- Health Check Endpoint

---

# Tech Stack

| Technology | Description |
|---|---|
| Golang | Programming Language |
| Gin | HTTP Web Framework |
| GORM | ORM Library |
| MySQL | Relational Database |
| JWT | Authentication |
| Docker | Containerization |

---

# Project Structure

```text
love-expense-tracker-go/
│
├── cmd/
│   └── main.go
│
├── config/
│   └── database.go
│
├── internal/
│   ├── dto/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── repository/
│   ├── service/
│   └── utils/
│
├── routes/
│   └── routes.go
│
├── Dockerfile
├── docker-compose.yml
├── README.md
├── .gitignore
├── .env
├── go.mod
└── go.sum
```

---

# Database Schema

## Users Table

```sql
CREATE TABLE users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    
    name VARCHAR(100) NOT NULL,
    
    email VARCHAR(100) NOT NULL UNIQUE,
    
    password VARCHAR(255) NOT NULL,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP 
    ON UPDATE CURRENT_TIMESTAMP
);
```

---

## Expenses Table

```sql
CREATE TABLE expenses (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    
    user_id BIGINT UNSIGNED NOT NULL,
    
    title VARCHAR(255) NOT NULL,
    
    category VARCHAR(100) NOT NULL,
    
    amount DECIMAL(12,2) NOT NULL,
    
    expense_date DATE NOT NULL,
    
    note TEXT,
    
    split_bill BOOLEAN DEFAULT FALSE,
    
    partner_name VARCHAR(100),
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP 
    ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_expense_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);
```

---

# Installation

## 1. Clone Repository

```bash
git clone https://github.com/your-username/love-expense-tracker-go.git
```

---

## 2. Move Into Project

```bash
cd love-expense-tracker-go
```

---

## 3. Install Dependencies

```bash
go mod tidy
```

---

# Environment Variables

Create `.env` file in root project:

```env
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=love_expense_tracker_go

APP_PORT=8080

JWT_SECRET=love-secret-key
```

---

# Run Project Locally

```bash
go run cmd/main.go
```

Server will run at:

```text
http://localhost:8080
```

---

# Run Using Docker

## Build & Run

```bash
docker compose up --build
```

---

## Stop Container

```bash
docker compose down
```

---

# API Endpoints

# Auth

## Register

### Request

```http
POST /api/register
```

### Body

```json
{
  "name": "<Name>",
  "email": "<Email>@gmail.com",
  "password": "<Password>"
}
```

### Response

```json
{
  "status": "success",
  "message": "register success",
  "data": null
}
```

---

## Login

### Request

```http
POST /api/login
```

### Body

```json
{
  "email": "<email>@gmail.com",
  "password": "<password>>"
}
```

### Response

```json
{
  "status": "success",
  "message": "login success",
  "data": {
    "token": "JWT_TOKEN"
  }
}
```

---

# Expense

## Create Expense

### Request

```http
POST /api/expenses
```

### Headers

```text
Authorization: Bearer JWT_TOKEN
```

### Body

```json
{
  "title": "Dinner Sushi",
  "category": "Food",
  "amount": 250000,
  "expense_date": "2026-05-25",
  "note": "Dinner anniversary",
  "split_bill": true,
  "partner_name": "Ayu"
}
```

---

## Get Expenses

### Request

```http
GET /api/expenses
```

---

## Query Parameters

| Parameter | Example |
|---|---|
| category | Food |
| month | 5 |
| page | 1 |
| limit | 10 |
| sort | amount DESC |

---

## Example

```http
GET /api/expenses?category=Food&page=1&limit=5
```

---

## Response

```json
{
  "status": "success",
  "message": "expenses fetched",
  "data": [
    {
      "id": 1,
      "user_id": 1,
      "title": "Dinner Sushi",
      "category": "Food",
      "amount": 250000,
      "expense_date": "2026-05-25T00:00:00Z",
      "note": "Dinner anniversary",
      "split_bill": true,
      "partner_name": "Ayu",
      "created_at": "2026-05-29T10:00:00Z"
    }
  ]
}
```

---

## Update Expense

### Request

```http
PUT /api/expenses/:id
```

---

## Delete Expense

### Request

```http
DELETE /api/expenses/:id
```

---

# Summary

## Request

```http
GET /api/summary
```

---

## Response

```json
{
  "status": "success",
  "message": "summary fetched",
  "data": {
    "total_expense": 2500000,
    "total_food": 1500000,
    "total_transport": 500000,
    "total_movie": 500000
  }
}
```

---

# Analytics

## Request

```http
GET /api/analytics
```

---

## Response

```json
{
  "status": "success",
  "message": "analytics fetched",
  "data": {
    "you": 2500000,
    "partner": 1000000,
    "winner": "you"
  }
}
```

---

# Health Check

## Request

```http
GET /health
```

### Response

```json
{
  "status": "ok"
}
```

---

# Validation Example

## Invalid Register Request

```json
{
  "status": "error",
  "message": "Email must be valid email"
}
```

---

# Testing

Run unit test:

```bash
go test ./...
```

---

# Middleware

## JWT Middleware
Protect private routes using JWT token authentication.

---

## Logging Middleware
Logs:
- request method
- endpoint
- status code
- request duration

---

# Security Features

- Password hashing using bcrypt
- JWT authentication
- Protected routes
- User ownership validation

---

# Future Improvements

## Backend
- Refresh Token
- Swagger Documentation
- Soft Delete
- Redis Cache
- Unit Test Coverage
- CI/CD Pipeline

---

## Frontend
- React / Next.js Frontend
- Dashboard UI
- Expense Charts
- Receipt Upload

---

# Author

Zidane Putra Andriant

---

# License

This project is for learning and portfolio purposes.