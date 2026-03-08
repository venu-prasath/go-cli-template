FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev

RUN CGO_ENABLED=0 go build \
    -ldflags "-s -w -X github.com/yourusername/projectname/internal/version.Version=${VERSION}" \
    -o /app/projectname .

FROM alpine:3.20

RUN apk --no-cache add ca-certificates

COPY --from=builder /app/projectname /usr/local/bin/projectname

ENTRYPOINT ["projectname"]
