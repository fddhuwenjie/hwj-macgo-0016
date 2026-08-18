# 本质评测环境说明

## 项目

- 项目编号：`hwj-macgo-0016`
- 项目名称：配额预留账本引擎
- 项目说明：管理配额版本、预留、消耗、释放、续期与结算的一致性账本核心

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-macgo-0016:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-macgo-0016:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-macgo-0016:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 配额预留账本引擎

本系统实现了一个配额预留账本引擎，用于管理租户、配额池、预留、消耗和释放等操作，支持划拨额度、创建预留、部分消耗、续期、释放和结算。系统提供双向账本，保证数量守恒，并通过原子校验、乐观并发、文件持久化和后台任务确保正确性。

## 功能特性

- 领域对象：租户、配额池、配额版本、划拨、预留、消耗批次、释放、续期、结算凭据、调整记录、账本分录等。
- 状态机：预留经历待确认、活动、部分消耗、续期、释放、到期或结算。
- 原子规则：活动预留与已消耗总量不超过配额版本上限；部分消耗失败不留单边分录；旧版本迟到结算不消耗新额度。
- 幂等性：基于租户、配额池和操作摘要联合隔离。
- 并发控制：乐观并发版本号，互斥保护共享状态。
- 持久化：使用写前日志、原子快照和校验的本地目录存储，支持安全尾部截断、快照轮换、写入失败回滚和重启恢复。
- 后台任务：到期回收。
- 查询：可用额度、过期占用、紧迫度稳定排序。
- 自检：`go run ./cmd/ledger --self-check` 执行真实运行自检并返回 0。

## 构建与测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

要求 Go 1.21+，使用标准库，无外部依赖。

## 目录结构

- `cmd/ledger`：主程序入口。
- `internal/domain`：领域对象。
- `internal/application`：应用服务。
- `internal/repository`：文件持久化仓库。
- `internal/journal`：写前日志。
- `internal/recovery`：恢复管理。
- `internal/scheduler`：后台任务。
- `internal/query`：查询服务。
- `internal/audit`：审计日志。

## 说明

详细信息请参阅 `docs/` 目录（如有）。
