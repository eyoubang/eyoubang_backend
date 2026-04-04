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

### 1. 认证 (Auth)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/auth/register` | 用户注册（手机号/密码） |
| POST | `/api/v1/auth/login` | 用户登录（返回 JWT） |
| POST | `/api/v1/auth/wx-login` | 微信小程序一键登录 |
| POST | `/api/v1/auth/refresh` | 刷新 Token |
| POST | `/api/v1/auth/logout` | 退出登录 |

### 2. 用户 (User)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| GET | `/api/v1/users/me` | 获取当前用户信息 |
| PATCH | `/api/v1/users/me` | 更新用户信息 |
| POST | `/api/v1/users/password` | 修改密码 |

### 3. 地址 (Address)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/users/addresses` | 创建新地址 |
| GET | `/api/v1/users/addresses` | 获取地址列表 |
| PATCH | `/api/v1/users/addresses/:id` | 更新地址信息 |
| DELETE | `/api/v1/users/addresses/:id` | 删除地址 |
| POST | `/api/v1/users/addresses/:id/default` | 设为默认地址 |

### 4. 跑腿员 (Courier)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/couriers/profile` | 申请/更新跑腿员资料 |
| POST | `/api/v1/couriers/online` | 切换上下线状态 |
| POST | `/api/v1/couriers/location` | 上报地理位置 (Geo) |
| GET | `/api/v1/couriers/me` | 获取跑腿员自身信息 |

### 5. 订单 (Order)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/orders` | 创建订单 |
| GET | `/api/v1/orders` | 订单列表（支持状态筛选） |
| GET | `/api/v1/orders/:id` | 订单详情 |
| GET | `/api/v1/orders/:id/events` | 订单时间轴/事件流 |
| POST | `/api/v1/orders/:id/cancel` | 取消订单 |
| POST | `/api/v1/orders/:id/accept` | 跑腿员接单 |
| POST | `/api/v1/orders/:id/status` | 更新订单状态（取货/送达） |
| POST | `/api/v1/dispatch/auto/:id` | 触发自动派单（测试用） |

### 6. 支付 (Payment)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/payments/:order_id/create` | 创建支付订单 |
| GET | `/api/v1/payments/:order_id` | 查询支付状态 |
| POST | `/api/v1/payments/:order_id/refund` | 申请退款 |
| POST | `/api/v1/payments/callback` | 支付平台回调入口 |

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
| GET | `/api/v1/chat/history` | 获取聊天历史记录 |
| GET | `/api/v1/chat/unread-count` | 获取未读消息数 |

### 9. 评价 (Review)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/reviews` | 评价订单 |
| GET | `/api/v1/reviews/courier/:courier_user_id` | 查看跑腿员评价 |
| GET | `/api/v1/reviews/mine` | 查看我的评价 |

### 10. 系统与文件 (System)
| 方法 | 路径 | 描述 |
| --- | --- | --- |
| POST | `/api/v1/files/upload` | 上传文件 |
| GET | `/api/v1/files/token` | 获取上传凭证（如七牛/OSS） |
| GET | `/api/v1/system/config` | 获取系统全局配置 |
| GET | `/api/v1/system/banner` | 获取首页 Banner |
| GET | `/api/v1/system/version` | 获取版本信息 |

## 说明

- RabbitMQ 目前是可插拔发布接口，默认空实现；保持 `RABBITMQ_URL` 为空时不会阻塞 Docker 启动。
- 微信支付当前为可联调的回调模拟流程，便于先打通业务闭环。
- 回调签名：`X-Signature = hex(hmac_sha256(raw_body, PAYMENT_CALLBACK_SECRET))`
- 幂等键：可在下单与创建支付时传 `Idempotency-Key` 请求头
- `/healthz` 用于存活检查，`/readyz` 会同时校验 MySQL 与 Redis 连通性；Compose 中后端与 Nginx 的健康状态均基于该就绪能力。
