# Fullstack App Template

个人使用的全栈开发模板。当前业务是 EasyGEO：首页提交要推广的产品链接，选择国内或全球市场和套餐，跳转支付宝付款。付款后管理端能看到订单，人工录入 AI 查看次数和引用次数。用户通过 `/effect/<编码>` 查看效果。

在线演示：<https://fullstack-app-template.linzhiqing.dev/>

管理端：<https://fullstack-app-template.linzhiqing.dev/admin/>（账号 `admin`，密码 `admin123`）

## 技术栈

- 公共前端：React + Vite + TypeScript + [BoldKit](https://boldkit.dev)
- 管理端：React + Vite + Ant Design + `@ant-design/pro-components`
- 后端：Go + Gin + GORM
- 部署：本机执行 `deploy.sh` 构建镜像并上传到服务器。1Panel 负责域名、HTTPS 证书和反向代理

开发时前后端分开运行，部署时用 `go:embed` 合成一个二进制和一个应用镜像。数据库使用 SQLite 文件。缓存和对象存储不预设。

## 项目结构

```text
web/                    # 公共前端，访问 /
admin/                  # 管理端，访问 /admin/
server/cmd/server/      # Go 程序入口
server/internal/config/ # 环境变量配置
server/internal/database/ # GORM 连接和迁移
server/internal/model/  # GORM 模型
server/internal/store/  # 查询
server/internal/httpapi/ # Gin 路由和静态资源
server/internal/middleware/
server/internal/response/
server/web/dist/        # 两套前端的构建产物
deploy/                 # Compose 和环境变量模板
```

## 本地开发

安装依赖（需要 pnpm 11）：

```bash
corepack enable
make install
```

启动 Go 服务：

```bash
cp deploy/.env.example deploy/.env
make server-dev
```

`make server-dev` 使用仓库里的 `data/app.db`，并把 `ENCRYPTION_KEY` 传给 Go 进程。

在另外两个终端启动前端：

```bash
make web-dev
make admin-dev
```

开发地址：

- 公共前端：`http://localhost:3000/`
- 管理端：`http://localhost:5173/admin/`
- Go 服务：`http://localhost:8000/`
- 健康检查：`http://localhost:8000/healthz`

两个 Vite 开发服务器都会将 `/api` 和 `/healthz` 通过同源代理转发到 `http://127.0.0.1:8000`，因此本地开发不需要给 Gin 添加 CORS 白名单，也不需要额外的前端 `.env` 文件。启动 Go 服务后，再分别运行 `make web-dev` 和 `make admin-dev` 即可。

## API 规范

当前提供：

```text
GET  /healthz
GET  /api/woodfish
POST /api/woodfish
GET  /api/geo/plans
POST /api/geo/campaigns
GET  /api/geo/campaigns/:code
GET  /api/geo/pay/return
POST /api/alipay/notify
GET  /api/admin/geo/campaigns
POST /api/admin/geo/campaigns/effect
POST /api/admin/login
GET  /api/admin/session
POST /api/admin/logout
```

`POST /api/geo/campaigns` 创建待付款订单并返回支付宝收银台地址。只有产品链接和套餐必填。`GET /api/geo/campaigns/:code` 是公开的效果页数据。支付宝异步通知 `POST /api/alipay/notify` 按支付宝协议返回纯文本 `success` 或 `fail`，这是统一 JSON 响应之外的唯一例外。同步回跳先验签，再跳到 `/effect/<编码>`。

套餐是一次性的月费：59.9、399、999，不会自动续费。支付宝要配置 `ALIPAY_APP_ID`、`ALIPAY_PRIVATE_KEY`、`ALIPAY_PUBLIC_KEY` 和 `APP_PUBLIC_URL`，四个都空着时可以打开页面，但付款会返回未配置。

`GET /api/woodfish` 仍是模板示例。管理端账号和密码写死为 `admin` / `admin123`，不能在页面里修改。

响应统一为：

```json
{
  "success": true,
  "message": "",
  "data": {
    "status": "ok"
  }
}
```

后续业务接口统一放在 `/api/*` 或 `/api/admin/*` 下，只允许使用 `GET` 和 `POST`。不得未经说明加入 `PATCH`、`PUT` 或 `DELETE`。业务接口必须通过后端的统一响应封装返回数据。

## 环境变量

唯一的环境变量模板是：

```text
deploy/.env.example
```

复制为本地或生产配置：

```bash
cp deploy/.env.example deploy/.env
```

`deploy/.env` 被 Git 忽略。应用容器读取这个文件：

```dotenv
SQLITE_PATH=/data/app.db
ENCRYPTION_KEY=replace-with-a-long-random-key
# APP_HOST_PORT=3000
# ALIPAY_APP_ID=
# ALIPAY_PRIVATE_KEY=
# ALIPAY_PUBLIC_KEY=
# APP_PUBLIC_URL=https://geo.beisi.tech
# ALIPAY_GATEWAY=https://openapi.alipay.com/gateway.do
```

`SQLITE_PATH` 在容器里固定为 `/data/app.db`。服务启动时用 GORM 打开这个文件并执行 `AutoMigrate`。本地 Go 监听 `8000`，镜像监听容器端口 `3000`，这两个监听端口不通过环境变量改变。`APP_HOST_PORT` 只决定映射到宿主机哪个回环端口。支付宝私钥填应用私钥，公钥填支付宝公钥，密钥使用一行 base64 或把 PEM 换行写成 `\n`。

## Docker Compose

`deploy/docker-compose.yml` 只启动应用。SQLite 文件放在命名卷 `/data`。端口只绑定宿主机回环地址，默认 `127.0.0.1:3000`。

```bash
cp deploy/.env.example deploy/.env
docker compose \
  --env-file deploy/.env \
  -f deploy/docker-compose.yml \
  up -d
```

本地构建镜像：

```bash
docker build --platform linux/amd64 -t easygeo:latest .
docker compose \
  --env-file deploy/.env \
  -f deploy/docker-compose.yml \
  up -d
```

打包镜像固定监听容器端口 `3000`。Compose 默认把这个端口映射到宿主机 `127.0.0.1:3000`，适合由 1Panel 反向代理。服务器上 `3000` 已被占用时，在 `.env` 里去掉 `APP_HOST_PORT` 的注释并改成空闲端口。

## 1Panel 部署

生产域名是 `geo.beisi.tech`。服务器目录：

```text
/opt/easygeo/deploy/
```

在本机执行：

```bash
./deploy.sh
```

脚本用 `~/.ssh/id_ed25519_beisi_cicd` 连接 `root@121.41.119.56`，在本机构建 `linux/amd64` 镜像，传到服务器后执行 `docker compose up -d`。服务器上还没有 `.env` 时会生成一份，其中支付宝密钥是占位值。之后再次部署不会覆盖 `.env`。

应用只监听 `127.0.0.1:3000`。在 1Panel 把 `geo.beisi.tech` 反代到这个地址，并配置 HTTPS。证书不放进镜像。

支付宝配置在服务器的 `/opt/easygeo/deploy/.env`。四个值和 `APP_PUBLIC_URL=https://geo.beisi.tech` 已经占位，换成真实的应用私钥和支付宝公钥后才会完成付款。

## 构建检查

```bash
make test
make build
docker build --platform linux/amd64 -t easygeo:latest .
```

## 部署

不再使用 GitHub Actions。构建在本机完成，由 `deploy.sh` 上传到 `121.41.119.56` 的 `/opt/easygeo/deploy/`。
