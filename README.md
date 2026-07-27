# Zero-Knowledge Store

A secure, multi-tenant full-stack application designed to safely store encrypted secrets. The backend is built with Go, the frontend uses React (Vite), and data is persisted using a PostgreSQL database. The entire application is containerized using Docker for consistent, reproducible environments.

## 🚀 Tech Stack

*   **Backend:** Go (Golang)
*   **Frontend:** React (Vite, TypeScript)
*   **Database:** PostgreSQL
*   **Infrastructure:** Docker, Docker Compose

## 📋 Prerequisites

To run this project, you only need to have Docker installed on your machine. You do not need Go, Node.js, or PostgreSQL installed locally, as Docker handles all dependencies.

*   [Docker Desktop](https://www.docker.com/products/docker-desktop/) installed and running.
*   Git (for version control).

## 🛠️ Getting Started

Follow these steps to get the application running on your local machine.

### 1. Clone the Repository
```bash
git clone [https://github.com/YOUR_USERNAME/zero-knowledge-store.git](https://github.com/YOUR_USERNAME/zero-knowledge-store.git)
cd zero-knowledge-store
```

### 2. Start the Application
To build the images and start the containers in detached mode (running in the background), run:
```bash
docker compose up -d --build
```

Note: The --build flag ensures that any recent changes to your Go or React code are compiled into the new Docker images.

### 3. Access the Application
Once the containers are running and the backend connects to the database, you can access the services at the following local URLs:
```bash
Frontend: http://localhost:5173 (or whichever port Vite is mapped to)

Backend API: http://localhost:8080

Database: localhost:5432 (Internal Docker network)
```

## 🛑 Managing the Application Lifecycle
Here are the essential Docker commands to manage your application's state.

### View Logs
If you want to see what is happening behind the scenes (e.g., verifying the database connection retry loop):

#### View backend logs
```bash
docker logs zks-backend
```

#### View all logs in real-time
```bash
docker compose logs -f
```

## Stop the Application
To gracefully stop the running containers without losing your database data:

```bash
docker compose down
```

## Hard Reset (Wipe Database)
If you need to completely reset the application, clear the database schema, and destroy all saved secrets, you can tear down the containers and their associated volumes:

```bash
docker compose down -v
```
Warning: This will permanently delete all data inside the PostgreSQL database.

## 📁 Project Structure
```bash
/zks-backend/: Contains the Go server, routing handlers, middleware, and database connection logic (with retry mechanisms for Docker initialization).

/zks-frontend/: Contains the React/Vite user interface.

docker-compose.yml: Orchestrates the frontend, backend, and database containers, ensuring they sit on the same bridge network and start in the correct sequence.
```