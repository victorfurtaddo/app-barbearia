FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN go build -o /bin/api ./cmd/api
RUN go build -o /bin/migrate ./cmd/migrate

FROM alpine:3.20
WORKDIR /app
COPY --from=build /bin/api /bin/api
COPY --from=build /bin/migrate /bin/migrate
COPY db/migrations ./db/migrations
EXPOSE 8080
CMD ["/bin/api"]
