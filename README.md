# 📚 Library Management API (Gin + Go)

A RESTful backend API for managing books, built using Go and the Gin framework.
This project demonstrates clean architecture with layered design (controllers, services, repositories).

---

## 🚀 Features

* 📖 Get all books
* 🔍 Get book by ID
* ➕ Create a new book
* 🔄 Update book details
* ❌ Delete a book
* 📉 Checkout a book (decrease quantity)
* 📈 Checkin a book (increase quantity)

---

## 🧱 Project Structure

```
api-gin/
│
├── controllers/     # Handles HTTP requests
├── services/        # Business logic
├── repository/      # Data storage (in-memory)
├── models/          # Data structures
├── routes/          # Route definitions
│
├── main.go          # Entry point
├── go.mod
├── go.sum
```

---

## ⚙️ Tech Stack

* Go (Golang)
* Gin Web Framework

---

## ▶️ Getting Started

### 1. Clone the repository

```
git clone https://github.com/your-username/api-gin.git
cd api-gin
```

### 2. Install dependencies

```
go mod tidy
```

### 3. Run the server

```
go run main.go
```

Server will start at:

```
http://localhost:8080
```

---

## 📡 API Endpoints

### 📚 Get all books

```
GET /books
```

---

### 🔍 Get book by ID

```
GET /books/:id
```

---

### ➕ Create a new book

```
POST /books
```

**Body:**

```json
{
  "id": "4",
  "title": "Atomic Habits",
  "author": "James Clear",
  "quantity": 10
}
```

---

### 🔄 Update a book

```
PATCH /books/:id/update
```

**Body (partial/full):**

```json
{
  "title": "Updated Title",
  "author": "New Author",
  "quantity": 20
}
```

---

### ❌ Delete a book

```
DELETE /books/:id/delete
```

---

### 📉 Checkout a book

```
PATCH /books/:id/checkout
```

---

### 📈 Checkin a book

```
PATCH /books/:id/checkin
```

---

## 🧠 Architecture

This project follows a layered architecture:

```
Route → Controller → Service → Repository → Data
```

* **Controller**: Handles HTTP requests/responses
* **Service**: Contains business logic
* **Repository**: Manages data (currently in-memory slice)
* **Models**: Defines data structures

---

## ⚠️ Notes

* Data is stored in-memory (resets on server restart)
* No authentication yet (planned improvement)
* No database integration yet (future enhancement)

---

## 🚀 Future Improvements

* ✅ Add input validation
* 🗄️ Add database (PostgreSQL / SQLite)
* 🔐 Add JWT authentication
* 📄 Add Swagger API documentation
* 🐳 Dockerize the application
* 📊 Add pagination & filtering

---

## 👨‍💻 Author

**Iha Agrawal**

---

## ⭐ If you like this project

Give it a star ⭐ on GitHub!
