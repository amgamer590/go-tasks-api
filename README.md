# Go Tasks API

Simple REST API built with Go's standard library (`net/http`) for managing tasks in memory.

## Endpoints

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/tasks` | Create a new task |
| `GET` | `/tasks` | Get all tasks |
| `GET` | `/tasks/{id}` | Get a single task by ID |
| `PUT` | `/tasks/{id}` | Update an existing task |
| `DELETE` | `/tasks/{id}` | Delete a task by ID |

## Run Locally

```bash
go run main.go
```

The server starts on `http://localhost:8080`.

You can import `tasks-api.postman_collection.json` into Postman to test all endpoints right away.
