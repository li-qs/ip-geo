# IPGeo

基于 IP2Location 数据库的 IP 地理位置查询服务。

## 快速开始

### 1. 准备数据

将 IP2Location BIN 数据库文件放入 `data/` 目录，或在 `config.yaml` 中指定路径：

```bash
mkdir -p data
cp /path/to/IP2LOCATION-LITE-DB5.BIN ./data/
```

### 2. 配置

```bash
cp config.example.yaml config.yaml
```

编辑 `config.yaml`，填入 ip2location 下载 token（用于每月自动更新）：

```yaml
server:
  port: 8080

download:
  token: "YOUR_TOKEN"        # ip2location 下载 token
  ipv4_code: "DB5LITEBIN"
  ipv6_code: "DB5LITEBINIPV6"
  ipv4_path: "./data/IP2LOCATION-LITE-DB5.BIN"
  ipv6_path: "./data/IP2LOCATION-LITE-DB5.IPV6.BIN"
```

### 3. 运行

```bash
go run .
```

## API

### 查询 IP

```
GET /?ip=8.8.8.8
```

返回示例：

```json
{
  "ip": "8.8.8.8",
  "country": "United States",
  "country_code": "US",
  "region": "California",
  "city": "Mountain View",
  "isp": "Google LLC",
  "latitude": 37.4056,
  "longitude": -122.0775,
  "timezone": "-07:00"
}
```

### 健康检查

```
GET /ping
```

## 自动更新

程序启动 10 秒后首次检查更新，之后每月 1 号凌晨 2 点自动下载最新数据库。更新过程中采用读写锁保护，不影响在线查询。若未配置 token 则跳过下载，仅使用本地文件。

## 编译

```bash
go build -o ipgeo .
./ipgeo
```
