# Single image: Go API + built web app (same origin → no CORS, websockets just work).
# Firebase web config is read from web/.env.production (it is public, not a secret).

FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS api
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /api /api
COPY --from=web /web/dist /web
ENV STATIC_DIR=/web
EXPOSE 8080
ENTRYPOINT ["/api"]
