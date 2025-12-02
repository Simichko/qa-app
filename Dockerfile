FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod .
RUN go mod download

COPY . .
RUN go build -o build/qa-app cmd/main.go

FROM alpine
COPY --from=builder /app/build/qa-app /qa-app
ENTRYPOINT ["./qa-app"]
