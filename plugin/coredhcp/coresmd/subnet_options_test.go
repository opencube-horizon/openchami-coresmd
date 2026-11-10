// SPDX-FileCopyrightText: © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package coresmd

import (
	"net"
	"testing"

	"github.com/insomniacslk/dhcp/dhcpv4"
)

func TestSubnetOptions_selects_by_request_path(t *testing.T) {
	options, err := parseSubnetOptions("172.109.0.0/24:router=172.109.0.1,netmask=255.255.255.0,dns=172.109.0.2;172.110.0.0/24:router=172.110.0.1,netmask=255.255.255.0,dns=172.110.0.2")
	if err != nil {
		t.Fatalf("parse subnet options: %v", err)
	}

	tests := []struct {
		name       string
		giaddr     net.IP
		serverIP   net.IP
		wantRouter net.IP
		wantMask   net.IPMask
		wantDNS    net.IP
	}{
		{
			name:       "relayed request uses subnet containing giaddr",
			giaddr:     net.ParseIP("172.109.0.1"),
			serverIP:   net.ParseIP("172.110.0.10"),
			wantRouter: net.ParseIP("172.109.0.1"),
			wantMask:   net.CIDRMask(24, 32),
			wantDNS:    net.ParseIP("172.109.0.2"),
		},
		{
			name:       "direct request uses subnet containing receiving server address",
			giaddr:     net.IPv4zero,
			serverIP:   net.ParseIP("172.110.0.10"),
			wantRouter: net.ParseIP("172.110.0.1"),
			wantMask:   net.CIDRMask(24, 32),
			wantDNS:    net.ParseIP("172.110.0.2"),
		},
		{
			name:       "no matching subnet preserves global plugin options",
			giaddr:     net.ParseIP("192.0.2.1"),
			serverIP:   net.ParseIP("192.0.2.2"),
			wantRouter: net.ParseIP("10.0.0.1"),
			wantMask:   net.CIDRMask(16, 32),
			wantDNS:    net.ParseIP("10.0.0.2"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given
			req := &dhcpv4.DHCPv4{GatewayIPAddr: tt.giaddr}
			resp := &dhcpv4.DHCPv4{ServerIPAddr: tt.serverIP, Options: dhcpv4.Options{}}
			resp.Options.Update(dhcpv4.OptRouter(net.ParseIP("10.0.0.1")))
			resp.Options.Update(dhcpv4.OptSubnetMask(net.CIDRMask(16, 32)))
			resp.Options.Update(dhcpv4.OptDNS(net.ParseIP("10.0.0.2")))

			// When
			applySubnetOptions(req, resp, options)

			// Then
			if got := dhcpv4.GetIPs(dhcpv4.OptionRouter, resp.Options); len(got) != 1 || !got[0].Equal(tt.wantRouter) {
				t.Fatalf("router = %v, want %s", got, tt.wantRouter)
			}
			if got := dhcpv4.GetIP(dhcpv4.OptionSubnetMask, resp.Options); !got.Equal(net.IP(tt.wantMask)) {
				t.Fatalf("netmask = %s, want %s", got, net.IP(tt.wantMask))
			}
			if got := dhcpv4.GetIPs(dhcpv4.OptionDomainNameServer, resp.Options); len(got) != 1 || !got[0].Equal(tt.wantDNS) {
				t.Fatalf("dns = %v, want %s", got, tt.wantDNS)
			}
		})
	}
}

func TestSubnetOptions_parse_from_config(t *testing.T) {
	// When
	cfg, errs := parseConfig("subnets=172.109.0.0/24:router=172.109.0.1,netmask=255.255.255.0,dns=172.109.0.2")

	// Then
	if len(errs) != 0 {
		t.Fatalf("parseConfig() errors = %v", errs)
	}
	if len(cfg.subnetOptions) != 1 {
		t.Fatalf("subnet options count = %d, want 1", len(cfg.subnetOptions))
	}
}
