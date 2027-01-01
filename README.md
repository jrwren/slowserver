# slowserver

Slowserver is a simple web app with an intentionally slow responding endpoint
and a websocket echo and websocket pinger endpoint.

This can be useful for testing HTTP clients and proxies.

Also included is wsocat, a command line websocket client.

## Running

Use go install to install slowserver and wsocat.

```sh
go install github.com/jrwren/slowserver/...
```

In one shell run the server:

```sh
slowserver
```

Then run wsocat to connect to it:

```sh
wsocat ws://localhost:8080/ws-pinger
```

Use `-H` before the URL to add a custom HTTP header to the WebSocket
handshake. Repeat the flag for additional headers. This works with both
the default client and `-useXNWS`.

```sh
wsocat -H 'X-Example: demo' -H 'X-Request-ID: 123' ws://localhost:8080/ws-pinger
```

## HTTP metrics

Scrape `/metrics` for Prometheus metrics. The `handler` label is the registered
route, so unmatched paths are grouped under `/`.

| Metric | Measures |
| --- | --- |
| `slowserver_http_requests_in_flight` | Requests still being handled, including open WebSockets |
| `slowserver_http_requests_total` | Requests that returned normally, grouped by method |
| `slowserver_http_request_duration_seconds` | Time spent in the handler, including delays |
| `slowserver_http_response_size_bytes` | HTTP body bytes written after compression, excluding WebSocket frames |

The counter and histograms update when the handler returns. The deliberate
panic at `/slam` only affects the in-flight gauge. A scrape counts itself as
an in-flight request to `/metrics`.

## Embedding the word list

By default, `/slow` and `/slam/body` read `/usr/share/dict/words` at runtime.
To run without a system dictionary, place a nonempty word list named `words`
in the repository root and build with the `embedwords` tag. For example:

```sh
cp /usr/share/dict/words ./words
go build -tags embedwords .
```

The binary includes the contents of `words`. Rebuild it to change the list.

## Running via Docker

```sh
docker pull ghcr.io/jrwren/slowserver:latest
docker run --name slowserver ghcr.io/jrwren/slowserver:latest
```

![Docker Build & Push](https://github.com/jrwren/slowserver/actions/workflows/docker-image.yml/badge.svg)

## Docker Image

The latest image is published to GitHub Container Registry:

`ghcr.io/jrwren/slowserver:latest`

[View on GHCR](https://github.com/jrwren/slowserver/pkgs/container/slowserver)
