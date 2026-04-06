# 跑腿小程序后端（Go + Gin）

## 技术栈

- Go + Gin
- GORM + MySQL
- Redis（Session、GEO 位置）
- JWT 鉴权
- WebSocket 聊天
- Zap 日志
- Viper 配置
- cron 超时订单任务
- Docker + Nginx

## 生产化能力（当前已实现）

- 请求治理：`X-Request-ID`、Zap 访问日志、登录限流、关键写接口幂等
- 订单安全：状态机约束、接单事务锁、派单分布式锁
- 支付安全：回调签名校验（HMAC-SHA256）、金额一致性校验、回调幂等
- 运行安全：`/healthz` + `/readyz`、优雅停机、上传文件白名单与大小限制
- 查询规范：订单与通知支持分页参数 `page`、`size`
- 订单轨迹：订单事件流水（创建、接单、状态变更、取消、自动派单）

## 架构

- 单体模块化，严格遵循三层架构：
- **Handler 层** (`internal/handler`)：处理 HTTP 请求、参数校验、调用 Service、返回响应。
- **Service 层** (`internal/service`)：处理核心业务逻辑、事务控制、调用 Repository。
- **Repository 层** (`internal/repository`)：数据访问对象 (DAO)，封装数据库和缓存操作。
- **Model 层** (`internal/model`)：定义数据模型和常量。

## 目录结构

```
runner-system 
  │ 
  ├── cmd 
  │   └── server 
  │       └── main.go 
  │ 
  ├── internal 
  │ 
  │   ├── handler         # Controller 层
  │   │   ├── user_handler.go 
  │   │   ├── address_handler.go 
  │   │   ├── order_handler.go 
  │   │   ├── ...
  │   │   └── router.go 
  │ 
  │   ├── service         # Service 层
  │   │   ├── user_service.go 
  │   │   ├── address_service.go 
  │   │   ├── order_service.go 
  │   │   └── ...
  │ 
  │   ├── repository      # DAO 层
  │   │   ├── user_repository.go 
  │   │   ├── address_repository.go 
  │   │   ├── order_repository.go 
  │   │   └── ...
  │ 
  │   ├── model           # 模型层
  │   │   ├── user.go 
  │   │   ├── address.go 
  │   │   ├── order.go 
  │   │   └── ...
```

## Docker 启动

1. 直接构建并启动全部服务：

```bash
docker compose up --build -d
```

如本机无法直接访问 Docker Hub，Compose 会默认通过 `IMAGE_MIRROR=swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io` 拉取基础镜像；也可在启动前自行覆盖：

```bash
$env:IMAGE_MIRROR="swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io"
docker compose up --build -d
```

2. 查看各容器健康状态：

```bash
docker compose ps
```

3. 验证健康检查：

```bash
curl http://localhost/healthz
curl http://localhost/readyz
curl http://localhost:8080/readyz
```

4. 查看后端日志：

```bash
docker compose logs -f backend
```

## 配置说明

- Docker Compose 默认即可启动，不要求预先手工复制 `.env`。
- Docker Compose 内置了指向 `mysql` 与 `redis` 的容器网络配置，不会受宿主机本地 `.env` 中数据库地址影响。
- 如需覆盖密钥类配置，可复制 `.env.example` 为 `.env` 后修改，Compose 会读取根目录 `.env` 中的同名变量。
- 容器内应用会按 `.env` → `.env.example` → 环境变量默认值 的顺序补齐配置，镜像直接运行时也能拿到 Docker 网络下的 MySQL 与 Redis 默认地址。
- `UPLOAD_DIR` 在 Compose 中默认映射为 `/app/uploads`，并挂载到宿主机 `./uploads`。

## 接口文档

- 除 `/api/v1/auth/*` 与 `/api/v1/payments/callback` 外，其余 `/api/v1/*` 接口均要求 `Authorization: Bearer <token>`。
- 统一返回结构为 `{ code, message, data }`；参数错误、未登录、越权、资源不存在与状态冲突会返回对应错误信息。
- 分页接口统一支持 `page` 与 `size`，默认 `page=1`、`size=20`，`size` 最大为 `100`。

### 1. 认证 (Auth)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/auth/register` | 用户注册，要求 `phone/password/name`，`role` 仅支持 `user/courier` |
| POST | `/api/v1/auth/login` | 用户登录，返回 JWT 与用户信息 |
| POST | `/api/v1/auth/wx-login` | 微信小程序一键登录，首次登录自动创建普通用户 |
| POST | `/api/v1/auth/refresh` | 刷新 Token，支持请求体 `token` 或 `Authorization` 头 |
| POST | `/api/v1/auth/logout` | 退出登录，当前为无状态确认接口 |

### 2. 用户 (User)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| GET | `/api/v1/users/me` | 获取当前用户信息 |
| PATCH | `/api/v1/users/me` | 更新用户信息，支持 `name/avatar_url` |
| POST | `/api/v1/users/password` | 修改密码，要求 `old_password/new_password` |

### 3. 地址 (Address)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/users/addresses` | 创建新地址，首个地址会自动设为默认 |
| GET | `/api/v1/users/addresses` | 获取地址列表 |
| PATCH | `/api/v1/users/addresses/:id` | 更新地址信息 |
| DELETE | `/api/v1/users/addresses/:id` | 删除地址，删除默认地址后会自动补选新的默认地址 |
| POST | `/api/v1/users/addresses/:id/default` | 设为默认地址，仅允许操作自己的地址 |

### 4. 跑腿员 (Courier)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/couriers/profile` | 申请/更新跑腿员资料，要求 `real_name/id_card` |
| POST | `/api/v1/couriers/online` | 切换上下线状态，要求已先提交跑腿员资料 |
| POST | `/api/v1/couriers/location` | 上报地理位置 (Geo)，要求先完成资料并传合法经纬度 |
| GET | `/api/v1/couriers/me` | 获取跑腿员自身信息 |

### 5. 订单 (Order)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/orders` | 创建订单，要求取件/收件地址、货物描述与距离信息 |
| GET | `/api/v1/orders` | 订单列表（支持状态筛选） |
| GET | `/api/v1/orders/:id` | 订单详情，仅允许订单用户或关联跑腿员访问 |
| GET | `/api/v1/orders/:id/events` | 订单时间轴/事件流，访问边界与订单详情一致 |
| POST | `/api/v1/orders/:id/cancel` | 取消订单，仅订单用户可操作且必须满足状态流转规则 |
| POST | `/api/v1/orders/:id/accept` | 跑腿员接单 |
| POST | `/api/v1/orders/:id/status` | 更新订单状态，仅关联跑腿员可操作，支持 `picked_up/delivered/finished/canceled` 等合法流转 |
| POST | `/api/v1/dispatch/auto/:id` | 触发自动派单，仅下单用户可触发，会分配首个在线跑腿员 |

### 6. 支付 (Payment)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/payments/:order_id/create` | 创建支付订单，仅订单用户可操作，已存在未退款支付单时直接返回现有结果 |
| GET | `/api/v1/payments/:order_id` | 查询支付状态，仅订单用户可查看 |
| POST | `/api/v1/payments/:order_id/refund` | 申请退款，仅已支付订单可退款，重复退款幂等返回当前退款结果 |
| POST | `/api/v1/payments/callback` | 支付平台回调入口，要求 `out_trade_no/wechat_txn_id/amount_fen/signature` |

### 7. 通知 (Notification)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| GET | `/api/v1/notifications` | 获取通知列表 |
| GET | `/api/v1/notifications/unread-count` | 获取未读通知数 |
| POST | `/api/v1/notifications/:id/read` | 标记单条通知已读 |
| POST | `/api/v1/notifications/read-all` | 标记所有通知已读 |

### 8. 聊天 (Chat)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| GET | `/api/v1/chat/history` | 获取聊天历史记录，要求 `order_id` 且仅允许关联订单用户或跑腿员访问 |
| GET | `/api/v1/chat/unread-count` | 获取未读消息数 |

### 9. 评价 (Review)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/reviews` | 评价订单，要求订单已完成且同一订单仅可评价一次 |
| GET | `/api/v1/reviews/courier/:courier_user_id` | 查看跑腿员评价 |
| GET | `/api/v1/reviews/mine` | 查看我的评价 |

### 10. 系统与文件 (System)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/files/upload` | 上传图片文件，支持 jpg/jpeg/png/gif/webp，大小不超过 5MB |
| GET | `/api/v1/files/token` | 获取上传凭证（如七牛/OSS） |
| GET | `/api/v1/system/config` | 获取系统全局配置 |
| GET | `/api/v1/system/banner` | 获取首页 Banner |
| GET | `/api/v1/system/version` | 获取版本信息 |

## 说明

- RabbitMQ 目前是可插拔发布接口，默认空实现；保持 `RABBITMQ_URL` 为空时不会阻塞 Docker 启动。
- 微信支付当前为可联调的回调模拟流程，便于先打通业务闭环。
- 回调签名：`signature = hex(hmac_sha256(out_trade_no + ":" + wechat_txn_id + ":" + amount_fen, PAYMENT_CALLBACK_SECRET))`
- 上传成功后文件会落到 `UPLOAD_DIR`，并通过 `/uploads/<file>` 提供访问路径。
- `/healthz` 用于存活检查，`/readyz` 会同时校验 MySQL 与 Redis 连通性；Compose 中后端与 Nginx 的健康状态均基于该就绪能力。
