# 本质评测环境说明

## 项目

- 项目编号：`hwj-macgo-0016`
- 项目名称：配额预留账本引擎
- 项目说明：管理配额版本、预留、消耗、释放与结算的可恢复账本核心。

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

本项目实现一个离线可运行的配额预留账本引擎，管理租户、配额池、预留、消耗和释放记录，支持划拨额度、创建预留、部分消耗、续期、释放和结算。

## 功能特点

- 双向账本：任何变更保持数量守恒。
- 预留状态机：待确认、活动、部分消耗、续期、释放、到期、结算。
- 幂等操作：按租户、配额池和操作摘要联合隔离。
- 原子校验：活动预留、已消耗、未决批次和配额版本上限原子校验。
- 乐观并发与版本控制。
- 到期回收后台任务。
- 批量划拨的部分失败明细。
- 完整审计，哈希链保证顺序与完整性。
- 可用额度、过期占用和紧迫度稳定排序查询。
- 使用写前日志和原子快照的可恢复持久化。

## 构建与运行

```bash
go build ./...
./quota-engine --self-check
```

## 测试

```bash
go test ./...
go test -race ./...
go vet ./...
```

## 项目结构

- `cmd`：可执行入口与自检。
- `domain`：领域对象、状态机、不变量与错误。
- `application`：用例编排、事务、幂等。
- `repository`：仓储接口、内存与文件实现、深拷贝。
- `journal`：写前日志。
- `recovery`：快照、日志重放与恢复校验。
- `scheduler`：后台任务调度。
- `query`：过滤、排序、分页与派生查询。
- `audit`：审计事件、哈希链。
- `internal/clockidcodec`：时钟、标识与编码。
