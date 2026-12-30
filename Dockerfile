FROM golang:1 AS build
WORKDIR /s
COPY . .
RUN CGO_ENABLED=0 go build -o /srv .
FROM debian:stable-slim
COPY --from=build /srv /srv
CMD ["/srv"]
