FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY internal/ ./internal/
COPY cmd/api/ ./cmd/api/
COPY cmd/migrate/ ./cmd/migrate/
COPY cmd/data/ ./cmd/data/
COPY cmd/benchmark/ ./cmd/benchmark/
COPY cmd/history/ ./cmd/history/
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-api ./cmd/api
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-migrate ./cmd/migrate
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-data ./cmd/data
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-benchmark ./cmd/benchmark
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-history ./cmd/history

FROM alpine:3.23 AS migrate
COPY --from=build /out/medica-migrate /usr/local/bin/medica-migrate
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/medica-migrate"]

FROM alpine:3.23 AS data
COPY --from=build /out/medica-data /usr/local/bin/medica-data
ENTRYPOINT ["/usr/local/bin/medica-data"]

FROM alpine:3.23 AS benchmark
COPY --from=build /out/medica-benchmark /usr/local/bin/medica-benchmark
ENTRYPOINT ["/usr/local/bin/medica-benchmark"]

FROM alpine:3.23 AS history
COPY --from=build /out/medica-history /usr/local/bin/medica-history
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/medica-history"]

FROM alpine:3.23 AS api
COPY --from=build /out/medica-api /usr/local/bin/medica-api
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/medica-api"]
