# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0002`
- 项目名称：地质岩芯取样流转服务
- 项目说明：地质岩芯取样流转服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0002:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0002:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0002:benzhi-amd64 bash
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

# 地质岩芯取样流转服务

本项目是一个基于 Go 标准库的 HTTP JSON 服务，用于管理地质岩芯箱、取样申请、样品发放与归还。服务使用内存存储，无需外部依赖，适合演示与测试。

## 功能

- 登记岩芯箱及其连续深度区间
- 提交取样申请（同一岩芯箱的取样区间不能重叠）
- 批准申请并发放样品（申请只有在待审核状态才能批准，已发放记录不得重复发放）
- 归还剩余材料（归还量不能超过实际领用量，按发放区间尾部向前释放）
- 查询岩芯箱当前可用深度区间（待审核申请会预留区间，已归还尾段重新可用）

## 目录结构

```
.
├── cmd/
│   └── server/
│       └── main.go          # 服务入口
├── internal/
│   ├── domain/
│   │   └── model.go         # 领域模型定义
│   ├── store/
│   │   └── memory_store.go  # 内存存储实现
│   ├── service/
│   │   ├── service.go       # 业务逻辑层
│   │   └── service_test.go  # 单元测试
│   └── httpapi/
│       ├── handler.go       # HTTP 处理器
│       └── router.go        # 路由配置
├── go.mod
├── README.md
└── (固定环境文件，本仓库已包含)
```

## 快速开始

### 构建与运行

```bash
go build ./...
./server
```

服务默认监听 `:8080`。

### 接口示例

#### 登记岩芯箱

```bash
curl -X POST http://localhost:8080/coreboxes \
  -H "Content-Type: application/json" \
  -d '{"id":"BOX-001","start_depth":100,"end_depth":200}'
```

#### 提交取样申请

```bash
curl -X POST http://localhost:8080/applications \
  -H "Content-Type: application/json" \
  -d '{"id":"APP-001","box_id":"BOX-001","start_depth":120,"end_depth":130}'
```

#### 批准申请

```bash
curl -X POST http://localhost:8080/applications/APP-001/approve
```

#### 归还样品

```bash
curl -X POST http://localhost:8080/returns \
  -H "Content-Type: application/json" \
  -d '{"record_id":"REC-APP-001","returned_length":5}'
```

#### 查询岩芯箱可用区间

```bash
curl http://localhost:8080/coreboxes/BOX-001/available-intervals
```

## 测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## 容器部署

本仓库包含 `Dockerfile`、`.dockerignore` 及构建脚本，支持 `linux/amd64` 和 `linux/arm64`。使用方法参见 `BENZHI_README.md`。

## 设计说明

- 领域模型定义在 `internal/domain`，包含 `CoreBox`、`SampleApplication`、`IssuedRecord` 等结构。
- 存储层使用内存加互斥锁实现，保证并发安全。
- 业务规则在 `service` 层实现，包括区间重叠校验、状态流转和归还余量计算。
- 服务层会串行化申请、批准和归还等复合写操作，保证并发请求不会突破区间与数量约束。
- HTTP 层仅做 JSON 解析与响应，依赖注入 service。
