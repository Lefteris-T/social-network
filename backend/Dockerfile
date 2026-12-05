# Stage 1: build
FROM docker.io/library/golang:1.26-bookworm AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/social-network .

# Stage 2: run
FROM docker.io/library/debian:bookworm-slim AS runtime
ENV DATA_DIR=/data
RUN apt-get update \
    && apt-get install -y --no-install-recommends sqlite3 ca-certificates \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
RUN mkdir -p /data && chown -R 10001:10001 /app /data
COPY --from=build /out/social-network /app/social-network
EXPOSE 8080
USER 10001:10001
CMD ["/app/social-network"]