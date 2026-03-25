# SeeU - 直播平台微服务架构

## 技术栈

- 前端：React + TypeScript
- 后端：Go + Kratos 微服务
- 通信：gRPC + HTTP Gateway
- 存储：MySQL + Redis
- 消息队列：RocketMQ/Kafka

---

## 一、微服务拆分方案

| 服务名 | 职责 |
|--------|------|
| **user-svc** | 用户注册、登录、JWT鉴权、用户信息管理 |
| **room-svc** | 直播间CRUD、开播/关播状态机、房间配置 |
| **live-svc** | RTMP/WebRTC推拉流管理、CDN调度、流地址生成 |
| **danmaku-svc** | 弹幕发送/接收、消息广播、WebSocket长连接管理 |
| **gift-svc** | 礼物配置、送礼逻辑、调用wallet扣钱 |
| **wallet-svc** | 账户余额、扣款/充值、资金流水、对账 |
| **im-svc** | 私信、系统通知、主播后台消息 |
| **gateway** | HTTP/gRPC网关、统一入口、路由、限流 |

---

## 二、各服务详细职责

### 1. user-svc
- 注册/登录（手机号、第三方OAuth）
- JWT Token签发与刷新
- 用户Profile（昵称、头像、等级）
- 关注/粉丝关系

### 2. room-svc
- 直播间创建/编辑/删除
- 开播→直播中→关播状态流转
- 房间分类、标签、封面
- 在线观众数统计

### 3. live-svc
- 推流地址生成（RTMP）
- 拉流地址调度（HLS/FLV/WebRTC）
- CDN回源策略
- 直播流鉴权防盗链
- 转码任务下发

### 4. danmaku-svc
- WebSocket连接管理（单机10万+连接）
- 弹幕发送/过滤（敏感词）
- 按房间广播消息
- 弹幕历史存储

### 5. gift-svc
- 礼物商品管理
- 送礼逻辑
- 调用wallet-svc扣款
- 礼物记录

### 6. wallet-svc
- 用户余额管理
- 扣款/充值（带幂等key）
- 资金流水（强一致）
- 对账功能

### 7. im-svc
- 私信会话管理
- 系统通知推送
- 主播开播提醒

### 8. gateway
- RESTful API路由到gRPC
- 统一认证中间件
- 限流/熔断
- WebSocket代理

---

## 三、服务调用关系

```
┌─────────────┐
│   Gateway   │
└──────┬──────┘
       │ gRPC
       ▼
┌──────────────────────────────────────────────────┐
│  user-svc ◄────► room-svc ◄────► live-svc       │
│      │              │              │              │
│      │              ▼              │              │
│      │         danmaku-svc         │              │
│      │              │              │              │
│      └──────► gift-svc ◄───────────┘              │
│                   │                               │
│                   ▼                               │
│               wallet-svc                          │
│                   │                               │
│                   ▼                               │
│                 im-svc                            │
└──────────────────────────────────────────────────┘
```

### 调用关系明细

| 调用方 | 被调方 | 方式 | 场景 |
|--------|--------|------|------|
| gateway | 所有svc | gRPC同步 | 请求转发 |
| danmaku-svc | user-svc | gRPC同步 | 发弹幕时验证用户 |
| danmaku-svc | room-svc | gRPC同步 | 验证房间状态 |
| gift-svc | wallet-svc | gRPC同步 | 送礼扣款 |
| gift-svc | danmaku-svc | MQ异步 | 送礼后广播全房间 |
| room-svc | live-svc | gRPC同步 | 开播时获取推流地址 |
| user-svc | wallet-svc | gRPC同步 | 注册时开户 |
| im-svc | wallet-svc | gRPC同步 | 充值到账通知触发 |
| 所有svc | MQ | 异步事件 | 日志、统计、通知 |

---

## 四、高并发核心服务

| 服务 | 并发压力来源 | 量级预估 |
|------|-------------|---------|
| **danmaku-svc** | WebSocket长连接、消息广播 | 单房间10万连接，峰值10万条/秒 |
| **live-svc** | 拉流请求、CDN调度 | 千万级播放请求 |
| **gift-svc** | 送礼扣费、流水写入 | 峰值万级/秒 |
| **wallet-svc** | 资金操作 | 峰值万级/秒 |
| **gateway** | 所有HTTP/WebSocket入口 | 全站流量 |

---

## 五、Redis / MQ 使用明细

### Redis使用

| 服务 | 用途 | 数据结构 |
|------|------|---------|
| user-svc | Session缓存、Token黑名单 | String |
| room-svc | 房间在线人数、热门房间排行 | String + ZSet |
| live-svc | 流地址缓存、播放鉴权Token | String + Hash |
| danmaku-svc | 弹幕限流、房间消息暂存 | String + List |
| gift-svc | 用户余额热数据、礼物库存 | String + Hash |
| wallet-svc | 账户余额热数据 | String |

### 消息队列

| Topic | 生产者 | 消费者 | 用途 |
|-------|--------|--------|------|
| gift-event | gift-svc | danmaku-svc、统计服务 | 送礼广播+统计 |
| live-event | live-svc | room-svc、推荐服务 | 开播/关播事件 |
| danmaku-event | danmaku-svc | 数据分析 | 弹幕落库 |
| user-event | user-svc | 推荐服务 | 用户行为事件 |
| wallet-event | wallet-svc | 对账服务 | 资金变动事件 |

---

## 六、wallet-svc 设计

### 职责边界

- **wallet-svc**：账户余额、扣款/充值、资金流水、对账
- **gift-svc**：礼物逻辑、调用wallet扣钱

### 核心原则

- 所有金额变动必须带 `request_id` 做幂等
- 先扣款再写流水，同一事务
- 不做任何业务判断（不过问为什么扣钱）

### 表结构

```sql
-- 账户表
CREATE TABLE account (
    id BIGINT PRIMARY KEY,
    user_id BIGINT UNIQUE NOT NULL,
    balance BIGINT NOT NULL DEFAULT 0,
    frozen BIGINT NOT NULL DEFAULT 0,
    version BIGINT NOT NULL DEFAULT 0,
    created_at DATETIME,
    updated_at DATETIME
);

-- 资金流水表
CREATE TABLE ledger (
    id BIGINT PRIMARY KEY,
    request_id VARCHAR(64) UNIQUE NOT NULL,
    user_id BIGINT NOT NULL,
    type TINYINT NOT NULL,
    amount BIGINT NOT NULL,
    balance_before BIGINT NOT NULL,
    balance_after BIGINT NOT NULL,
    biz_type VARCHAR(32) NOT NULL,
    biz_id VARCHAR(64),
    created_at DATETIME,
    INDEX idx_user_time (user_id, created_at)
);
```

---

## 七、user-svc 详细设计

### 接口列表

| 接口 | 职责 | 调用方 |
|------|------|--------|
| Register | 手机号注册，返回Token | Gateway |
| Login | 登录验证，签发Token | Gateway |
| RefreshToken | 刷新过期Token | Gateway |
| Logout | 注销，Token加入黑名单 | Gateway |
| GetProfile | 获取用户资料 | 其他所有svc |
| UpdateProfile | 更新昵称/头像/签名 | Gateway |
| GetUserByIds | 批量查询用户 | room/danmaku/gift |
| VerifyToken | 验证Token有效性 | Gateway中间件 |
| Follow | 关注用户 | Gateway |
| Unfollow | 取消关注 | Gateway |
| GetFollowList | 获取关注列表 | Gateway |
| GetFansList | 获取粉丝列表 | Gateway |

### 鉴权方案（JWT + Redis双验证）

- `access_token`: JWT，payload含 `{user_id, exp: 2h}`，存Redis做快速验证
- `refresh_token`: 随机字符串，有效期7天
- access_token过期后，客户端用refresh_token换取新token

**VerifyToken流程：**
1. 检查 Redis blacklist:{token} 是否存在 → 存在则无效
2. 检查 Redis token:{token} 是否存在 → 命中直接返回user_id
3. 未命中则解析JWT验签+过期时间 → 通过则写入Redis并返回
4. 以上都失败则返回无效

### Redis Key设计

| Key Pattern | 类型 | TTL | 用途 |
|-------------|------|-----|------|
| token:access:{token} | String | 2h | 存user_id，验证Token |
| token:blacklist:{token} | String | 等于Token剩余TTL | 登出后黑名单 |
| token:refresh:{token} | String | 7d | 存user_id |
| user:profile:{user_id} | Hash | 30min | 用户资料缓存 |
| ratelogin:{phone} | String | 60s | 登录限流 |
| sms:code:{phone} | String | 5min | 验证码 |

### 数据库表结构

```sql
CREATE TABLE `user` (
    `id` BIGINT PRIMARY KEY,
    `phone` VARCHAR(20) UNIQUE NOT NULL,
    `password_hash` VARCHAR(128) NOT NULL,
    `nickname` VARCHAR(32) NOT NULL DEFAULT '',
    `avatar` VARCHAR(256) NOT NULL DEFAULT '',
    `bio` VARCHAR(200) NOT NULL DEFAULT '',
    `status` TINYINT NOT NULL DEFAULT 1,
    `created_at` DATETIME NOT NULL,
    `updated_at` DATETIME NOT NULL,
    INDEX `idx_phone` (`phone`)
) ENGINE=InnoDB;

CREATE TABLE `user_relation` (
    `id` BIGINT PRIMARY KEY,
    `user_id` BIGINT NOT NULL,
    `follow_id` BIGINT NOT NULL,
    `created_at` DATETIME NOT NULL,
    UNIQUE INDEX `uk_user_follow` (`user_id`, `follow_id`),
    INDEX `idx_follow_id` (`follow_id`)
) ENGINE=InnoDB;
```

---

## 八、user-service 目录结构

```
user-service/
├── api/user/v1/
│   ├── user.proto
│   ├── user.pb.go
│   ├── user_grpc.pb.go
│   └── user_http.pb.go
├── cmd/user/
│   ├── main.go
│   ├── wire.go
│   └── wire_gen.go
├── internal/
│   ├── conf/conf.go
│   ├── server/
│   │   ├── grpc.go
│   │   └── http.go
│   ├── service/user.go
│   ├── biz/
│   │   ├── repo.go
│   │   ├── user.go
│   │   └── relation.go
│   └── data/
│       ├── data.go
│       ├── user.go
│       └── relation.go
├── configs/config.yaml
├── scripts/init.sql
├── go.mod
└── Makefile
```

### Kratos分层职责

| 层 | 职责 | 不做什么 |
|----|------|---------|
| service | 接收Proto请求，调用biz，组装响应 | 不写业务逻辑 |
| biz | 验证码校验、密码比对、Token生成规则 | 不碰数据库/Redis |
| data | MySQL CRUD、Redis读写 | 不做业务判断 |

---

## 九、运行方式

```bash
cd user-service

# 1. 初始化数据库
mysql -u root -p < scripts/init.sql

# 2. 修改配置
vim configs/config.yaml

# 3. 安装依赖
go mod tidy

# 4. 运行服务
go run ./cmd/user -conf ./configs/config.yaml
```

### API端点

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /v1/auth/register | 注册 |
| POST | /v1/auth/login | 登录 |
| POST | /v1/auth/refresh | 刷新Token |
| POST | /v1/auth/logout | 登出 |
| POST | /v1/auth/verify | 验证Token |
| GET | /v1/users/{user_id} | 获取用户信息 |
| PUT | /v1/users/{user_id} | 更新用户信息 |
| POST | /v1/users/batch | 批量获取用户 |
| POST | /v1/users/{user_id}/follow | 关注 |
| POST | /v1/users/{user_id}/unfollow | 取消关注 |
| GET | /v1/users/{user_id}/following | 关注列表 |
| GET | /v1/users/{user_id}/fans | 粉丝列表 |

---

## 十、边界划分原则

- **room-svc只管房间元数据和状态**，不涉及流媒体
- **live-svc只管流的生命周期**，不关心房间业务
- **danmaku-svc是纯消息通道**，不做扣费/鉴权（调用其他服务）
- **gift-svc是礼物域**，负责送礼逻辑，调用wallet扣钱
- **wallet-svc是资金域**，所有金额变动必须在这里，幂等+强一致
- **user-svc是身份域**，其他服务通过user_id查询，不冗余用户数据
