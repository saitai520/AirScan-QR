# Go 单文件版

`main.go` 实现的本地服务器：页面与 wasm 编解码器通过 `go:embed` 打进二进制，**分发只需要一个 exe**，内网机器不装 Python 也能跑。

## 使用

双击 `dist/AirScan-QR-windows-amd64.exe`（或对应平台的二进制），自动打开浏览器：

```
本机：https://127.0.0.1:8080/
手机：https://<局域网IP>:8080/
```

- 内置自签证书（有效期到 2036 年），浏览器提示"不安全"点「继续前往」
- 手机要用摄像头当接收端必须 HTTPS；只当发送端用 HTTP 也行
- `Ctrl+C` 退出

## 参数

| 参数 | 默认 | 说明 |
| :--- | :--- | :--- |
| `-port` | 8080 | 监听端口 |
| `-proto` | https | `https` 或 `http` |

示例：`AirScan-QR-windows-amd64.exe -port 9000 -proto http`

## 构建

装有 Go（1.24+）的机器上：

```sh
sh build.sh
```

一次产出三个平台的二进制到 `dist/`：

- `AirScan-QR-windows-amd64.exe`
- `AirScan-QR-linux-amd64`
- `AirScan-QR-macos-arm64`（Apple Silicon；Intel Mac 把脚本里 darwin 那行改成 `darwin/amd64` 再跑一次）

## 注意

- exe 里是**构建时刻的页面快照**：改了 `index.html` 或 wasm 后要重新 `go build`。
- 开发调试建议直接用 pyw 或静态服务器跑仓库原文件，互不影响。
