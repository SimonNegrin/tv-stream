package system

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

type Info struct {
	ServerID  string
	Version   string
	Hostname  string
	Addresses []string
	MAC       string
	Broadcast string
}

type interfaceAddress struct {
	name      string
	mac       string
	ip        string
	broadcast string
}

// Collect reúne los datos de red que necesita el QR y el Wake-on-LAN.
func Collect(wolMAC, serverID, version string) Info {
	hostname, _ := os.Hostname()
	info := Info{
		ServerID: serverID,
		Version:  version,
		Hostname: hostname,
		MAC:      wolMAC,
	}

	interfaces, err := net.Interfaces()
	if err != nil {
		return info
	}

	var found []interfaceAddress
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		mac := ""
		if len(iface.HardwareAddr) > 0 {
			mac = iface.HardwareAddr.String()
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipnet.IP.To4()
			if ip == nil {
				continue
			}
			found = append(found, interfaceAddress{
				name:      iface.Name,
				mac:       mac,
				ip:        ip.String(),
				broadcast: broadcastAddress(ip, ipnet.Mask),
			})
		}
	}

	// Las direcciones de LAN doméstica van primero: el QR y el WOL las usan.
	sort.SliceStable(found, func(i, j int) bool {
		return addressPriority(found[i].ip) > addressPriority(found[j].ip)
	})

	for _, candidate := range found {
		info.Addresses = append(info.Addresses, candidate.ip)
	}

	if info.MAC == "" {
		for _, candidate := range found {
			if isUsableMAC(candidate.mac) && isPhysicalInterface(candidate.name) {
				info.MAC = candidate.mac
				break
			}
		}
	}
	if info.MAC == "" {
		for _, candidate := range found {
			if isUsableMAC(candidate.mac) {
				info.MAC = candidate.mac
				break
			}
		}
	}
	if len(found) > 0 {
		info.Broadcast = found[0].broadcast
	}

	return info
}

func addressPriority(ip string) int {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return 0
	}
	a, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0
	}
	b, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0
	}
	switch {
	case a == 192 && b == 168:
		return 4
	case a == 10:
		return 3
	case a == 172 && b >= 16 && b <= 31:
		return 2
	case a == 169 && b == 254:
		return 0
	default:
		return 1
	}
}

func isPhysicalInterface(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasPrefix(lower, "en") ||
		strings.HasPrefix(lower, "eth") ||
		strings.HasPrefix(lower, "wl")
}

// Algunos entornos virtualizados reportan MAC nulas o locales como 02:00:...
func isUsableMAC(mac string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(mac, "-", ":"))
	return normalized != "" &&
		normalized != "00:00:00:00:00:00" &&
		normalized != "02:00:00:00:00:00"
}

func broadcastAddress(ip net.IP, mask net.IPMask) string {
	if len(mask) == net.IPv6len {
		mask = mask[12:]
	}
	if len(mask) != net.IPv4len || len(ip) != net.IPv4len {
		return ""
	}

	broadcast := make(net.IP, net.IPv4len)
	for i := 0; i < net.IPv4len; i++ {
		broadcast[i] = ip[i] | ^mask[i]
	}
	return broadcast.String()
}

func PowerOff() error {
	if runtime.GOOS != "linux" {
		return errors.New("el apagado remoto solo está disponible en Linux")
	}
	return exec.Command("systemctl", "poweroff").Run()
}

func Reboot() error {
	if runtime.GOOS != "linux" {
		return errors.New("el reinicio remoto solo está disponible en Linux")
	}
	return exec.Command("systemctl", "reboot").Run()
}
