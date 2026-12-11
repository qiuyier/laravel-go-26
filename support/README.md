# Support 工单系统 · 第 02 期

基于 Laravel Go 官方应用模板 `v0.3.0`。从首页点击「查看工单」可进入 `/tickets`，再点击「返回首页」回到首页。两条路由都由 Go 注册，页面由 Inertia 交给 React 渲染。

## 环境

- Go 1.27
- Laravel CLI。本期用 `0.4.0` 验证。
- Node.js `22.18+`（22 系列）、`24.11+`（24 系列）或 `26+`。具体范围见 `package.json`。
- Docker 或可用的本地 PostgreSQL。

## 运行示例

从仓库根目录进入项目，在本机另起一个开发数据库。

```sh
cd support
docker run --rm -d --name laravel-go-26-support-db \
  -p 127.0.0.1:15432:5432 \
  -e POSTGRES_DB=support -e POSTGRES_PASSWORD=support-dev \
  postgres:18-alpine
```

第一次运行时准备配置和前端依赖。`.env.example` 里的连接串对应上面的本地容器。使用现成 PostgreSQL 时，把 `.env` 中的 `DATABASE_URL` 换成自己的连接串。

```sh
cp .env.example .env
npm ci
laravel key:generate
laravel migrate
laravel dev
```

打开 [http://localhost:8000](http://localhost:8000)，依次点击「查看工单」和「返回首页」。直接刷新 `/tickets` 也能打开工单列表。全新数据库的工单列表显示「暂无工单」。

如果 8000 已被占用，在 `.env` 中设置空闲的 `SERVER_PORT`，并把 `APP_URL` 的端口改成同一个值，然后重启 `laravel dev`。数据库首次启动时若迁移连接失败，等 `docker exec laravel-go-26-support-db pg_isready -U postgres -d support` 返回 `accepting connections` 再重试。

## 验证与源码

```sh
laravel route:list
go test ./...
go vet ./...
npm run check
npm run build
```

- [Go 路由](routes/web.go) 和 [工单列表 Handler](handlers/tickets/tickets.go)
- [首页](resources/js/pages/Welcome.tsx) 和 [工单列表页](resources/js/pages/Tickets/Index.tsx)
- [页面功能测试](tests/feature/welcome_test.go)

本期应用保留了 [Laravel Go 模板的 MIT 许可](LICENSE.md)。
