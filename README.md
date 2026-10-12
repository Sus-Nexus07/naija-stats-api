# Naija Stats API

A RESTful API built from scratch with Go — no third-party frameworks, using the standard library. Manages football teams and players with complete CRUD operations, atomic JSON persistence, query filtering, pagination, and automated tests.

> Built as a practical backend engineering project to learn how real APIs work at the HTTP level.

---

## Tech Stack

- **Language:** Go (1.22+)
- **Routing & HTTP:** Standard library `net/http` (`http.ServeMux` with pattern matching)
- **Serialization:** `encoding/json`
- **Storage:** Thread-safe in-memory store with atomic JSON persistence (`sync.RWMutex`, temporary file + atomic rename)
- **Testing:** Standard library `testing` and `net/http/httptest`

---

## Project Structure

```
naija-stats-api/
│
├── main.go          ← Server entry point, configuration, and graceful shutdown
├── handlers.go      ← HTTP route handlers, request validation, response helpers
├── handlers_test.go ← Integration tests for HTTP endpoints, validation, and filters
├── models.go        ← Domain models (Team, Player), request DTOs, pagination types
├── storage.go       ← Thread-safe Store, atomic file persistence, ID management
├── storage_test.go  ← Unit tests for atomic file storage, ID generation, and rollback
├── players.json     ← Persisted player records
├── teams.json       ← Persisted team records
├── go.mod           ← Go module definition
└── README.md        ← Project documentation
```

---

## Getting Started

### Prerequisites

- Go 1.22 or higher installed.

### Clone and Run

```bash
git clone https://github.com/Sus-Nexus07/naija-stats-api.git
cd naija-stats-api
```

**Run the server:**
```bash
go run .
```

By default, the server starts at `http://localhost:8080`.
You can customize the port via the `PORT` environment variable:
```bash
PORT=9000 go run .
```

### Run Automated Tests

Run the full test suite with verbose output:
```bash
go test -v ./...
```

Run tests without cached results:
```bash
go test -count=1 ./...
```

---

## API Endpoints

### Teams

| Method | Endpoint | Description | Status Code |
|--------|----------|-------------|-------------|
| GET | `/teams` | Get all teams (supports filter & pagination) | `200 OK` |
| POST | `/teams` | Add a new team | `201 Created` |
| GET | `/teams/{id}` | Get team by ID | `200 OK` / `404 Not Found` |
| PUT | `/teams/{id}` | Update an existing team | `200 OK` / `404 Not Found` |
| DELETE | `/teams/{id}` | Delete a team | `204 No Content` / `404 Not Found` |

#### Examples

**GET /teams**
```bash
curl http://localhost:8080/teams
```

**POST /teams**
```bash
curl -X POST http://localhost:8080/teams \
  -H "Content-Type: application/json" \
  -d '{"name":"Enyimba FC","country":"Nigeria"}'
```

**GET /teams/1**
```bash
curl http://localhost:8080/teams/1
```

**PUT /teams/1**
```bash
curl -X PUT http://localhost:8080/teams/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Enyimba International FC","country":"Nigeria"}'
```

**DELETE /teams/1**
```bash
curl -X DELETE http://localhost:8080/teams/1
```

---

### Players

| Method | Endpoint | Description | Status Code |
|--------|----------|-------------|-------------|
| GET | `/players` | Get all players (supports filter & pagination) | `200 OK` |
| POST | `/players` | Add a new player | `201 Created` |
| GET | `/players/{id}` | Get player by ID | `200 OK` / `404 Not Found` |
| PUT | `/players/{id}` | Update an existing player | `200 OK` / `404 Not Found` |
| DELETE | `/players/{id}` | Delete a player | `204 No Content` / `404 Not Found` |

#### Examples

**GET /players**
```bash
curl http://localhost:8080/players
```

**POST /players**
```bash
curl -X POST http://localhost:8080/players \
  -H "Content-Type: application/json" \
  -d '{"name":"Victor Osimhen","team":"Galatasaray","country":"Nigeria"}'
```

**GET /players/1**
```bash
curl http://localhost:8080/players/1
```

**PUT /players/1**
```bash
curl -X PUT http://localhost:8080/players/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Victor Osimhen","team":"Napoli","country":"Nigeria"}'
```

**DELETE /players/1**
```bash
curl -X DELETE http://localhost:8080/players/1
```

---

## Query Parameters: Filtering & Pagination

Both `/players` and `/teams` support query parameters for search, filtering, and pagination.

### Filtering

Filters are case-insensitive and combine using logical AND.

- **Filter players by country:**
  ```bash
  curl "http://localhost:8080/players?country=Nigeria"
  ```
- **Filter players by club:**
  ```bash
  curl "http://localhost:8080/players?team=Fulham"
  ```
- **Search players by name (substring match):**
  ```bash
  curl "http://localhost:8080/players?search=Victor"
  ```
- **Search teams by name:**
  ```bash
  curl "http://localhost:8080/teams?search=Rangers"
  ```
- **Filter teams by country:**
  ```bash
  curl "http://localhost:8080/teams?country=Nigeria"
  ```

### Pagination

Add `page` and `limit` to paginate results:

```bash
curl "http://localhost:8080/players?page=1&limit=10"
```

**Paginated Response Format:**
```json
{
  "data": [
    { "id": 1, "name": "Victor Osimhen", "team": "Galatasaray", "country": "Nigeria" }
  ],
  "page": 1,
  "limit": 10,
  "total": 1,
  "total_pages": 1
}
```

- `page`: default `1`, must be a positive integer.
- `limit`: default `10`, maximum `100`, must be a positive integer.
- When `page` or `limit` is omitted, the endpoint returns the standard array `[...]` for backward compatibility.

---

## Validation & HTTP Status Codes

The API strictly validates incoming requests and returns consistent HTTP status codes:

- `200 OK`: Successful retrieval or update.
- `201 Created`: Resource successfully created. Returns the created resource.
- `204 No Content`: Resource successfully deleted.
- `400 Bad Request`:
  - Malformed or empty JSON bodies.
  - Unknown fields in request payloads (`DisallowUnknownFields`).
  - Extraneous trailing JSON data.
  - Missing required fields (`name`, `team`, `country`).
  - Invalid, non-numeric, or non-positive IDs (`/players/0`, `/players/-1`, `/players/abc`).
  - Invalid pagination parameters.
- `404 Not Found`: Requested resource ID does not exist.
- `405 Method Not Allowed`: Unsupported HTTP verb on an endpoint (e.g., `PATCH /players`).
- `409 Conflict`: Returned if duplicate IDs exist in historical data, preventing accidental corruption.
- `413 Request Entity Too Large`: Request body exceeds the 1 MiB size limit.
- `500 Internal Server Error`: Persistence or unexpected server error (logged server-side without leaking internal file paths).

---

## Data Safety & Persistence Architecture

1. **Thread-Safety:** In-memory access is synchronized with `sync.RWMutex`, allowing concurrent reads while safeguarding mutations.
2. **Atomic Writes:** Saves data to a temporary file (`tmp-*.json`) in the same directory, flushes to disk (`Sync()`), and renames the file into place (`os.Rename()`). This avoids file corruption during unexpected crashes.
3. **State Rollback on Failure:** When creating, updating, or deleting, changes are only applied to in-memory state after disk persistence succeeds. If a write fails, the in-memory state remains untouched.
4. **Duplicate ID Detection:** Scans datasets on startup. Next ID counters are reconstructed as `max(existingIDs) + 1` to prevent collisions. Existing duplicate IDs are flagged and protected against conflicting updates.

---

## 🚧 Roadmap

- [x] Complete CRUD for Players (`GET`, `POST`, `GET /id`, `PUT /id`, `DELETE /id`)
- [x] Complete CRUD for Teams (`GET`, `POST`, `GET /id`, `PUT /id`, `DELETE /id`)
- [x] Search and filtering (case-insensitive by team, country, name substring)
- [x] Pagination (`page` and `limit` with metadata)
- [x] Atomic JSON persistence & failure rollback
- [x] Reliable ID management (max ID + 1, preserving gaps, duplicate detection)
- [x] Production-grade HTTP server with timeouts and graceful shutdown
- [x] Automated test suite using `net/http/httptest`
- [ ] PostgreSQL integration (relational schema, connection pooling, migrations)
- [ ] Authentication with JWT
- [ ] Docker & Docker Compose setup
- [ ] OpenAPI / Swagger documentation
- [ ] Cloud deployment (Railway / Render)

---

## Author

**Richard Obodo**
Backend Developer (Go)
Learning backend engineering through practical projects and real-world APIs.