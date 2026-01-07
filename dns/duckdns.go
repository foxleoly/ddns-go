package dns

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/jeessy2/ddns-go/v6/config"
	"github.com/jeessy2/ddns-go/v6/util"
)

const (
    duckdnsEndpoint string = "https://www.duckdns.org/update"
)

// Duckdns Duckdns
type Duckdns struct {
    DNS     config.DNS
    Domains config.Domains
    TTL     string
}

// DuckdnsResp Duckdns response
type DuckdnsResp struct {
    Success bool   `json:"success"`
    Msg     string `json:"msg"`
}

// Init 初始化
func (d *Duckdns) Init(dnsConf *config.DnsConfig, ipv4cache *util.IpCache, ipv6cache *util.IpCache) {
    d.Domains.Ipv4Cache = ipv4cache
    d.Domains.Ipv6Cache = ipv6cache
    d.DNS = dnsConf.DNS
    d.Domains.GetNewIp(dnsConf)
    if dnsConf.TTL == "" {
        // 默认600s
        d.TTL = "600"
    } else {
        d.TTL = dnsConf.TTL
    }
}

// AddUpdateDomainRecords 添加或更新IPv4/IPv6记录
func (d *Duckdns) AddUpdateDomainRecords() config.Domains {
    d.addUpdateDomainRecords("A")
    d.addUpdateDomainRecords("AAAA")
    util.Log("DuckDNS 更新Dns record %s",d.Domains)
    return d.Domains
}

func (d *Duckdns) addUpdateDomainRecords(recordType string) {
    ipAddr, domains := d.Domains.GetNewIpResult(recordType)

    if ipAddr == "" {
        return
    }

    for _, domain := range domains {
        // For DuckDNS, we need to update each domain with the IP address
        // DuckDNS API only supports updating one domain at a time
        d.updateDomain(domain, recordType, ipAddr)
    }
}

// updateDomain 更新域名记录
func (d *Duckdns) updateDomain(domain *config.Domain, recordType string, ipAddr string) {
    // DuckDNS only supports updating A records, not AAAS records
    // For AAAS records, we'll skip the update
    if recordType == "AAAA" {
        util.Log("DuckDNS does not support AAAS records, skipping update for %s", domain)
        return
    }

    // DuckDNS API requires a token, which is the user's DuckDNS token
    // The token is stored in the DNS ID field
    token := d.DNS.ID

    // DuckDNS API parameters
    params := url.Values{}
    params.Set("domains", domain.DomainName)
    params.Set("token", token)
    params.Set("ip", ipAddr)

    var result DuckdnsResp
    err := d.request(params, &result)

    if err != nil {
        util.Log("更新域名解析 %s 失败! 异常信息: %s", domain, err)
        domain.UpdateStatus = config.UpdatedFailed
        return
    }

    if result.Success {
        util.Log("更新域名解析 %s 成功! IP: %s", domain, ipAddr)
        domain.UpdateStatus = config.UpdatedSuccess
    } else {
        util.Log("更新域名解析 %s 失败! 错误信息: %s", domain, result.Msg)
        domain.UpdateStatus = config.UpdatedFailed
    }
}

// request 统一请求接口
func (d *Duckdns) request(params url.Values, result interface{}) (err error) {
    method := http.MethodGet

    req, err := http.NewRequest(
        method,
        duckdnsEndpoint,
        nil,
    )
    if err != nil {
        return
    }

    req.URL.RawQuery = params.Encode()

    client := util.CreateHTTPClient()
    resp, err := client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    // DuckDNS returns plain text response, not JSON
    // We need to parse the response manually
    body, err := util.GetHTTPResponseOrg(resp, err)
    if err != nil {
        return err
    }

    // DuckDNS returns "OK" for success or "KO" for failure
    bodyStr := strings.TrimSpace(string(body))
    if strings.HasPrefix(bodyStr, "OK") {
        resultData := result.(*DuckdnsResp)
        resultData.Success = true
        resultData.Msg = bodyStr
    } else {
        resultData := result.(*DuckdnsResp)
        resultData.Success = false
        resultData.Msg = bodyStr
    }
    util.Log("Duckdns update: %s", bodyStr)

    return
}