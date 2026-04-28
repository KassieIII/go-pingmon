# build stage
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/pingmon ./cmd/pingmon

# runtime stage
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/pingmon /pingmon
EXPOSE 8080
ENTRYPOINT ["/pingmon"]
