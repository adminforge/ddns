package model

type HostRepository interface {
	GetHost(hostname string) (*Host, error)
	SetHost(host *Host) error
}
