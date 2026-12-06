FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go .
RUN CGO_ENABLED=0 go build -trimpath -o /out/medica-api .

FROM alpine:3.23
COPY --from=build /out/medica-api /usr/local/bin/medica-api
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/medica-api"]
