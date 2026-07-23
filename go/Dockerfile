# Dockerfile for the phone book service (P6b).
#
# Multi-stage build: pure-Go binary (D4: no CGo) on scratch.
# Build context is the go/ directory.
#
# Design decisions:
#   - D4:  CGO_ENABLED=0 — modernc.org/sqlite is pure-Go, no C dependency.
#   - D6:  no go:embed — static/ is COPY'd as a separate layer.
#   - D9:  no silent fallbacks — binary fails fast on missing DB/migration.
#   - D10: kept under 500 lines.
FROM golang:1.26 AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o phonebook .

FROM scratch
COPY --from=builder /build/phonebook /phonebook
COPY --from=builder /build/static /static
EXPOSE 8080
ENV PORT=8080
ENV DB_PATH=/data/phonebook.db
ENV STATIC_DIR=/static
ENTRYPOINT ["/phonebook"]
