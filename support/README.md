# Support 工单系统 · 第 05 期

项目使用 Laravel Go `v0.3.0`。本期增加一个只读的示例工单详情页。Handler 在 `if err != nil` 里区分工单缺失和意外故障，分别用 `web.Abort` 和 `web.Fail` 响应。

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

打开 [http://localhost:8002](http://localhost:8002)，点击「查看工单」，再点「查看示例工单」。详情地址是 `/tickets/SUP-1001`，标题为「无法下载账单」。点「返回工单列表」回到上一页。

本仓库用 8002，方便和 `laravel new support --go` 生成的默认 8000 实例同时运行。已有 `.env` 时，设置 `SERVER_PORT=8002` 和 `APP_URL=http://localhost:8002` 后重启 `laravel dev`。如果 8002 也被占用，可以把两项改成同一个空闲端口。

数据库首次启动时若迁移连接失败，等 `docker exec laravel-go-26-support-db pg_isready -U postgres -d support` 返回 `accepting connections` 再重试。

## 验证详情与错误响应

```sh
curl -sS -o /dev/null -w '%{http_code}\n' http://localhost:8002/tickets/SUP-1001
curl -i -H 'Accept: application/json' http://localhost:8002/tickets/SUP-9999
go test -count=1 ./tests/feature -run 'Test(ShowsPreviewTicket|MissingPreviewTicketReturnsNotFound|UnexpectedPreviewTicketErrorIsReported)$' -v
```

第一条输出 `200`。第二条返回 `404`，JSON 的 `message` 为 `Not Found`。第三条会验证详情页、找不到工单，以及测试注入的意外错误。意外错误走 `web.Fail`，测试在关闭调试时同时断言 HTTP `500`、JSON `message: "Server Error"` 和原始错误仍可报告。

## 查看响应头

在浏览器的 Network 面板中选中 `/tickets` 请求，可以在 Response Headers 里看到 `Server-Timing` 和 `X-Request-Id`。也可以另开一个终端直接发送 GET 请求。

```sh
curl -sS -D - -o /dev/null http://localhost:8002/tickets
curl -sS -D - -o /dev/null http://localhost:8002/
curl -sS -D - -o /dev/null http://localhost:8002/up
```

`/tickets` 的计时头形如 `Server-Timing: tickets;dur=0.123`，单位为毫秒。其他两个响应没有这项计时。要找同一次请求的服务端日志，可以在 Go 服务输出中按响应里的 `X-Request-Id` 查找 `request_id`。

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
- [工单路由](routes/web.go)、[只读示例数据](ticketing/preview.go) 和 [详情 Handler](handlers/tickets/show.go)
- [详情和错误响应测试](tests/feature/ticket_details_test.go)
- [首页](resources/js/pages/Welcome.tsx) 和 [工单列表页](resources/js/pages/Tickets/Index.tsx)
- [分流预览与响应头测试](tests/feature/tickets_test.go)

本期应用保留了 [Laravel Go 模板的 MIT 许可](LICENSE.md)。
