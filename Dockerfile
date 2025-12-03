FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod .
RUN go mod download

COPY . .
RUN go build -o build/qa-app cmd/main.go

FROM alpine
COPY --from=builder /app/build/qa-app /qa-app
COPY --from=builder /app/migrations/ /migrations/
ENTRYPOINT ["./qa-app"]
