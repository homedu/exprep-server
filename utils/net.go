package utils

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

func GetLocalIP() string {
	conn, err := net.Dial("udp4", "8.8.8.8:80")
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	ip := conn.LocalAddr().(*net.UDPAddr).IP
	// fmt.Println(ip.String())
	return ip.String()
}

// isTCPPortOpen 尝试建立 TCP 连接以判断指定端口是否正常监听
func isTCPPortOpen(host string, port int, timeout time.Duration) bool {
	// net.JoinHostPort 自动兼容 IPv4 ("127.0.0.1:80") 和 IPv6 ("[::1]:80")
	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false
	}
	// 探测成功后务必关闭连接，避免占用目标服务的连接数
	_ = conn.Close()
	return true
}

// CheckPorts 批量检查多个端口状态
func CheckPorts(host string, ports []int) map[int]bool {
	results := make(map[int]bool, len(ports))
	for _, port := range ports {
		// 本机检测超时设为 500ms 即可；如果是公网/跨机房检测，建议设为 2~3 秒
		results[port] = isTCPPortOpen(host, port, 500*time.Millisecond)
	}
	return results
}

// CheckLocalLinuxPort 读取 /proc/net/tcp 检查本机端口是否处于 LISTEN 状态
func CheckLocalLinuxPort(targetPort int) (bool, error) {
	// 同时检查 IPv4 和 IPv6
	files := []string{"/proc/net/tcp", "/proc/net/tcp6"}
	for _, filePath := range files {
		file, err := os.Open(filePath)
		if err != nil {
			continue // 部分环境可能未开启 IPv6，跳过即可
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		// 跳过第一行表头
		if !scanner.Scan() {
			continue
		}
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) < 4 {
				continue
			}
			// fields[3] 为连接状态，"0A" 代表 TCP_LISTEN（正在监听）
			if fields[3] != "0A" {
				continue
			}
			// fields[1] 为 local_address，格式为 "十六进制IP:十六进制端口"
			parts := strings.Split(fields[1], ":")
			if len(parts) != 2 {
				continue
			}
			// 将 16 进制端口号转换为 10 进制整数
			port, err := strconv.ParseInt(parts[1], 16, 32)
			if err == nil && int(port) == targetPort {
				return true, nil
			}
		}
		if err := scanner.Err(); err != nil {
			return false, err
		}
	}
	return false, nil
}

func CheckLocalLinuxPorts(targetPorts ...int) (bool, error) {
	for _, port := range targetPorts {
		if ok, err := CheckLocalLinuxPort(port); err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}
