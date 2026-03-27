FROM golang:1.24-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/wikiwiki ./main.go

FROM alpine:3.22
WORKDIR /app

RUN mkdir -p /storage

COPY --from=build /out/wikiwiki /app/wikiwiki

ENV ADDR=:8080
ENV DB_PATH=/storage/wiki.db

EXPOSE 8080

CMD ["/app/wikiwiki"]
