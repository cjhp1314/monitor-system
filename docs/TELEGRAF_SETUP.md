# Telegraf 配置指南

本指南介绍如何配置 Telegraf 将监控数据发送到监控系统。

## 安装 Telegraf

### Linux
```bash
wget https://dl.influxdata.com/telegraf/releases/telegraf_1.28.0-1_amd64.deb
sudo dpkg -i telegraf_1.28.0-1_amd64.deb
```

### macOS
```bash
brew install telegraf
```

### Docker
```bash
docker run -d --name=telegraf \
  -v /var/run/docker.sock:/var/run/docker.sock:ro \
  -v /:/host:ro \
  -v /etc/telegraf:/etc/telegraf:ro \
  telegraf:latest
```

## 配置 Telegraf

编辑 `/etc/telegraf/telegraf.conf` 文件：

### 基本配置

```toml
[agent]
  interval = "10s"
  round_interval = true
  metric_batch_size = 1000
  metric_buffer_limit = 10000
  collection_jitter = "0s"
  flush_interval = "10s"
  flush_jitter = "0s"
  precision = ""
  debug = false
  quiet = false
  logtarget = "file"
  logfile = "/var/log/telegraf/telegraf.log"
  hostname = ""
  omit_hostname = false
```

### 输入插件配置示例

#### CPU 监控
```toml
[[inputs.cpu]]
  percpu = true
  totalcpu = true
  collect_cpu_time = false
  report_active = false
```

#### 内存监控
```toml
[[inputs.mem]]
```

#### 磁盘监控
```toml
[[inputs.disk]]
  ignore_fs = ["tmpfs", "devtmpfs", "devfs", "iso9660", "overlay", "aufs", "squashfs"]
```

#### 网络监控
```toml
[[inputs.net]]
```

#### 系统负载
```toml
[[inputs.system]]
```

### 输出配置（发送到监控系统）

```toml
[[outputs.http]]
  url = "http://localhost:8080/api/metrics/telegraf"
  method = "POST"
  data_format = "prometheus"
  [outputs.http.headers]
    Content-Type = "text/plain"
```

或者使用 Prometheus 客户端格式：

```toml
[[outputs.http]]
  url = "http://localhost:8080/api/metrics/telegraf"
  method = "POST"
  data_format = "prometheusremotewrite"
  [outputs.http.headers]
    Content-Type = "application/x-protobuf"
```

## 完整的 Telegraf 配置示例

```toml
[agent]
  interval = "10s"
  round_interval = true
  metric_batch_size = 1000
  metric_buffer_limit = 10000
  flush_interval = "10s"

[[inputs.cpu]]
  percpu = true
  totalcpu = true

[[inputs.mem]]

[[inputs.disk]]
  ignore_fs = ["tmpfs", "devtmpfs"]

[[inputs.net]]

[[inputs.system]]

[[inputs.docker]]
  endpoint = "unix:///var/run/docker.sock"
  container_name_include = []
  container_name_exclude = []
  timeout = "5s"
  perdevice = true
  total = false

[[outputs.http]]
  url = "http://your-monitor-server:8080/api/metrics/telegraf"
  method = "POST"
  data_format = "prometheus"
  [outputs.http.headers]
    Content-Type = "text/plain"
```

## 启动 Telegraf

### Linux
```bash
sudo systemctl start telegraf
sudo systemctl enable telegraf
```

### 使用配置文件启动
```bash
telegraf --config /path/to/telegraf.conf
```

### 测试配置
```bash
telegraf --config /path/to/telegraf.conf --test
```

## 验证数据接收

1. 登录监控系统
2. 进入仪表板页面
3. 选择指标（如 `cpu_usage`, `memory_usage`）
4. 查看是否显示数据

## 常见问题

### 数据未显示
- 检查 Telegraf 是否正常运行：`systemctl status telegraf`
- 查看 Telegraf 日志：`tail -f /var/log/telegraf/telegraf.log`
- 确认监控系统服务是否正常运行
- 检查网络连接和防火墙设置

### 指标名称不匹配
- Telegraf 发送的指标名称可能与前端显示的默认名称不同
- 在 VictoriaMetrics 中查询实际指标名称
- 修改前端代码中的指标列表或添加指标名称映射

## 参考资源

- [Telegraf 官方文档](https://docs.influxdata.com/telegraf/)
- [Telegraf 输入插件列表](https://docs.influxdata.com/telegraf/v1/plugins/)
- [Telegraf 输出插件列表](https://docs.influxdata.com/telegraf/v1/plugins/#output-plugins)

