# 系统架构说明

## 整体架构

```
┌─────────────┐
│   Telegraf  │ 监控数据采集
└──────┬──────┘
       │ HTTP POST
       ▼
┌─────────────────────────────────┐
│     Go Backend API Server       │
│  ┌───────────────────────────┐  │
│  │   Gin Router + Handlers   │  │
│  └───────────────────────────┘  │
│  ┌───────────────────────────┐  │
│  │   Authentication (JWT)    │  │
│  └───────────────────────────┘  │
│  ┌───────────────────────────┐  │
│  │   Business Logic          │  │
│  └───────────────────────────┘  │
└───┬─────────────────────────┬───┘
    │                         │
    │                         │
    ▼                         ▼
┌─────────────┐      ┌──────────────┐
│  Victoria   │      │    MySQL     │
│  Metrics    │      │              │
│  (时序数据) │      │ (元数据管理) │
└─────────────┘      └──────────────┘
    │                         │
    │                         │
    └──────────┬──────────────┘
               │
               ▼
    ┌──────────────────┐
    │   Vue Frontend   │
    │  ┌────────────┐  │
    │  │  ECharts   │  │  数据可视化
    │  └────────────┘  │
    │  ┌────────────┐  │
    │  │ Element+   │  │  UI组件库
    │  └────────────┘  │
    └──────────────────┘
```

## 组件说明

### 1. 数据采集层（Telegraf）

- **功能**：从各种来源收集监控数据（CPU、内存、磁盘、网络等）
- **协议**：HTTP POST
- **数据格式**：Prometheus 格式
- **端点**：`POST /api/metrics/telegraf`

### 2. 后端服务（Go）

#### 2.1 API 层
- **框架**：Gin
- **路由**：RESTful API
- **认证**：JWT Bearer Token

#### 2.2 业务逻辑层
- **认证服务**：用户注册、登录、JWT 生成/验证
- **监控数据服务**：接收 Telegraf 数据、查询 VictoriaMetrics
- **告警规则服务**：告警规则的 CRUD 操作

#### 2.3 数据访问层
- **时序数据**：VictoriaMetrics（通过 HTTP API）
- **关系数据**：MySQL（通过 GORM）

### 3. 数据存储层

#### 3.1 VictoriaMetrics（时序数据库）
- **用途**：存储监控指标数据
- **特点**：高性能、压缩存储、Prometheus 兼容
- **API**：Prometheus 兼容的查询 API

#### 3.2 MySQL（关系数据库）
- **用途**：存储系统元数据
  - 用户信息（users）
  - 告警规则（alert_rules）
- **ORM**：GORM

### 4. 前端应用（Vue 3）

#### 4.1 页面
- **登录页**：用户认证
- **仪表板**：监控数据可视化
- **告警规则页**：告警规则管理

#### 4.2 技术栈
- **框架**：Vue 3 (Composition API)
- **路由**：Vue Router
- **状态管理**：Pinia
- **UI 组件**：Element Plus
- **图表**：ECharts (vue-echarts)
- **HTTP 客户端**：Axios

## 数据流

### 监控数据上报流程

```
Telegraf Agent
    │
    │ 采集系统指标
    ▼
HTTP POST /api/metrics/telegraf
    │
    │ 接收并转发
    ▼
VictoriaMetrics Service
    │
    │ 写入时序数据
    ▼
VictoriaMetrics Database
```

### 数据查询流程

```
Vue Frontend
    │
    │ HTTP GET /api/metrics/query
    │ Authorization: Bearer <token>
    ▼
Backend API (Auth Middleware)
    │
    │ 验证 JWT Token
    ▼
Metrics Handler
    │
    │ 构建 PromQL 查询
    ▼
VictoriaMetrics Query API
    │
    │ 返回时间序列数据
    ▼
Frontend ECharts
    │
    │ 渲染图表
    ▼
用户界面
```

### 告警规则管理流程

```
Frontend Form
    │
    │ HTTP POST/PUT /api/alerts
    │ Authorization: Bearer <token>
    ▼
Backend API (Auth Middleware)
    │
    │ 验证权限
    ▼
Alert Handler
    │
    │ 保存/更新
    ▼
MySQL Database
    │
    │ 存储规则配置
    ▼
Alert Rules Table
```

## 安全机制

1. **JWT 认证**
   - Token 过期时间：24 小时
   - 存储在 localStorage
   - 请求头：`Authorization: Bearer <token>`

2. **密码加密**
   - 使用 bcrypt 哈希
   - 默认 cost：10

3. **CORS 配置**
   - 允许来源：`http://localhost:5173`, `http://localhost:3000`
   - 允许方法：GET, POST, PUT, DELETE, OPTIONS
   - 允许凭证：true

## 扩展性考虑

### 水平扩展
- 后端：无状态服务，可以部署多个实例
- VictoriaMetrics：支持集群模式
- MySQL：支持主从复制

### 性能优化
- VictoriaMetrics：自动压缩、高效存储
- 前端：组件懒加载、图表按需渲染
- 数据库：索引优化（GORM 自动创建）

### 监控告警（未来扩展）
- 基于告警规则定期查询 VictoriaMetrics
- 触发条件时发送通知（邮件、钉钉、企业微信等）
- 告警历史记录

## 技术选型理由

1. **VictoriaMetrics**
   - 比 Prometheus 更轻量
   - 性能更好，存储效率更高
   - 兼容 Prometheus API

2. **Go + Gin**
   - 高性能、并发友好
   - 简单易用
   - 丰富的生态系统

3. **Vue 3**
   - 现代化框架
   - 组合式 API 更灵活
   - 良好的开发体验

4. **Element Plus**
   - 成熟的组件库
   - 中文文档完善
   - 开箱即用

