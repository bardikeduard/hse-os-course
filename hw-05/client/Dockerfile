FROM golang:1.25-alpine AS builder

WORKDIR /build
COPY . .
RUN go mod tidy -v
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o /build/client ./main.go

FROM scratch

COPY --from=builder --chmod=0755 /build/client /usr/bin/client

CMD ["/usr/bin/client"]
