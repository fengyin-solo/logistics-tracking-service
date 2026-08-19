# 物流追踪（logistics）

物流运单全链路追踪服务：管理网点、包裹与运单，运单按状态机流转并在每次流转时自动生成轨迹节点，支持按运单查询完整轨迹。

纯 Go 标准库实现（`net/http` + 标准库），零第三方依赖，内存存储。

## 运行

```bash
go run ./cmd/server
# 或
go build -o server ./cmd/server && ./server
```

环境变量：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `ADDR` | `:8080` | 完整监听地址（覆盖 PORT） |
| `MAX_PAGE_SIZE` | `100` | 分页最大条数 |
| `LOG_LEVEL` | `info` | 日志级别（debug/info/warn/error） |


## API 一览

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/stations` | 创建网点 |
| `GET /api/stations` | 分页查询网点列表 |
| `GET /api/stations/{id}` | 查询单个网点 |
| `PUT /api/stations/{id}` | 更新网点 |
| `DELETE /api/stations/{id}` | 删除网点 |
| `POST /api/packages` | 创建包裹 |
| `GET /api/packages` | 分页查询包裹列表 |
| `GET /api/packages/{id}` | 查询单个包裹 |
| `PUT /api/packages/{id}` | 更新包裹 |
| `DELETE /api/packages/{id}` | 删除包裹 |
| `POST /api/waybills` | 创建运单 |
| `GET /api/waybills` | 分页查询运单列表 |
| `GET /api/waybills/{id}` | 查询单个运单 |
| `PUT /api/waybills/{id}` | 更新运单 |
| `DELETE /api/waybills/{id}` | 删除运单 |
| `POST /api/waybills/{id}/transition` | 运单状态流转 |
| `POST /api/tracking-events` | 创建轨迹节点 |
| `GET /api/tracking-events` | 分页查询轨迹节点列表 |
| `GET /api/tracking-events/{id}` | 查询单个轨迹节点 |
| `PUT /api/tracking-events/{id}` | 更新轨迹节点 |
| `DELETE /api/tracking-events/{id}` | 删除轨迹节点 |
| `POST /api/waybills/{id}/transition` | 运单状态流转（自动写入轨迹） |
| `GET /api/waybills/{id}/events` | 查询运单轨迹 |
| `GET /api/stats/overview` | 全局统计汇总（各实体总量与状态分布） |
| `GET /api/stats/stations` | 网点工作量统计（始发/目的运单数） |
| `GET /api/stats/delivery` | 运单送达统计（送达/在途/取消与送达率） |
| `GET /api/stats/events` | 轨迹事件类型与网点分布统计 |

统一响应结构：`{"code":0,"message":"ok","data":...}`；错误时 `code` 非 0 且 `message` 说明原因。

## 目录结构

```
origin/
├── cmd/server/        # 入口
├── internal/
│   ├── app/           # 依赖装配
│   ├── config/        # 环境变量配置
│   ├── model/         # 领域模型
│   ├── store/         # 数据访问（内存实现）
│   ├── service/       # 业务逻辑
│   └── handler/       # HTTP 处理器
└── pkg/
    ├── httpx/         # 统一响应与分页
    ├── idgen/         # ID 生成
    └── logger/        # 分级日志
```
