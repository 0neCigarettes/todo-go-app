FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /todo .

FROM alpine:3.20
WORKDIR /app
RUN adduser -D -u 1001 appuser
COPY --from=build /todo /app/todo
COPY templates /app/templates
USER appuser
EXPOSE 8080
CMD ["/app/todo"]
