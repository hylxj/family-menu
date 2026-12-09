# 轻量部署指南

本项目已重构为 **Go 单二进制 + SQLite 单文件**，无 MySQL / JDK / Nginx 依赖，常驻内存仅 **~15–25 MB**，可在 1C512M 甚至更低配的云服务器上轻松运行。

## 方式一：单二进制 + systemd（最省资源，推荐）

### 1. 本机交叉编译 Linux 二进制

```bash
# 打包前端
cd frontend && npm ci && npm run build
rm -rf ../web/dist && cp -r dist ../web/dist

# 编译零依赖 Linux amd64 二进制
cd ..
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o family-menu-linux-amd64 .
```

### 2. 上传到服务器并启用 systemd

```bash
ssh root@<服务器IP> "mkdir -p /opt/family-menu/data"
scp family-menu-linux-amd64 root@<服务器IP>:/opt/family-menu/family-menu
scp deploy/family-menu.service root@<服务器IP>:/etc/systemd/system/family-menu.service

ssh root@<服务器IP> "
  chmod +x /opt/family-menu/family-menu
  systemctl daemon-reload
  systemctl enable --now family-menu
  systemctl status family-menu --no-pager
"
```

访问：`http://<服务器IP>:8080`（如需监听 80 端口，修改 `family-menu.service` 中的 `-addr :80` 即可）。

### 3. 数据备份

所有数据都在单个文件 `/opt/family-menu/data/family_menu.db` 中，备份只需拷贝该文件即可：

```bash
cp /opt/family-menu/data/family_menu.db /opt/family-menu/data/family_menu_$(date +%Y%m%d).db
```

## 方式二：超轻量 Docker 部署（单容器 ~20MB）

```bash
cd deploy
docker compose up -d --build
```
