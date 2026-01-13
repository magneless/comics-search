# XKCD Comics Search Engine

![Go Version](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![Architecture](https://img.shields.io/badge/Architecture-Microservices-orange)
![Docker](https://img.shields.io/badge/Docker-Enabled-blue?logo=docker&logoColor=white)

A distributed full-stack application for searching XKCD comics by keywords. Built with **Go**, **Microservices**, and **Hexagonal Architecture**.

## Features

- **Full-text Search:** Efficiently search for comics using keywords.
- **Microservices Architecture:** Scalable and decoupled services communicating via gRPC and NATS.
- **Admin Dashboard:** 
  - Update the local database with new comics from `xkcd.com`.
  - View database status.
- **Image Processing:** dedicated service for downloading and serving comic images.

## Architecture

The system implements **Hexagonal Architecture (Ports and Adapters)** to ensure separation of concerns.

### Services Breakdown
*   **`api`**: API Gateway. Handles external HTTP requests and routes them to internal services.
*   **`frontend`**: Web interface for users and administrators.
*   **`search`**: Core logic for searching comics in the database or search index.
*   **`images`**: Handles downloading, storage, and retrieval of comic images.
*   **`update`**: Background worker responsible for syncing the local database with the source.
*   **`words`**: Service for stemming and keyword normalization.

### Communication
*   **Synchronous:** gRPC for direct service-to-service communication.
*   **Asynchronous:** NATS for event-driven updates (e.g., triggering a DB update).

## Tech Stack

| Category | Technologies |
|----------|--------------|
| **Language** | Go (Golang) |
| **Databases** | PostgreSQL, MongoDB |
| **Communication** | gRPC, NATS  |
| **Auth** | JWT |
| **Infrastructure** | Docker, Docker Compose |
| **Tooling** | Makefile |

## Getting Started

### Prerequisites
*   Docker & Docker Compose installed on your machine.
*   Make (optional, but recommended).

### Installation

1. Clone the repository:
    ```bash
    git clone https://github.com/magneless/comics-search.git
    cd comics-search
    ```
    Alternatively:
    ```bash
    docker compose up -d --build
    ```
2. Start the application:
    ```bash
    make up
    ```
3. Access the application:
    Open your browser and navigate to http://localhost:28084.

### Usage
1. Search: Enter keywords on the main page to find relevant comics.
2. Admin Panel: Login to access the dashboard. From here, you can trigger a database update to fetch the latest comics from xkcd.
