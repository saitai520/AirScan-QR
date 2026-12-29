// AirScan-QR · 本地服务器（Go 版，单文件免安装）
//
// 编译：go build -o AirScan-QR.exe AirScan-QR.go
// 双击运行后自动打开浏览器；Ctrl+C 退出。
//
// 与 AirScan-QR.pyw 行为对齐：
//   - 内置自签证书 HTTPS（浏览器提示"不安全"时点"继续前往"）
//   - 手机当接收端（用摄像头）必须 HTTPS；只当发送端用 HTTP 也可以
//   - .wasm 返回 application/wasm；所有响应带 Cache-Control: no-store
//
// 用法：AirScan-QR [-port 8080] [-proto https|http]
package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// 与 AirScan-QR.pyw 同一套自签证书（有效期到 2036 年；仅用于本机/局域网自测）
const certPEM = `-----BEGIN CERTIFICATE-----
MIIDLTCCAhWgAwIBAgIUc3JwAVeKH/trhBFtuTMkiGWQebcwDQYJKoZIhvcNAQEL
BQAwFTETMBEGA1UEAwwKQWlyU2Nhbi1RUjAeFw0yNjExMTEwODMwNDJaFw0zNjEx
MDgwODMwNDJaMBUxEzARBgNVBAMMCkFpclNjYW4tUVIwggEiMA0GCSqGSIb3DQEB
AQUAA4IBDwAwggEKAoIBAQC7s/++rYd9hRNCh2gOu+igW0Olf/oSpsZzi4VIsRtO
YvcsQ2PSxO+Kmlcr/t0+MWUK1RhGJ5m3EbiaiNLg733i5EGZPGz0XtCv/OP8xY7X
opRB56jlYY/XLKEG7n4FbX/DkfgK+xxGjFi5xJaP1GyC8gSyw8W9iS9/Gv7ecNuO
FBvrJkCeEryz142bH00PJYnuL9xGEB5+Avb543gyVUcOFEluYkTZSEnP0Uk8zxaU
I2/j1hz+2cjMX7jnHrCmpKtZI9cpuUSd3GscRN6V19+2mnVOaw20FVnMXEA+kGDU
K4eHuccw3psZOh8FXkWn8hPwhMmo3t1MJZoqA920Ygt3AgMBAAGjdTBzMB0GA1Ud
DgQWBBQFsBe+ZsAHy1eG8X7vAuCqvZsx2DAfBgNVHSMEGDAWgBQFsBe+ZsAHy1eG
8X7vAuCqvZsx2DAPBgNVHRMBAf8EBTADAQH/MCAGA1UdEQQZMBeCCWxvY2FsaG9z
dIcEfwAAAYcEAAAAADANBgkqhkiG9w0BAQsFAAOCAQEAoTNEZGHkUjvaqw4Bzm2A
RHYeeFJw7yDIhFDLxrqwIxSpIIXkLFiKlhrGVUZSiFDrOmm6S7QjcLnbdFqMMMGh
aJemmT8I0R1kryVJBEoHvLux3E85yZl5XrAkjppBSwHZO/oTVxCY0Cc4466664UQ
gy9/cLJ76l3yHAW1YdoJPTKPM1HzmhgrWD7Z5NyScp/4QM7DnBFpUF1Jn1RwGWMN
YoHLFapORdbLCIf9r4hlPKPgjlZTezNYW9kdnrMk33hLjDz9YyI5LuQBNhts5FRh
mE5FvrAnwKBlnH2K28/kOUgQ+VQ3u0/BIUvXhU8zD/OCgjLXE2Za93ufVHrBlL/T
/Q==
-----END CERTIFICATE-----
`

const keyPEM = `-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7s/++rYd9hRNC
h2gOu+igW0Olf/oSpsZzi4VIsRtOYvcsQ2PSxO+Kmlcr/t0+MWUK1RhGJ5m3Ebia
iNLg733i5EGZPGz0XtCv/OP8xY7XopRB56jlYY/XLKEG7n4FbX/DkfgK+xxGjFi5
xJaP1GyC8gSyw8W9iS9/Gv7ecNuOFBvrJkCeEryz142bH00PJYnuL9xGEB5+Avb5
43gyVUcOFEluYkTZSEnP0Uk8zxaUI2/j1hz+2cjMX7jnHrCmpKtZI9cpuUSd3Gsc
RN6V19+2mnVOaw20FVnMXEA+kGDUK4eHuccw3psZOh8FXkWn8hPwhMmo3t1MJZoq
A920Ygt3AgMBAAECggEAC7FOTJ/9sTWBeiL6OfS9rIOS5rPerZvC//6gemNB+rOS
hyjZho8rBtzPclepi47DJxYYMYKVAkDx2XqNfGKe2mvypCuN8/kWEeh0gVIDMG6Z
wrM+I6/cqIBItahUpFzqWRH2PCThYYmrm0LiSCpo6g1Oep5UapappUbWup+YJbUC
pSMDXTRqHepFZeqMabNlUCWzMD9AAHsgXD78QEZdSyvHzFgZgs5N8MgyBhcMmeNG
wdz07Cdfb8UTtEajH05wO7g5zgFRgoVUl4DJwYGZM20ZlPAAOsRxxr0m4KyveIw6
3VCpkygYv43dvKePj5US9odICBJUaUv8QBDNPf6IpQKBgQDkHolPNReJ0cVk6yq8
2dW1Zyrdqm4mh61N6UMXZS77vWUzj3qD/7HPo2sipJXm6nMh+yOGX+2EzxuLgW34
n5eltWQKIbep3JdEp/6d1dIipLZoL1tHsRteyx/Q4pXGtsH9DDbqz3ve2RPRXiWE
Nxcc5RVMgvsoaxBSol0UqwR1CwKBgQDSpOjpftEqRYfe/sftR9qJVuQtjBXVvcPg
mYZa4/+5rTv9QCNthMnhmkiw2E4WPT7Dye0zgYa84PwY/tR30ccaAmhS1TTFsBEw
z61LjGyIfSG5B4KUNKkeE+VT/6u1OI05/uFFzTr8O7i8jHVpLBbIysUEWlIqWi0a
4Sl6YkQuxQKBgQC0ru8pOq8zLWEBJzeJr6yS621Ld8OZZxvAu0K11CIbqQ7wgPOU
e8GV6iVgoiZNaWPaBXZE59RUvkpd/B1jsNzHlt3vHHfB5gQ2kC2fTI4NfJMyAFh3
d3NraM4BgIcLhxQt3y/cWo0NnLkSu1RR3eTDsTtmh9RxViPun8XEKhT0swKBgGWL
PAB7swdmt2YnemeHcPEuIxdV5ZzBOzEFsYAVU0zGFxoxliKQleWcw5gE3jfYVG57
5E4lDbf12XGPPwt35DxEltf/kc4O32qhYs/9pMBzWhNhbHBXpoMqYi4JHVRiK6qe
lShaFCpN+/Ng3qTRrTYkka9UfzGNgRrpGl62ClplAoGAbs1YTd4Y8POjvq/u5Z87
XtIurLJmfX0HZep2Zu5pC5dj1koYNGBjss0SIEWxTbtXTE8FZcrUy3nwc6IeQaOc
PTo6HQIvCitihAE7bMx2olxU7pmNt5WSUbd4LlLgyq2pfK4OXWOPH9vT4slN4om1
Y1iWWf1+g+hEG8HKwv5L/4U=
-----END PRIVATE KEY-----
`

var mimeOverride = map[string]string{
	".wasm": "application/wasm",
	".js":   "text/javascript",
}

// 状态码日志中间件
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, code: 200}
		next.ServeHTTP(sw, r)
		log.Printf("%s  %d", r.URL.Path, sw.code)
	})
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(code int) {
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}

func handler(root string) http.Handler {
	fs := http.FileServer(http.Dir(root))
	return logging(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if ct, ok := mimeOverride[strings.ToLower(filepath.Ext(r.URL.Path))]; ok {
			w.Header().Set("Content-Type", ct)
		}
		fs.ServeHTTP(w, r)
	}))
}

// lanIP 用 UDP 探测出口 IP，探测不到就回退 127.0.0.1（同 pyw 的 lan_ip）
func lanIP() string {
	s, err := net.DialTimeout("udp", "8.8.8.8:80", 2*time.Second)
	if err != nil {
		return "127.0.0.1"
	}
	defer s.Close()
	return s.LocalAddr().(*net.UDPAddr).IP.String()
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("打开浏览器失败：%v（请手动访问上面的地址）", err)
	}
}

// 服务根目录：优先 exe 所在目录；go run 时 exe 在临时构建目录，没有页面文件，回退到工作目录
func serveRoot() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
			return dir
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

func mustTLS() *tls.Config {
	cert, err := tls.X509KeyPair([]byte(certPEM), []byte(keyPEM))
	if err != nil {
		log.Fatalf("解析内置证书失败：%v", err)
	}
	return &tls.Config{Certificates: []tls.Certificate{cert}}
}

func main() {
	port := flag.Int("port", 8080, "监听端口")
	proto := flag.String("proto", "https", "协议：https 或 http")
	flag.Parse()

	scheme := strings.ToLower(*proto)
	if scheme != "https" && scheme != "http" {
		log.Fatalf("协议只支持 https / http，收到：%s", *proto)
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf("0.0.0.0:%d", *port),
		Handler: handler(serveRoot()),
	}

	localURL := fmt.Sprintf("%s://127.0.0.1:%d/", scheme, *port)
	lanURL := fmt.Sprintf("%s://%s:%d/", scheme, lanIP(), *port)

	fmt.Println("AirScan-QR · 本地服务器（Go 版）")
	fmt.Printf("根目录：%s\n", serveRoot())
	fmt.Printf("本机：%s\n手机：%s\n", localURL, lanURL)
	if scheme == "https" {
		fmt.Println("提示：内置自签证书，浏览器提示不安全时点「继续前往」；手机要用摄像头必须 HTTPS。")
	}
	fmt.Println("Ctrl+C 退出。")

	openBrowser(localURL)

	if scheme == "https" {
		srv.TLSConfig = mustTLS()
		log.Fatal(srv.ListenAndServeTLS("", ""))
	} else {
		log.Fatal(srv.ListenAndServe())
	}
}
