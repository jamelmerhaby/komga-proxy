# komga-proxy

A lightweight sidecar proxy for [Komga](https://komga.org) that enforces alphabetical sorting on the OPDS library feed.

## The Problem
By default, Komga serves its OPDS library list (the top-level navigation) based on the internal database ID or the date the library was created. For users with many libraries (e.g., "One Library per Character"), this makes navigation in mobile apps like **Panels** or **Chunky** difficult, as there is no way to re-sort them alphabetically within the app.

## The Solution
`komga-proxy` sits between your OPDS reader and your Komga server. It intercepts the XML response for the library list, re-orders the entries alphabetically using "Smart Sort" logic, and serves the modified feed to your device.

**Smart Sort Logic:**
- Ignores leading articles (`The`, `A`, `An`).
- Strips non-alphanumeric characters during comparison.
- Case-insensitive.
- *Example:* "The Avengers" will correctly sort under **A**, and "Spider-Man" will follow "S.H.I.E.L.D."

---

## Deployment

### 1. Requirements
- A running Komga instance.
- Both containers should share the same Docker network.

### 2. Docker Compose
Add this to your existing `docker-compose.yaml` (or create a new one):

```yaml
services:
  komga-proxy:
    image: ghcr.io/${GITHUB_USERNAME}/komga-proxy:latest
    container_name: komga-proxy
    restart: unless-stopped
    ports:
      - "9090:9090"
    environment:
      - KOMGA_URL=http://komga:8080 # The internal URL of your Komga container
    networks:
      - komga_network

networks:
  komga_network:
    external: true
```

### 3. Usage in Panels / OPDS Readers
Update your OPDS server URL in your reading app:
- **Old:** `http://your-server-ip:8080/opds/v1.2`
- **New:** `http://your-server-ip:9090/opds/v1.2`

*Note: All authentication (Basic Auth) and file streaming are passed through transparently. Your credentials remain secure.*

---

## Development

### Built with:
- **Go 1.22**
- **etree** (XML manipulation)

### Local Build:
```bash
go mod download
go build -o komga-proxy main.go
KOMGA_URL=http://localhost:8080 ./komga-proxy
```

## License
MIT
