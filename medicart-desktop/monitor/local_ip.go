package monitor

import (
	"fmt"
	"net"
	"sort"
	"strings"
)

// virtualAdapterHints match adapters the TR8 can never reach (WSL, Hyper-V, Docker, VPNs, VMs).
var virtualAdapterHints = []string{
	"vethernet", "wsl", "hyper-v", "docker", "virtualbox", "vmware", "vbox",
	"utun", "tailscale", "zerotier", "wireguard", "bridge", "awdl", "llw", "loopback",
}

// LocalIPv4Addresses returns this computer's LAN IPv4 addresses, physical adapters first.
func LocalIPv4Addresses() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	type candidate struct {
		ip      string
		virtual bool
	}
	var found []candidate
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		name := strings.ToLower(iface.Name)
		virtual := false
		for _, hint := range virtualAdapterHints {
			if strings.Contains(name, hint) {
				virtual = true
				break
			}
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			found = append(found, candidate{ip: ip.String(), virtual: virtual})
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return !found[i].virtual && found[j].virtual })
	out := make([]string, 0, len(found))
	for _, c := range found {
		out = append(out, c.ip)
	}
	return out
}

// MonitorDestinationText tells the user what to enter on the TR8 as the HL7 server address.
func MonitorDestinationText(port int) string {
	if port <= 0 {
		port = DefaultUDPPort
	}
	ips := LocalIPv4Addresses()
	if len(ips) == 0 {
		return fmt.Sprintf("Set TR8 server to this PC's IP, port %d (no network address found — is the PC on the network?)", port)
	}
	text := fmt.Sprintf("Set TR8 server IP %s, port %d", ips[0], port)
	if len(ips) > 1 {
		text += fmt.Sprintf(" (other addresses: %s)", strings.Join(ips[1:], ", "))
	}
	return text
}
