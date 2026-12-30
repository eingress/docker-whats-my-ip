# Docker What's My IP

A simple IP echo service designed to run behind a Cloudflare proxy. It reads the client's real IP from the `Cf-Connecting-Ip` header and returns it as plain text.

If the header is absent (e.g. direct access not via Cloudflare) or is not a valid IP address, the service returns `400 Bad Request`. Only `GET` and `HEAD` are supported; other methods return `405 Method Not Allowed`.

## Usage

```sh
docker run -d -p 0.0.0.0:10101:10101 ghcr.io/eingress/whats-my-ip
```

Cloudflare normally sets the header; to test locally, set it yourself:

```sh
curl -H 'Cf-Connecting-Ip: 203.0.113.42' http://0.0.0.0:10101
# 203.0.113.42
```

## Security

The service trusts the `Cf-Connecting-Ip` header, so anyone who can reach it directly can forge the result. If you rely on the response, make sure the origin is only reachable through Cloudflare, e.g. with firewall rules for [Cloudflare's IP ranges](https://www.cloudflare.com/ips/), Cloudflare Tunnel, or Authenticated Origin Pulls.

The container runs as a non-root user (`65534`).

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `10101` | Port the service listens on (1–65535). As the container is non-root, ports below 1024 may not work on every runtime |

## Health check

The image includes a `/health` endpoint that returns `200 OK`, and a built-in `HEALTHCHECK` so container orchestrators can monitor service health.

```sh
curl http://0.0.0.0:10101/health
```

## Traefik

See [traefik/README.md](traefik/README.md) for an example deployment behind Traefik with automatic TLS.
