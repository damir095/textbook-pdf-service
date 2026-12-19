FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/documents ./cmd/documents && CGO_ENABLED=0 go build -o /bin/cleaning ./cmd/cleaning

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends poppler-utils && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /bin/documents /bin/cleaning /usr/local/bin/
COPY web ./web
CMD ["documents"]

