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
Chapter "0..1"--"1..*" Page
Manga "*" -- "*" MangaSource
User "0..1" -- "*" Progress
Progress "1" -- "1" Chapter 

Provider "1" -- "*" Job
MangaSource "1" -- "1" Provider
```