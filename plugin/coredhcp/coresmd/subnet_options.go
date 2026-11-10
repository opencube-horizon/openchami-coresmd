// SPDX-FileCopyrightText: © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package coresmd

import (
	"fmt"
	"net"
	"strings"

	"github.com/insomniacslk/dhcp/dhcpv4"
)

type SubnetOptions struct {
	network *net.IPNet
	router  net.IP
	netmask net.IPMask
	dns     net.IP
}

func parseSubnetOptions(raw string) ([]SubnetOptions, error) {
	entries := strings.Split(raw, ";")
	options := make([]SubnetOptions, 0, len(entries))
	for _, entry := range entries {
		cidr, values, ok := strings.Cut(strings.TrimSpace(entry), ":router=")
		if !ok {
			return nil, fmt.Errorf("invalid subnet %q: expected <cidr>:router=<ip>,netmask=<mask>,dns=<ip>", entry)
		}

		_, network, err := net.ParseCIDR(cidr)
		if err != nil || network.IP.To4() == nil {
			return nil, fmt.Errorf("invalid IPv4 CIDR %q", cidr)
		}

		fields := map[string]string{"router": strings.TrimSpace(strings.SplitN(values, ",", 2)[0])}
		for _, field := range strings.Split(values, ",")[1:] {
			key, value, found := strings.Cut(field, "=")
			if !found {
				return nil, fmt.Errorf("invalid subnet option %q", field)
			}
			fields[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}

		router := net.ParseIP(fields["router"]).To4()
		maskIP := net.ParseIP(fields["netmask"]).To4()
		dns := net.ParseIP(fields["dns"]).To4()
		if router == nil || maskIP == nil || dns == nil {
			return nil, fmt.Errorf("subnet %q requires IPv4 router, netmask, and dns values", cidr)
		}
		if !network.Contains(router) {
			return nil, fmt.Errorf("router %s is outside subnet %s", router, cidr)
		}

		options = append(options, SubnetOptions{
			network: network,
			router:  router,
			netmask: net.IPMask(maskIP),
			dns:     dns,
		})
	}
	return options, nil
}

func applySubnetOptions(req, resp *dhcpv4.DHCPv4, options []SubnetOptions) {
	selectionIP := req.GatewayIPAddr
	if len(selectionIP) == 0 || selectionIP.IsUnspecified() {
		selectionIP = resp.ServerIPAddr
	}
	for _, configured := range options {
		if configured.network.Contains(selectionIP) {
			resp.Options.Update(dhcpv4.OptRouter(configured.router))
			resp.Options.Update(dhcpv4.OptSubnetMask(configured.netmask))
			resp.Options.Update(dhcpv4.OptDNS(configured.dns))
			return
		}
	}
}
