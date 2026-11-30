FROM node:22-alpine AS web-builder

WORKDIR /web
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY apps/web/ ./
RUN npm run build

FROM golang:1.26-alpine AS go-builder

ARG VERSION=2.0.0
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=web-builder /web/dist ./apps/web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X main.Version=${VERSION}" \
    -o /out/kioskd ./cmd/kioskd

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=go-builder /out/kioskd /usr/local/bin/kioskd
EXPOSE 58671
ENTRYPOINT ["/usr/local/bin/kioskd"]
