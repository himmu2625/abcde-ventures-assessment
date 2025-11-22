# Shopping Cart — Full Stack Application

This project implements a complete shopping cart system using a Go backend (Gin + GORM) and a React frontend. It covers user authentication, item browsing, cart functionality, checkout flow, and order history.

---

## Overview

The application allows a user to:
1. Register or log in.
2. View a list of items.
3. Add items to a personal cart.
4. View and manage the cart.
5. Proceed to checkout and convert the cart into an order.
6. View the history of all previously placed orders.
7. Open a detailed view for each order, showing all items and quantities.

All data is stored in a database, and each user has a persistent cart and order history.

---

## Project Structure

shopping-cart/
├── backend/
│ ├── cmd/server/main.go
│ ├── internal/
│ │ ├── config/
│ │ ├── handlers/
│ │ ├── middleware/
│ │ ├── models/
│ │ ├── repository/
│ │ └── services/
│ ├── scripts/
│ ├── tests/
│ ├── go.mod
│ └── go.sum
├── frontend/
│ ├── src/
│ │ ├── pages/
│ │ ├── components/
│ │ ├── hooks/
│ │ ├── context/
│ │ └── services/
│ ├── package.json
│ └── vite.config.js
├── postman_collection.json
├── .env.example
└── README.md

yaml
Copy code

---

## Running the Project Locally

### Backend Setup (Go)

Step 1: Install dependencies
cd backend
go mod download

arduino
Copy code

Step 2: Start the backend using the default SQLite setup
go run cmd/server/main.go

yaml
Copy code

Backend runs at:
http://localhost:8080

powershell
Copy code

(Optional) Using PostgreSQL
DATABASE_URL="postgres://user:password@localhost:5432/shopping_cart?sslmode=disable"
go run cmd/server/main.go

vbnet
Copy code

Step 3: Seed the database (optional)
go run scripts/seed.go

yaml
Copy code

---

### Frontend Setup (React)

cd frontend
npm install
npm run dev

yaml
Copy code

Frontend runs at:
http://localhost:5173

yaml
Copy code

---

## Running Tests

cd backend
go test ./...

yaml
Copy code

---

# API Documentation

## Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /users | Create a new user |
| POST | /users/login | Log in and receive a token |

---

## Items

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /items | Create a new item |
| GET | /items | List all items |

---

## Carts

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| POST | /carts | Add an item to the cart | Yes |
| GET | /carts | Get the user’s cart | Yes |

---

## Orders

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| POST | /orders | Convert cart into an order | Yes |
| GET | /orders | List all user orders | Yes |
| GET | /orders/:id | View detailed order information | Yes |

---

## Authentication Header

All protected routes require a token:
Authorization: Bearer <token>

yaml
Copy code

---

## Example cURL Commands

Create User:
curl -X POST http://localhost:8080/users
-H "Content-Type: application/json"
-d '{"username":"john","password":"secret123"}'

makefile
Copy code

Login:
curl -X POST http://localhost:8080/users/login
-H "Content-Type: application/json"
-d '{"username":"john","password":"secret123"}'

css
Copy code

Add Item to Cart:
curl -X POST http://localhost:8080/carts
-H "Content-Type: application/json"
-H "Authorization: Bearer <token>"
-d '{"item_id":1,"quantity":2}'

makefile
Copy code

Checkout:
curl -X POST http://localhost:8080/orders
-H "Authorization: Bearer <token>"

yaml
Copy code

List Orders:
curl -H "Authorization: Bearer <token>"
http://localhost:8080/orders

css
Copy code

View Order Details:
curl -H "Authorization: Bearer <token>"
http://localhost:8080/orders/1

yaml
Copy code

---

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| PORT | Backend port | 8080 |
| DATABASE_URL | Database connection string | sqlite://shopping_cart.db |
| DB_TYPE | Database type (sqlite or postgres) | sqlite |
| JWT_SECRET | Secret used for token generation | change-me |
| CORS_ORIGINS | Allowed frontend origins | http://localhost:5173 |

---

## Database Schema Overview

Users  
Items  
Carts  
CartItems  
Orders  

These tables store user data, items, cart contents, and order records including item snapshots and totals.

---

## Frontend Features

Items List Screen  
Cart View with quantity and total  
Checkout Flow  
Order History with order timestamps and totals  
Order Details page showing item-wise breakdown  

---

## Currency Format

All prices displayed in Indian Rupees (Rs. 999.00).

---

## Git Setup Guide

git init
git add .
git commit -m "Initial project setup"
git commit -m "Add authentication"
git commit -m "Add items module"
git commit -m "Add cart functionality"
git commit -m "Add order system"
git commit -m "Add React frontend"
git commit -m "Add documentation"

yaml
Copy code

---

## License

MIT