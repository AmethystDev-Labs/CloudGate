# CloudGate

> Go reverse proxy with browser TLS/JA3 fingerprint spoofing via `bogdanfinn/tls-client`. Bypasses fingerprint-based bot detection with zero config.

## 简介

CloudGate 是一个基于 Go 构建的 HTTP 反向代理网关，使用 [`bogdanfinn/tls-client`](https://github.com/bogdanfinn/tls-client) 发起出站请求，模拟 Chrome 浏览器的 TLS/JA3/JA4 指纹，绕过基于指纹识别的反爬机制。

**核心能力：**

- 🔒 **TLS 指纹伪装** — 默认使用 Chrome 120 指纹，服务端看到的 ClientHello 与真实 Chrome 一致
- 🌐 **HTTP/2 指纹支持** — 通过 `bogdanfinn/fhttp` 模拟浏览器 H2 帧顺序（SETTINGS/WINDOW_UPDATE）
- 🔀 **上游代理** — 支持 HTTP / SOCKS5 代理透传
- ⚙️ **零侵入配置** — 全部通过环境变量驱动，无需修改代码

## 快速开始

### 编译

```bash
git clone https://github.com/your-username/CloudGate
cd CloudGate
go build -o cloudgate .
```

### 运行

```powershell
# PowerShell
$env:BASE_URL = "https://httpbin.org"
$env:UPSTREAM_PROXY = "http://127.0.0.1:7890"   # 可选
go run .
```

```bash
# Bash / Linux / macOS
BASE_URL=https://httpbin.org \
UPSTREAM_PROXY=http://127.0.0.1:7890 \
./cloudgate
```

### 验证

```bash
curl http://localhost:8080/get?hello=cloudgate
```

## 环境变量

| 变量名           | 必填 | 默认值   | 说明                                        |
|------------------|------|----------|---------------------------------------------|
| `BASE_URL`       | ✅   | —        | 目标服务的 base URL，如 `https://api.example.com` |
| `LISTEN_ADDR`    | ❌   | `:8080`  | 监听地址，如 `:9000` 或 `0.0.0.0:8080`     |
| `UPSTREAM_PROXY` | ❌   | —        | 上游代理地址，支持 `http://` 和 `socks5://` |

> 未设置 `UPSTREAM_PROXY` 时，自动回退读取系统环境变量 `HTTP_PROXY` / `HTTPS_PROXY` / `NO_PROXY`。

## 请求转发行为

CloudGate 将所有入站请求原样转发到 `BASE_URL`，保留以下信息：

- HTTP 方法（GET / POST / PUT / DELETE 等）
- 完整路径与 Query String
- 请求 Body
- 请求 Headers（自动附加 `X-Forwarded-For` / `X-Forwarded-Host`）

## 技术依赖

| 依赖 | 版本 | 用途 |
|------|------|------|
| [`bogdanfinn/tls-client`](https://github.com/bogdanfinn/tls-client) | v1.14.0 | TLS 指纹伪装 |
| [`bogdanfinn/fhttp`](https://github.com/bogdanfinn/fhttp) | v0.6.8 | HTTP/2 指纹 |

## License

本项目基于 [MIT License](./LICENSE) 开源。

本项目依赖 [`bogdanfinn/tls-client`](https://github.com/bogdanfinn/tls-client)，该库采用 **BSD-4-Clause** 许可证。根据其广告条款，所有提及本软件的文档或宣传材料须注明：

> This product includes software developed by bogdanfinn.