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

打开 [http://localhost:8002](http://localhost:8002)，依次点击「查看工单」和「返回首页」。点击后应看到地址栏变为 `/tickets`、页面显示「工单列表」和「暂无工单」。直接刷新列表页也能打开。

本仓库用 8002，方便和 `laravel new support --go` 生成的默认 8000 实例同时运行。已有 `.env` 时，设置 `SERVER_PORT=8002` 和 `APP_URL=http://localhost:8002` 后重启 `laravel dev`。如果 8002 也被占用，可以把两项改成同一个空闲端口。

数据库首次启动时若迁移连接失败，等 `docker exec laravel-go-26-support-db pg_isready -U postgres -d support` 返回 `accepting connections` 再重试。

## 请求成功，页面没跳转

如果 `/tickets` 返回了 `component: "Tickets/Index"`，浏览器需要找到对应的 [`resources/js/pages/Tickets/Index.tsx`](resources/js/pages/Tickets/Index.tsx)。`Tickets` 和 `Index` 都要保持大小写一致。误写为 `Tickets/index.tsx` 时，即使请求返回 `200`，Console 仍会报 `Page not found: Tickets/Index`，页面会停在首页。

如果系统无法直接更改文件名的大小写，先把 `index.tsx` 改成 `index-temp.tsx`，再改成 `Index.tsx`，最后刷新首页重试。开发模式响应里的 `version` 可能是空字符串。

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
