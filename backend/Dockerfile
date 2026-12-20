# Stage 1: build the binary (big image, has the Go compiler)
FROM golang:1.27-alpine AS build
WORKDIR /src

# copy go.mod first: dependencies are downloaded again only when they change
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /ws-server .

# Stage 2: run it (small image, only the binary)
FROM alpine:3.22
COPY --from=build /ws-server /ws-server
USER nobody
EXPOSE 8080
CMD ["/ws-server"]
