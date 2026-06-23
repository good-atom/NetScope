FROM node:22-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json ./
RUN npm install
COPY frontend/ ./
RUN npm run build

FROM golang:1.25-alpine AS backend
WORKDIR /src
COPY go.mod ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/netscope ./cmd/netscope

FROM alpine:3.21
RUN apk add --no-cache iproute2 iputils
WORKDIR /app
COPY --from=backend /out/netscope /app/netscope
COPY --from=frontend /src/frontend/dist /app/web
ENV NETSCOPE_ADDR=:8080
ENV NETSCOPE_WEB_DIR=/app/web
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/netscope"]
