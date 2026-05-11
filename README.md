# 内部配置中心与灰度开关系统 (MVP)

一个基于 Go + Gin + PostgreSQL + GORM 的配置中心 MVP 版本。

## 功能特性

- **版本快照**: 每次发布生成不可变的配置版本快照
- **简单审批状态机**: 草稿 → 发布申请 → 审批 → 发布
- **灰度规则**: 支持 user_id 白名单灰度
- **回滚机制**: 回滚时创建新版本，不覆盖历史

## 技术栈

- **Go**: 1.23
- **Gin**: 1.9.1
- **PostgreSQL**: 15
- **GORM**: 1.25.5
- **JWT**: 认证

## 快速开始

### 使用 Dockerfile (推荐)

**前置条件**: 确保 Docker 已安装并运行。

```bash
# 进入项目目录
cd /Users/wen/workspace/字节项目/docker-question/056_config-center-feature-flag-system

# 构建镜像
docker build -t config-center .

# 运行容器
docker run -d -p 18056:8080 --name docker-question-056 config-center

# 查看容器状态
docker ps

# 查看容器日志
docker logs -f docker-question-056

# 停止并删除容器
docker stop docker-question-056 && docker rm docker-question-056
```

**服务地址**:
- API: http://localhost:18056

### 本地运行

需要先安装 Go 1.23 和 PostgreSQL。

```bash
# 1. 复制环境变量
cp .env.example .env

# 2. 修改 .env 中的数据库连接信息
# DB_HOST=localhost
# DB_PORT=5432 (或你的 PostgreSQL 端口)
# DB_USER=postgres
# DB_PASSWORD=postgres
# DB_NAME=config_center

# 3. 创建数据库
# 在 PostgreSQL 中执行: CREATE DATABASE config_center;

# 4. 安装依赖
go mod tidy

# 5. 运行迁移和 seed 数据
RUN_MIGRATIONS=true RUN_SEED=true go run main.go

# 6. 普通运行 (后续启动)
go run main.go
```

## 测试账号

| 用户名 | 密码 | 角色 | 权限 |
|--------|------|------|------|
| admin | admin123 | admin | 管理员，可审批发布 |
| developer | dev123 | developer | 开发者，可创建应用和配置 |

## Seed 数据

服务启动后自动创建以下数据:

- **应用**: 电商营销系统
  - app_key: `ecommerce-marketing-app-key-123456`
- **配置项 1**: `feature.new_user_coupon` (boolean: true)
- **配置项 2**: `feature.618_promotion` (string: "active")
- **已发布版本**: version 1

## API 接口

所有管理接口需要在 Header 中携带 JWT Token:
```
Authorization: Bearer <token>
```

客户端拉取配置需要 app_key:
```
X-App-Key: <app_key>
# 或通过 query 参数
?app_key=<app_key>
```

---

### 1. 登录

获取 JWT Token，有效期 24 小时。

```bash
curl -X POST http://localhost:18056/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

**响应示例**:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": 1,
    "username": "admin",
    "role": "admin"
  }
}
```

---

### 2. 创建应用

```bash
curl -X POST http://localhost:18056/api/v1/applications \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "name": "我的新应用"
  }'
```

> 系统会自动生成唯一的 app_key。

---

### 3. 应用列表

```bash
curl -X GET http://localhost:18056/api/v1/applications \
  -H "Authorization: Bearer <token>"
```

> admin 可看到所有应用，普通用户只能看到自己创建的应用。

---

### 4. 创建配置草稿

```bash
curl -X POST http://localhost:18056/api/v1/applications/1/configs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "key": "feature.marketing_switch",
    "value_type": "boolean",
    "value": "true",
    "description": "营销活动开关",
    "gray_rule": {
      "user_id_whitelist": ["1001", "1002", "1003"]
    }
  }'
```

**参数说明**:
- `value_type`: 支持 `boolean` 和 `string` 两种类型
- `gray_rule`: 可选，灰度规则。仅支持 `user_id_whitelist` 格式

---

### 5. 更新配置草稿

> ⚠️ 只能更新状态为 `draft` 的配置。已发布的配置不能直接修改。

```bash
curl -X PUT http://localhost:18056/api/v1/applications/1/configs/3 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "value": "false",
    "description": "营销活动开关-已修改",
    "gray_rule": {
      "user_id_whitelist": ["1001", "1002"]
    }
  }'
```

---

### 6. 配置列表

```bash
# 全部配置
curl -X GET http://localhost:18056/api/v1/applications/1/configs \
  -H "Authorization: Bearer <token>"

# 仅草稿
curl -X GET "http://localhost:18056/api/v1/applications/1/configs?status=draft" \
  -H "Authorization: Bearer <token>"

# 仅已发布
curl -X GET "http://localhost:18056/api/v1/applications/1/configs?status=published" \
  -H "Authorization: Bearer <token>"
```

---

### 7. 创建发布申请

将所有 `draft` 状态的配置提交审批。

```bash
curl -X POST http://localhost:18056/api/v1/applications/1/publish-requests \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "title": "发布营销开关配置",
    "description": "包含新的营销活动开关"
  }'
```

> 注意: 同一应用同一时间只能有一个待审批的发布申请。

---

### 8. 审批发布 (需要 admin 角色)

```bash
# 批准
curl -X POST http://localhost:18056/api/v1/publish-requests/1/approve \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin_token>" \
  -d '{
    "approved": true
  }'

# 拒绝
curl -X POST http://localhost:18056/api/v1/publish-requests/1/approve \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin_token>" \
  -d '{
    "approved": false
  }'
```

> 批准后系统会:
> 1. 将所有 draft 配置状态改为 published
> 2. 创建新的配置版本 (config_versions)
> 3. 标记新版本为 is_current=true

---

### 9. 客户端拉取配置

使用 app_key 拉取当前生效的配置。

```bash
# 不带 user_id (获取全量配置，不含灰度限制的配置)
curl -X GET "http://localhost:18056/api/v1/client/config" \
  -H "X-App-Key: ecommerce-marketing-app-key-123456"

# 带 user_id (用于灰度判断，白名单用户能看到灰度配置)
curl -X GET "http://localhost:18056/api/v1/client/config?user_id=1001" \
  -H "X-App-Key: ecommerce-marketing-app-key-123456"
```

**响应示例**:
```json
{
  "version": 2,
  "configs": [
    {
      "key": "feature.new_user_coupon",
      "value_type": "boolean",
      "value": "true"
    },
    {
      "key": "feature.marketing_switch",
      "value_type": "boolean",
      "value": "true"
    }
  ],
  "created_at": "2026-05-02T01:36:36.397116Z"
}
```

---

### 10. 版本列表

```bash
curl -X GET http://localhost:18056/api/v1/applications/1/versions \
  -H "Authorization: Bearer <token>"
```

**响应示例**:
```json
[
  {
    "id": 2,
    "application_id": 1,
    "version": 2,
    "is_current": true,
    "published_by": 1,
    "created_at": "2026-05-02T01:36:36.397116Z"
  },
  {
    "id": 1,
    "application_id": 1,
    "version": 1,
    "is_current": false,
    "published_by": 1,
    "created_at": "2026-05-02T01:35:08.016233Z"
  }
]
```

---

### 11. 回滚版本

> ⚠️ 回滚不是删除版本，而是**创建新版本**，将配置快照恢复到指定版本的状态。

```bash
# 回滚到 id=1 的版本 (即 version 1)
curl -X POST http://localhost:18056/api/v1/versions/1/rollback \
  -H "Authorization: Bearer <token>"
```

**响应示例**:
```json
{
  "message": "Rollback successful",
  "rollback_from": 1,
  "new_version": 3,
  "version": {
    "id": 3,
    "version": 3,
    "is_current": true
  }
}
```

---

### 12. 审计日志 (需要 admin 角色)

```bash
# 分页查询
curl -X GET "http://localhost:18056/api/v1/audit-logs?page=1&page_size=20" \
  -H "Authorization: Bearer <admin_token>"

# 按操作类型筛选
curl -X GET "http://localhost:18056/api/v1/audit-logs?action=publish_config" \
  -H "Authorization: Bearer <admin_token>"

# 按资源类型筛选
curl -X GET "http://localhost:18056/api/v1/audit-logs?resource_type=config_version" \
  -H "Authorization: Bearer <admin_token>"

# 按用户筛选
curl -X GET "http://localhost:18056/api/v1/audit-logs?user_id=1" \
  -H "Authorization: Bearer <admin_token>"
```

---

### 13. 灰度命中测试

测试某个 user_id 是否能命中特定配置的灰度规则。

```bash
# 命中的用户 (在白名单中)
curl -X GET "http://localhost:18056/api/v1/configs/3/gray-test?user_id=1001" \
  -H "Authorization: Bearer <token>"

# 未命中的用户 (不在白名单中)
curl -X GET "http://localhost:18056/api/v1/configs/3/gray-test?user_id=9999" \
  -H "Authorization: Bearer <token>"
```

**命中响应**:
```json
{
  "hit": true,
  "message": "User is in whitelist, config is effective",
  "gray_rule": {
    "user_id_whitelist": ["1001", "1002", "1003"]
  },
  "user_id": "1001"
}
```

**未命中响应**:
```json
{
  "hit": false,
  "message": "User is not in whitelist, config is not effective",
  "gray_rule": {
    "user_id_whitelist": ["1001", "1002", "1003"]
  },
  "user_id": "9999"
}
```

---

## 端到端验收步骤

以下步骤按顺序执行，验证完整业务闭环。

### 前置准备

确保 Docker 已启动，然后:

```bash
cd /Users/wen/workspace/字节项目/docker-question/056_config-center-feature-flag-system

# 构建并运行
docker build -t config-center .
docker run -d -p 18056:8080 --name docker-question-056 config-center

# 等待服务启动 (约 15 秒)
sleep 15
```

---

### 步骤 1: 登录获取 Token

```bash
# 登录并保存 token
LOGIN_RESPONSE=$(curl -s -X POST http://localhost:18056/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}')

echo "登录响应: $LOGIN_RESPONSE"

# 提取 token
TOKEN=$(echo "$LOGIN_RESPONSE" | sed 's/.*"token":"\([^"]*\)".*/\1/')
echo "Token: $TOKEN"
```

---

### 步骤 2: 查看应用列表

```bash
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:18056/api/v1/applications
```

预期结果: 能看到 `电商营销系统` (id=1)。

---

### 步骤 3: 创建营销开关草稿

```bash
curl -s -X POST http://localhost:18056/api/v1/applications/1/configs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "key": "feature.marketing_switch",
    "value_type": "boolean",
    "value": "true",
    "description": "营销活动总开关"
  }'
```

预期结果: 创建成功，`status` 为 `draft`。

---

### 步骤 4: 查看草稿配置

```bash
curl -s -H "Authorization: Bearer $TOKEN" "http://localhost:18056/api/v1/applications/1/configs?status=draft"
```

预期结果: 能看到刚创建的 `feature.marketing_switch`。

---

### 步骤 5: 创建发布申请

```bash
curl -s -X POST http://localhost:18056/api/v1/applications/1/publish-requests \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "发布营销开关配置",
    "description": "新增营销活动开关配置"
  }'
```

预期结果: 创建成功，`status` 为 `pending`，`id` 为 `1`。

---

### 步骤 6: 审批发布

> admin 用户才能审批。

```bash
curl -s -X POST http://localhost:18056/api/v1/publish-requests/1/approve \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"approved": true}'
```

预期结果: 审批成功，`version` 为 `2` (因为 seed 数据已经是 version 1)。

---

### 步骤 7: 客户端拉取验证新配置

```bash
curl -s -H "X-App-Key: ecommerce-marketing-app-key-123456" "http://localhost:18056/api/v1/client/config"
```

预期结果: 
- `version` 为 `2`
- `configs` 数组中包含 `feature.marketing_switch`

---

### 步骤 8: 查看版本列表

```bash
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:18056/api/v1/applications/1/versions
```

预期结果: 
- version 1: `is_current: false` (seed 数据)
- version 2: `is_current: true` (刚发布的新版本)

---

### 步骤 9: 回滚到上一版本

> 回滚到 id=1 的版本 (即 version 1，不包含 marketing_switch)

```bash
curl -s -X POST http://localhost:18056/api/v1/versions/1/rollback \
  -H "Authorization: Bearer $TOKEN"
```

预期结果: 回滚成功，创建了 `new_version: 3`。

---

### 步骤 10: 验证回滚生效

```bash
curl -s -H "X-App-Key: ecommerce-marketing-app-key-123456" "http://localhost:18056/api/v1/client/config"
```

预期结果:
- `version` 为 `3`
- `configs` 数组中 **不包含** `feature.marketing_switch` (已回滚到 version 1 的状态)

---

### 步骤 11: 查看最终版本记录

```bash
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:18056/api/v1/applications/1/versions
```

预期结果: 共有 3 个版本:
- version 1: is_current: false (seed 数据)
- version 2: is_current: false (发布了 marketing_switch)
- version 3: is_current: true (回滚后的版本，相当于 version 1 的快照)

---

## 验收通过标准

以上步骤全部执行成功即表示验收通过，验证了以下核心业务闭环:

1. ✅ **发布流程**: 草稿 → 发布申请 → 审批 → 新版本 → 客户端可见
2. ✅ **版本快照**: 每次发布/回滚都创建不可变版本
3. ✅ **回滚机制**: 回滚创建新版本，不覆盖历史
4. ✅ **状态机保护**: 只有草稿能修改，已发布的配置不可直接修改

---

## 数据表结构

| 表名 | 说明 |
|------|------|
| users | 用户表 (用户名、密码、角色) |
| applications | 应用表 (name、app_key、owner) |
| config_items | 配置项表 (key、value_type、value、status、gray_rule) |
| config_versions | 配置版本表 (version、config_snapshot、is_current) |
| publish_requests | 发布申请表 (status、approved_by) |
| audit_logs | 审计日志表 (action、resource_type、details) |

---

## 配置状态机

```
draft (草稿) 
    ↓
  [创建发布申请]
    ↓
pending (待审批)
    ↓
  [审批]
   /  \
approved  rejected
 (已批准)  (已拒绝)
    ↓
published (已发布 → 生成新版本)
```

---

## Mock 说明

以下组件使用 Mock 或简化实现:

| 组件 | 实现方式 |
|------|----------|
| 客户端 SDK | 使用 curl 示例模拟 |
| 消息推送 | 无推送，客户端轮询 |
| 企业微信通知 | 无通知 |
| 灰度平台 | 仅支持 user_id 白名单，通过 JSON 配置 |
| 多租户 | 单租户模式，通过 application_id 隔离 |
| 多环境 | 单环境 (生产) |
| 配置 diff | 无可视化，通过版本快照对比 |

---

## 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| PORT | 服务端口 | 8080 |
| DB_HOST | 数据库地址 | localhost |
| DB_PORT | 数据库端口 | 5432 |
| DB_USER | 数据库用户 | postgres |
| DB_PASSWORD | 数据库密码 | postgres |
| DB_NAME | 数据库名 | config_center |
| JWT_SECRET | JWT 密钥 | 预设值 |
| RUN_MIGRATIONS | 启动时运行迁移 | true |
| RUN_SEED | 启动时运行 seed | true |

---

## 常见问题

### Q1: 如何修改已发布的配置？

**A**: 不能直接修改已发布的配置。需要:
1. 创建新的配置草稿 (可以用相同的 key，但状态是 draft)
2. 创建发布申请
3. 审批发布 (会创建新版本，覆盖已发布的同 key 配置)

### Q2: 如何查看日志排查问题？

```bash
# 查看容器日志
docker logs -f docker-question-056
```

### Q3: 如何完全重置环境？

```bash
# 停止并删除容器
docker stop docker-question-056 && docker rm docker-question-056

# 重新构建并运行
docker build -t config-center .
docker run -d -p 18056:8080 --name docker-question-056 config-center
```
