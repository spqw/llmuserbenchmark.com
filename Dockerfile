FROM golang:1.25-alpine AS builder
WORKDIR /app

RUN apk add --no-cache build-base

COPY go.mod go.sum ./
RUN go mod download

COPY api ./api
RUN CGO_ENABLED=1 go build -o /out/server ./api/main.go

FROM nginx:1.29-alpine

RUN apk add --no-cache ca-certificates

COPY --from=builder /out/server /usr/local/bin/server
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY website/ /usr/share/nginx/html/
COPY start.sh /start.sh

RUN chmod +x /start.sh && mkdir -p /data

ENV API_PORT=3001
ENV DB_PATH=/data/bench.db

EXPOSE 80
CMD ["/start.sh"]
