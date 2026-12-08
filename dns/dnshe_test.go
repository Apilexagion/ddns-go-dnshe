package dns

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Apilexagion/ddns-go-dnshe/v6/config"
	"github.com/Apilexagion/ddns-go-dnshe/v6/util"
)

func TestParseDnsheResponse(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		want   string
		failed bool
	}{
		{name: "good JSON", body: "{\"success\":true,\"status\":\"good\",\"changed\":true}", want: "good"},
		{name: "nochg JSON", body: "{\"success\":true,\"status\":\"nochg\",\"changed\":false}", want: "nochg"},
		{name: "plain good", body: "good\n", want: "good"},
		{name: "API error", body: "{\"success\":false,\"status\":\"error\",\"message\":\"invalid token\"}", failed: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDnsheResponse([]byte(tt.body))
			if tt.failed {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDnsheUsesSeparateTokensForRecordTypes(t *testing.T) {
	oldEndpoint := dnsheEndpoint
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		var ip struct {
			IP string `json:"ip"`
		}
		if err := json.NewDecoder(r.Body).Decode(&ip); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		switch r.Header.Get("Authorization") {
		case "Bearer token-a":
			if ip.IP != "198.51.100.10" {
				t.Errorf("A record IP = %q", ip.IP)
			}
			w.Write([]byte(`{"success":true,"status":"good"}`))
		case "Bearer token-aaaa":
			if ip.IP != "2001:db8::10" {
				t.Errorf("AAAA record IP = %q", ip.IP)
			}
			w.Write([]byte(`{"success":true,"status":"nochg"}`))
		default:
			t.Errorf("unexpected authorization header")
			http.Error(w, `invalid token`, http.StatusUnauthorized)
		}
	}))
	defer server.Close()
	dnsheEndpoint = server.URL
	t.Cleanup(func() { dnsheEndpoint = oldEndpoint })

	dnshe := &Dnshe{
		DNS: config.DNS{ID: "token-a", Secret: "token-aaaa"},
		Domains: config.Domains{
			Ipv4Addr:    "198.51.100.10",
			Ipv4Cache:   &util.IpCache{},
			Ipv4Domains: []*config.Domain{{DomainName: "a.example.test"}},
			Ipv6Addr:    "2001:db8::10",
			Ipv6Cache:   &util.IpCache{},
			Ipv6Domains: []*config.Domain{{DomainName: "aaaa.example.test"}},
		},
		httpClient: server.Client(),
	}
	dnshe.AddUpdateDomainRecords()

	if got := dnshe.Domains.Ipv4Domains[0].UpdateStatus; got != config.UpdatedSuccess {
		t.Errorf("A record status = %q, want success", got)
	}
	if got := dnshe.Domains.Ipv6Domains[0].UpdateStatus; got != config.UpdatedNothing {
		t.Errorf("AAAA record status = %q, want unchanged", got)
	}
}

func TestDnsheRejectsMultipleRecordsForOneToken(t *testing.T) {
	domains := []*config.Domain{
		{DomainName: "one.example.test"},
		{DomainName: "two.example.test"},
	}
	dnshe := &Dnshe{
		DNS: config.DNS{ID: "token-a"},
		Domains: config.Domains{
			Ipv4Addr:    "198.51.100.10",
			Ipv4Cache:   &util.IpCache{},
			Ipv4Domains: domains,
		},
	}

	dnshe.addUpdateDomainRecords("A")
	for _, domain := range domains {
		if got := domain.UpdateStatus; got != config.UpdatedFailed {
			t.Errorf("record status = %q, want failure", got)
		}
	}
}

func TestDnsheUpdatesMultipleConfiguredRecords(t *testing.T) {
	oldEndpoint := dnsheEndpoint
	seenTokens := make(map[string]bool)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		seenTokens[token] = true
		var body struct {
			IP string `json:"ip"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		wantIP := "198.51.100.25"
		if token == "Bearer token-v6" {
			wantIP = "2001:db8::25"
		}
		if body.IP != wantIP {
			t.Errorf("IP for %s = %q, want %q", token, body.IP, wantIP)
		}
		w.Write([]byte(`{"success":true,"status":"good"}`))
	}))
	defer server.Close()
	dnsheEndpoint = server.URL
	t.Cleanup(func() { dnsheEndpoint = oldEndpoint })

	aDomains := []*config.Domain{{DomainName: "one.example.test"}, {SubDomain: "two", DomainName: "example.test"}}
	aaaaDomains := []*config.Domain{{DomainName: "v6.example.test"}}
	dnshe := &Dnshe{
		Records: []config.DNSHERecord{
			{Type: "A", Domain: "one.example.test", Token: "token-v4-1"},
			{Type: "A", Domain: "two.example.test", Token: "token-v4-2"},
			{Type: "AAAA", Domain: "v6.example.test", Token: "token-v6"},
		},
		Domains: config.Domains{
			Ipv4Addr:    "198.51.100.25",
			Ipv4Cache:   &util.IpCache{},
			Ipv4Domains: aDomains,
			Ipv6Addr:    "2001:db8::25",
			Ipv6Cache:   &util.IpCache{},
			Ipv6Domains: aaaaDomains,
		},
		httpClient: server.Client(),
	}
	dnshe.AddUpdateDomainRecords()

	for _, token := range []string{"Bearer token-v4-1", "Bearer token-v4-2", "Bearer token-v6"} {
		if !seenTokens[token] {
			t.Errorf("missing update for %s", token)
		}
	}
	for _, domain := range append(aDomains, aaaaDomains...) {
		if got := domain.UpdateStatus; got != config.UpdatedSuccess {
			t.Errorf("status = %q, want success", got)
		}
	}
}
