# Backend Web Resto with AI

A RESTful API backend for restaurant management and AI-powered menu recommendations built with **Go**, **Gin**, **GORM**, **SQLite**, **Google Gemini AI**, **Docker**, and interactive API documentation powered by **Swagger UI (`swaggo`)**.

## Tech Stack

- **Language:** Go (Golang 1.26+)
- **Web Framework:** [Gin](https://github.com/gin-gonic/gin)
- **ORM:** [GORM](https://gorm.io/)
- **Database:** SQLite (`resto.db`)
- **AI Engine:** [Google GenAI SDK (`gemini-2.5-flash`)](https://pkg.go.dev/google.golang.org/genai)
- **Containerization:** Docker & Docker Compose (Multi-Stage Alpine Build)
- **API Documentation:** [Swaggo](https://github.com/swaggo/swag) & [gin-swagger](https://github.com/swaggo/gin-swagger)

## Project Structure

```text
backend-gin/
├── config/
│   └── database.go           # SQLite connection (supports DB_PATH) & GORM AutoMigrate
├── controllers/
│   ├── ai-controller.go      # Gemini AI menu recommendation, upsell & description handlers
│   ├── menu-controller.go    # CRUD handlers for Menu & Meja
│   └── pesanan-controller.go # Order transactions, kitchen status & payment handlers
├── docs/                     # Auto-generated Swagger documentation
├── models/
│   └── models.go             # GORM models (Menu, Meja, Pesanan, DetailPesanan) & DTOs
├── .dockerignore
├── .env.example              # Environment variable template
├── .gitignore
├── docker-compose.yml        # Docker Compose service & persistent SQLite volume config
├── Dockerfile                # Multi-stage Docker build configuration
├── go.mod
├── go.sum
└── main.go                   # Application entry point & route definitions
```

## Prerequisites

- **Docker & Docker Compose** *(recommended for containerized deployment)*
- **Go** (1.26 or higher) & **GCC / C Compiler** *(for running locally without Docker)*
- **Google Gemini API Key** (obtainable from [Google AI Studio](https://aistudio.google.com/))

## Getting Started

### 1. Clone & Configure Environment

```bash
git clone [https://github.com/skhis008/backend-gin.git](https://github.com/skhis008/backend-gin.git)
cd backend-gin
cp .env.example .env
```

Edit `.env` and fill in your Gemini API key:

```env
GEMINI_API_KEY=your_gemini_api_key_here
```

### 2. Run with Docker Compose (Recommended)

Build the image and start the container in detached mode (SQLite data is persisted automatically via Docker volume `resto_data`):

```bash
docker compose up -d --build
```

Useful Docker commands:
- View logs: `docker compose logs -f`
- Stop container: `docker compose down`

### 3. Run Locally (Without Docker)

```bash
go mod tidy
swag init
go run .
```

The server will start on `http://localhost:8080`.

## API Documentation (Swagger UI)

Once the server is running, open your browser and navigate to:

```text
http://localhost:8080/swagger/index.html
```

## Available Endpoints

### Master Data (Menu & Meja)
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/menu` | Retrieve menu items (supports `search`, `kategori`, `page`, `limit`) |
| `POST` | `/menu` | Add a new menu item |
| `PUT` | `/menu/:id` | Update an existing menu item by ID |
| `DELETE` | `/menu/:id` | Delete a menu item by ID |
| `GET` | `/meja` | Retrieve all restaurant tables (supports `status` filter) |
| `POST` | `/meja` | Add a new restaurant table |

### Transactions, Kitchen & Payment
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/pesanan` | Retrieve all orders with table and item details |
| `GET` | `/pesanan/:id` | Retrieve a single order receipt by ID |
| `POST` | `/pesanan` | Create a new order (validates table, calculates total, marks table occupied) |
| `PATCH` | `/pesanan/:id/status` | Update kitchen order status (`dimasak` / `selesai`) |
| `PATCH` | `/pesanan/:id/bayar` | Process order payment (`lunas`) and free up the table (`kosong`) |

### AI Assistant (SmartMenu AI)
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `POST` | `/ai/rekomendasi` | Get personalized menu recommendations based on mood, taste, or budget |
| `POST` | `/ai/upsell` | Suggest a complementary menu item based on current cart items |
| `POST` | `/ai/deskripsi` | Auto-generate appetizing menu descriptions and flavor tags |

## Sample Request Bodies

### Create Menu (`POST /menu`)
```json
{
  "nama": "Nasi Padang",
  "kategori": "makanan",
  "harga": 15000,
  "tersedia": true
}
```

### Create Order (`POST /pesanan`)
```json
{
  "meja_id": 1,
  "nama_pelanggan": "Rio",
  "items": [
    { "menu_id": 1, "jumlah": 2 },
    { "menu_id": 2, "jumlah": 1 }
  ]
}
```

### AI Menu Recommendation (`POST /ai/rekomendasi`)
```json
{
  "preferensi": "Lagi hujan dingin, mau makanan berkuah hangat, budget maksimal 35000"
}
```
