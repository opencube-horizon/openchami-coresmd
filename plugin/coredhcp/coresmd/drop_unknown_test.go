// SPDX-FileCopyrightText: © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package coresmd

import (
	"net"
	"testing"

	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/insomniacslk/dhcp/dhcpv6"

	"github.com/openchami/coresmd/internal/cache"
	"github.com/openchami/coresmd/internal/smdclient"
)

func TestHandler4_unknownMAC_respectsDropUnknown(t *testing.T) {
	oldConfig, oldCache := globalConfig, smdCache
	t.Cleanup(func() { globalConfig, smdCache = oldConfig, oldCache })
	smdCache = &cache.Cache{
		EthernetInterfaces: map[string]smdclient.EthernetInterface{},
		Components:         map[string]smdclient.Component{},
	}

	for _, tt := range []struct {
		name        string
		dropUnknown bool
		wantNil     bool
		wantStop    bool
	}{
		{"drops when enabled", true, true, true},
		{"passes through when disabled", false, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			globalConfig = Config{dropUnknown: tt.dropUnknown}
			hw, err := net.ParseMAC("02:00:00:00:00:01")
			if err != nil {
				t.Fatal(err)
			}
			req, err := dhcpv4.New(dhcpv4.WithHwAddr(hw), dhcpv4.WithMessageType(dhcpv4.MessageTypeDiscover))
			if err != nil {
				t.Fatal(err)
			}
			resp, err := dhcpv4.NewReplyFromRequest(req, dhcpv4.WithMessageType(dhcpv4.MessageTypeOffer))
			if err != nil {
				t.Fatal(err)
			}

			got, stop := Handler4(req, resp)

			if (got == nil) != tt.wantNil || stop != tt.wantStop {
				t.Fatalf("Handler4()=(nil=%v, stop=%v), want (nil=%v, stop=%v)", got == nil, stop, tt.wantNil, tt.wantStop)
			}
		})
	}
}

func TestHandler6_unknownMAC_dropsWhenEnabled(t *testing.T) {
	oldConfig, oldCache := globalConfig, smdCache
	t.Cleanup(func() { globalConfig, smdCache = oldConfig, oldCache })
	globalConfig = Config{dropUnknown: true}
	smdCache = &cache.Cache{
		EthernetInterfaces: map[string]smdclient.EthernetInterface{},
		Components:         map[string]smdclient.Component{},
	}
	hw, err := net.ParseMAC("02:00:00:00:00:01")
	if err != nil {
		t.Fatal(err)
	}
	req, err := dhcpv6.NewSolicit(hw)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := dhcpv6.NewAdvertiseFromSolicit(req)
	if err != nil {
		t.Fatal(err)
	}

	got, stop := Handler6(req, resp)

	if got != nil || !stop {
		t.Fatalf("Handler6()=(%v, %v), want (nil, true)", got, stop)
	}
}
