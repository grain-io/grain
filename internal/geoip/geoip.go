package geoip

import "net"

type Resolver interface {
	Lookup(ip net.IP) Result
}

type Result struct {
	Country string
	City    string
	ISP     string
}
