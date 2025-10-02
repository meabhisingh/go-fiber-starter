# Go-Fiber Starter Kit 🚀

A production-ready, opinionated starter template for building scalable and maintainable web services using Go and the Fiber web framework. This kit is built with a clean, layered architecture to enforce separation of concerns and make testing a breeze.

## ✨ Features

- **Fast & Efficient**: Built on Go and Fiber, one of the fastest web frameworks available.
- **Layered Architecture**: Enforces a clean separation of concerns (Handler → Service → Repository).
- **Centralized Configuration**: Manage all environment variables from a single `.env` file.
- **Docker Ready**: Includes a multi-stage Dockerfile and `docker-compose.yaml` for easy containerization.
- **Hot-Reloading**: Integrated with Air for a seamless development experience.
- **Boilerplate Included**: Comes with a ready-to-use health check and a sample item feature module to get you started.
- **Structured Error Handling**: A centralized error handler for consistent API error responses.

## 📦 Project Structure

The project follows a clean, modular structure designed for scalability.

```
go-fiber-starter/
├── cmd/
│   └── main.go           # Application entry point
├── internal/
│   ├── api/
│   │   ├── handler/      # HTTP handlers
│   │   ├── middleware/   # Custom middleware (e.g., error handler)
│   │   ├── presenter/    # API response formatters
│   │   └── router/       # Route registration
│   ├── config/           # Configuration loading
│   ├── feature/
│   │   └── item/         # Example feature module (business logic)
│   └── server/           # Server setup and initialization
├── .air.toml             # Configuration for hot-reloading
├── .env.example          # Example environment variables
├── Dockerfile            # Multi-stage Dockerfile for production
└── go.mod                # Go module dependencies
```

## ⚙️ Getting Started

Follow these steps to get your local development environment up and running.

### Prerequisites

- Go version 1.24+
- Docker
- Air (for hot-reloading)

```shell
go install github.com/air-verse/air@latest
```

### Installation & Running

1.  **Clone the repository:**

    ```shell
    git clone https://github.com/meabhisingh/go-fiber-starter.git
    cd go-fiber-starter
    ```

2.  **Set up your environment variables:**
    Copy the example file and customize it if needed.

    ```shell
    cp .env.example .env
    ```

3.  **Install dependencies:**
    `go mod tidy` will download all the necessary modules.

    ```shell
    go mod tidy
    ```

4.  **Run the application:**

    **With Hot-Reloading (Recommended for Development):**

    ```shell
    air
    ```

    The server will automatically restart every time you save a `.go` file.

    **Without Hot-Reloading:**

    ```shell
    go run ./cmd/main.go
    ```

The server will start on `http://localhost:3000` (or the port specified in your `.env` file).

## 🔌 API Endpoints

The starter kit comes with the following pre-configured endpoints.

| Method | Path               | Description                               |
| :----- | :----------------- | :---------------------------------------- |
| `GET`  | `/api/v1/health`   | Checks if the API is running correctly.   |
| `GET`  | `/api/v1/items`    | Retrieves a list of all sample items.     |
| `GET`  | `/api/v1/items/:id`| Retrieves a single sample item by its ID. |

### Example Usage:

```shell
# Check the health of the API
curl http://localhost:3000/api/v1/health

# Get all items
curl http://localhost:3000/api/v1/items

# Get a specific item
curl http://localhost:3000/api/v1/items/item-001
```

## 🏛️ Architecture Overview

This starter kit uses a classic **Layered Architecture** to keep the code clean, testable, and maintainable.

- **Handler**: The outermost layer. Its only job is to handle HTTP requests and responses. It knows nothing about business logic.
- **Service**: The business logic layer. It orchestrates tasks, applies rules, and coordinates with data sources. It knows nothing about HTTP.
- **Repository**: The data access layer. Its only job is to communicate with the database. It knows nothing about business logic or HTTP.

This separation allows you to easily test each part of your application in isolation and swap out components (like changing your database) with minimal impact on the rest of the code.

## 🐳 Docker Support

A multi-stage `Dockerfile` is included for building a small, secure production image.

**Build the Docker image:**

```shell
docker build -t go-fiber-starter .
```

**Run the Docker container:**

```shell
docker run -p 3000:3000 --name my-app go-fiber-starter
```

You can also use the included `compose.dev.yaml` for a development environment with hot-reloading inside Docker.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📜 License

This project is licensed under the MIT License.