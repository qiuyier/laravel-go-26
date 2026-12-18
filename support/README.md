# Support 工单系统 · 第 03 期

项目使用 Laravel Go `v0.3.0`。第 03 期沿用第 02 期的工单页，加入只读的工单分流预览。应用启动时按配置构造分流规则，工单页从请求上下文获取规则，并显示两种示例类型的处理组。

## 环境

- Go 1.27
- Laravel CLI，用于运行 `laravel dev` 和项目命令。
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

打开 [http://localhost:8002](http://localhost:8002) 后点击「查看工单」。地址栏应变为 `/tickets`，页面上的「工单分流预览」会显示账单类为 `billing`、其他类型为 `general`。刷新后仍可查看预览，再点击「返回首页」。

本仓库用 8002，方便和 `laravel new support --go` 生成的默认 8000 实例同时运行。已有 `.env` 时，设置 `SERVER_PORT=8002` 和 `APP_URL=http://localhost:8002` 后重启 `laravel dev`。如果 8002 也被占用，可以把两项改成同一个空闲端口。

数据库首次启动时若迁移连接失败，等 `docker exec laravel-go-26-support-db pg_isready -U postgres -d support` 返回 `accepting connections` 再重试。

## 切换默认处理组

停止当前开发进程，在 `support/` 目录用下列命令启动。

```sh
SUPPORT_DEFAULT_TEAM=triage laravel dev
```

再打开 `/tickets`。账单类仍显示 `billing`，其他类型会变成 `triage`。也可以把 `SUPPORT_DEFAULT_TEAM=triage` 写入 `.env` 后重启应用。变量缺失或为空时，应用使用 `general`。预览用固定的示例类型计算分流结果。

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

- [应用装配](bootstrap/app.go)、[服务构造](services/services.go) 和 [工单分流规则](ticketing/routing.go)
- [工单列表 Handler](handlers/tickets/tickets.go)
- [首页](resources/js/pages/Welcome.tsx) 和 [工单列表页](resources/js/pages/Tickets/Index.tsx)
- [分流预览功能测试](tests/feature/tickets_test.go)

本期应用保留了 [Laravel Go 模板的 MIT 许可](LICENSE.md)。
