package server

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"
)

var geoHTTPClient = &http.Client{Timeout: 3 * time.Second}

// lookupIPLocation 多源高精度 IP 归属地解析（优先国内百度/IP9 移动基站库，海外/异常兜底 ip-api），自带内存缓存
func (s *Server) lookupIPLocation(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return ""
	}
	parsed := net.ParseIP(ip)
	if parsed != nil && (parsed.IsLoopback() || parsed.IsPrivate() || parsed.IsLinkLocalUnicast()) {
		return "本地 / 局域网"
	}

	s.geoMu.RLock()
	cached, ok := s.geoCache[ip]
	s.geoMu.RUnlock()
	if ok && cached != "" {
		return cached
	}

	loc := queryBaiduIP(geoHTTPClient, ip)
	if loc == "" {
		loc = queryIP9(geoHTTPClient, ip)
	}
	if loc == "" {
		loc = queryIPAPI(geoHTTPClient, ip)
	}
	if loc == "" {
		return ""
	}

	s.geoMu.Lock()
	if len(s.geoCache) > 2000 {
		s.geoCache = make(map[string]string, 256)
	}
	s.geoCache[ip] = loc
	s.geoMu.Unlock()
	return loc
}

// 源 1：百度开放数据（国内三大运营商 4G/5G 移动网络基站段精度极高，大厂稳定免费）
func queryBaiduIP(client *http.Client, ip string) string {
	resp, err := client.Get("https://opendata.baidu.com/api.php?query=" + ip + "&co=&resource_id=6006&oe=utf8")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var res struct {
		Status string `json:"status"`
		Data   []struct {
			Location string `json:"location"`
		} `json:"data"`
	}
	if json.NewDecoder(resp.Body).Decode(&res) != nil || res.Status != "0" || len(res.Data) == 0 {
		return ""
	}
	loc := strings.TrimSpace(res.Data[0].Location)
	if loc == "" {
		return ""
	}
	// 统一格式：如 "贵州省贵阳市 联通" -> "中国 · 贵州省贵阳市 · 联通"
	fields := strings.Fields(loc)
	return strings.Join(fields, " · ")
}

// 源 2：IP9 国内结构化 IP 库（精准识别省市与运营商）
func queryIP9(client *http.Client, ip string) string {
	resp, err := client.Get("https://ip9.com.cn/get?ip=" + ip)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var res struct {
		Ret  int `json:"ret"`
		Data struct {
			Country string `json:"country"`
			Prov    string `json:"prov"`
			City    string `json:"city"`
			ISP     string `json:"isp"`
		} `json:"data"`
	}
	if json.NewDecoder(resp.Body).Decode(&res) != nil || res.Ret != 200 {
		return ""
	}
	return joinUniqueGeo(res.Data.Country, res.Data.Prov, res.Data.City, res.Data.ISP)
}

// 源 3：ip-api.com 兜底（海外 IP 识别友好）
func queryIPAPI(client *http.Client, ip string) string {
	resp, err := client.Get("http://ip-api.com/json/" + ip + "?lang=zh-CN&fields=status,country,regionName,city,isp")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var geo struct {
		Status     string `json:"status"`
		Country    string `json:"country"`
		RegionName string `json:"regionName"`
		City       string `json:"city"`
		ISP        string `json:"isp"`
	}
	if json.NewDecoder(resp.Body).Decode(&geo) != nil || geo.Status != "success" {
		return ""
	}
	return joinUniqueGeo(geo.Country, geo.RegionName, geo.City)
}

func joinUniqueGeo(items ...string) string {
	parts := make([]string, 0, len(items))
	for _, p := range items {
		p = strings.TrimSpace(p)
		if p != "" && (len(parts) == 0 || parts[len(parts)-1] != p) {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, " · ")
}
