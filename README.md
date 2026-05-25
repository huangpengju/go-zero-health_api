# health_api

基于 [go-zero](https://go-zero.dev/) 的 **L1 练习项目**：健康检查与配置管理。用于理解 RestConf、运维探针（`/health`、`/ready`）、环境变量覆盖配置，以及本地配置文件热加载。

## 功能概览

| 能力 | 说明 |
|------|------|
| 存活探针 | `GET /health` — 进程是否存活，返回版本与服务名 |
| 就绪探针 | `GET /ready` — 依赖是否就绪，可选 MySQL Ping |
| 配置加载 | `-f` 指定 yaml，`conf.UseEnv()` 支持环境变量 |
| 配置热加载 | 修改 yaml 后自动 `Reload`（无需重启，部分字段除外） |

### 两个接口的区别

| 接口 | 探针类型 | 在问什么 | 典型失败处理 |
|------|----------|----------|--------------|
| `GET /health` | Liveness（存活） | 进程还活着吗？ | 重启 Pod / 进程 |
| `GET /ready` | Readiness（就绪） | 能接流量了吗？依赖 OK 吗？ | 暂时摘掉流量，不一定重启 |

```mermaid
flowchart LR
  health["GET /health"]
  ready["GET /ready"]
  svc[ServiceContext]
  db[(MySQL optional)]

  health --> svc
  ready --> svc
  ready --> db
```

## 环境要求

- **Go** `1.24+`（见 `go.mod`）
- **goctl** `1.10.x`（与代码生成注释一致）
- **可选**：MySQL（仅当配置了 `DB.DataSource` 时，`/ready` 会执行 Ping）

安装 goctl：

```bash
go install github.com/zeromicro/go-zero/tools/goctl@latest
```

## 快速开始

```bash
cd health_api
go mod download
go run . -f etc/health_api.yaml
```

默认监听：`http://0.0.0.0:8899`

使用备用配置文件：

```bash
go run . -f etc/health_api.dev.yaml
```

编译后运行：

```bash
go build -o health_api .
./health_api -f etc/health_api.yaml
```

### 验证接口

**curl（Linux / macOS / Git Bash）：**

```bash
curl http://127.0.0.1:8899/health
curl http://127.0.0.1:8899/ready
```

**PowerShell（Windows）：**

```powershell
Invoke-RestMethod http://127.0.0.1:8899/health | ConvertTo-Json
Invoke-RestMethod http://127.0.0.1:8899/ready | ConvertTo-Json
```

## API 说明

### GET /health

存活检查，始终返回 HTTP **200**（进程能处理请求即视为存活）。

**响应示例：**

```json
{
  "status": "ok",
  "version": "1.0.0",
  "name": "health_api"
}
```

| 字段 | 含义 |
|------|------|
| `status` | 固定为 `ok` |
| `version` | 来自配置 `Version`（可被环境变量覆盖，见下文） |
| `name` | 来自配置 `Name`（RestConf 服务名） |

不检查数据库等外部依赖，避免 DB 故障导致误重启。

---

### GET /ready

就绪检查。`DB.DataSource` 为空时跳过 DB；配置 DSN 后会 Ping MySQL（2 秒超时）。

**未配置 DB（默认）：**

```json
{
  "ready": true,
  "checks": {
    "self": "ok",
    "db": "skipped"
  }
}
```

**DB 正常：**

```json
{
  "ready": true,
  "checks": {
    "self": "ok",
    "db": "ok"
  }
}
```

**DB 不可用：**

- HTTP 状态码：**503**
- 响应体示例：

```json
{
  "ready": false,
  "checks": {
    "self": "ok",
    "db": "fail: ..."
  }
}
```

## 配置说明

主配置文件：[etc/health_api.yaml](etc/health_api.yaml)

开发配置：[etc/health_api.dev.yaml](etc/health_api.dev.yaml)

结构体定义：[internal/config/config.go](internal/config/config.go)

| 字段 | 含义 |
|------|------|
| `Name` | 服务名称，出现在日志与 `/health` 响应 |
| `Host` | 监听地址，`0.0.0.0` 表示所有网卡 |
| `Port` | 监听端口（默认 `8899`） |
| `Timeout` | HTTP 请求超时，单位**毫秒** |
| `Log` | 日志：`Mode`（`console` / `file`）、`Level` 等 |
| `Version` | 应用版本号 |
| `DB.DataSource` | 可选 MySQL DSN；留空则 `/ready` 跳过 DB Ping |

示例 DSN：

```
user:password@tcp(127.0.0.1:3306)/dbname?parseTime=true
```

### 指定配置文件：`-f`

```bash
go run . -f etc/health_api.yaml
go run . -f etc/health_api.dev.yaml
```

入口在 [health_api.go](health_api.go)：

```go
var configFile = flag.String("f", "etc/health_api.yaml", "the config file")
conf.MustLoad(*configFile, &c, conf.UseEnv())
```

### 环境变量覆盖（两种方式）

**方式 1：`conf.UseEnv()`**

加载前对 yaml 内容做 `${VAR}` 替换。例如：

```yaml
Port: ${HEALTH_PORT}
```

启动前：

```powershell
# Windows PowerShell
$env:HEALTH_PORT = "9000"
```

```bash
# Linux / macOS
export HEALTH_PORT=9000
```

**方式 2：结构体 `env` tag**

在 `internal/config/config.go` 中：

```go
Version string `json:",default=1.0.0,env=APP_VERSION"`
DataSource string `json:",optional,env=DB_DATA_SOURCE"`
```

设置环境变量后，**每次** `MustLoad` / 热加载 `Load` 都会从环境变量读取，**优先级高于 yaml 文件中的同名字段**。

```powershell
$env:APP_VERSION = "2.0.0"
$env:DB_DATA_SOURCE = "user:pass@tcp(127.0.0.1:3306)/db?parseTime=true"
go run . -f etc/health_api.yaml
```

### 配置优先级（常见问题）

若已设置 `APP_VERSION`，则修改 yaml 里的 `Version` **不会**体现在 `/health` 上；修改 `Name` 则会生效（`Name` 无 `env` tag）。

| 现象 | 原因 |
|------|------|
| 改 yaml `Version` 不变 | 环境变量 `APP_VERSION` 仍覆盖 yaml |
| 改 yaml `Name` 会变 | 热加载正常，且 `Name` 无 env 覆盖 |

**验证热加载 Version 前，先清除环境变量：**

```powershell
Remove-Item Env:APP_VERSION -ErrorAction SilentlyContinue
go run . -f etc/health_api.yaml
# 修改 yaml 中 Version 并保存，再请求 /health
```

## 配置热加载

实现见 [internal/config/reload.go](internal/config/reload.go)：使用 `fsnotify` 监听配置文件变更 → 重新 `conf.Load` → `ServiceContext.Reload`。

流程：

```
保存 etc/health_api.yaml
  → fsnotify 触发
  → conf.Load(..., conf.UseEnv())
  → svc.Reload(next)
  → 下次 /health、/ready 使用新配置
```

### 热加载边界

| 热加载可更新 | 需要重启进程 |
|-------------|--------------|
| `Version`（无 `APP_VERSION` 时）、`Name`、`DB.DataSource` | `Port`、`Host`（监听已绑定） |

生产环境更常见的是 **滚动发布** 更新配置；本地文件热加载适合理解机制。大规模场景可使用 go-zero [配置中心](https://go-zero.dev/guides/microservice/config-center/)（etcd 等）。

## 项目结构

```
health_api/
├── health.api              # API 契约（goctl 输入）
├── health_api.go           # 入口：-f、MustLoad、UseEnv、Watch
├── go.mod / go.sum
├── README.md
├── etc/
│   ├── health_api.yaml     # 默认配置
│   └── health_api.dev.yaml # 开发配置
└── internal/
    ├── config/
    │   ├── config.go       # Config 结构体
    │   └── reload.go       # 文件热加载
    ├── checker/
    │   └── db.go           # 可选 MySQL Ping
    ├── handler/            # HTTP 层（goctl 生成）
    ├── logic/              # 业务逻辑
    ├── svc/
    │   └── service_context.go  # 配置与依赖容器
    └── types/              # 请求/响应类型（goctl 生成）
```

请求链路：

```
health.api → handler → logic → svc → checker（DB）
```

## 开发与重新生成

从 `health.api` 重新生成代码：

```bash
goctl api go -api health.api -dir . -style go_zero
```

**注意**：goctl 会覆盖 `internal/handler/`、`internal/types/`；`internal/logic/` 中已编写的逻辑不会被覆盖，但重新生成后请检查 import 与路由是否一致。

### 推荐实现顺序（实践）

1. `etc/*.yaml` + `internal/config/config.go`
2. `health_api.go`（`MustLoad`、可选 `UseEnv`、`Watch`）
3. `internal/svc/service_context.go`
4. `internal/logic/health_logic.go` → 验证 `/health`
5. `internal/checker/db.go` + `ready_logic.go` + `ready_handler.go` → 验证 `/ready`
6. 环境变量与热加载进阶

## 上传 GitHub

可将本目录单独作为仓库根目录，或作为 `go-zero-demo` 的子目录。

**请勿提交：**

- 含真实密码的 `DB.DataSource`
- 编译产物 `*.exe`（已通过 `.gitignore` 排除）

**建议仓库步骤：**

```bash
cd health_api
git init
git add .
git commit -m "feat: health check API with go-zero"
git branch -M main
git remote add origin <your-repo-url>
git push -u origin main
```

## 参考链接

- [go-zero 官方文档](https://go-zero.dev/)
- [配置概览](https://go-zero.dev/reference/configuration/overview/)
- [配置中心](https://go-zero.dev/guides/microservice/config-center/)

## License

学习与练习用途，按需自行添加 License 文件。
