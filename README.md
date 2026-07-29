 # Groupie Tracker

**Groupie Tracker** is a web application built in Go that consumes a multi-endpoint external REST API, manipulates raw JSON data, and presents an interactive interface showcasing musical bands, their members, creation details, first album dates, and interconnected concert locations and dates.

This project strictly adheres to the Go standard library, implementing a clean Model-View-Controller (MVC) architecture with layered services, robust error handling, and audit-compliant HTTP protocol responses.

---

## 📋 Table of Contents

- [Overview](#-overview)
- [Key Features](#-key-features)
- [Architecture & Design Pattern](#-architecture--design-pattern)
- [Project Directory Structure](#-project-directory-structure)
- [API Integration & Data Mapping](#-api-integration--data-mapping)
- [Audit & Error Handling Specifications](#-audit--error-handling-specifications)
- [Getting Started](#-getting-started)
- [Testing](#-testing)
- [Team Division & Responsibilities](#-team-division--responsibilities)

---

## 🎯 Overview

The primary goal of Groupie Tracker is to build a user-friendly client-server web interface that consumes data from four distinct API resources and stitches them together into unified user views. 

The application retrieves live data from the official API:
`https://groupietrackers.herokuapp.com/api`

---

## ✨ Key Features

- **Artist Catalog:** Displays a visual directory of bands and artists with core information (name, image, creation year, first album date).
- **Consolidated Artist Detail View:** Aggregates a band's profile, full member list, and a mapped schedule linking exact concert locations with performance dates.
- **Client-Side & Server-Side Search:** Search capabilities filtering across artists, members, locations, and dates.
- **Strict Protocol Validation:** Enforces strict HTTP status code responses (`200`, `400`, `404`, `405`, `500`).
- **Resilient Fallback Design:** Custom HTML error pages that fall back to standard HTTP errors if rendering fails, ensuring zero server runtime crashes.
- **Zero Third-Party Frameworks:** Built exclusively using standard Go packages (`net/http`, `html/template`, `encoding/json`, `strconv`).

---

## 🏗 Architecture & Design Pattern

The application follows an **Enterprise Layered Architecture**:

1. **Router (`internal/router`):** Maps paths to handlers and mounts the static asset file server.
2. **Handlers (`internal/handlers`):** Validates incoming HTTP requests, checks URL paths and parameters, handles errors, and renders HTML templates.
3. **Services (`internal/services`):** Executes core business logic, such as combining raw artist structs with concert relation mappings.
4. **Client (`internal/client`):** Issues HTTP requests to the external REST API and decodes raw JSON into Go structs.
5. **Models (`internal/models`):** Defines strongly-typed Go data structures and template page wrappers.

---

## 📁 Project Directory Structure

```text
.
├── cmd/
│   └── web/
│       └── main.go              # Main application entry point & server setup
├── go.mod                       # Go module definition
├── internal/
│   ├── client/                  # Low-level REST API HTTP client
│   │   ├── client_test.go       # API client unit tests
│   │   └── groupie.go           # External API endpoints fetching logic
│   ├── handlers/                # HTTP Handlers & Error management
│   │   ├── artist.go            # /artist handler
│   │   ├── error.go             # Custom error rendering engine
│   │   ├── handlers_test.go     # HTTP handlers integration tests
│   │   ├── home.go              # / handler
│   │   └── search.go            # /search handler
│   ├── models/                  # Struct definitions
│   │   ├── artist.go            # Artist model
│   │   ├── date.go              # Concert dates model
│   │   ├── location.go          # Concert locations model
│   │   ├── page.go              # HTML View models (HomePageData, ArtistPageData)
│   │   └── relation.go          # Concert relation mapping model
│   ├── router/                  # HTTP Multiplexer (ServeMux)
│   │   └── routes.go            # Route registrations & static file server
│   └── services/                # Business logic & data stitching
│       ├── artist_service.go    # Data aggregation logic for artists
│       ├── search_service.go    # Data filter & search matching logic
│       └── services_test.go     # Business logic tests
├── static/                      # Static web assets
│   ├── css/
│   │   └── style.css            # Stylesheets
│   ├── images/                  # Images and graphics
│   └── js/
│       └── search.js            # Frontend interactivity
├── templates/                   # Go HTML templates
│   ├── 404.html                 # Custom Page Not Found view
│   ├── 500.html                 # Custom Internal Error view
│   ├── artist.html              # Artist detail template
│   ├── index.html               # Home catalog template
│   ├── layout.html              # Base layout wrapper
│   └── search.html              # Search results template
└── README.md                    # Project documentation