FROM golang:alpine AS deps

RUN apk add --no-cache git ca-certificates

RUN --mount=type=secret,id=github_token \
  GITHUB_TOKEN=$(cat /run/secrets/github_token) && \
  git config --global url."https://x-access-token:${GITHUB_TOKEN}@github.com".insteadOf "https://github.com"

WORKDIR /order

COPY go.mod go.sum ./

RUN go mod download

FROM golang:alpine AS build

WORKDIR /order

COPY --from=deps /go/pkg/mod /go/pkg/mod
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
  -ldflags="-w -s" \
  -o /order_service \
  ./cmd/order/main.go

FROM scratch AS final

COPY --from=build /order_service /order_service

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY --from=build /order/config/ config/

EXPOSE 6001

ENTRYPOINT ["/order_service"]

CMD ["--config","config/local.yaml"]
