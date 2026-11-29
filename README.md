# Gin with Swagger

A RESTful API backend for restaurant management built with **Go**, **Gin**, **GORM**, **SQLite**, and interactive API documentation powered by **Swagger UI (`swaggo`)**.

## Tech Stack

- **Language:** Go (Golang)
- **Web Framework:** [Gin](https://github.com/gin-gonic/gin)
- **ORM:** [GORM](https://gorm.io/)
- **Database:** SQLite (`resto.db`)
- **API Documentation:** [Swaggo](https://github.com/swaggo/swag) & [gin-swagger](https://github.com/swaggo/gin-swagger)

## Project Structure

```text
backend-gin/
├── config/
│   └── database.go        # SQLite connection & GORM AutoMigrate
├── controllers/
│   └── menu-controller.go # CRUD handlers with Swagger annotations
├── docs/                  # Auto-generated Swagger documentation
├── models/
│   └── models.go          # GORM data models (Menu, Meja, Pesanan, DetailPesanan)
├── .gitignore
├── go.mod
├── go.sum
└── main.go                # Application entry point & route definitions
```

## Prerequisites

Make sure you have the following installed on your machine:

- **Go** (1.21 or higher)
- **GCC / C Compiler** (required for CGO / `go-sqlite3`, e.g., `build-essential` and `libsqlite3-dev` on Debian/Ubuntu)
- **Swag CLI** for generating Swagger docs:
  ```bash
  go install [github.com/swaggo/swag/cmd/swag@latest](https://github.com/swaggo/swag/cmd/swag@latest)
  ```

## Installation & Setup

1. **Clone the repository:**
   ```bash
   git clone [https://github.com/skhis008/backend-gin.git](https://github.com/skhis008/backend-gin.git)
   cd backend-gin
   ```

2. **Install dependencies:**
   ```bash
   go mod tidy
   ```

3. **Generate Swagger documentation:**
   ```bash
   swag init
   ```

4. **Run the server:**
   ```bash
   go run .
   ```
   The server will start on `http://localhost:8080` (or the configured port in `main.go`) and automatically create the `resto.db` SQLite database file.

## API Documentation (Swagger UI)

Once the server is running, open your browser and navigate to:

```text
http://localhost:8080/swagger/index.html
```

You can interactively test all available endpoints directly from the browser.

## Available Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/menu` | Retrieve all restaurant menu items |
| `POST` | `/menu` | Add a new menu item |
| `PUT` | `/menu/:id` | Update an existing menu item by ID |
| `DELETE` | `/menu/:id` | Delete a menu item by ID |

### Sample Request Body (`POST /menu`)

```json
{
  "nama": "Nasi Padang",
  "kategori": "makanan",
  "harga": 10000,
  "tersedia": true
}
```
