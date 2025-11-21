# Go Clean Architecture

This project is an example implementation of Clean Architecture in Go (Golang). It demonstrates how to structure a Go application to be independent of frameworks, testable, and easy to maintain.

## Features

-   **Clean Architecture Layers**:
    -   **Domain**: Enterprise business rules and entities.
    -   **Usecase**: Application business rules.
    -   **Repository**: Interface adapters for data persistence.
    -   **Delivery**: Interface adapters for external agencies (HTTP, etc.).
-   **Dependency Injection**: Decoupled components for better testability.
-   **Docker Support**: Easy containerization and orchestration.
-   **RESTful API**: Example implementation using Echo framework.

## Tech Stack

-   **Language**: [Go](https://golang.org/) (1.25+)
-   **Web Framework**: [Echo](https://echo.labstack.com/)
-   **Database**: MySQL
-   **Containerization**: Docker & Docker Compose
-   **Testing**: Testify, Mockery
-   **Linting**: golangci-lint

## Project Structure

```
.
├── app          # Application entry points (main.go)
├── domain       # Domain entities and repository interfaces
├── internal     # Private application code (handlers, usecases, repositories)
├── audit        # Audit service example
├── article      # Article domain specific logic (SQL, etc.)
├── bin          # Compiled binaries
└── ...
```

## Getting Started

### Prerequisites

-   [Go](https://golang.org/doc/install) 1.25 or higher
-   [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/install/)
-   [Make](https://www.gnu.org/software/make/)

### Installation

1.  Clone the repository:
    ```bash
    git clone <repository-url>
    cd clean-arch-new
    ```

2.  Setup environment variables:
    ```bash
    cp example.env .env
    ```

### Running the Application

You can run the application using Docker Compose and Air for hot-reloading (development mode):

```bash
make up
```

This command will start the MySQL and MongoDB containers in the background and run the Go application locally using `air`.

To stop the application:

```bash
make down
```

To clean up volumes and orphans:

```bash
make destroy
```

### Database Setup

The project includes an `article.sql` file to initialize the MySQL database. Docker Compose handles this automatically by mounting it to `/docker-entrypoint-initdb.d/init.sql`.

## Testing

To run the tests:

```bash
make tests
```

To run tests with race detection:

```bash
make tests-complete
```

## API Endpoints

Once the application is running (default port 9090), you can access:

-   `GET /articles`: Fetch articles
-   (Add other endpoints as discovered)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
