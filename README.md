# Senior Golang API Test — Task Manager

## Objective
Build a small, production-ready REST HTTP API service in Go that manages tasks and assigns them to users on demand.

This test is only partially about a functional technical implementation. It is about the complete package for production readiness, which includes documentation about your architecture choices, the trade offs you made due to the time constraint etc. Having a good readme file is way more important than any additional feature you can add to the bag. If you're running out of time, state what is missing and the problems you ran into.

## Rules
Time limit: 4 hours
Goal: Show senior-level code quality, structure, and decision-making.

- Candidate is **encouraged** to use LLM during the test. Usage of LLM must be detailed in a Readme
- Code must be production-ready:
  - Design document
  - Authentication
  - Logging
  - Error handling
  - Graceful shutdown
  - Tests
  - ... (it is up to you to decide what are the top priorities for a production ready app, state your choices in the design document)
- Candidate is **encouraged** to implement any additional features or improvements they might believe would make the API more robust, maintainable, or user-friendly in a real-world production environment.

The constraint and specifications are deliberately kept vague to encourage initiative.

## API functionality required

1. **Create Task**  
   - Accessible only to `admin` user
   - Priority can be assigned to a task during creation
   - Priority must be a positive integer (lower = higher priority)

2. **Request Task(s)**  
   - Accessible to `admin` and `worker` users
   - Assigns the highest-priority `pending` tasks to requesting user (oldest first if equal priority)  

3. **Complete Task**  
   - Accessible to the `worker` assigned to the task or an `admin`
   - Sets `result` and changes status to `completed`  

4. **Validate Task**  
   - Accessible only to `admin` users  
   - Can mark a completed task as:
     - `validated` (accepted result)
     - `pending` (rejected — available for reassignment)

5. **List Tasks**  
   - Optional filters: `status`, `assigned_to`, `priority`

---

## Constraints
- A worker cannot exceed their capacity of concurrent `in_progress` tasks
- Tasks must always be assigned based on **priority first**, then **oldest first** within the same priority level.  
- Status transitions must follow the workflow:
  - `pending` → `in_progress` → `completed` → `validated`
  - `completed` → `pending` (if rejected)
- Use PostgreSQL for persistence (docker-compose provided)
- All endpoints must be authenticated (token-based auth is fine)

---

## Technical Constraints
- Go 1.20+
- Any web framework is fine (net/http, Gin, Echo, Fiber, etc.)

---

## Bonus Points

Add an endpoint to do:

**Get Assignment Plan**  
   - Accessible only to `admin` users
   - Generates an optimal assignment plan for all pending tasks based on:
     - Task priority (lowest number first)
     - Oldest-first within same priority
     - Respecting each worker’s capacity minus current in-progress count
     - Fair load distribution when priorities tie
   - Does not update the database
   - Returns a JSON preview of how tasks could be assigned right now (format to be determined by the candidate)

---

## Provided Setup

A .zip file containing:
```
.
└── task-manager-api-test
   ├── cmd
   │   └── main.go
   ├── docker-compose.yml
   ├── go.mod
   └── README.md
```

### Docker Compose
A PostgreSQL instance is included. Run:
```sh
docker compose up -d
```

It will start the database, then use the following to connect to it:

Database:
* Host: localhost
* Port: 5432
* User: test
* Password: test
* DB: taskmanager

```sh
psql -h localhost -p 5432 -U test -d taskmanager
```


## Deliverables
* Source code in this repository
* Readme:
    * Paragraph on the candidate use of LLM for the test
    * Instructions to run locally
    * Outline your design decisions
    * In case you run out of time, state what is missing and the troubles you ran into
* Tests runnable with:
```sh
go test ./...
```

