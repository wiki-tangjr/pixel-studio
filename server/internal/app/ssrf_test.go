package app

import (
	"net"
	"testing"
)

// TestSSRFBlocksCloudMetadataAndReserved 锁定 SSRF 黑名单：必须拦截云元数据/CGNAT/内网/保留段，放行公网。
func TestSSRFBlocksCloudMetadataAndReserved(t *testing.T) {
	blocked := []string{
		"100.100.100.200", // 阿里云 ECS 元数据(CGNAT 100.64/10) —— blocker 核心
		"100.64.0.1", "100.127.255.254", // CGNAT 边界
		"169.254.169.254",                  // AWS/GCP 元数据(链路本地)
		"10.0.0.5", "172.16.0.1", "192.168.1.1", // RFC1918
		"127.0.0.1", "0.0.0.0", // 回环/未指定
		"198.18.0.1", "240.0.0.1", "255.255.255.255", // 保留
		"::1", "fc00::1", "fe80::1", // IPv6 回环/ULA/链路本地
		"::ffff:100.100.100.200", // IPv4-mapped 绕过尝试
	}
	for _, s := range blocked {
		if !isBlockedSSRFIP(net.ParseIP(s)) {
			t.Errorf("应拦截但放行了: %s", s)
		}
	}
	allowed := []string{"1.1.1.1", "8.8.8.8", "114.114.114.114", "203.0.113.10"}
	for _, s := range allowed {
		if isBlockedSSRFIP(net.ParseIP(s)) {
			t.Errorf("应放行但拦截了: %s", s)
		}
	}
	if !isBlockedSSRFIP(nil) {
		t.Error("nil IP 应拦截")
	}
}
