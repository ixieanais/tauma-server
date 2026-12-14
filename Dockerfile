FROM golang:1.27.5-alpine3.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

FROM scratch

COPY --from=builder /app/server /server

EXPOSE 8924

ENTRYPOINT ["/server"]
