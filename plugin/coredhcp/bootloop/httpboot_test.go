// SPDX-FileCopyrightText: © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// SPDX-License-Identifier: MIT

package bootloop

import (
	"bytes"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/coredhcp/coredhcp/plugins/allocators/bitmap"
	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/insomniacslk/dhcp/iana"
)

func TestHTTPBoot_initial_boot_selection(t *testing.T) {
	tests := []struct {
		name          string
		classID       string
		arch          iana.Arch
		httpBootURI   string
		wantBootFile  string
		wantClassID   string
		wantLogPhrase string
	}{
		{
			name:         "HTTP client unknown MAC receives architecture-specific URL",
			classID:      "HTTPClient:Arch:00016",
			arch:         iana.EFI_X86_64_HTTP,
			httpBootURI:  "http://boot.example/boot/{arch}/boot.efi",
			wantBootFile: "http://boot.example/boot/x86_64/boot.efi",
			wantClassID:  "HTTPClient",
		},
		{
			name:         "PXE client unknown MAC keeps TFTP filename",
			classID:      "PXEClient:Arch:00007",
			arch:         iana.EFI_X86_64,
			wantBootFile: "ipxe-x86_64.efi",
		},
		{
			name:          "HTTP client with URI unset receives no boot filename",
			classID:       "HTTPClient:Arch:00016",
			arch:          iana.EFI_X86_64_HTTP,
			wantLogPhrase: "http_boot_uri is unset",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given
			previousConfig := globalConfig
			globalConfig.httpBootURI = tt.httpBootURI
			t.Cleanup(func() { globalConfig = previousConfig })

			var logs bytes.Buffer
			previousOutput := log.Logger.Out
			log.Logger.SetOutput(&logs)
			t.Cleanup(func() { log.Logger.SetOutput(previousOutput) })

			req := &dhcpv4.DHCPv4{
				ClientHWAddr: net.HardwareAddr{0, 1, 2, 3, 4, 5},
				Options:      dhcpv4.Options{},
			}
			req.Options.Update(dhcpv4.OptClassIdentifier(tt.classID))
			req.Options.Update(dhcpv4.OptClientArch(tt.arch))
			resp := &dhcpv4.DHCPv4{ServerIPAddr: net.ParseIP("192.0.2.1"), Options: dhcpv4.Options{}}
			allocator, err := bitmap.NewIPv4Allocator(net.ParseIP("192.0.2.10"), net.ParseIP("192.0.2.20"))
			if err != nil {
				t.Fatal(err)
			}
			db := openTestDB(t)
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			state := PluginState{Recordsv4: make(map[string]*Record), LeaseTime: time.Minute, leasedb: db, allocator: allocator}

			// When
			got, stop := state.Handler4(req, resp)

			// Then
			if !stop || got == nil {
				t.Fatal("bootloop did not return a response and stop the handler chain")
			}
			if bootFile := string(got.Options.Get(dhcpv4.OptionBootfileName)); bootFile != tt.wantBootFile {
				t.Fatalf("boot filename = %q, want %q", bootFile, tt.wantBootFile)
			}
			if classID := got.ClassIdentifier(); classID != tt.wantClassID {
				t.Fatalf("class identifier = %q, want %q", classID, tt.wantClassID)
			}
			if tt.wantLogPhrase != "" && !strings.Contains(logs.String(), tt.wantLogPhrase) {
				t.Fatalf("logs = %q, want phrase %q", logs.String(), tt.wantLogPhrase)
			}
			if tt.wantLogPhrase != "" && !strings.Contains(logs.String(), "level=warning") {
				t.Fatalf("expected warning level in logs: %s", logs.String())
			}
		})
	}
}

func TestParseConfig_HTTPBootURI(t *testing.T) {
	// When
	cfg, errs := parseConfig("http_boot_uri=http://boot.example/boot/{arch}/boot.efi")

	// Then
	if len(errs) != 0 {
		t.Fatalf("parseConfig() errors = %v", errs)
	}
	if cfg.httpBootURI != "http://boot.example/boot/{arch}/boot.efi" {
		t.Fatalf("httpBootURI = %q", cfg.httpBootURI)
	}
}
