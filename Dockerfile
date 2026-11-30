FROM golang:1.27.4-alpine AS base
WORKDIR /app
ENV GOTOOLCHAIN=local CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM base AS test
CMD ["go", "test", "-count=1", "-v", "./..."]

FROM base AS build
RUN GOMAXPROCS=2 GOMEMLIMIT=256MiB go build -p 1 -trimpath -ldflags="-s -w" -o /out/pollfy ./cmd/api

FROM alpine:3.23 AS runtime
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 pollfy
USER pollfy
COPY --from=build /out/pollfy /usr/local/bin/pollfy
EXPOSE 8080
ENTRYPOINT ["pollfy"]
