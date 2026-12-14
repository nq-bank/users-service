FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/users-service ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/users-service /users-service
EXPOSE 50051
USER nonroot:nonroot
ENTRYPOINT ["/users-service"]
