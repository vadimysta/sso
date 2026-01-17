# SSO Service (gRPC)

A simple Single Sign-On (SSO) authentication service implemented in Go using gRPC.

## Technologies

- **Go**: Primary programming language.
- **gRPC**: Framework for remote procedure calls.
- **PostgreSQL**: Relational database for user storage.
- **Docker & Docker Compose**: Containerization and service orchestration.
- **Migrate**: For database migration management.
- **Makefile**: For convenient command execution.

## Project Structure

- `cmd/`: Application entry points.
  - `sso/`: The main SSO application.
  - `migrator/`: Utility for applying database migrations.
- `config/`: Configuration files.
- `internal/`: Internal application logic, not intended for import by other projects.
  - `app/`: Layer that initializes the application.
  - `domain/`: Domain data models (users, applications).
  - `grpc/`: gRPC server and its handlers.
  - `services/`: Service layer containing business logic (e.g., authentication service).
  - `storage/`: Layer for interacting with the storage (PostgreSQL).
- `migrations/`: SQL files for database migrations.
- `docker-compose.yml`: Defines services, networks, and volumes for Docker.
- `Dockerfile`: Instructions for building the application's Docker image.
- `Makefile`: Simplifies starting and stopping the project.

## Getting Started

### Prerequisites

- **Docker** and **Docker Compose**
- **Go** (for local development outside Docker)
- **Make**

### Installation and Running

1.  **Clone the repository:**

    ```bash
    git clone https://github.com/vadimysta/sso.git
    cd sso
    ```

2.  **Configure:**

    Copy the example configuration file.
    **Important:** This step is not required for running via `docker-compose`, as database configuration is overridden in `docker-compose.yml`. However, it is necessary for local execution without Docker.

    ```bash
    cp config/local.yaml.example config/local.yaml
    ```

    Open `config/local.yaml` and modify parameters as needed.

3.  **Start the project:**

    This command will build images, bring up containers with the database and application, and apply migrations.

    ```bash
    make up
    ```

    The application will be accessible on port `44044`.

## Makefile Commands

- `make up`: Start all services in the background.
- `make down`: Stop and remove all services.
- `make logs`: View logs of the running `sso` service.