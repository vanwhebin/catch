# Traffic Proxy Capture Tool

一个用Go语言实现的自签名流量代理捕获工具，可以拦截和记录HTTP/HTTPS流量，支持将请求转发到指定的目标地址。

## 功能特性

- ✅ 支持HTTP和HTTPS流量拦截
- ✅ 自动生成自签名证书用于HTTPS流量解析
- ✅ 捕获并记录所有请求和响应
- ✅ 支持浏览器和Postman等客户端
- ✅ 可选的请求转发到指定目标服务器
- ✅ JSON格式的详细日志记录
- ✅ 实时控制台输出
- ✅ 优雅关闭支持

## 安装和运行

1. 确保安装了Go 1.21+
2. 下载依赖：
```bash
go mod tidy
```

3. 运行工具：
```bash
# 基本代理模式（正常转发流量）
go run . -port 8080

# 转发到指定目标服务器
go run . -port 8080 -target 192.168.1.100 -target-port 3000

# 显示帮助
go run . -help
```

## 配置客户端

### 浏览器配置
1. 打开浏览器的代理设置
2. 设置HTTP代理：
   - 主机：`127.0.0.1`
   - 端口：`8080`（或你指定的端口）

### 信任自签名根证书（消除HTTPS警告）
- 运行工具后，会生成根CA证书 `cert.pem` 与私钥 `key.pem`（已持久化复用）。
- 将 `cert.pem` 导入到系统/浏览器的“受信任的根证书颁发机构”。

Windows/Chrome/Edge：
1. Win + R 输入 `certmgr.msc`
2. 受信任的根证书颁发机构 → 证书 → 右键导入
3. 选择 `cert.pem`（如果需要，先用OpenSSL转换为 `.cer`：`openssl x509 -in cert.pem -out cert.cer`）
4. 重启浏览器

Firefox（独立证书库）：
1. 设置 → 隐私与安全 → 证书 → 查看证书
2. “证书机构” → 导入 → 选择 `cert.pem` → 勾选“信任此CA以标识网站”
3. 确认并重启Firefox

注意：导入后，浏览器将信任代理动态签发的网站证书，从而可无警告地拦截HTTPS进行调试。

### Postman配置
1. 打开Postman设置
2. 进入Proxy选项卡
3. 设置HTTP代理：
   - 主机：`127.0.0.1`
   - 端口：`8080`
4. 启用"Use proxy"选项

## 输出文件

工具运行时会生成以下文件：

- `traffic.log` - JSON格式的详细流量日志
- `cert.pem` - 自签名根CA证书（用于HTTPS拦截/动态签发）
- `key.pem` - 私钥文件

## 日志格式

每条日志记录包含以下信息：
```json
{
  "timestamp": "2025-01-20T10:30:45Z",
  "method": "GET",
  "url": "https://example.com/api/data",
  "host": "example.com",
  "headers": {
    "User-Agent": "Mozilla/5.0...",
    "Accept": "application/json"
  },
  "request_body": "",
  "status_code": 200,
  "response_body": "{\"data\": \"value\"}",
  "is_https": true
}
```

## 注意事项

1. **HTTPS证书信任**：首次使用时，浏览器会警告证书不受信任，需要手动添加例外或导入证书
2. **性能**：大量流量可能会产生较大的日志文件
3. **安全**：此工具仅用于合法的网络分析和调试，请遵守相关法律法规

## 使用场景

- API调试和分析
- 网络流量监控
- 安全测试
- 开发环境调试
- 流量转发和重定向

## 命令行参数

- `-port`：代理服务器监听端口（默认：8080）
- `-target`：目标主机地址（可选）
- `-target-port`：目标端口（可选）
- `-help`：显示帮助信息