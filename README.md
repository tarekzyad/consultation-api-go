# Consultation API (Go)

A GraphQL API server written in Go, using [gqlgen](https://github.com/99designs/gqlgen) and MySQL.

## Tech Stack

- **Go** 1.24.5
- **GraphQL** with [gqlgen](https://github.com/99designs/gqlgen)
- **MySQL** database
- **HTTP** server using Go's standard `net/http` package

## Project Structure

```text
.
├── db_image/          # Database-related assets
├── graph/             # GraphQL schema, generated code, models, and resolvers
├── pkg/
│   └── database/      # Database connection package
├── .env.example       # Example database configuration
├── gqlgen.yml         # gqlgen code-generation configuration
├── go.mod
├── go.sum
└── server.go          # Application entry point
```

## Prerequisites

Make sure you have the following installed:

- [Go 1.24.5 or later](https://go.dev/dl/)
- [MySQL](https://dev.mysql.com/downloads/)

You also need access to a MySQL database.

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/tarekzyad/consultation-api-go.git
cd consultation-api-go
```

### 2. Configure environment variables

Create a `.env` file in the project root using `.env.example`:

```bash
cp .env.example .env
```

On Windows PowerShell:

```powershell
Copy-Item .env.example .env
```

Update the values to match your MySQL configuration:

```env
MYSQLUSER=root
MYSQLPASSWORD=your_password
MYSQLHOST=localhost
MYSQLPORT=3306
MYSQLDATABASE=your_database
```

Do not commit your real `.env` file or database credentials.

### 3. Install dependencies

```bash
go mod download
```

### 4. Run the server

```bash
go run server.go
```

By default, the server listens on port `8081`. You can override this using the `PORT` environment variable.

```bash
# Linux / macOS
PORT=8080 go run server.go
```

```powershell
# Windows PowerShell
$env:PORT = "8080"
go run server.go
```

## GraphQL

The server exposes:

- **GraphQL endpoint:** `http://localhost:8081/query`
- **GraphQL Playground:** `http://localhost:8081/`

Use the Playground to explore and execute operations supported by the schema.

> The endpoint and default port are defined in `server.go`.

## GraphQL Code Generation

This project uses `gqlgen`. Its generation settings are defined in `gqlgen.yml`.

After changing GraphQL schema files, regenerate the corresponding Go code with:

```bash
go run github.com/99designs/gqlgen generate
```

Review the generated changes before committing them.

## Development Notes

- Database connection setup is located in `pkg/database`.
- GraphQL schemas and resolver implementations are located in `graph`.
- The HTTP server registers GET, POST, and OPTIONS transports.
- CORS is currently configured in `server.go`. Before deploying publicly, replace the wildcard origin with the trusted frontend origin(s).

## Configuration

| Variable | Description |
|---|---|
| `MYSQLUSER` | MySQL username |
| `MYSQLPASSWORD` | MySQL password |
| `MYSQLHOST` | MySQL host |
| `MYSQLPORT` | MySQL port |
| `MYSQLDATABASE` | Database name |
| `PORT` | HTTP server port (defaults to `8081`) |

## License

No license file is currently listed in the repository. Unless a license is added, all rights remain with the copyright holder.
