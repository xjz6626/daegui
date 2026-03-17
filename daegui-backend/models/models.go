package models

// DaeConfig 代表了整个配置文件的完整结构
type DaeConfig struct {
	Global       GlobalConfig   `json:"global"`
	Subscription []Subscription `json:"subscription"`
	Node         []Node         `json:"node"`
	DNS          DNSConfig      `json:"dns"`
	Group        []Group        `json:"group"`
	Routing      RoutingConfig  `json:"routing"`
}

// GlobalConfig 全局设置
type GlobalConfig struct {
	TproxyPort                int      `json:"tproxy_port"`
	TproxyPortProtect         bool     `json:"tproxy_port_protect"`
	LogLevel                  string   `json:"log_level"`
	LanInterface              []string `json:"lan_interface"` // 前端传数组，后端转成逗号分隔
	WanInterface              []string `json:"wan_interface"`
	AutoConfigKernelParameter bool     `json:"auto_config_kernel_parameter"`
	TCPCheckURL               string   `json:"tcp_check_url"`
	TCPCheckHTTPMethod        string   `json:"tcp_check_http_method"`
	UDPCheckDNS               string   `json:"udp_check_dns"`
	CheckInterval             string   `json:"check_interval"`
	CheckTolerance            string   `json:"check_tolerance"`
	DialMode                  string   `json:"dial_mode"`
	AllowInsecure             bool     `json:"allow_insecure"`
	MPTCP                     bool     `json:"mptcp"`
}

// Subscription 订阅
type Subscription struct {
	Tag     string `json:"tag"`
	URL     string `json:"url"`
	Persist bool   `json:"persist"` // 决定是否使用 -file 后缀
}

// Node 自定义节点
type Node struct {
	Tag string `json:"tag"`
	URL string `json:"url"`
}

// DNSConfig DNS 设置
type DNSConfig struct {
	IPVersionPrefer int        `json:"ipversion_prefer"`
	Upstream        []Upstream `json:"upstream"`
	Routing         DNSRouting `json:"routing"`
}

type Upstream struct {
	Tag string `json:"tag"`
	URL string `json:"url"`
}

type DNSRouting struct {
	Request  DNSRuleSet `json:"request"`
	Response DNSRuleSet `json:"response"`
}

// DNSRuleSet 通用的规则集（包含规则列表和兜底）
type DNSRuleSet struct {
	Rules    []Rule `json:"rules"`
	Fallback string `json:"fallback"`
}

// Group 节点组
type Group struct {
	Tag     string   `json:"tag"`
	Policy  string   `json:"policy"`
	Filters []string `json:"filters"` // 过滤器列表
}

// RoutingConfig 主路由设置
type RoutingConfig struct {
	Rules    []Rule `json:"rules"`
	Fallback string `json:"fallback"` // 兜底的 group
}

// Rule 通用规则定义 (条件 -> 目标)
type Rule struct {
	Condition string `json:"condition"` // 例如: "domain(geosite:cn)"
	Target    string `json:"target"`    // 例如: "direct" 或 "alidns"
}
