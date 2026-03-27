# Test Project No.2 — TCC Technical Test

A full-stack web application built with **Angular 19** (frontend) and **Go 1.26.1** (backend), connected via REST API and containerized with Docker Compose.

---

## 🗂 Project Structure

```
.
├── backend/          # Go Fiber REST API
├── frontend/         # Angular 19 SPA
├── createTable.sql   # Database schema
├── docker-compose.yaml
└── README.md
```

### 🗂 backend structure

```
├── config
│   └── config.go
├── database
│   └── database.go
├── dockerfile
├── go.mod
├── go.sum
├── handlers
│   ├── auth.go
│   └── auth_test.go
├── main.go
├── middleware
│   ├── jwt.go
│   └── jwt_test.go
├── models
│   └── user.go
├── repository
│   └── auth.go
└── services
    ├── auth.go
    └── auth_test.go
```

### 🗂 frontend structure

```
├── app
│   ├── app.component.css
│   ├── app.component.html
│   ├── app.component.spec.ts
│   ├── app.component.ts
│   ├── app.config.ts
│   ├── app.routes.ts
│   ├── guards
│   │   ├── auth.guard.spec.ts
│   │   └── auth.guard.ts
│   ├── models
│   ├── page
│   │   ├── home
│   │   │   ├── home.component.css
│   │   │   ├── home.component.html
│   │   │   ├── home.component.spec.ts
│   │   │   └── home.component.ts
│   │   ├── login
│   │   │   ├── login.component.css
│   │   │   ├── login.component.html
│   │   │   ├── login.component.spec.ts
│   │   │   └── login.component.ts
│   │   └── register
│   │       ├── register.component.css
│   │       ├── register.component.html
│   │       ├── register.component.spec.ts
│   │       └── register.component.ts
│   ├── services
│   │   └── api
│   │       ├── auth.service.spec.ts
│   │       └── auth.service.ts
│   ├── shared
│   │   └── navbar
│   │       ├── navbar.component.css
│   │       ├── navbar.component.html
│   │       ├── navbar.component.spec.ts
│   │       └── navbar.component.ts
│   └── validators
│       └── password-match.validator.ts
├── environment
│   ├── environment.development.ts
│   └── environment.ts
├── index.html
├── main.ts
└── styles.css
```

---

## ⚙️ Prerequisites

| Tool                    | Version                  |
| ----------------------- | ------------------------ |
| Go                      | 1.26.1+                  |
| Node.js                 | 18+                      |
| Angular CLI             | 19+                      |
| Docker & Docker Compose | latest                   |
| PostgreSQL              | 14+ (if running locally) |

---

## 🚀 Running Locally

### Backend

1. Go to the backend directory:

   ```bash
   cd backend
   ```

2. Create a `.env` file:

   ```env
   JWTSECRET=your_jwt_secret_here
   PORT=3000
   DATABASE_HOST=localhost
   DATABASE_PORT=5432
   DATABASE_NAME=your_db_name
   DATABASE_USER=your_db_user
   DATABASE_PASSWORD=your_db_password
   ```

3. Run the server:
   ```bash
   go run main.go
   ```

The API will be available at `http://localhost:3000`

---

### Frontend

1. Go to the frontend directory:

   ```bash
   cd frontend
   ```

2. Set the backend API URL in `src/environments/environment.ts`:

   ```ts
   export const environment = {
     production: false,
     apiUrl: "http://localhost:3000",
   };
   ```

3. Install dependencies and start the dev server:
   ```bash
   npm install
   ng serve
   ```

The app will be available at `http://localhost:4200`

---

## 🐳 Running with Docker Compose

1. In the root directory, create a `.env` file:

   ```env
   JWTSECRET=your_jwt_secret_here
   PORT=3000
   DATABASE_HOST=db
   DATABASE_PORT=5432
   DATABASE_NAME=your_db_name
   DATABASE_USER=your_db_user
   DATABASE_PASSWORD=your_db_password
   ```

2. Start all services:
   ```bash
   docker compose up -d
   ```

---

## 📚 Tech Stack

### Backend

- [Go Fiber](https://gofiber.io/) — HTTP framework
- [GORM](https://gorm.io/) — ORM for database access

### Frontend

- [Angular 19](https://angular.io/) — SPA framework
