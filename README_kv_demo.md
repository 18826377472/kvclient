# KV Demo (Go + ConnectRPC + Next.js)

## 后端

位置：`kvserver`

启动：

```bash
cd kvserver
go mod tidy
go test ./...
go run ./cmd/server
```

默认端口：`8080`

Endpoint（Connect JSON）：

- POST `/kv.KVService/Set` body: `{ "key": "k", "value": "v" }`
- POST `/kv.KVService/Get` body: `{ "key": "k" }`

需携带请求头：`Connect-Protocol-Version: 1`

## 前端

位置：`kvclient`

启动：

```bash
cd kvclient
npm i
npm run dev
```

默认端口：`3000`

配置后端地址：在环境变量中设置 `NEXT_PUBLIC_KV_BASE_URL`，默认 `http://localhost:8080`


