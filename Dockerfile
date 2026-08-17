FROM golang:1.24 AS rule-builder
WORKDIR /quality
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /quality-server ./cmd/server
FROM gcr.io/distroless/base-debian12:nonroot
COPY --from=rule-builder /quality-server /quality-server
EXPOSE 8080
ENTRYPOINT ["/quality-server"]
