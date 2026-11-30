# Architecture

MangaHub is planned as a mobile and web application for discovering and reading manga from multiple sources. It collects the top 10 of reading now from it's user and updates automatically, every day. The workers have defined a cron job inside of them.

## System overview

```mermaid
flowchart LR
    User[Reader] -->|uses| App[Expo mobile and web app]
    App -->|HTTP JSON API| API[Go API<br/>chi router]
    API -->|catalog, chapters, pages| Catalog[(Manga catalog and reading data)]

    API -->|publishes collection jobs| Queue[RabbitMQ]
    Queue -->|dispatches jobs| Workers[Collection workers]
    Workers -->|API, scraping, download| Sources[Manga source providers]
    Workers -->|persists collected data| Catalog
```

## Backend routes

The current router declares these API paths:

| Method | Path | Intended purpose |
| --- | --- | --- |
| GET | `/api/v1/manga` | List or filter manga |
| GET | `/api/v1/manga/{id}` | Retrieve a manga by ID |
| GET | `/api/v1/reading` | Retrieve reading information |
| GET | `/api/v1/query/{name}` | Search for manga by name |

`docs/swagger.yaml` documents the API shape. Keep the API paths and parameter behavior there aligned with the router as the implementation evolves.

## Domain concepts

The domain model in [domain.md](domain.md) identifies these concepts:

- **Manga** has a name, author, and year, and is made up of chapters.
- **Chapter** belongs to a manga and contains pages.
- **Page** has a number and a cbz file reference.
- **MangaSource** links a manga to an external source and identifier.
- **Provider** describes a source integration by name and base URL.
- **User** may have **Progress** records that track a page in a chapter.
- **Job** represents provider work with a type, status, and attempt count.

This is a conceptual model only; persistence, provider interfaces, and background job processing have not been implemented.

## Frontend

The frontend lives in `frontend/` and is an Expo application targeting Android, iOS, and web. Screens are under `frontend/src/app/`; shared UI components, hooks, and theme values are in adjacent directories under `src/`. The current screens are still the Expo starter screens and are not yet connected to the API.

## Database

Turso. Because i want to try it.