# Groupie Tracker

A lightweight web application built in **Go** that consumes an external REST API to display, organize, and visualize detailed information about music artists, their concert locations, tour dates, and relations.

---

## 💡 Goal of the Project

The primary goal of **Groupie Tracker** is to build a robust client-server web application using Go's standard library (`net/http`, `html/template`). The project focuses on:

* **Consuming REST APIs:** Fetching and decoding multi-endpoint JSON data cleanly using Go standard libraries.
* **Data Association & Aggrregation:** Combining separate data sources (artists, locations, dates, and relations) into unified page views.
* **Server-Side Rendering:** Executing HTML templates dynamically to present data visually through cards and detail pages.
* **Resilient Error Handling:** Handling unexpected edge cases, invalid route requests, and network issues without server panics.

---

## ⚡ Features & What It Does

* **Artist Catalogue:** View a full grid of artists featuring artwork, band names, creation years, and first album release dates.
* **Artist Detail Pages:** Click on any artist to access an isolated view containing:
  * Full band member roster.
  * Interactive location and date mappings.
  * Formatted concert schedule via relation data endpoints.
* **Client-Side Styling:** Clean responsive layout built with custom CSS.
* **Custom Error Handling:** Dedicated user-friendly responses for `404 Not Found`, `400 Bad Request`, and `500 Internal Server Error`.

---

## 📡 API Endpoints Used

The application retrieves dynamic data from the official **Groupie Trackers API**:

| Resource | Endpoint | Description |
| :--- | :--- | :--- |
| **Artists** | `/api/artists` | General band details (names, images, members, years) |
| **Locations** | `/api/locations` | Past and upcoming tour locations |
| **Dates** | `/api/dates` | Performance and concert dates |
| **Relations** | `/api/relation` | Links concert locations directly to corresponding dates |

---

## 📂 Project Structure

```text
groupie-tracker/
├── cmd/
│   └── web/
│       └── main.go           # Server startup, routing, and HTTP setup
├── internal/
│   ├── api/
│   │   └── client.go         # API client & JSON decoding logic
│   ├── handlers/
│   │   ├── handlers.go       # HTTP handlers (Home, Detail page)
│   │   └── errors.go         # Error page execution helpers
│   └── models/
│       └── models.go         # Struct definitions for API responses
├── ui/
│   ├── static/               # CSS styles & static assets
│   │   ├── css/
│   │   │   └── style.css
│   └── html/                 # Go HTML templates
│       ├── base.tmpl         # Layout wrapper
│       ├── pages/
│       │   ├── home.tmpl     # Artists grid page
│       │   ├── artist.tmpl   # Single artist detail page
│       │   └── error.tmpl    # Custom error template
└── README.md
