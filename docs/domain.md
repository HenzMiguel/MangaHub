```mermaid
classDiagram

class Manga {
    author
    name
    year
}

class Page {
    number
    file
}

class Chapter {
    number
}


class MangaSource {
    externalID
    sourceUrl
}

class Provider {
    baseURL
    name
}

class User {
}

class Progress {
    pageNumber
}

class Job {
   type
   status
   attempts 
}


Manga "1"--"1..*" Chapter
Chapter "1"--"1..*" Page
Manga "*" -- "1" MangaSource
User "1" -- "*" Progress
Progress "1" -- "1" Manga

Provider "1" -- "1" Job
```