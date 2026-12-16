FROM golang:1.26-alpine AS go-tools
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

FROM go-tools AS build-migrate
COPY tools/migrate/*.go ./tools/migrate/
COPY tools/migrate/internal/ ./tools/migrate/internal/
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-migrate ./tools/migrate

FROM alpine:3.23 AS migrate
COPY --from=build-migrate /out/medica-migrate /usr/local/bin/medica-migrate
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/medica-migrate"]

FROM go-tools AS build-data
COPY tests/data/*.go ./tests/data/
COPY tests/data/sql/ ./tests/data/sql/
COPY internal/validation/ ./internal/validation/
RUN CGO_ENABLED=0 go test -c -trimpath -o /out/medica-data.test ./tests/data

FROM alpine:3.23 AS data
COPY --from=build-data /out/medica-data.test /usr/local/bin/medica-data.test
ENTRYPOINT ["/usr/local/bin/medica-data.test", "-test.v", "-test.run=^TestDataCommand$"]

FROM go-tools AS build-benchmark
COPY tools/benchmark/*.go ./tools/benchmark/
COPY tools/benchmark/internal/ ./tools/benchmark/internal/
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-benchmark ./tools/benchmark

FROM alpine:3.23 AS benchmark
COPY --from=build-benchmark /out/medica-benchmark /usr/local/bin/medica-benchmark
ENTRYPOINT ["/usr/local/bin/medica-benchmark"]

FROM go-tools AS build-history
COPY tools/history/*.go ./tools/history/
COPY tools/history/internal/ ./tools/history/internal/
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-history ./tools/history

FROM alpine:3.23 AS history
COPY --from=build-history /out/medica-history /usr/local/bin/medica-history
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/medica-history"]
