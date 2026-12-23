// Package host defines a registered Host and the hostname and token rules.
package host

import (
	"crypto/sha1"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var hostnameRegex = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?)$`)

type Host struct {
	Hostname string `redis:"-"`
	Ip       string `redis:"ip"`
	Token    string `redis:"token"`
}

func (h *Host) GenerateAndSetToken() {
	hash := sha1.New()
	hash.Write([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
	hash.Write([]byte(h.Hostname))

	h.Token = fmt.Sprintf("%x", hash.Sum(nil))
}

func (h *Host) IsIPv4() bool {
	return strings.Contains(h.Ip, ".")
}

func IsValidHostname(host string) (string, bool) {
	valid := hostnameRegex.MatchString(host)
	host = strings.ToLower(host)
	return host, valid
}

type Store interface {
	GetHost(hostname string) (*Host, error)
	SetHost(host *Host) error
}
