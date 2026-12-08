package dns

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/Apilexagion/ddns-go-dnshe/v6/config"
	"github.com/Apilexagion/ddns-go-dnshe/v6/util"
)

// DNSHE DDNS API endpoint. A DNSHE DDNS token is bound to one A/AAAA record.
var dnsheEndpoint = "https://api005.dnshe.com/index.php?m=domain_hub&endpoint=ddns&action=update"

// Dnshe implements DNSHE's token-based DDNS API. DNS.ID and DNS.Secret are
// retained only for legacy configurations without per-record token mappings.
type Dnshe struct {
	DNS        config.DNS
	Domains    config.Domains
	Records    []config.DNSHERecord
	httpClient *http.Client
}

type dnsheResponse struct {
	Success bool   `json:"success"`
	Status  string `json:"status"`
	Changed bool   `json:"changed"`
	IP      string `json:"ip"`
	Message string `json:"message"`
	Error   string `json:"error"`
}

// Init initializes the provider.
func (d *Dnshe) Init(dnsConf *config.DnsConfig, ipv4cache *util.IpCache, ipv6cache *util.IpCache) {
	d.Domains.Ipv4Cache = ipv4cache
	d.Domains.Ipv6Cache = ipv6cache
	d.DNS = dnsConf.DNS
	d.Domains.GetNewIp(dnsConf)
	d.Records = dnsConf.DNSHERecords
	d.httpClient = dnsConf.GetHTTPClient()
}

// AddUpdateDomainRecords updates each token-bound DNSHE A/AAAA record.
func (d *Dnshe) AddUpdateDomainRecords() config.Domains {
	if len(d.Records) > 0 {
		d.addConfiguredRecords()
		return d.Domains
	}
	// Keep compatibility with pre-record-table configurations.
	d.addUpdateDomainRecords("A")
	d.addUpdateDomainRecords("AAAA")
	return d.Domains
}

func (d *Dnshe) addConfiguredRecords() {
	ipByType := make(map[string]string, 2)
	domainsByType := make(map[string][]*config.Domain, 2)
	for _, recordType := range []string{"A", "AAAA"} {
		ipAddr, domains := d.Domains.GetNewIpResult(recordType)
		ipByType[recordType] = ipAddr
		domainsByType[recordType] = domains
		if ipAddr != "" {
			setDnsheStatus(domains, config.UpdatedFailed)
		}
	}
	for _, record := range d.Records {
		recordType := strings.ToUpper(strings.TrimSpace(record.Type))
		if recordType != "A" && recordType != "AAAA" {
			util.Log("DNSHE 记录类型无效: %s", record.Type)
			continue
		}
		ipAddr, domains := ipByType[recordType], domainsByType[recordType]
		if ipAddr == "" || len(domains) == 0 {
			continue
		}
		targets := matchingDnsheDomains(domains, record.Domain)
		if len(targets) == 0 {
			util.Log("DNSHE %s 记录未在域名列表中找到: %s", recordType, record.Domain)
			continue
		}
		if strings.TrimSpace(record.Token) == "" {
			util.Log("DNSHE %s 记录未配置 DDNS Token: %s", recordType, record.Domain)
			setDnsheStatus(targets, config.UpdatedFailed)
			continue
		}
		d.updateRecord(recordType, ipAddr, strings.TrimSpace(record.Token), targets)
	}
}

func (d *Dnshe) addUpdateDomainRecords(recordType string) {
	ipAddr, domains := d.Domains.GetNewIpResult(recordType)
	if ipAddr == "" || len(domains) == 0 {
		return
	}

	token := d.DNS.ID
	if recordType == "AAAA" {
		token = d.DNS.Secret
	}
	if token == "" {
		util.Log("DNSHE %s DDNS Token 未配置", recordType)
		setDnsheStatus(domains, config.UpdatedFailed)
		return
	}
	if len(domains) != 1 {
		util.Log("DNSHE 的 DDNS Token 绑定单条记录; %s 类型需单独配置一个域名, 当前数量: %d", recordType, len(domains))
		setDnsheStatus(domains, config.UpdatedFailed)
		return
	}

	d.updateRecord(recordType, ipAddr, token, domains)
}

func (d *Dnshe) updateRecord(recordType, ipAddr, token string, domains []*config.Domain) {
	body, err := json.Marshal(map[string]string{"ip": ipAddr})
	if err != nil {
		util.Log("DNSHE 请求数据生成失败: %s", err)
		setDnsheStatus(domains, config.UpdatedFailed)
		return
	}

	req, err := http.NewRequest(http.MethodPost, dnsheEndpoint, bytes.NewReader(body))
	if err != nil {
		util.Log("DNSHE 请求创建失败: %s", err)
		setDnsheStatus(domains, config.UpdatedFailed)
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.httpClient.Do(req)
	respBody, err := util.GetHTTPResponseOrg(resp, err)
	if err != nil {
		util.Log("DNSHE 更新 %s 记录失败: %s", recordType, err)
		setDnsheStatus(domains, config.UpdatedFailed)
		return
	}

	status, parseErr := parseDnsheResponse(respBody)
	if parseErr != nil {
		util.Log("DNSHE 更新 %s 记录失败: %s, 返回内容: %s", recordType, parseErr, strings.TrimSpace(string(respBody)))
		setDnsheStatus(domains, config.UpdatedFailed)
		return
	}

	switch status {
	case "good":
		util.Log("DNSHE 更新 %s 记录成功! IP: %s", recordType, ipAddr)
		setDnsheStatus(domains, config.UpdatedSuccess)
	case "nochg":
		util.Log("DNSHE %s 记录未变化, IP: %s", recordType, ipAddr)
		setDnsheStatus(domains, string(config.UpdatedNothing))
	default:
		util.Log("DNSHE 更新 %s 记录返回未知状态: %s", recordType, status)
		setDnsheStatus(domains, config.UpdatedFailed)
	}
}

func matchingDnsheDomains(domains []*config.Domain, domainName string) []*config.Domain {
	want := normalizeDnsheDomain(domainName)
	if want == "" {
		return nil
	}
	var matches []*config.Domain
	for _, domain := range domains {
		if normalizeDnsheDomain(domain.String()) == want {
			matches = append(matches, domain)
		}
	}
	return matches
}

func normalizeDnsheDomain(domainName string) string {
	domainName = strings.TrimSpace(strings.SplitN(domainName, "?", 2)[0])
	if parts := strings.SplitN(domainName, ":", 2); len(parts) == 2 {
		domainName = parts[0] + "." + parts[1]
	}
	domainName = strings.TrimSuffix(strings.ToLower(domainName), ".")
	if domainName == "" {
		return ""
	}
	return config.Domain{DomainName: domainName}.ToASCII()
}

func setDnsheStatus(domains []*config.Domain, status string) {
	for _, domain := range domains {
		switch status {
		case string(config.UpdatedSuccess):
			domain.UpdateStatus = config.UpdatedSuccess
		case string(config.UpdatedNothing):
			domain.UpdateStatus = config.UpdatedNothing
		default:
			domain.UpdateStatus = config.UpdatedFailed
		}
	}
}

func parseDnsheResponse(body []byte) (string, error) {
	var result dnsheResponse
	if err := json.Unmarshal(body, &result); err == nil {
		status := strings.ToLower(strings.TrimSpace(result.Status))
		if result.Success && (status == "good" || status == "nochg") {
			return status, nil
		}
		message := strings.TrimSpace(result.Message)
		if message == "" {
			message = strings.TrimSpace(result.Error)
		}
		if message == "" {
			message = "API 返回 success=false 或未知状态"
		}
		return "", fmt.Errorf("%s", message)
	}

	status := strings.ToLower(strings.TrimSpace(string(body)))
	if status == "good" || status == "nochg" {
		return status, nil
	}
	return "", fmt.Errorf("无法解析 API 返回值")
}
