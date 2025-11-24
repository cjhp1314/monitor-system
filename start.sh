#!/bin/bash

echo "==================================="
echo "  监控系统启动脚本"
echo "==================================="

# 检查 Docker 是否运行
if ! docker info > /dev/null 2>&1; then
    echo "错误: Docker 未运行，请先启动 Docker"
    exit 1
fi

# 启动 MySQL 和 VictoriaMetrics
echo "启动 MySQL 和 VictoriaMetrics..."
docker-compose up -d

# 等待服务就绪
echo "等待服务启动..."
sleep 10

# 检查 MySQL 连接
echo "检查 MySQL 连接..."
until docker exec monitor_mysql mysqladmin ping -h localhost --silent; do
    echo "等待 MySQL 启动..."
    sleep 2
done
echo "MySQL 已就绪"

# 检查 VictoriaMetrics 连接
echo "检查 VictoriaMetrics 连接..."
until curl -s http://localhost:8428/health > /dev/null; do
    echo "等待 VictoriaMetrics 启动..."
    sleep 2
done
echo "VictoriaMetrics 已就绪"

echo ""
echo "==================================="
echo "  服务启动完成"
echo "==================================="
echo "MySQL: localhost:3306"
echo "VictoriaMetrics: http://localhost:8428"
echo ""
echo "请在新终端中启动后端和前端服务："
echo "  后端: cd backend && go run main.go"
echo "  前端: cd frontend && npm run dev"
echo ""

