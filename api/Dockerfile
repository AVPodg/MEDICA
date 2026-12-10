FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go .
COPY internal/ ./internal/
COPY cmd/migrate/ ./cmd/migrate/
COPY cmd/data/ ./cmd/data/
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-api .
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-migrate ./cmd/migrate
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-data ./cmd/data

FROM alpine:3.23 AS migrate
COPY --from=build /out/medica-migrate /usr/local/bin/medica-migrate
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/medica-migrate"]

FROM alpine:3.23 AS data
COPY --from=build /out/medica-data /usr/local/bin/medica-data
ENTRYPOINT ["/usr/local/bin/medica-data"]

FROM alpine:3.23 AS api
COPY --from=build /out/medica-api /usr/local/bin/medica-api
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/medica-api"]
