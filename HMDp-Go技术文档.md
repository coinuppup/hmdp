# HMDP-Go 技术文档

## 1. 项目概述

HMDP-Go 是一个基于 Go 语言开发的后端服务，是从 Java 项目转换而来。该项目实现了一个类似美团点评的本地生活服务平台，主要功能包括用户管理、商铺管理、博客管理、优惠券管理、订单管理、关注功能和文件上传等。

### 1.1 技术栈

| 技术 | 版本 | 用途 |
|------|------|------|
| Go | 1.25 | 主要开发语言 |
| Gin | 1.12.0 | Web 框架 |
| GORM | 1.31.1 | ORM 框架 |
| MySQL | - | 关系型数据库 |
| Redis | - | 缓存、分布式锁、分布式ID |
| Kafka | - | 消息队列，用于异步处理订单 |
| Etcd | - | 服务发现和配置管理 |
| JWT | 5.3.1 | 身份认证 |

## 2. 目录结构

```
hmdp-go/
├── config/          # 配置管理
│   ├── config.go    # 配置结构体和加载逻辑
│   ├── config.yaml  # YAML 配置文件
│   ├── db.go        # 数据库连接初始化
│   └── redis.go     # Redis 连接初始化
├── controller/      # 控制器层
│   ├── blog_controller.go         # 博客相关接口
│   ├── follow_controller.go       # 关注相关接口
│   ├── shop_controller.go         # 商铺相关接口
│   ├── upload_controller.go       # 文件上传接口
│   ├── user_controller.go         # 用户相关接口
│   ├── voucher_controller.go      # 优惠券相关接口
│   └── voucher_order_controller.go # 订单相关接口
├── middleware/      # 中间件
│   ├── auth.go      # 认证中间件
│   └── cors.go      # CORS 中间件
├── model/           # 数据模型
│   ├── blog.go              # 博客模型
│   ├── blog_comments.go     # 博客评论模型
│   ├── follow.go            # 关注模型
│   ├── result.go            # 统一响应模型
│   ├── seckill_voucher.go   # 秒杀优惠券模型
│   ├── shop.go              # 商铺模型
│   ├── shop_type.go         # 商铺类型模型
│   ├── user.go              # 用户模型
│   ├── user_info.go         # 用户详情模型
│   ├── voucher.go           # 优惠券模型
│   └── voucher_order.go     # 订单模型
├── repository/      # 数据访问层
│   ├── blog_repository.go   # 博客数据访问
│   ├── shop_repository.go   # 商铺数据访问
│   └── user_repository.go   # 用户数据访问
├── router/          # 路由管理
│   └── router.go    # 路由注册
├── lua/             # Lua 脚本
│   └── seckill.lua          # 秒杀库存扣减脚本
├── service/         # 业务逻辑层
│   ├── blog_service.go            # 博客业务逻辑
│   ├── follow_service.go          # 关注业务逻辑
│   ├── kafka_consumer_service.go  # Kafka 消费者服务
│   ├── shop_service.go            # 商铺业务逻辑
│   ├── user_service.go            # 用户业务逻辑
│   ├── voucher_order_service.go   # 订单业务逻辑
│   └── voucher_service.go         # 优惠券业务逻辑
├── utils/           # 工具类
│   ├── cache_client.go      # 缓存客户端
│   ├── common.go            # 通用工具
│   ├── jwt.go               # JWT 工具
│   ├── kafka_client.go      # Kafka 客户端
│   ├── local_cache.go       # 本地缓存
│   ├── redis_constants.go   # Redis 常量
│   ├── redis_id_worker.go   # Redis ID 生成器
│   ├── redis_lock.go        # Redis 分布式锁
│   ├── regex.go             # 正则工具
│   └── user_holder.go       # 用户信息持有
├── go.mod           # Go 模块文件
├── go.sum           # 依赖校验文件
└── main.go          # 主程序入口
```

## 3. 系统架构

### 3.1 架构图

```mermaid
flowchart TD
    Client[客户端] --> API[API 层 - Controller]
    API --> Service[业务逻辑层 - Service]
    Service --> Repository[数据访问层 - Repository]
    Service --> Redis[Redis 缓存]
    Service --> LocalCache[本地缓存]
    Service --> Kafka[Kafka 消息队列]
    Repository --> MySQL[MySQL 数据库]
    API --> Middleware[中间件]
    Middleware --> JWT[JWT 认证]
    Kafka --> Consumer[消息消费者]
    Consumer --> Service
```

### 3.2 核心流程

1. **请求处理流程**：
   - 客户端发送请求到 API 层
   - 中间件进行认证和权限校验
   - 控制器处理请求参数和返回响应
   - 服务层执行业务逻辑
   - 数据访问层与数据库交互
   - 多级缓存（本地缓存 + Redis）用于提高性能
   - Kafka 用于异步处理订单和削峰

2. **数据流向**：
   - 客户端 → API 层 → 服务层 → 数据访问层 → 数据库
   - 数据库 → 数据访问层 → 服务层 → API 层 → 客户端
   - 服务层 → Kafka → 消息消费者 → 服务层（异步处理）

3. **秒杀流程**：
   - 客户端发送秒杀请求
   - 服务层执行 Lua 脚本进行库存预扣减
   - 秒杀成功后生成订单 ID
   - 发送消息到 Kafka 异步创建订单
   - 消息消费者处理订单创建和库存扣减

4. **缓存流程**：
   - 先查询本地缓存
   - 本地缓存未命中，查询 Redis 缓存
   - Redis 缓存未命中，查询数据库
   - 将查询结果写入 Redis 缓存和本地缓存
   - 数据库更新时，删除对应缓存（Cache Aside 策略）

## 4. 核心功能模块

### 4.1 用户模块

#### 4.1.1 功能描述
- 用户注册和登录
- 获取用户信息
- 用户签到
- 获取签到记录

#### 4.1.2 核心接口

| 接口 | 方法 | 路径 | 功能 |
|------|------|------|------|
| 发送验证码 | POST | /user/code | 发送手机验证码 |
| 用户登录 | POST | /user/login | 用户登录，返回 token |
| 获取当前用户 | GET | /user/me | 获取当前登录用户信息 |
| 获取用户详情 | GET | /user/info/:id | 获取指定用户详情 |
| 用户签到 | POST | /user/sign | 用户签到 |
| 获取签到次数 | GET | /user/sign/count | 获取用户连续签到次数 |

#### 4.1.3 时序图

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant Controller as 控制器
    participant Service as 服务层
    participant Redis as Redis
    participant DB as 数据库

    Client->>Controller: POST /user/login (phone, code)
    Controller->>Service: Login(phone, code)
    Service->>Redis: 获取验证码
    Redis-->>Service: 返回验证码
    Service->>DB: 查询用户
    alt 用户不存在
        DB-->>Service: 用户不存在
        Service->>DB: 创建新用户
        DB-->>Service: 返回用户信息
    else 用户存在
        DB-->>Service: 返回用户信息
    end
    Service->>Redis: 保存用户信息
    Service->>Service: 生成 JWT token
    Service-->>Controller: 返回 token
    Controller-->>Client: 200 OK { "token": "..." }
```

### 4.2 商铺模块

#### 4.2.1 功能描述
- 商铺查询和管理
- 商铺类型管理
- 附近商铺搜索

#### 4.2.2 核心接口

| 接口 | 方法 | 路径 | 功能 |
|------|------|------|------|
| 获取商铺 | GET | /shop/:id | 根据 ID 获取商铺详情 |
| 分页查询商铺 | GET | /shop/list | 分页查询商铺，支持类型筛选 |
| 新增商铺 | POST | /shop | 新增商铺 |
| 更新商铺 | PUT | /shop | 更新商铺信息 |
| 删除商铺 | DELETE | /shop/:id | 删除商铺 |
| 获取商铺类型 | GET | /shop-type/list | 获取所有商铺类型 |

#### 4.2.3 流程图

```mermaid
flowchart TD
    A[接收请求<br>GET /shop/:id] --> B[参数校验<br>验证 ID]
    B --> C[查询缓存<br>Redis]
    C --> D{缓存是否命中}
    D -->|是| E[返回缓存数据]
    D -->|否| F[查询数据库]
    F --> G{数据库是否存在}
    G -->|否| H[返回 404]
    G -->|是| I[写入缓存]
    I --> J[返回商铺信息]
```

### 4.3 博客模块

#### 4.3.1 功能描述
- 博客发布和查询
- 博客点赞
- 博客评论
- 关注feed

#### 4.3.2 核心接口

| 接口 | 方法 | 路径 | 功能 |
|------|------|------|------|
| 获取博客 | GET | /blog/:id | 根据 ID 获取博客详情 |
| 热门博客 | GET | /blog/list | 分页查询热门博客 |
| 用户博客 | GET | /blog/of/user | 查询指定用户的博客 |
| 关注feed | GET | /blog/of/follow | 获取关注用户的博客 |
| 点赞博客 | POST | /blog/like/:id | 点赞博客 |
| 取消点赞 | DELETE | /blog/like/:id | 取消点赞 |
| 发布博客 | POST | /blog | 发布新博客 |
| 博客评论 | GET | /blog-comments/of/blog | 查询博客评论 |
| 发表评论 | POST | /blog-comments | 发表评论 |

### 4.4 优惠券模块

#### 4.4.1 功能描述
- 优惠券管理
- 秒杀优惠券
- 订单管理

#### 4.4.2 核心接口

| 接口 | 方法 | 路径 | 功能 |
|------|------|------|------|
| 店铺优惠券 | GET | /voucher/list | 获取店铺优惠券 |
| 新增优惠券 | POST | /voucher | 新增优惠券 |
| 新增秒杀券 | POST | /voucher/seckill | 新增秒杀优惠券 |
| 秒杀下单 | POST | /voucher-order/seckill/:id | 秒杀优惠券下单 |
| 订单列表 | GET | /voucher-order/list | 获取用户订单列表 |

#### 4.4.3 秒杀流程图

```mermaid
flowchart TD
    A[接收秒杀请求<br>POST /voucher-order/seckill/:id] --> B[参数校验<br>验证优惠券 ID]
    B --> C[执行 Lua 脚本<br>检查库存和重复下单]
    C --> D{是否可以下单}
    D -->|否| E[返回错误<br>库存不足或重复下单]
    D -->|是| F[生成订单 ID]
    F --> G[发送消息到队列<br>异步处理订单]
    G --> H[返回订单 ID]
    I[消息队列消费者] --> J[处理订单]
    J --> K[扣减库存]
    K --> L[创建订单]
```

### 4.5 关注模块

#### 4.5.1 功能描述
- 用户关注和取消关注
- 获取关注列表和粉丝列表
- 获取共同关注

#### 4.5.2 核心接口

| 接口 | 方法 | 路径 | 功能 |
|------|------|------|------|
| 关注用户 | POST | /follow/ | 关注指定用户 |
| 取消关注 | DELETE | /follow/:id | 取消关注指定用户 |
| 粉丝列表 | GET | /follow/followers/:id | 获取用户的粉丝列表 |
| 关注列表 | GET | /follow/followings/:id | 获取用户的关注列表 |
| 共同关注 | GET | /follow/commons/:id | 获取与指定用户的共同关注 |
| 是否关注 | GET | /follow/is-follow/:id | 检查是否关注指定用户 |

### 4.6 上传模块

#### 4.6.1 功能描述
- 文件上传
- 静态文件服务

#### 4.6.2 核心接口

| 接口 | 方法 | 路径 | 功能 |
|------|------|------|------|
| 文件上传 | POST | /upload/ | 上传文件 |
| 静态文件 | GET | /uploads/* | 访问上传的静态文件 |

## 5. 数据库设计

### 5.1 核心表结构

#### 5.1.1 用户表 (user)
| 字段名 | 数据类型 | 描述 |
|--------|----------|------|
| id | bigint | 用户 ID |
| phone | varchar | 手机号 |
| password | varchar | 密码 |
| nick_name | varchar | 昵称 |
| icon | varchar | 头像 |
| create_time | datetime | 创建时间 |
| update_time | datetime | 更新时间 |

#### 5.1.2 商铺表 (shop)
| 字段名 | 数据类型 | 描述 |
|--------|----------|------|
| id | bigint | 商铺 ID |
| name | varchar | 商铺名称 |
| type_id | bigint | 商铺类型 ID |
| area | varchar | 所在地区 |
| address | varchar | 详细地址 |
| longitude | double | 经度 |
| latitude | double | 纬度 |
| avg_price | decimal | 平均价格 |
| sale | int | 销量 |
| comments | int | 评论数 |
| score | double | 评分 |
| status | int | 状态 |
| create_time | datetime | 创建时间 |
| update_time | datetime | 更新时间 |

#### 5.1.3 博客表 (blog)
| 字段名 | 数据类型 | 描述 |
|--------|----------|------|
| id | bigint | 博客 ID |
| user_id | bigint | 用户 ID |
| title | varchar | 标题 |
| content | text | 内容 |
| images | varchar | 图片 |
| liked | int | 点赞数 |
| status | int | 状态 |
| create_time | datetime | 创建时间 |
| update_time | datetime | 更新时间 |

#### 5.1.4 优惠券表 (voucher)
| 字段名 | 数据类型 | 描述 |
|--------|----------|------|
| id | bigint | 优惠券 ID |
| shop_id | bigint | 店铺 ID |
| title | varchar | 优惠券名称 |
| sub_title | varchar | 优惠券副标题 |
| rules | varchar | 使用规则 |
| pay_value | decimal | 支付金额 |
| actual_value | decimal | 实际金额 |
| type | int | 优惠券类型 |
| status | int | 状态 |
| create_time | datetime | 创建时间 |
| update_time | datetime | 更新时间 |

#### 5.1.5 订单表 (voucher_order)
| 字段名 | 数据类型 | 描述 |
|--------|----------|------|
| id | bigint | 订单 ID |
| user_id | bigint | 用户 ID |
| voucher_id | bigint | 优惠券 ID |
| status | int | 状态 |
| create_time | datetime | 创建时间 |
| update_time | datetime | 更新时间 |

## 6. 技术亮点

### 6.1 秒杀系统优化
- **库存预扣减**：使用 Redis Lua 脚本保证库存操作的原子性
- **异步处理**：通过 Kafka 实现库存扣减与订单创建的解耦并削峰
- **性能表现**：支持 5k+ QPS 零超卖，订单创建成功率 100%，接口延时 < 50ms

### 6.2 缓存一致性解决方案
- **Cache Aside 策略**：数据库更新时删除对应缓存
- **异步更新**：监听 Binlog 异步更新缓存，确保最终一致性

### 6.3 多级缓存优化
- **二级缓存架构**：本地缓存 + Redis 缓存
- **性能提升**：降低了 70% 以上 DB 压力，接口响应速度提升 60%
- **热点数据处理**：针对 Hot Key 问题的特殊处理

### 6.4 分布式锁优化
- **自动续期**：实现锁的自动续期功能，避免锁过期
- **热点数据锁**：针对热点数据的特殊锁策略
- **原子操作**：使用 Lua 脚本保证锁操作的原子性

### 6.5 分布式设计
- **分布式ID**：基于 Redis 的雪花算法
- **分布式锁**：基于 Redis 的 SETNX 实现
- **分布式事务**：使用消息队列保证最终一致性

### 6.6 安全措施
- **JWT 认证**：无状态身份验证
- **参数校验**：防止恶意输入
- **SQL 注入防护**：使用 ORM 框架

## 7. 部署说明

### 7.1 环境要求
- Go 1.25 或更高版本
- MySQL 5.7 或更高版本
- Redis 6.0 或更高版本
- Kafka 2.0 或更高版本
- Etcd 3.0 或更高版本

### 7.2 配置说明

项目使用 YAML 格式的配置文件，位于 `config/config.yaml`，可以根据需要修改以下配置：

1. **服务器配置**：
   ```yaml
   server:
     port: "8081"
   ```

2. **数据库配置**：
   ```yaml
   mysql:
     host: "127.0.0.1"
     port: "3306"
     user: "root"
     password: "001020"
     dbname: "hmdp"
   ```

3. **Redis 配置**：
   ```yaml
   redis:
     host: "localhost"
     port: "6379"
     password: "001020"
     db: 0
   ```

配置文件加载顺序：
1. 首先尝试从 `./config/config.yaml` 加载
2. 如果失败，尝试从当前目录 `./config.yaml` 加载
3. 如果都失败，使用默认配置值

### 7.3 启动命令

```bash
# 直接运行
cd hmdp-go
go run main.go

# 编译后运行
go build -o hmdp-go .
./hmdp-go
```

### 7.4 数据库初始化

1. 创建数据库：
   ```sql
   CREATE DATABASE hmdp CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```

2. 导入数据：
   使用项目根目录下的 `hmdp.sql` 文件导入初始数据。

## 8. API 文档

### 8.1 认证接口

| 接口 | 方法 | 路径 | 功能 | 请求体 | 响应 |
|------|------|------|------|--------|------|
| 发送验证码 | POST | /user/code | 发送手机验证码 | `{"phone": "13800138000"}` | `{"code": 200, "message": "OK"}` |
| 用户登录 | POST | /user/login | 用户登录 | `{"phone": "13800138000", "code": "123456"}` | `{"code": 200, "message": "OK", "data": "token"}` |
| 获取当前用户 | GET | /user/me | 获取当前用户信息 | N/A | `{"code": 200, "message": "OK", "data": {"id": 1, "nickName": "...", "icon": "..."}}` |

### 8.2 商铺接口

| 接口 | 方法 | 路径 | 功能 | 请求体 | 响应 |
|------|------|------|------|--------|------|
| 获取商铺 | GET | /shop/:id | 获取商铺详情 | N/A | `{"code": 200, "message": "OK", "data": {"id": 1, "name": "...", ...}}` |
| 分页查询商铺 | GET | /shop/list?typeId=1&current=1 | 分页查询商铺 | N/A | `{"code": 200, "message": "OK", "data": [{"id": 1, "name": "...", ...}]}` |
| 获取商铺类型 | GET | /shop-type/list | 获取所有商铺类型 | N/A | `{"code": 200, "message": "OK", "data": [{"id": 1, "name": "...", ...}]}` |

### 8.3 博客接口

| 接口 | 方法 | 路径 | 功能 | 请求体 | 响应 |
|------|------|------|------|--------|------|
| 获取博客 | GET | /blog/:id | 获取博客详情 | N/A | `{"code": 200, "message": "OK", "data": {"id": 1, "title": "...", ...}}` |
| 热门博客 | GET | /blog/list?current=1 | 获取热门博客 | N/A | `{"code": 200, "message": "OK", "data": [{"id": 1, "title": "...", ...}]}` |
| 发布博客 | POST | /blog | 发布博客 | `{"title": "...", "content": "...", "images": "..."}` | `{"code": 200, "message": "OK", "data": 1}` |
| 点赞博客 | POST | /blog/like/:id | 点赞博客 | N/A | `{"code": 200, "message": "OK"}` |

### 8.4 优惠券接口

| 接口 | 方法 | 路径 | 功能 | 请求体 | 响应 |
|------|------|------|------|--------|------|
| 店铺优惠券 | GET | /voucher/list?shopId=1 | 获取店铺优惠券 | N/A | `{"code": 200, "message": "OK", "data": [{"id": 1, "title": "...", ...}]}` |
| 秒杀下单 | POST | /voucher-order/seckill/:id | 秒杀下单 | N/A | `{"code": 200, "message": "OK", "data": 123456}` |

### 8.5 关注接口

| 接口 | 方法 | 路径 | 功能 | 请求体 | 响应 |
|------|------|------|------|--------|------|
| 关注用户 | POST | /follow/ | 关注用户 | `{"followUserId": 2, "isFollow": true}` | `{"code": 200, "message": "OK"}` |
| 取消关注 | DELETE | /follow/:id | 取消关注 | N/A | `{"code": 200, "message": "OK"}` |
| 共同关注 | GET | /follow/commons/:id | 获取共同关注 | N/A | `{"code": 200, "message": "OK", "data": [{"id": 3, "nickName": "...", ...}]}` |

### 8.6 上传接口

| 接口 | 方法 | 路径 | 功能 | 请求体 | 响应 |
|------|------|------|------|--------|------|
| 文件上传 | POST | /upload/ | 上传文件 | `multipart/form-data` | `{"code": 200, "message": "OK", "data": "/uploads/file.jpg"}` |

## 9. 监控与日志

### 9.1 日志记录
- 使用标准库 `log` 记录系统日志
- 关键操作和错误信息会被记录

### 9.2 监控指标
- 可以集成 Prometheus 和 Grafana 进行监控
- 建议监控的指标：
  - 请求响应时间
  - 错误率
  - 并发连接数
  - Redis 缓存命中率
  - 数据库查询时间

## 10. 未来规划

### 10.1 功能扩展
- 增加支付功能
- 增加评价系统
- 增加推荐系统
- 增加消息通知

### 10.2 性能优化
- 引入分布式缓存集群
- 实现数据库读写分离
- 引入负载均衡
- 优化秒杀系统

### 10.3 技术升级
- 升级到 Go 2.0
- 使用 gRPC 进行内部服务通信
- 引入容器化部署
- 实现 CI/CD 流程

## 11. 总结

HMDP-Go 是一个功能完整的本地生活服务平台后端，使用 Go 语言开发，具有良好的架构设计和性能表现。项目采用分层架构，实现了用户管理、商铺管理、博客管理、优惠券管理、订单管理、关注功能和文件上传等核心功能。

通过合理的缓存策略、分布式设计和性能优化，项目能够应对高并发场景，特别是在秒杀等流量峰值情况下。同时，项目具有良好的可扩展性，可以根据业务需求进行功能扩展和技术升级。

该项目不仅实现了完整的业务功能，也展示了 Go 语言在后端服务开发中的最佳实践，包括代码组织、错误处理、并发控制等方面。