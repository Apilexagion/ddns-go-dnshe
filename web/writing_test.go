package web

import (
	"testing"

	"github.com/Apilexagion/ddns-go-dnshe/v6/config"
)

func TestGetDnsheRecordsForJSMigratesLegacyTokens(t *testing.T) {
	conf := &config.DnsConfig{DNS: config.DNS{
		Name:   "dnshe",
		ID:     "ipv4-token-secret",
		Secret: "ipv6-token-secret",
	}}
	conf.Ipv4.Domains = []string{"one.example.test", "two.example.test"}
	conf.Ipv6.Domains = []string{"v6.example.test"}

	records := getDnsheRecordsForJS(conf)
	if len(records) != 3 {
		t.Fatalf("got %d migrated records, want 3", len(records))
	}
	if records[0].Type != "A" || records[0].Domain != "one.example.test" || records[0].Token != hideSecret(conf.DNS.ID) {
		t.Errorf("unexpected first migrated record: %+v", records[0])
	}
	if records[1].Token != "" {
		t.Errorf("legacy token should not be copied to another record: %q", records[1].Token)
	}
	if records[2].Type != "AAAA" || records[2].Domain != "v6.example.test" || records[2].Token != hideSecret(conf.DNS.Secret) {
		t.Errorf("unexpected IPv6 migrated record: %+v", records[2])
	}
}

func TestRestoreDnsheTokensPreservesMaskedTokenWhenDomainChanges(t *testing.T) {
	previous := &config.DnsConfig{
		DNS: config.DNS{Name: "dnshe"},
		DNSHERecords: []config.DNSHERecord{{
			Type: "A", Domain: "old.example.test", Token: "long-dnshe-token",
		}},
	}
	records := []config.DNSHERecord{{
		Type: "A", Domain: "new.example.test", Token: hideSecret("long-dnshe-token"),
	}}

	got := restoreDnsheTokens(records, previous)
	if got[0].Token != "long-dnshe-token" {
		t.Fatalf("token = %q, want original token", got[0].Token)
	}
}
