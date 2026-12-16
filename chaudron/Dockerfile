# ---------- сборка ----------
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o chaudron .

# ---------- запуск ----------
FROM alpine
COPY --from=build /src/chaudron /chaudron
USER nobody
EXPOSE 8080
CMD ["/chaudron"]