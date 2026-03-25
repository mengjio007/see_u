# SeeU 直播平台 - Docker 部署指南

## 系统要求

- Docker >= 20.10
- Docker Compose >= 2.0
- 可用内存 >= 4GB
- 可用磁盘空间 >= 10GB

## 快速启动

### Linux/macOS

```bash
# 添加执行权限
chmod +x start.sh stop.sh logs.sh

# 启动所有服务
./start.sh

# 查看日志
./logs.sh gateway
./logs.sh user-service

# 停止服务
./stop.sh
```

### Windows

```cmd
# 启动所有服务
start.bat

# 停止服务
stop.bat

# 查看日志
docker-compose logs -f [service_name]
```

## 服务端口

| 服务 | HTTP端口 | gRPC端口 | 说明 |
|------|----------|----------|------|
| gateway | 8080 | - | API网关 |
| user-service | 8000 | 9000 | 用户服务 |
| room-service | 8001 | 9001 | 直播间服务 |
| live-service | 8002 | 9002 | 流媒体服务 |
| danmaku-service | - | 9003 | 弹幕服务 |
| wallet-service | - | 9005 | 钱包服务 |
| gift-service | - | 9004 | 礼物服务 |
| im-service | - | 9006 | 即时通讯服务 |
| mysql | 3306 | - | MySQL数据库 |
| redis | 6379 | - | Redis缓存 |

## API 端点

### 用户服务

```bash
# 注册
curl -X POST http://localhost:8080/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800000001","password":"123456"}'

# 登录
curl -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800000001","password":"123456"}'

# 获取用户信息
curl http://localhost:8080/v1/users/1
```

### 直播间服务

```bash
# 获取房间列表
curl http://localhost:8080/v1/rooms

# 获取房间详情
curl http://localhost:8080/v1/rooms/1

# 开播
curl -X POST http://localhost:8080/v1/rooms/1/start \
  -H "Content-Type: application/json" \
  -d '{"owner_id":1}'

# 进入房间
curl -X POST http://localhost:8080/v1/rooms/1/enter \
  -H "Content-Type: application/json" \
  -d '{"user_id":2}'
```

### 礼物服务

```bash
# 获取礼物列表
curl http://localhost:8080/v1/gifts

# 送礼
curl -X POST http://localhost:8080/v1/gifts/send \
  -H "Content-Type: application/json" \
  -d '{"room_id":1,"to_user_id":1,"gift_id":1,"count":1}'
```

### 即时通讯

```bash
# 发送消息
curl -X POST http://localhost:8080/v1/im/send \
  -H "Content-Type: application/json" \
  -d '{"to_user_id":1,"content":"你好","type":1}'

# 获取会话列表
curl http://localhost:8080/v1/im/conversations

# 获取通知
curl http://localhost:8080/v1/im/notifications
```

## 数据库

### 连接信息

- Host: localhost
- Port: 3306
- User: root
- Password: root123

### 数据库列表

| 数据库 | 说明 |
|--------|------|
| see_u_user | 用户数据 |
| see_u_room | 直播间数据 |
| see_u_live | 流媒体数据 |
| see_u_wallet | 钱包数据 |
| see_u_gift | 礼物数据 |
| see_u_im | 即时通讯数据 |

## 测试数据

系统自动初始化以下测试数据：

### 用户
- 用户1: 13800000001 (主播小王)
- 用户2: 13800000002 (观众小李)
- 用户3: 13800000003 (观众小张)

### 钱包余额
- 每个用户: 100元 (10000分)

### 礼物
- 鲜花: 0.1元
- 棒棒糖: 0.5元
- 啤酒: 1元
- 火箭: 10元
- 跑车: 50元
- 飞机: 100元
- 游艇: 500元
- 城堡: 1000元

## 常见问题

### 1. 端口被占用

修改 `docker-compose.yml` 中的端口映射：

```yaml
user-service:
  ports:
    - "8010:8000"  # 改为8010
    - "9010:9000"  # 改为9010
```

### 2. 服务启动失败

查看日志排查问题：

```bash
docker-compose logs [service_name]
```

### 3. 数据库连接失败

确保MySQL服务已启动并健康：

```bash
docker-compose ps mysql
docker-compose logs mysql
```

### 4. 清理所有数据

```bash
docker-compose down -v
```

## 开发模式

如果需要本地开发，可以只启动基础设施：

```bash
# 只启动MySQL和Redis
docker-compose up -d mysql redis

# 本地运行服务
cd user-service && go run ./cmd/user -conf ./configs/config.yaml
```

## 目录结构

```
see_u/
├── docker-compose.yml      # Docker Compose配置
├── start.sh/start.bat      # 启动脚本
├── stop.sh/stop.bat        # 停止脚本
├── logs.sh                 # 日志查看脚本
├── scripts/
│   └── init.sql            # 数据库初始化脚本
├── user-service/
│   ├── Dockerfile
│   └── ...
├── room-service/
│   ├── Dockerfile
│   └── ...
└── ...
```
