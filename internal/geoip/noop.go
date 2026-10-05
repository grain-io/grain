package geoip

import "net"

type noopResolver struct{}

func NewNoopResolver() Resolver {
	return &noopResolver{}
}

func (n *noopResolver) Lookup(net.IP) Result {
	return Result{}
}
