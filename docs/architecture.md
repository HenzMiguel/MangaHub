# Architecture

MangaHub is planned as a mobile and web application for discovering and reading manga from multiple sources. The repository currently contains an Expo frontend scaffold and an early Go HTTP API scaffold. The responsibilities and data flow below describe the intended system; the backend handlers and integration are not implemented yet.

## System overview

```mermaid
flowchart LR
    User[Reader] -->|uses| App[Expo mobile and web app]
    App -->|HTTP JSON API| API[Go API<br/>chi router]
    API -->|catalog, chapters, pages| Catalog[(Manga catalog and reading data)]
    API -->|search and content requests| Sources[Manga source providers]
```

The frontend is built with Expo and React Native and uses Expo Router for file-based navigation. The backend is a Go service using chi to route HTTP requests. The API is mounted under `/api/v1`.

## Backend routes

The current router declares these API paths:

| Method | Path | Intended purpose |
| --- | --- | --- |
| GET | `/api/v1/manga` | List or filter manga |
| GET | `/api/v1/manga/{id}` | Retrieve a manga by ID |
| GET | `/api/v1/reading` | Retrieve reading information |
| GET | `/api/v1/manga/{name}` | Search for manga by name |

These are declarations in progress: handlers are empty. Also, chi treats `{id}` and `{name}` as the same single path segment shape, so they cannot be separate routes at `/manga/{...}`. The name search should use a distinct path (for example, `/api/v1/manga/search`) or a query parameter (for example, `/api/v1/manga?name=...`).

`docs/swagger.yaml` documents the API shape. Keep the API paths and parameter behavior there aligned with the router as the implementation evolves.

## Domain concepts

The domain model in [domain.md](domain.md) identifies these concepts:

- **Manga** has a name, author, and year, and is made up of chapters.
- **Chapter** belongs to a manga and contains pages.
- **Page** has a number and a file reference.
- **MangaSource** links a manga to an external source and identifier.
- **Provider** describes a source integration by name and base URL.
- **User** may have **Progress** records that track a page in a chapter.
- **Job** represents provider work with a type, status, and attempt count.

This is a conceptual model only; persistence, provider interfaces, and background job processing have not been implemented.

## Frontend

The frontend lives in `frontend/` and is an Expo application targeting Android, iOS, and web. Screens are under `frontend/src/app/`; shared UI components, hooks, and theme values are in adjacent directories under `src/`. The current screens are still the Expo starter screens and are not yet connected to the API.

## Current implementation status

- The Go service starts an HTTP server on port `8080` and mounts the chi API router at `/api/v1`.
- Route handlers are empty; there is no implemented data store or source-provider integration.
- The frontend is an unmodified starter scaffold and does not yet make API requests.
- `docs/use_case.md` captures the initial user actions: list, search, and read manga, and view reading progress.

## Intended request flow

1. A reader browses or searches in the frontend.
2. The frontend requests the corresponding `/api/v1` endpoint.
3. The Go API returns catalog or reading data, drawing on stored manga data and provider integrations as those components are implemented.
4. The frontend presents manga chapters and pages and can later use progress data to resume reading.
