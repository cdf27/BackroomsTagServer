FROM golang:1 AS build
WORKDIR /s
COPY . .
RUN CGO_ENABLED=0 go build -o /app/game .
FROM debian:stable-slim
COPY --from=build /app/game /app/game
CMD ["/app/game"]
