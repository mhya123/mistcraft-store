# MistCraft

MistCraft 是一个面向数字商品的全栈电商平台，包含 Go 后端、用户 storefront 和管理后台。项目采用模块化单体架构，支持 SQLite 与 PostgreSQL，并可将两个 Vue 单页应用嵌入同一个生产二进制文件。

## 功能概览

- 数字商品、分类、卡密和库存管理
- 用户注册、登录、订单、钱包与售后流程
- 独立的用户端与管理端 JWT 认证域
- Casbin RBAC 权限控制与 TOTP 双因素认证
- Redis/asynq 异步任务（可选）
- SQLite 或 PostgreSQL 数据存储
- SMTP 邮件通知与多语言 API 响应
- 可配置的管理后台路径
- 支持源码运行、Docker 和单二进制部署

## 技术栈

| 层级 | 技术 |
| --- | --- |
| 后端 | Go 1.26、Gin、GORM |
| 数据库 | SQLite、PostgreSQL |
| 认证与授权 | JWT、Casbin、TOTP 2FA |
| 异步任务 | Redis、asynq（可选） |
| 用户端 | Vue 3、Vite、TypeScript、Tailwind CSS v4 |
| 管理端 | Vue 3、Vite、TypeScript、shadcn-vue、reka-ui |
| 包管理 | pnpm 10.34.3 |

## 目录结构

```text
.
├── cmd/server/                 # 服务入口与 admin 运维子命令
├── internal/
│   ├── app/                    # 应用装配、HTTP 服务和后台任务
│   ├── bootstrap/              # 各业务模块的依赖注入
│   ├── modules/                # 按领域拆分的业务模块
│   ├── workflows/              # 跨模块业务流程
│   ├── platform/               # 数据库、HTTP 等基础设施
│   ├── shared/                 # 与业务无关的共享基础类型
│   ├── authz/                  # Casbin 模型与内置角色
│   ├── web/                    # SPA 挂载与 embed 资源
│   └── architecture/           # 架构约束测试
├── frontend/
│   ├── user/                   # 用户 storefront，开发端口 5173
│   └── admin/                  # 管理后台，开发端口 5174
├── config.yml.example          # 配置示例
├── Dockerfile                  # 全栈镜像构建文件
└── .goreleaser.yaml            # 发布构建配置
```

首次启动后会创建 `db/`、`uploads/` 和 `logs/` 运行时目录。请勿将这些目录或包含密钥的 `config.yml` 提交到仓库。

## 架构约束

每个业务领域位于 `internal/modules/<name>/`，按以下层次组织：

| 层 | 职责 |
| --- | --- |
| `domain/` | 实体、值对象和业务不变量 |
| `application/` | 用例与端口接口 |
| `infrastructure/` | GORM 存储、外部网关和队列适配器 |
| `transport/` | HTTP handler 与响应组装 |
| `contract/` | 模块对外公开的接口 |

模块之间只能通过 `contract/` 交互。`internal/architecture/` 会解析整个代码树的 import，并在架构边界被破坏时让测试失败。

后台的 `/api/v1/admin/...` 路由全部经过 Casbin。新增、删除或重命名后台路由时，要同步检查 `internal/authz/bootstrap.go` 中的内置角色种子，并运行 RBAC 覆盖测试。

### SQLite 事务约束

SQLite 写连接使用单连接池。事务闭包中的所有查询和写入必须使用事务句柄，或使用绑定到该句柄的 store；不要在事务中访问全局数据库连接，也不要在事务内调用外部 HTTP 服务。事务需要的设置应在开启事务前读取。

## 配置

复制示例配置并按环境修改：

```bash
cp config.yml.example config.yml
```

至少应设置安全的 JWT 密钥，并确认 `web.admin_path`。配置文件包含数据库、Redis、SMTP、上传目录和外部服务等选项；生产环境不要使用示例密钥。

## 本地开发

后端和两个前端分别运行，以获得热更新：

```bash
SERVER_PORT=9091 go run ./cmd/server
```

```bash
cd frontend/user
pnpm install
pnpm run dev
```

```bash
cd frontend/admin
pnpm install
pnpm run dev
```

用户端默认运行在 `http://localhost:5173`，管理端默认运行在 `http://localhost:5174`。两个开发服务器会把 `/api`、`/uploads`、`/sitemap.xml` 和 `/robots.txt` 代理到后端 `http://localhost:9091`。

包管理器统一使用 Corepack 提供的 pnpm 10.34.3。不要使用 `pnpm --dir`，请先进入对应前端目录再执行命令。

## 运行模式

```bash
./mistcraft                   # HTTP 服务和后台 worker
./mistcraft -mode api         # 仅 HTTP 服务
./mistcraft -mode worker      # 仅后台 worker
```

同一个二进制还提供管理运维命令：

```bash
./mistcraft admin list-admins
./mistcraft admin reset-password
./mistcraft admin reset-2fa
```

## 前端与构建标签

| 标签 | 作用 |
| --- | --- |
| 无 | 仅构建 API，默认本地开发模式 |
| `fullstack` | 使用 `go:embed` 嵌入 `internal/web/dist/admin` 与 `internal/web/dist/user` |
| `release` | 启用生产环境的外部 URL 构建行为 |

管理端路径由 `web.admin_path` 在运行时决定。原生 `<a href>` 和 `window.location` 跳转必须使用 `src/utils/adminBase.ts` 的 `adminUrl()`；`router-link` 和 `router.push()` 不要重复添加管理端前缀。

用户端模板位于 `frontend/user/src/templates/<name>/`，没有专用页面时回落到 `src/views/`。模板选择由 `storefront_template` 站点设置控制。

构建全栈二进制：

```bash
goreleaser build --snapshot --single-target --clean
```

手动构建：

```bash
cd frontend/admin
pnpm run build:fullstack

cd ../user
pnpm run build

cd ../..
rm -rf internal/web/dist
mkdir -p internal/web/dist
cp -r frontend/admin/dist internal/web/dist/admin
cp -r frontend/user/dist internal/web/dist/user
go build -tags release,fullstack -o mistcraft ./cmd/server
```

管理端必须使用 `build:fullstack`，普通 `build` 会把资源固定到 `/`，在自定义 `web.admin_path` 下无法正常工作。

## 部署

### 官方安装脚本

Ubuntu 22.04+ 或 Debian 12+ 可以使用官方交互式安装脚本：

```bash
curl -fsSL https://raw.githubusercontent.com/mhya123/mistcraft-store/main/scripts/dujiao-next-manager.sh \
  -o /tmp/dujiao-next-manager.sh
sudo bash /tmp/dujiao-next-manager.sh install
```

脚本会配置 systemd、独立 Redis、Nginx、SQLite 和 Let's Encrypt。常用管理命令：

```bash
sudo dujiao-next-manager status
sudo dujiao-next-manager logs app
sudo dujiao-next-manager restart
sudo dujiao-next-manager configure-domain
sudo dujiao-next-manager configure-admin-path
sudo dujiao-next-manager renew-cert
sudo dujiao-next-manager admin-reset-password
sudo dujiao-next-manager admin-reset-2fa
sudo dujiao-next-manager uninstall
```

### 二进制或 Docker

从 [Releases](https://github.com/mhya123/mistcraft-store/releases) 下载发布包：

```bash
tar -xzf MistCraft_*.tar.gz
cp config.yml.example config.yml
./mistcraft
```

Docker 运行示例：

```bash
docker run -d -p 8080:8080 \
  -v "$PWD/config.yml:/app/config.yml:ro" \
  dujiaonext/dujiao-next:latest
```

完整的手动部署说明见 [官方文档](https://dujiao-next.com/deploy/manual)。

## 测试与检查

后端：

```bash
gofmt -l $(git ls-files '*.go')
go vet ./...
go test ./...
```

前端：

```bash
cd frontend/user
pnpm run test
pnpm run build

cd ../admin
pnpm run test
pnpm run build
```

健康检查接口为 `GET /health`。`/api`、`/uploads` 和 `/health` 是保留前缀，未匹配的请求会返回 404，不会回退到 SPA 首页。

## 多语言

用户端文案位于 `frontend/user/src/i18n/locales/`，管理端文案位于 `frontend/admin/src/i18n/index.ts`。API 返回给用户的文案统一使用 `internal/i18n/messages.go` 中的消息 key，并同步维护 `zh-CN`、`zh-TW` 和 `en-US`。

## 许可证与文档

- 在线文档：[dujiao-next.com](https://dujiao-next.com)
- 手动部署：[dujiao-next.com/deploy/manual](https://dujiao-next.com/deploy/manual)
