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
- 标记说明：`[已实现]` 表示当前代码中已有对应路由；`[需扩展]` 表示已有路由但字段不足以完整支撑前端页面；`[需新增]` 表示当前代码尚未实现，该部分为接口设计稿，供后续后端开发与前端联调使用。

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

### 11. 前端页面映射总览
| 页面/模块 | 当前可复用接口 | 需扩展 | 需新增 |
| --- | --- | --- | --- |
| 首页附近热门订单 | `GET /api/v1/orders` | 列表卡片字段、筛选条件、附近场景 | `GET /api/v1/discovery/orders/nearby` |
| 发布任务 | `POST /api/v1/orders`、`POST /api/v1/payments/:order_id/create`、`GET /api/v1/users/addresses` | 服务类型、取件码、加急、赏金档位、期望时间 | `GET /api/v1/orders/service-types` |
| 消息页 | `GET /api/v1/notifications`、`GET /api/v1/notifications/unread-count`、`GET /api/v1/chat/unread-count` | 通知分类、消息聚合统计 | `GET /api/v1/messages/overview`、`GET /api/v1/chat/sessions` |
| 我的 | `GET /api/v1/users/me`、`GET /api/v1/couriers/me`、`GET /api/v1/users/addresses` | 个人中心聚合字段、钱包摘要、订单状态数、认证状态、主题偏好 | `GET /api/v1/users/me/dashboard` |
| 我的钱包 | 支付相关接口可复用部分资金动作语义 | 钱包摘要挂载字段 | `GET /api/v1/wallet/summary`、`GET /api/v1/wallet/transactions`、`POST /api/v1/wallet/recharge`、`POST /api/v1/wallet/withdraw` |
| 常用地址 | `POST/GET/PATCH/DELETE /api/v1/users/addresses`、`POST /api/v1/users/addresses/:id/default` | 展示友好字段、地址标签约束 | 无 |
| 我的成就 | 无 | 无 | `GET /api/v1/couriers/achievements/summary`、`GET /api/v1/couriers/achievements` |
| 跑腿数据 | 订单、评价数据可作为统计来源 | 跑腿员资料增加统计摘要 | `GET /api/v1/couriers/stats/overview`、`GET /api/v1/couriers/stats/trend`、`GET /api/v1/couriers/stats/monthly` |
| 意见反馈 | 文件上传接口可复用附件上传 | 无 | `POST /api/v1/feedback`、`GET /api/v1/feedback/types` |
| 主题设置/邀请好友/实名认证状态 | `GET /api/v1/couriers/me` 可复用部分认证数据 | `GET /api/v1/users/me` 返回更多资料 | `PUT /api/v1/users/preferences/theme`、`GET /api/v1/invites/summary` |

### 12. 已有接口的前端对齐扩展设计

#### 12.1 `GET /api/v1/users/me` `[需扩展]`
当前已返回 `id/phone/name/avatar_url/role/score/created_at/updated_at`，建议补充个人中心页需要的聚合字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `display_id` | string | 前端展示用用户编号，例如截图中的 `ID: --` |
| `published_order_count` | int | 发布订单数 |
| `completed_order_count` | int | 完成跑腿数 |
| `credit_score` | number | 信誉分 |
| `rating_score` | number | 评分 |
| `wallet_summary.balance_fen` | int64 | 钱包余额，单位分 |
| `wallet_summary.balance_yuan` | string | 钱包余额展示字符串，单位元 |
| `wallet_summary.withdrawable_fen` | int64 | 可提现金额 |
| `real_name_verified` | bool | 是否已实名 |
| `real_name_verified_at` | string | 实名通过时间，ISO8601 |
| `theme_code` | string | 当前主题，如 `sky_blue` / `campus_green` |
| `pending_order_count` | int | 待支付订单数 |
| `accepted_order_count` | int | 待接单或待处理订单数 |
| `in_progress_order_count` | int | 进行中订单数 |
| `finished_order_count` | int | 已完成订单数 |
| `pending_review_count` | int | 待评价订单数 |

#### 12.2 `POST /api/v1/orders` `[需扩展]`
当前已支持地址、经纬度、货物描述、备注与距离，建议扩展为能够完整承接“发布任务”页面：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `service_type` | string | 是 | 服务类型：`express_pickup/canteen_purchase/print_copy/general_errand` |
| `pickup_address` | string | 是 | 取件地文本 |
| `pickup_lat` | number | 是 | 取件纬度 |
| `pickup_lng` | number | 是 | 取件经度 |
| `dropoff_address` | string | 是 | 送达地文本 |
| `dropoff_lat` | number | 是 | 送达纬度 |
| `dropoff_lng` | number | 是 | 送达经度 |
| `pickup_code` | string | 否 | 取件码，如快递柜码、外卖取餐码 |
| `goods_desc` | string | 是 | 任务简述 |
| `remark` | string | 否 | 详细任务说明 |
| `expected_finished_at` | string | 否 | 期望完成时间，ISO8601 |
| `is_urgent` | bool | 否 | 是否加急 |
| `reward_fen` | int64 | 是 | 用户选择的赏金金额，单位分 |
| `reward_option` | string | 否 | 预设赏金档位：`economy/recommended/boost/custom` |
| `distance_meter` | number | 是 | 预估距离，单位米 |
| `attachments` | []string | 否 | 已上传附件 URL 列表 |

建议响应补充：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `service_type` | string | 服务类型 |
| `pickup_code` | string | 取件码 |
| `is_urgent` | bool | 是否加急 |
| `reward_fen` | int64 | 实付赏金 |
| `reward_option` | string | 赏金档位 |
| `payment_status` | string | `unpaid/paid/refunded` |

#### 12.3 `GET /api/v1/orders` `[需扩展]`
当前仅支持 `status` 筛选，建议扩展为可支撑首页卡片、订单大厅和我的订单：

查询参数建议：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| `scene` | string | 场景：`mine/hall/nearby` |
| `status` | string | 订单状态筛选 |
| `service_type` | string | 服务类型筛选 |
| `urgent_only` | bool | 仅看加急单 |
| `page` | int | 页码 |
| `size` | int | 每页数量 |

列表项建议补充：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `service_type` | string | 服务类型编码 |
| `service_type_label` | string | 服务类型文案 |
| `is_urgent` | bool | 是否加急 |
| `reward_fen` | int64 | 赏金金额，单位分 |
| `reward_yuan` | string | 赏金展示文案 |
| `pickup_address_short` | string | 卡片用取件地址简称 |
| `dropoff_address_short` | string | 卡片用送达地址简称 |
| `publisher_name` | string | 发布者昵称 |
| `publisher_score` | number | 发布者信誉分 |
| `published_at` | string | 发布时间 |
| `can_accept` | bool | 当前用户是否可接单 |

#### 12.4 `GET /api/v1/notifications` `[需扩展]`
当前通知模型仅包含 `title/content/read/created_at`，建议补充：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `type` | string | 通知分类：`system/order/promo` |
| `biz_type` | string | 业务类型，例如 `order_status/payment/promotion` |
| `biz_id` | string | 业务关联 ID |
| `action_url` | string | 点击跳转路径 |
| `icon` | string | 前端展示图标 |

#### 12.5 `GET /api/v1/users/addresses` `[需扩展]`
当前地址字段已可满足基础展示，建议增加以下派生字段以减少前端拼装：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `full_address` | string | `province + city + detail` 拼接结果 |
| `masked_phone` | string | 脱敏手机号 |

#### 12.6 `GET /api/v1/couriers/me` `[需扩展]`
当前已返回跑腿员实名资料和上下线状态，建议增加：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `verification_status` | string | `unsubmitted/pending/approved/rejected` |
| `level` | int | 当前等级 |
| `badge_name` | string | 当前称号 |
| `month_order_count` | int | 本月接单数 |
| `month_income_fen` | int64 | 本月收入 |
| `avg_rating` | number | 平均评分 |

### 13. 前端页面所需新增 API 设计

#### 13.1 首页附近热门订单
| 状态 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| `[需新增]` | GET | `/api/v1/discovery/orders/nearby` | 获取首页“附近热门订单”列表 |

建议查询参数：`lat`、`lng`、`radius_meter`、`service_type`、`urgent_only`、`page`、`size`

建议响应字段：`id/service_type/service_type_label/is_urgent/goods_desc/pickup_address_short/dropoff_address_short/publisher_name/publisher_score/reward_fen/reward_yuan/created_at/distance_meter`

#### 13.2 服务类型配置
| 状态 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| `[需新增]` | GET | `/api/v1/orders/service-types` | 获取发布任务页的服务类型、图标、默认赏金档位和文案提示 |

建议响应：

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "code": "express_pickup",
      "name": "快递代取",
      "icon": "express",
      "default_reward_options": [
        { "code": "economy", "label": "经济", "amount_fen": 300 },
        { "code": "recommended", "label": "推荐", "amount_fen": 500 }
      ]
    }
  ]
}
```

#### 13.3 消息中心概览
| 状态 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| `[需新增]` | GET | `/api/v1/messages/overview` | 聚合系统通知、订单通知、活动优惠和最近会话未读数 |
| `[需新增]` | GET | `/api/v1/chat/sessions` | 最近会话列表，支持消息页“最近会话”区域 |

`/api/v1/messages/overview` 建议返回：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `system_unread_count` | int | 系统通知未读数 |
| `order_unread_count` | int | 订单通知未读数 |
| `promo_unread_count` | int | 活动优惠未读数 |
| `chat_unread_count` | int | 会话未读总数 |

#### 13.4 个人中心聚合
| 状态 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| `[需新增]` | GET | `/api/v1/users/me/dashboard` | 聚合“我的”页面首屏所需信息，减少多接口串行请求 |

建议聚合 `users/me`、`couriers/me`、钱包摘要、订单状态计数、邀请统计和主题配置。

#### 13.5 钱包模块
| 状态 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| `[需新增]` | GET | `/api/v1/wallet/summary` | 获取余额、累计收入、累计支出、已提现金额 |
| `[需新增]` | GET | `/api/v1/wallet/transactions` | 获取钱包流水，支持 `type` 筛选 |
| `[需新增]` | POST | `/api/v1/wallet/recharge` | 创建充值单 |
| `[需新增]` | POST | `/api/v1/wallet/withdraw` | 提交提现申请 |

`GET /api/v1/wallet/transactions` 建议查询参数：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| `type` | string | `all/income/expense/recharge/withdraw` |
| `page` | int | 页码 |
| `size` | int | 每页数量 |

流水项建议字段：`id/type/title/amount_fen/amount_yuan/direction/related_order_id/status/created_at`

#### 13.6 跑腿数据
| 状态 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| `[需新增]` | GET | `/api/v1/couriers/stats/overview` | 获取本月/累计接单、收入、评分、完成率 |
| `[需新增]` | GET | `/api/v1/couriers/stats/trend` | 获取近 7 天趋势 |
| `[需新增]` | GET | `/api/v1/couriers/stats/monthly` | 获取月度汇总列表 |

建议字段：

| 接口 | 关键字段 |
| --- | --- |
| `/stats/overview` | `month_order_count/month_income_fen/avg_rating/total_order_count/total_income_fen/completion_rate` |
| `/stats/trend` | `dimension`、`points[{date,label,order_count,income_fen}]` |
| `/stats/monthly` | `month/order_count/income_fen/income_yuan` |

#### 13.7 成就模块
| 状态 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| `[需新增]` | GET | `/api/v1/couriers/achievements/summary` | 获取等级、称号、经验值和完成度 |
| `[需新增]` | GET | `/api/v1/couriers/achievements` | 获取成就列表 |

成就列表项建议字段：`id/code/name/icon/status/description/unlocked_at/progress_current/progress_target`

#### 13.8 意见反馈
| 状态 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| `[需新增]` | GET | `/api/v1/feedback/types` | 获取反馈类型枚举 |
| `[需新增]` | POST | `/api/v1/feedback` | 提交意见反馈 |

`POST /api/v1/feedback` 建议请求体：

```json
{
  "type": "bug",
  "content": "消息页打开后提示请求失败，最近会话为空。",
  "contact": "13800000000",
  "attachments": ["/uploads/feedback-1.png"]
}
```

字段约束建议：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `type` | string | `bug/feature/experience/complaint/other` |
| `content` | string | 至少 10 个字符，最多 500 个字符 |
| `contact` | string | 选填，手机号或微信号，最长 50 个字符 |
| `attachments` | []string | 选填，图片 URL 列表 |

#### 13.9 主题和邀请
| 状态 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| `[需新增]` | PUT | `/api/v1/users/preferences/theme` | 更新主题色 |
| `[需新增]` | GET | `/api/v1/invites/summary` | 获取邀请人数、奖励金额、邀请码/分享链接 |

### 14. 推荐枚举定义
| 枚举 | 建议值 |
| --- | --- |
| `service_type` | `express_pickup`、`canteen_purchase`、`print_copy`、`general_errand` |
| `reward_option` | `economy`、`recommended`、`boost`、`custom` |
| `notification.type` | `system`、`order`、`promo` |
| `wallet_transaction.type` | `income`、`expense`、`recharge`、`withdraw` |
| `feedback.type` | `bug`、`feature`、`experience`、`complaint`、`other` |
| `verification_status` | `unsubmitted`、`pending`、`approved`、`rejected` |
| `achievement.status` | `locked`、`unlocked` |

### 15. 页面调用链路建议

#### 15.1 首页
前端进入首页时，建议按以下顺序调用：

1. `GET /api/v1/system/banner`：拉取 Banner
2. `GET /api/v1/discovery/orders/nearby` `[需新增]`：拉取附近热门订单
3. 可选 `GET /api/v1/messages/overview` `[需新增]`：更新底部消息角标

首页热门订单卡片建议直接返回以下字段，避免前端再拼装：

| 字段 | 说明 |
| --- | --- |
| `service_type_label` | 如“快递代取”“食堂代买” |
| `is_urgent` | 是否显示“加急”标签 |
| `goods_desc` | 任务主描述 |
| `pickup_address_short` | 卡片中的“取”地址 |
| `dropoff_address_short` | 卡片中的“送”地址 |
| `publisher_name` | 发布者昵称 |
| `publisher_score` | 发布者信誉分 |
| `reward_yuan` | 按钮金额，如 `10.00` |
| `created_at_text` | 如“53天前”，可后端直接返回格式化文案，也可返回原始时间由前端处理 |

#### 15.2 发布任务页
建议前端进入页面时先取静态配置，再提交订单，再创建支付单：

1. `GET /api/v1/orders/service-types` `[需新增]`
2. `GET /api/v1/users/addresses`
3. 用户填写表单后调用 `POST /api/v1/orders`
4. 订单创建成功后调用 `POST /api/v1/payments/:order_id/create`
5. 支付成功后返回首页或订单详情页

发布任务页建议增加以下业务规则说明：

| 规则 | 说明 |
| --- | --- |
| 服务类型必填 | 四类服务必须明确选择一种 |
| 地址文本与经纬度同时提交 | 便于后端保存展示信息和后续距离计算 |
| `pickup_code` 按服务类型选填 | 快递代取、食堂代买场景常见，打印复印或万能跑腿可不填 |
| `expected_finished_at` 可为空 | 为空时表示尽快送达 |
| `is_urgent=true` 时建议与 `reward_option` 联动 | 前端可限制至少选择 `boost` 或更高自定义赏金 |
| `reward_fen` 与支付金额一致 | 创建订单后支付单以该金额为准 |

#### 15.3 消息页
建议采用“概览 + 分类列表 + 最近会话”模式：

1. `GET /api/v1/messages/overview` `[需新增]`
2. 用户点击“系统通知/订单通知/活动优惠”后，调用 `GET /api/v1/notifications?type=...` `[需扩展]`
3. 最近会话区域调用 `GET /api/v1/chat/sessions` `[需新增]`
4. 点击会话后调用 `GET /api/v1/chat/history?order_id=...`

最近会话列表建议字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `session_id` | string | 会话唯一标识，可用 `order_id + peer_id` 组合 |
| `order_id` | uint | 关联订单 ID |
| `peer_user_id` | uint | 对方用户 ID |
| `peer_name` | string | 对方昵称 |
| `peer_avatar_url` | string | 对方头像 |
| `last_message` | string | 最后一条消息摘要 |
| `last_message_at` | string | 最后消息时间 |
| `unread_count` | int | 未读条数 |

#### 15.4 我的页面
建议优先走聚合接口，减少前端在“我的”页面做多次串行请求：

1. `GET /api/v1/users/me/dashboard` `[需新增]`
2. 如用户是跑腿员且需要更多实名资料，再补 `GET /api/v1/couriers/me`

“我的”页建议聚合内容：

| 分组 | 关键字段 |
| --- | --- |
| 基础资料 | `id/display_id/name/avatar_url/role` |
| 统计数字 | `published_order_count/completed_order_count/credit_score/rating_score` |
| 钱包摘要 | `wallet_summary.balance_fen/wallet_summary.balance_yuan` |
| 我的订单 | `order_tabs.pending_payment/order_tabs.pending_accept/order_tabs.in_progress/order_tabs.finished/order_tabs.pending_review` |
| 设置项 | `theme_code/real_name_verified/invite_summary` |

#### 15.5 钱包页
建议拆成“总览 + 流水列表 + 动作接口”：

1. `GET /api/v1/wallet/summary`
2. `GET /api/v1/wallet/transactions?type=all`
3. 点击“充值”调用 `POST /api/v1/wallet/recharge`
4. 点击“提现”调用 `POST /api/v1/wallet/withdraw`

流水建议统一金额语义：

| 字段 | 说明 |
| --- | --- |
| `amount_fen` | 原始金额，单位分，计算和存储使用 |
| `amount_yuan` | 展示金额，字符串，前端直接渲染 |
| `direction` | `in/out`，前端决定使用绿色还是灰黑色 |
| `type` | `income/expense/recharge/withdraw` |
| `title` | 如“快递代取 - 订单收入”“提现到微信” |

#### 15.6 常用地址页
建议直接复用现有地址接口，前端只需额外依赖两个派生字段：

| 字段 | 说明 |
| --- | --- |
| `full_address` | 用于列表整行展示 |
| `masked_phone` | 用于地址联系人手机号脱敏展示 |

#### 15.7 跑腿数据页
建议拆成三段数据：

1. 顶部六宫格：`GET /api/v1/couriers/stats/overview`
2. 近 7 天趋势图：`GET /api/v1/couriers/stats/trend?dimension=orders`
3. 月度数据列表：`GET /api/v1/couriers/stats/monthly?page=1&size=12`

#### 15.8 成就页
建议使用两个接口：

1. `GET /api/v1/couriers/achievements/summary`
2. `GET /api/v1/couriers/achievements?status=all&page=1&size=20`

#### 15.9 意见反馈页
建议顺序：

1. `GET /api/v1/feedback/types`
2. 如有附件先 `POST /api/v1/files/upload`
3. `POST /api/v1/feedback`

### 16. 关键接口详细示例

#### 16.1 `GET /api/v1/users/me/dashboard` `[需新增]`
建议用途：承接“我的”页面首屏，减少多个模块化接口的并发请求数量。

建议响应：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "user": {
      "id": 1001,
      "display_id": "EB1001",
      "name": "陈同学",
      "avatar_url": "/uploads/avatar-1001.png",
      "role": "courier"
    },
    "stats": {
      "published_order_count": 0,
      "completed_order_count": 156,
      "credit_score": 96,
      "rating_score": 4.9
    },
    "wallet_summary": {
      "balance_fen": 32850,
      "balance_yuan": "328.50",
      "withdrawable_fen": 32850
    },
    "order_tabs": {
      "pending_payment": 0,
      "pending_accept": 1,
      "in_progress": 0,
      "finished": 0,
      "pending_review": 0
    },
    "courier_profile": {
      "verification_status": "approved",
      "level": 5,
      "badge_name": "金牌跑腿"
    },
    "preferences": {
      "theme_code": "sky_blue"
    },
    "invite_summary": {
      "invite_count": 5,
      "reward_fen": 500
    }
  }
}
```

#### 16.2 `GET /api/v1/wallet/summary` `[需新增]`
建议响应：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "balance_fen": 32850,
    "balance_yuan": "328.50",
    "total_income_fen": 3150,
    "total_income_yuan": "31.50",
    "total_expense_fen": 1800,
    "total_expense_yuan": "18.00",
    "withdrawn_fen": 13000,
    "withdrawn_yuan": "130.00",
    "can_recharge": true,
    "can_withdraw": true
  }
}
```

#### 16.3 `GET /api/v1/wallet/transactions` `[需新增]`
建议响应：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 9001,
        "type": "income",
        "title": "快递代取 - 订单收入",
        "amount_fen": 500,
        "amount_yuan": "5.00",
        "direction": "in",
        "related_order_id": 3001,
        "status": "success",
        "created_at": "2026-02-14T18:30:00+08:00"
      },
      {
        "id": 9002,
        "type": "withdraw",
        "title": "提现到微信",
        "amount_fen": 5000,
        "amount_yuan": "50.00",
        "direction": "out",
        "related_order_id": 0,
        "status": "success",
        "created_at": "2026-02-12T16:45:00+08:00"
      }
    ],
    "page": 1,
    "size": 20,
    "has_more": false
  }
}
```

#### 16.4 `GET /api/v1/couriers/stats/overview` `[需新增]`
建议响应：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "month_order_count": 32,
    "month_income_fen": 32900,
    "month_income_yuan": "329.00",
    "avg_rating": 4.9,
    "total_order_count": 156,
    "total_income_fen": 128100,
    "total_income_yuan": "1281.00",
    "completion_rate": 98.2
  }
}
```

#### 16.5 `GET /api/v1/couriers/stats/trend` `[需新增]`
建议查询参数：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| `dimension` | string | `orders` 或 `income` |
| `days` | int | 默认 `7` |

建议响应：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "dimension": "orders",
    "points": [
      { "date": "2026-04-06", "label": "周日", "order_count": 3, "income_fen": 3000 },
      { "date": "2026-04-07", "label": "周一", "order_count": 5, "income_fen": 5000 },
      { "date": "2026-04-08", "label": "周二", "order_count": 2, "income_fen": 2000 }
    ]
  }
}
```

#### 16.6 `GET /api/v1/couriers/achievements/summary` `[需新增]`
建议响应：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "level": 5,
    "badge_name": "金牌跑腿",
    "current_exp": 780,
    "next_level_exp": 1000,
    "unlocked_count": 8,
    "locked_count": 4,
    "completion_rate": 67
  }
}
```

#### 16.7 `GET /api/v1/couriers/achievements` `[需新增]`
建议查询参数：`status=all/unlocked/locked`、`page`、`size`

建议列表项：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | uint | 成就 ID |
| `code` | string | 成就编码 |
| `name` | string | 成就名称 |
| `icon` | string | 成就图标 |
| `status` | string | `locked/unlocked` |
| `description` | string | 如“累计完成 10 笔订单” |
| `unlocked_at` | string | 解锁时间 |
| `progress_current` | int | 当前进度 |
| `progress_target` | int | 目标进度 |

#### 16.8 `POST /api/v1/feedback` `[需新增]`
成功建议返回：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 6001,
    "type": "bug",
    "status": "submitted",
    "submitted_at": "2026-04-18T22:17:00+08:00"
  }
}
```

建议失败语义：

| 场景 | 建议返回 |
| --- | --- |
| `content` 少于 10 个字符 | `400`，提示描述过短 |
| `type` 非法 | `400`，提示反馈类型不支持 |
| 上传附件地址非法 | `400`，提示附件格式错误 |
| 未登录提交反馈 | `401` |

### 17. 前端联调注意点
| 主题 | 建议 |
| --- | --- |
| 金额字段 | 存储和计算统一使用 `*_fen`，展示统一使用 `*_yuan` 字符串 |
| 时间字段 | 建议统一返回 ISO8601，由前端自行格式化；若首页强依赖“xx分钟前”，可额外返回 `*_text` |
| 聚合接口 | “我的”页面优先使用聚合接口，减少前端多次请求带来的闪烁 |
| 状态枚举 | 前后端统一使用英文枚举，前端本地维护中文映射 |
| 附件上传 | 先走 `/api/v1/files/upload`，业务接口只保存 URL，不直接接收二进制 |
| 分页结构 | 新增列表接口建议统一返回 `list/page/size/has_more` |

## 说明

- RabbitMQ 目前是可插拔发布接口，默认空实现；保持 `RABBITMQ_URL` 为空时不会阻塞 Docker 启动。
- 微信支付当前为可联调的回调模拟流程，便于先打通业务闭环。
- 回调签名：`signature = hex(hmac_sha256(out_trade_no + ":" + wechat_txn_id + ":" + amount_fen, PAYMENT_CALLBACK_SECRET))`
- 上传成功后文件会落到 `UPLOAD_DIR`，并通过 `/uploads/<file>` 提供访问路径。
- `/healthz` 用于存活检查，`/readyz` 会同时校验 MySQL 与 Redis 连通性；Compose 中后端与 Nginx 的健康状态均基于该就绪能力。
