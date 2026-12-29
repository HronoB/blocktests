package node

import (
	"blocktests/internal/collections"
	"fmt"
	"net"
)

type Host struct {
	Ipaddress net.IP
	Port      int

	Key   collections.PublicKey
	trust float32
}

func (host *Host) GetAddress() string {
	return fmt.Sprintf("%s:%d", host.Ipaddress, host.Port)
}

func (host *Host) GetHttp(path string) string {
	result := fmt.Sprintf("http://%s/%s", host.GetAddress(), path)
	return result
}
