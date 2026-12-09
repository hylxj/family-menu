# 多阶段构建超轻量镜像（最终镜像约 20MB，运行内存 ~15-25MB）
FROM node:22-alpine AS web-builder
WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.26-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal/ ./internal/
COPY web/embed.go ./web/embed.go
COPY --from=web-builder /src/frontend/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /family-menu .

FROM alpine:3.21
RUN apk add --no-cache tzdata ca-certificates
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY --from=go-builder /family-menu /app/family-menu
EXPOSE 8080
VOLUME ["/app/data"]
ENTRYPOINT ["/app/family-menu", "-addr", ":8080", "-db", "/app/data/family_menu.db"]
