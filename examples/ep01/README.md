# 第 01 期 · 创建帖子的两种写法

两个示例都校验标题和正文，写入 SQLite，并提供帖子详情。标题必填且最多 255 个字符，正文必填。Laravel Go 版本还提供带 CSRF 保护的浏览器表单。

需要 Go 1.27.0 或更新版本。框架固定为 Laravel Go `v0.3.0`。SQLite 驱动使用纯 Go 实现。

从仓库根目录进入本期示例。

```sh
cd examples/ep01
```

## Laravel Go

首次运行时复制示例配置、生成应用密钥并迁移数据库。在同一终端启动服务。

```sh
cp .env.example .env
go run . key:generate
go run . migrate
go run .
```

如果本机的 8000 端口已被占用，把 `.env` 里的 `SERVER_PORT` 和 `APP_URL` 改到同一个空闲端口，访问时使用新端口。

打开 [创建帖子](http://127.0.0.1:8000/posts/create)。先只填标题并提交，浏览器会回到表单，显示正文错误并保留标题。填完正文再提交，浏览器会跳转到帖子详情页。

也可以从另一个终端调用共用 `Store` 的 JSON 入口。

```sh
curl -i http://127.0.0.1:8000/api/posts \
  -H 'Accept: application/json' \
  -H 'Content-Type: application/json' \
  -d '{"title":"Hello Laravel Go","body":"第一篇帖子"}'

curl -i http://127.0.0.1:8000/api/posts \
  -H 'Accept: application/json' \
  -H 'Content-Type: application/json' \
  -d '{"title":"缺少正文"}'
```

有效请求返回 `302`，`Location` 指向帖子详情。可对该地址发送 GET，并加上 `Accept: application/json` 读取已保存的帖子。第二个请求返回 `422`，响应的 `errors.body` 包含字段错误。

## chi + sqlc + validator

打开另一个终端，在 `examples/ep01` 目录运行。

```sh
go run ./comparison
```

在另一个终端发送下面两次请求。

```sh
curl -i http://127.0.0.1:8001/posts \
  -H 'Content-Type: application/json' \
  -d '{"title":"Hello chi","body":"第一篇帖子"}'

curl -i http://127.0.0.1:8001/posts \
  -H 'Content-Type: application/json' \
  -d '{"title":"缺少正文"}'
```

有效请求返回 `201 Created`，携带帖子 JSON 和指向详情的 `Location`。第二个请求返回 `422`。两个服务各自使用单独的 SQLite 文件。

## 示例源码

| 示例 | 从哪里读起 |
| --- | --- |
| Laravel Go | [校验与创建](handlers/posts/posts.go)、[路由](routes/posts.go)、[模型](models/post.go)、[迁移](database/migrations/migrations.go) |
| chi + sqlc + validator | [HTTP Handler](comparison/posts.go)、[SQL 查询](comparison/database/posts.sql)、[sqlc 配置](comparison/sqlc.yaml) |

sqlc 已生成的 Go 文件随仓库提交。改动 SQL 后，可从 `examples/ep01` 运行以下命令重新生成。

```sh
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0 -f comparison/sqlc.yaml generate
```
