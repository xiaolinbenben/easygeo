# 项目开发规范

## 架构边界

- `web/` 是公共前端，构建后访问 `/`。
- `admin/` 是管理端，构建后访问 `/admin/`。
- `server/cmd/server/` 是 Go 入口。
- Gin 路由放在 `server/internal/httpapi/`。
- 中间件放在 `server/internal/middleware/`。
- 统一响应放在 `server/internal/response/`。
- GORM 连接和迁移放在 `server/internal/database/`。
- GORM 模型放在 `server/internal/model/`。
- 查询放在 `server/internal/store/`。
- 前端包管理统一使用 pnpm 11.9.0，不使用 npm、yarn 或其他包管理器。

## API 规范

- 业务 API 使用 `/api/*` 或 `/api/admin/*`。
- 只允许 `GET` 和 `POST`。
- 不得未经明确设计加入 `PATCH`、`PUT`、`DELETE`。
- 所有 API 返回 `success`、`message`、`data` 三个字段。
- Handler 不直接拼接 JSON，统一使用 response 包。
- `server/internal/httpapi/woodfish.go` 是 GORM 业务接口的实现。新接口按模型、store、路由这三层添加，不在 Handler 里写查询。
- 参观管理端的账号密码写死为 `admin` / `admin123`。没有修改密码的接口。

## 数据访问

- 持久化只使用 GORM，数据库固定为 SQLite。驱动固定为纯 Go 的 `github.com/glebarez/sqlite`，这样可以继续 `CGO_ENABLED=0`。不使用 PostgreSQL，也不引入其他 ORM。
- 数据库文件路径只来自 `SQLITE_PATH`，必须是绝对路径。容器里固定为 `/data/app.db`，由 Compose 卷挂到 `/data`。本机 `make server-dev` 使用仓库里的 `data/app.db`。测试各自使用临时文件。
- SQLite 使用 WAL，连接池只有 1 个连接。
- 构建继续使用 `CGO_ENABLED=0`。
- 模型使用 GORM 默认表名。主键用自增 `uint`。包含 `CreatedAt` 和 `UpdatedAt`。只有业务需要软删除时才加 `gorm.DeletedAt`。
- 新增模型后，只在 `database.Migrate` 里注册并执行 `AutoMigrate`。不在请求路径里迁移。
- `AutoMigrate` 只建表和加列。删列、改列类型、改约束要单独写迁移。
- 查询使用 `WithContext`。列表在 store 里写明排序和上限，上限不交给客户端随意放大。
- 请求体使用独立结构体，再显式赋给模型。不要把 JSON 直接绑定到 GORM 模型。
- 字符串长度按字符数在 Handler 校验，并与模型 `size` 保持一致。
- 不要把 `0` 值主键传给 `First`。GORM 会忽略零值条件。
- 未找到记录用 `errors.Is(err, gorm.ErrRecordNotFound)` 转成统一响应。数据库错误只写日志，不返回给客户端。
- 日志里不打印数据库连接串和密码。
- 同一次请求里的多条写入放在 `Transaction` 里。更新用 `Updates` 并指定字段，不用 `Save` 回写整行。
- 需要把用户输入放进 SQL 时使用占位参数，不拼接 SQL。

## 配置与部署

- 开发时前后端分开运行。部署时前端构建产物由 `go:embed` 打进同一个 Go 二进制，再封装成一个应用镜像。
- 唯一环境变量模板是 `deploy/.env.example`。
- `deploy/.env` 只用于本地或生产环境，禁止提交。
- `.env.example` 必须填写 `SQLITE_PATH` 和 `ENCRYPTION_KEY`。容器路径固定为 `/data/app.db`。不提供 `DATABASE_URL`。
- `APP_HOST_PORT` 在 `.env.example` 里默认注释。它只改变宿主机回环地址上的端口映射，不改变容器内部端口。未设置时 Compose 使用应用 `3000`。
- 应用容器通过 `env_file` 读取 `deploy/.env`。
- 本地 `make server-dev` 读 `deploy/.env` 里的 `ENCRYPTION_KEY` 和支付宝变量，并自行传入仓库下的 `data/app.db`。`make test` 不需要数据库环境变量。
- 本地 Go 服务固定监听 `8000`，打包镜像固定监听容器端口 `3000`。这两个监听端口不通过环境变量覆盖。
- Vite 本地开发必须通过 `server.proxy` 将 `/api` 和 `/healthz` 转发到 `http://127.0.0.1:8000`；不要用 CORS 配置替代开发代理。
- HTTPS 证书由 1Panel 管理，不放入仓库或应用镜像。
- 只使用 `deploy/docker-compose.yml`。它只编排应用。SQLite 文件放在命名卷里。宿主机端口只绑定 `127.0.0.1`。
- 服务器目录是 `/opt/easygeo/deploy/`。`.env` 只放在这台服务器上，不提交。`deploy.sh` 在本机构建 `linux/amd64` 镜像，上传 `docker-compose.yml` 和镜像。服务器上已有 `.env` 时不覆盖。
- 生产服务器是 `121.41.119.56`，用本机私钥 `~/.ssh/id_ed25519_beisi_cicd` 以 `root` 登录。应用只监听宿主机 `127.0.0.1:3000`，由 1Panel 反代到 `https://geo.beisi.tech`。
- 应用镜像里不包含数据库文件。SQLite 数据在卷里。缓存和对象存储不预设。
- 1Panel 只负责域名、HTTPS 和反向代理。反向代理目标是 `127.0.0.1` 加上应用的宿主机端口，默认 `3000`。

## 质量检查

提交前至少运行：

```bash
make test
make build
docker build -t fullstack-app-template:local .
```

前端依赖变更必须提交对应的 `pnpm-lock.yaml`。不要提交 `node_modules`、`package-lock.json`、构建产物、本地 `.env` 或运行数据。
