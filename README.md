# 监控系统

基于 Vue + Go + VictoriaMetrics + MySQL 的监控系统，支持 Telegraf agent 数据上报、告警规则配置和图表可视化。

## 技术栈

### 后端
- Go 1.21+
- Gin Web框架
- GORM (MySQL ORM)
- VictoriaMetrics (时序数据库)
- JWT认证

### 前端
- Vue 3
- Element Plus
- ECharts
- Vite
- Vue Router
- Pinia

## 项目结构

```
deploy/
├── backend/          # Go后端服务
│   ├── config/       # 配置文件
│   ├── database/     # 数据库连接
│   ├── handlers/     # HTTP处理器
│   ├── middleware/   # 中间件
│   ├── models/       # 数据模型
│   ├── services/     # 业务服务
│   ├── utils/        # 工具函数
│   └── main.go       # 入口文件
├── frontend/         # Vue前端应用
│   ├── src/
│   │   ├── views/    # 页面组件
│   │   ├── layouts/  # 布局组件
│   │   ├── stores/   # Pinia状态管理
│   │   ├── router/   # 路由配置
│   │   └── utils/    # 工具函数
│   └── package.json
└── README.md
```

## 环境要求

- Go 1.21+
- Node.js 16+
- MySQL 5.7+
- VictoriaMetrics (推荐使用Docker运行)

## 快速开始

### 方式一：使用 Docker Compose（推荐）

使用提供的 Docker Compose 配置文件快速启动 MySQL 和 VictoriaMetrics：

```bash
# 启动基础服务（MySQL + VictoriaMetrics）
docker-compose up -d

# 或者使用启动脚本
./start.sh
```

这将启动：
- MySQL 8.0 在端口 3306
- VictoriaMetrics 在端口 8428

**注意**：使用 Docker Compose 时，后端环境变量应设置为：
- `MYSQL_USER=monitor`
- `MYSQL_PASSWORD=monitorpassword`

或者修改 `docker-compose.yml` 中的数据库配置。

### 方式二：手动启动服务

#### 1. 启动 VictoriaMetrics

使用 Docker 快速启动 VictoriaMetrics:

```bash
docker run -d \
  --name victoriametrics \
  -p 8428:8428 \
  victoriametrics/victoria-metrics:latest
```

#### 2. 配置数据库

创建 MySQL 数据库：

```sql
CREATE DATABASE monitor_system CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 3. 配置环境变量

创建 `backend/.env` 文件（可选，或在启动时设置环境变量）：

```bash
SERVER_PORT=8080
MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=your_password
MYSQL_DATABASE=monitor_system
VICTORIAMETRICS_URL=http://localhost:8428
JWT_SECRET=your-secret-key-change-in-production
```

### 4. 启动后端服务

```bash
cd backend
go mod download
go run main.go
```

后端服务将在 `http://localhost:8080` 启动。

### 5. 启动前端服务

```bash
cd frontend
npm install
npm run dev
```

前端应用将在 `http://localhost:5173` 启动。

## API 接口

### 认证接口

- `POST /api/register` - 用户注册
- `POST /api/login` - 用户登录
- `GET /api/profile` - 获取用户信息（需要认证）

### 监控数据接口

- `POST /api/metrics/telegraf` - 接收 Telegraf 数据（公开接口）
- `GET /api/metrics/query` - 查询监控数据（需要认证）
- `GET /api/metrics/list` - 获取指标列表（需要认证）

### 告警规则接口

- `POST /api/alerts` - 创建告警规则（需要认证）
- `GET /api/alerts` - 获取告警规则列表（需要认证）
- `GET /api/alerts/:id` - 获取单个告警规则（需要认证）
- `PUT /api/alerts/:id` - 更新告警规则（需要认证）
- `DELETE /api/alerts/:id` - 删除告警规则（需要认证）

### 主机管理接口

- `POST /api/hosts` - 创建主机（需要认证）
- `GET /api/hosts` - 获取主机列表（需要认证）
- `GET /api/hosts/:id` - 获取单个主机信息（需要认证）
- `PUT /api/hosts/:id` - 更新主机信息（需要认证）
- `DELETE /api/hosts/:id` - 删除主机（需要认证）

## Telegraf 配置

详细的 Telegraf 配置说明请参考 [Telegraf 配置指南](./docs/TELEGRAF_SETUP.md)

快速配置示例：

```toml
[[outputs.http]]
  url = "http://localhost:8080/api/metrics/telegraf"
  method = "POST"
  data_format = "prometheus"
  [outputs.http.headers]
    Content-Type = "text/plain"
```

## 功能特性

- ✅ 用户注册和登录
- ✅ JWT 身份认证
- ✅ Telegraf 数据接收和存储
- ✅ VictoriaMetrics 时序数据存储
- ✅ 告警规则配置（CRUD）
- ✅ 主机管理（CRUD）
- ✅ 监控数据可视化（ECharts图表）
- ✅ 响应式前端界面（Element Plus）

## 开发说明

### 数据库迁移

数据库表会在首次启动时自动创建（通过 GORM AutoMigrate）。

### 添加新功能

1. 在 `backend/models/` 中定义数据模型
2. 在 `backend/handlers/` 中实现HTTP处理器
3. 在 `backend/services/` 中实现业务逻辑
4. 在 `backend/main.go` 中注册路由
5. 在前端 `src/views/` 中创建页面组件

## 故障排除

### 数据库迁移错误：BLOB/TEXT column 'username' used in key specification

如果启动时遇到此错误，说明数据库中已有旧表结构。有两种解决方法：

**方法一：修复现有表（推荐，保留数据）**
```bash
# 连接到 MySQL
mysql -u root -p monitor_system

# 执行修复脚本
source backend/scripts/fix_db.sql
```

**方法二：重新创建数据库（会丢失所有数据）**
```bash
# 连接到 MySQL
mysql -u root -p

# 删除并重新创建数据库
DROP DATABASE IF EXISTS monitor_system;
CREATE DATABASE monitor_system CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

# 然后重新启动后端服务，AutoMigrate 会自动创建新表
```

### 主机表添加新字段

如果主机表已存在但缺少新字段（状态、使用率等），有两种方式处理：

**方法一：使用 GORM AutoMigrate（推荐）**
GORM 的 AutoMigrate 会自动添加新字段到现有表，只需重新启动后端服务即可。

**方法二：手动执行 SQL 脚本**
如果 AutoMigrate 未生效，可以手动执行迁移脚本：
```bash
# 连接到 MySQL
mysql -u root -p monitor_system

# 执行迁移脚本
source backend/scripts/add_host_fields.sql
```

注意：如果字段已存在，脚本会报错，可以忽略。

## 注意事项

- 生产环境请修改 JWT_SECRET
- 确保 VictoriaMetrics 和 MySQL 服务正常运行
- 前端开发环境已配置代理，无需处理 CORS 问题
- 首次运行或修改模型后，确保数据库表结构正确

## 许可证

MIT

