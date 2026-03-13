# Groupie Trackers

Groupie Trackers is a web application that consumes a given API and displays information about bands and artists. The project focuses on visualizing data and implementing client-server interactions.

## Project Overview

The API has four parts:

1. **Artists** – Information about bands/artists including names, images, year of formation, first album date, and members.
2. **Locations** – Last and/or upcoming concert locations.
3. **Dates** – Last and/or upcoming concert dates.
4. **Relation** – Links artists, dates, and locations together.

The goal is to build a user-friendly website displaying this information with visualizations such as blocks, cards, tables, lists, pages, or graphics.

## Features

- Display artist and concert information in a user-friendly way.
- Implement client-server events where actions triggered by the client request data from the server.
- Handle errors to ensure the site and server never crash.

## Backend

- Written in **Go** using only standard packages.
- Handles JSON data manipulation and storage.
- Provides HTTP server endpoints for the frontend.
- Recommended: includes unit tests.

## Frontend

- HTML-based pages.
- Displays data with visualizations and responds to events from the client.

## Requirements

- The server and site must never crash.
- All pages must work correctly and handle errors.
- Code must follow Go best practices.

## Learning Outcomes

- Data manipulation and storage.
- Working with JSON files and format.
- HTML development.
- Creating and displaying events/actions.
- Client-server communication.

## Usage

### Run with Go

1. Run the Go server:

   ```
   go run ./backend
   ```

2. Open the site in a browser at:

   ```
   http://localhost:3000
   ```

3. Interact with the site to view artist and concert information.

### Build and Run with Docker

1. Build the Docker image:

   ```
   docker build -t groupie-tracker .
   ```

2. Run the Docker container :

   ```
   docker run --rm -p 3000:3000 groupie-tracker
   ```

3. Open your browser at:

   ```
   http://localhost:3000
   ```

## Contributors

1. Kipkosgei Silas (ksilas)
2. Alphonce Oyunga (aloduor)
3. Clinton Otieno (cclinton)
