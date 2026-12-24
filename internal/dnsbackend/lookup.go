package dnsbackend

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// lookup answers a query for qname, given without its trailing dot. Names that don't resolve fall
// back to SOA + NS when qname is the zone apex.
func (b *backend) lookup(qname, qtype string) ([]response, error) {
	switch qtype {
	case "SOA":
		return []response{b.soa(qname)}, nil
	case "NS":
		return []response{b.ns(qname)}, nil
	}

	record, err := b.hostRecord(qname, qtype)
	if err == nil {
		return []response{record}, nil
	}

	if qname == b.apex() {
		return []response{b.soa(qname), b.ns(qname)}, nil
	}

	return nil, err
}

func (b *backend) hostRecord(qname, qtype string) (response, error) {
	if qtype != "A" && qtype != "AAAA" && qtype != "ANY" {
		return response{}, errors.New("Invalid request.")
	}

	hostname, err := b.hostname(qname)
	if err != nil {
		return response{}, err
	}

	if b.cfg.IsHostnameBlocked(hostname) {
		return response{}, errors.New("Hostname is blocked.")
	}

	h, err := b.hosts.GetHost(hostname)
	if err != nil {
		return response{}, err
	}

	recordType := "A"
	if !h.IsIPv4() {
		recordType = "AAAA"
	}

	if qtype != "ANY" && qtype != recordType {
		return response{}, errors.New("IP address is not valid for requested record")
	}

	return response{QType: recordType, QName: qname, Content: h.Ip, TTL: b.cfg.RecordTTL}, nil
}

func (b *backend) soa(qname string) response {
	content := fmt.Sprintf("%s. hostmaster%s. %d 1800 3600 7200 5", b.cfg.SOAFqdn, b.cfg.Domain, time.Now().Unix())
	return response{QType: "SOA", QName: qname, Content: content, TTL: b.cfg.RecordTTL}
}

func (b *backend) ns(qname string) response {
	return response{QType: "NS", QName: qname, Content: b.cfg.SOAFqdn, TTL: b.cfg.RecordTTL}
}

// hostname returns the host part of qname: pi.d.example.org -> pi
func (b *backend) hostname(qname string) (string, error) {
	qname = strings.ToLower(qname)

	if !strings.HasSuffix(qname, b.cfg.Domain) || qname == b.cfg.Domain {
		return "", errors.New("Query name does not correspond to our domain.")
	}

	return strings.TrimSuffix(qname, b.cfg.Domain), nil
}

func (b *backend) apex() string {
	return strings.TrimPrefix(b.cfg.Domain, ".")
}

func (b *backend) zone() string {
	zone := b.apex()
	if !strings.HasSuffix(zone, ".") {
		zone += "."
	}
	return zone
}
