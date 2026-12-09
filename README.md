# 家庭饭桌决策系统（Lite）

> 四川人专属，告别每天纠结"晚饭吃什么" —— 单二进制 + SQLite 极致轻量版，常驻内存仅 **~15–25 MB**。

## 功能特性

- 🍲 **智能菜单生成**：基于家庭成员辣度上限、过敏食材与历史记录，自动生成 7 天不重样的晚餐菜单
- 🛒 **购物清单聚合**：自动汇总 7 天食材，按蔬菜/肉类/水产/主食/调料分组
- 👨‍👩‍👧 **家庭成员管理**：支持辣度上限（0–3）、过敏原、启用状态切换
- 📖 **菜谱库管理**：内置 **55 道经典川菜 + 完整食材**，首次启动自动初始化，支持自定义增删改
- 📜 **吃饭历史**：记录每日晚餐并用于后续去重

## 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | Vue 3 + Vite + Element Plus + Pinia（打包后通过 `go:embed` 内嵌到后端） |
| 后端 | Go 标准库 `net/http`（零 Web 框架依赖） |
| 数据库 | SQLite（纯 Go `modernc.org/sqlite`，零 CGO 依赖，单文件存储） |
| 部署 | 单可执行文件 + `systemd`（或单个 ~20MB Docker 容器） |

## 快速开始

### 本地运行

```bash
# 1. 构建前端并拷贝到 web/dist
cd frontend && npm install && npm run build
cp -r dist ../web/dist

# 2. 启动服务（首次运行自动在 ./data/family_menu.db 初始化数据）
cd ..
go run . -addr :8080 -db ./data/family_menu.db
```

访问：`http://localhost:8080`
健康检查：`http://localhost:8080/api/health`

### 交叉编译 Linux 单二进制

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o family-menu-linux-amd64 .
```

将单个 `family-menu-linux-amd64` 传到服务器即可运行，无需安装 MySQL、JDK、Node.js 或 Nginx。详见 [docs/DEPLOY.md](docs/DEPLOY.md)。

## 目录结构

```text
family-menu/
├── main.go                 # 服务入口（HTTP + 内嵌前端）
├── internal/
│   ├── db/                 # SQLite 初始化与内置 seed.sql
│   ├── model/              # 数据结构与 JSON 模型
│   ├── service/            # 菜谱 / 成员 / 用餐记录 / 菜单生成算法
│   └── handler/            # /api/* 路由处理
├── web/                    # 前端静态资源内嵌目录
├── frontend/               # Vue 3 前端源码
├── deploy/                 # systemd 服务与轻量 Docker 配置
└── db/family_menu.sql      # 原始 MySQL 备份参考
```
