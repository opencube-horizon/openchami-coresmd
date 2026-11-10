<!--
SPDX-FileCopyrightText: © 2024-2025 Triad National Security, LLC.
SPDX-FileCopyrightText: © 2026 OpenCHAMI a Series of LF Projects, LLC

SPDX-License-Identifier: MIT
-->

# CoreDHCP Configuration Examples for CoreSMD

This directory contains example CoreDHCP configurations for the CoreSMD plugin.

## Contents

- [CoreDHCP Configuration Examples for CoreSMD](#coredhcp-configuration-examples-for-coresmd)
  - [Contents](#contents)
  - [DHCPv4 and DHCPv6 Support](#dhcpv4-and-dhcpv6-support)
  - [Positional vs. Key-Value Format](#positional-vs-key-value-format)
  - [Custom Hostnames](#custom-hostnames)

## Positional vs. Key-Value Format

Prior to CoreSMD v0.5.0, positional arguments were used to configure CoreSMD which made it difficult to match configuration values to configuration keys. An example of such configuration would be:

```yaml
plugins:
  - coresmd: https://foobar.openchami.cluster http://172.16.0.253:8081 /root_ca/root_ca.crt 30s 1h false
```

With fresh eyes, it's difficult to see what these values mean. With CoreSMD v0.5.0 and beyond, key-value pairs are used instead. The format is `key=value` with no spaces on either side of the equal sign (think [Linux kernel command line](https://www.man7.org/linux/man-pages/man7/bootparam.7.html)).

To migrate the above configuration to the new format, it would become:

```yaml
plugins:
  - coresmd: svc_base_uri=https://foobar.openchami.cluster ipxe_base_uri=http://172.16.0.253:8081 ca_cert=/root_ca/root_ca.crt cache_valid=30s lease_time=1h single_port=false
```

So as to not have an endless text line, a YAML multi-line string can also be used to separate the arguments:

```yaml
plugins:
  - coresmd: |
      svc_base_uri=https://foobar.openchami.cluster
      ipxe_base_uri=http://172.16.0.253:8081
      ca_cert=/root_ca/root_ca.crt
      cache_valid=30s
      lease_time=1h single_port=false
```

Comments are supported too:

```yaml
plugins:
  - coresmd: |
      /* SMD base URI */
      svc_base_uri=https://foobar.openchami.cluster
      /* BSS boot script base URI */
      ipxe_base_uri=http://172.16.0.253:8081
      /* CA trust bundle */
      ca_cert=/root_ca/root_ca.crt
      /* SMD cache validity duration */
      cache_valid=30s
      /* lease duration */
      lease_time=1h single_port=false
```

See [coredhcp.yaml](coredhcp.yaml) for a full example with documentation comments.

## DHCPv4 and DHCPv6 Support

The **coresmd** plugin supports both DHCPv4 (via `server4`) and DHCPv6 (via `server6`) configurations. Both protocols use the same configuration format and support the same features:

- IP address assignment from SMD inventory
- Custom hostname patterns for nodes and BMCs
- TFTP boot configuration for iPXE
- Configurable lease times and cache validity

### DHCPv6 Considerations

- **IPv6 Address Assignment**: The plugin will automatically select IPv6 addresses from the `IPAddresses` field in SMD's EthernetInterfaces. If both IPv4 and IPv6 addresses are present, DHCPv4 will use IPv4 addresses and DHCPv6 will use IPv6 addresses.
- **FQDN Support**: DHCPv6 uses the FQDN option to set hostnames, following RFC 4704.
- **Boot Configuration**: DHCPv6 supports boot file URL options for network booting with iPXE.
- **Lease Times**: DHCPv6 uses IANA (Identity Association for Non-temporary Addresses) with T1 and T2 timers calculated from the configured lease time.

### Example DHCPv6 Configuration

```yaml
server6:
  listen:
    - "[::]:547"  # Listen on all IPv6 interfaces

plugins:
  - server_id: LL 00:de:ad:be:ef:00
  - dns: fd00:100::254
  - coresmd: |
      svc_base_uri=https://smd.openchami.cluster
      ipxe_base_uri=http://[fd00:100::254]:8081
      ca_cert=/root_ca/root_ca.crt
      cache_valid=30s
      lease_time=1h
      node_pattern=nid{04d}
      bmc_pattern=bmc{04d}
      domain=openchami.cluster
```

See [coredhcp.yaml](coredhcp.yaml) for a complete example showing both DHCPv4 and DHCPv6 configurations.

## Custom Hostnames

Hostname patterns can be used to specify custom hostnames for nodes and BMCs. See [**hostnames.md**](hostnames.md) for more details.

## HTTP Boot and per-subnet DHCP options

The `bootloop` plugin accepts `http_boot_uri=<url>` for unknown UEFI HTTP Boot
clients. The URL may contain `{arch}`, which is replaced with `x86_64`, `i386`,
`arm64`, or `arm32`. PXE clients continue to receive the existing TFTP iPXE
filename. If `http_boot_uri` is unset, an HTTP Boot client receives no boot-file
option.

The `coresmd` plugin accepts per-subnet DHCP options in this form:

```text
subnets=<cidr>:router=<ip>,netmask=<mask>,dns=<ip>[;<cidr>:router=<ip>,netmask=<mask>,dns=<ip>...]
```

Relayed requests select the subnet containing `giaddr`. Direct requests select
the subnet containing `resp.ServerIPAddr` (CoreDHCP's configured `server_id`).
CoreDHCP's Handler4 API does not expose the receiving interface/address: for
direct clients on multiple interfaces, run a separate listener/server instance
with the appropriate `server_id`, or use DHCP relays with nonzero `giaddr`.
When no
entry matches, options already set by CoreDHCP's global `router`, `netmask`, and
`dns` plugins are preserved.

## Publishing container images (explicit opt-in)

`make publish REGISTRY=localhost:5001` builds and pushes `linux/amd64` and
`linux/arm64` images, tagged with `git describe --tags --always`. No publication
is part of the default `make` target. Remote publication is owner-triggered only:
set `REGISTRY` explicitly and `BUILDX_BUILDER` to an appropriate owner-managed
builder. The default builder is `ocb-local`; do not use remote farm builders for
local QA.

For local Colima, start a registry on port **5001** (5000 is macOS AirPlay):

```sh
docker --context colima run -d --restart=always -p 5001:5000 \
  --name ocb-local-registry registry:2
```

Create `buildkitd.toml` outside the source tree:

```toml
[registry."localhost:5001"]
  http = true
  insecure = true
```

The container builder needs host networking to reach Colima's published port.
Create it once (reuse it if present), then publish only to the local registry:

```sh
docker buildx create --name ocb-local --driver docker-container \
  --driver-opt network=host --buildkitd-config /path/to/buildkitd.toml colima
# Only if arm64 emulation is missing:
docker --context colima run --privileged --rm tonistiigi/binfmt --install arm64
make publish REGISTRY=localhost:5001 BUILDX_BUILDER=ocb-local
docker buildx imagetools inspect localhost:5001/openchami/coresmd:$(git describe --tags --always)
```

The Go build stage runs natively and cross-compiles both binaries; the runtime
image's package setup uses arm64 emulation. `.go/` and Git metadata are excluded
from the build context; publication passes source revision metadata as build args.
