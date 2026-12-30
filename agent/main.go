package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// vpn-agent 运行在安装了深信服 aTrust / 华为 SecoClient 等专有 VPN 的 Windows/Linux 虚拟机中，
// 将该虚拟机已连通的 VPN 网络暴露为内部 SOCKS5 出口，并定时向管控平台上报心跳。
func main() {
	serverURL := flag.String("server", "http://127.0.0.1:8080", "管控平台 API 地址")
	token := flag.String("token", "", "Admin 后台创建外置节点时生成的 Agent Token")
	listenAddr := flag.String("listen", "0.0.0.0:1080", "SOCKS5 代理监听地址")
	advertiseAddr := flag.String("advertise", "", "上报给管控平台的代理可达地址（如 192.168.10.50:1080）")
	flag.Parse()

	if *token == "" || *advertiseAddr == "" {
		log.Fatal("必须指定 -token 和 -advertise 参数")
	}

	go heartbeatLoop(*serverURL, *token, *advertiseAddr)

	ln, err := net.Listen("tcp", *listenAddr)
	if err != nil {
		log.Fatalf("监听 SOCKS5 失败: %v", err)
	}
	log.Printf("[AGENT] SOCKS5 出口已监听 %s，上报地址 %s", *listenAddr, *advertiseAddr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleSOCKS5(conn)
	}
}

func heartbeatLoop(serverURL, token, proxyAddr string) {
	client := &http.Client{Timeout: 8 * time.Second}
	send := func() {
		payload, _ := json.Marshal(map[string]string{
			"proxy_addr": proxyAddr,
			"status":     "connected",
		})
		req, err := http.NewRequest(http.MethodPost, serverURL+"/api/v1/agent/heartbeat", bytes.NewReader(payload))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Agent-Token", token)
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("[HEARTBEAT] 上报失败: %v", err)
			return
		}
		_ = resp.Body.Close()
	}

	send()
	ticker := time.NewTicker(15 * time.Second)
	for range ticker.C {
		send()
	}
}

func handleSOCKS5(conn net.Conn) {
	defer conn.Close()

	// 1. 无认证握手（部署于公司内部受信任管理网段，配合防火墙仅允许中转网关访问）
	head := make([]byte, 2)
	if _, err := io.ReadFull(conn, head); err != nil || head[0] != 0x05 {
		return
	}
	methods := make([]byte, int(head[1]))
	if _, err := io.ReadFull(conn, methods); err != nil {
		return
	}
	if _, err := conn.Write([]byte{0x05, 0x00}); err != nil {
		return
	}

	// 2. 读取 CONNECT 请求
	req := make([]byte, 4)
	if _, err := io.ReadFull(conn, req); err != nil || req[1] != 0x01 {
		return
	}

	var host string
	switch req[3] {
	case 0x01:
		ip := make([]byte, 4)
		if _, err := io.ReadFull(conn, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	case 0x03:
		l := make([]byte, 1)
		if _, err := io.ReadFull(conn, l); err != nil {
			return
		}
		d := make([]byte, int(l[0]))
		if _, err := io.ReadFull(conn, d); err != nil {
			return
		}
		host = string(d)
	case 0x04:
		ip := make([]byte, 16)
		if _, err := io.ReadFull(conn, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	default:
		return
	}

	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(conn, portBuf); err != nil {
		return
	}
	port := binary.BigEndian.Uint16(portBuf)
	target := net.JoinHostPort(host, strconv.Itoa(int(port)))

	remote, err := net.DialTimeout("tcp", target, 10*time.Second)
	if err != nil {
		_, _ = conn.Write([]byte{0x05, 0x04, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	defer remote.Close()

	_, _ = conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0})

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(remote, conn)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(conn, remote)
	}()
	wg.Wait()
}
