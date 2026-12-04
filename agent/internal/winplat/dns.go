//go:build windows

package winplat

import (
	"errors"
	"net"
	"regexp"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type adapter struct {
	Index uint32
	GUID  string
	Name  string
	DNS4  []string
	DNS6  []string
	Up    bool
	Type  uint32
}

func adapters() ([]adapter, error) {
	size := uint32(15000)
	var buf []byte
	for i := 0; i < 4; i++ {
		buf = make([]byte, size)
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, windows.GAA_FLAG_SKIP_ANYCAST|windows.GAA_FLAG_SKIP_MULTICAST, 0, (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0])), &size)
		if err == nil {
			break
		}
		if err != windows.ERROR_BUFFER_OVERFLOW {
			return nil, err
		}
		if i == 3 {
			return nil, err
		}
	}
	var out []adapter
	for a := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0])); a != nil; a = a.Next {
		ad := adapter{
			Index: a.IfIndex,
			GUID:  windows.BytePtrToString(a.AdapterName),
			Name:  windows.UTF16PtrToString(a.FriendlyName),
			Up:    a.OperStatus == windows.IfOperStatusUp,
			Type:  a.IfType,
		}
		if ad.Index == 0 {
			ad.Index = a.Ipv6IfIndex
		}
		for d := a.FirstDnsServerAddress; d != nil; d = d.Next {
			ip := d.Address.IP()
			if ip == nil {
				continue
			}
			if ip.To4() != nil {
				ad.DNS4 = append(ad.DNS4, ip.String())
			} else {
				ad.DNS6 = append(ad.DNS6, ip.String())
			}
		}
		out = append(out, ad)
	}
	return out, nil
}

const (
	ifTypeLoopback = 24
	ifTypeTunnel   = 131
)

func managed(a adapter) bool {
	return a.Up && a.Type != ifTypeLoopback && a.Type != ifTypeTunnel && a.GUID != ""
}

func isOurs4(d []string) bool { return len(d) == 1 && d[0] == "127.0.0.1" }
func isOurs6(d []string) bool { return len(d) == 1 && (d[0] == "::1") }

func readNameServer(base, guid string) string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+base+`\Parameters\Interfaces\`+guid, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue("NameServer")
	if err != nil {
		return ""
	}
	return v
}

func (p *Platform) enforceDNS() error {
	ads, err := adapters()
	if err != nil {
		return err
	}
	changed := false
	var errs []error
	for _, a := range ads {
		if !managed(a) {
			continue
		}
		ok4, ok6 := isOurs4(a.DNS4), isOurs6(a.DNS6) || len(a.DNS6) == 0 && !hasIPv6(a)
		if ok4 && ok6 {
			continue
		}
		if _, saved := p.bk.DNS[a.GUID]; !saved {
			v4 := readNameServer("Tcpip", a.GUID)
			v6 := readNameServer("Tcpip6", a.GUID)
			if strings.Contains(v4, "127.0.0.1") {
				v4 = ""
			}
			if strings.Contains(v6, "::1") {
				v6 = ""
			}
			p.bk.DNS[a.GUID] = dnsBackup{V4: v4, V6: v6}
			p.saveBackup()
		}
		idx := strconv.Itoa(int(a.Index))
		if !ok4 {
			if err := hidden(sys32("netsh.exe"), "interface", "ipv4", "set", "dnsservers", "name="+idx, "source=static", "address=127.0.0.1", "register=none", "validate=no"); err != nil {
				errs = append(errs, err)
			}
		}
		if !ok6 {
			_ = hidden(sys32("netsh.exe"), "interface", "ipv6", "set", "dnsservers", "name="+idx, "source=static", "address=::1", "register=none", "validate=no")
		}
		changed = true
	}
	if changed {
		flushDNS()
	}
	return errors.Join(errs...)
}

func hasIPv6(a adapter) bool {
	ifc, err := net.InterfaceByIndex(int(a.Index))
	if err != nil {
		return false
	}
	addrs, _ := ifc.Addrs()
	for _, ad := range addrs {
		if ipn, ok := ad.(*net.IPNet); ok && ipn.IP.To4() == nil {
			return true
		}
	}
	return false
}

var guidRe = regexp.MustCompile(`^\{[0-9A-Fa-f-]{36}\}$`)

func splitNS(v string) []string {
	f := strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' })
	out := f[:0]
	for _, s := range f {
		if net.ParseIP(s) != nil {
			out = append(out, s)
		}
	}
	return out
}

func (p *Platform) restoreDNS() {
	ads, _ := adapters()
	byGUID := map[string]adapter{}
	for _, a := range ads {
		byGUID[a.GUID] = a
	}
	for guid, b := range p.bk.DNS {
		a, ok := byGUID[guid]
		if ok {
			idx := strconv.Itoa(int(a.Index))
			setList("ipv4", idx, splitNS(b.V4))
			setList("ipv6", idx, splitNS(b.V6))
		} else {
			// adapter hozir yo'q — ro'yxatga to'g'ridan-to'g'ri yozamiz
			writeNameServer("Tcpip", guid, b.V4)
			writeNameServer("Tcpip6", guid, b.V6)
		}
	}
	// Zaxirada yo'q, lekin bizning manzilda qolgan adapterlar — DHCPga
	for _, a := range ads {
		if _, ok := p.bk.DNS[a.GUID]; ok || !managed(a) {
			continue
		}
		idx := strconv.Itoa(int(a.Index))
		if isOurs4(a.DNS4) {
			setList("ipv4", idx, nil)
		}
		if isOurs6(a.DNS6) {
			setList("ipv6", idx, nil)
		}
	}
	p.bk.DNS = map[string]dnsBackup{}
	p.saveBackup()
}

func setList(fam, idx string, list []string) {
	netsh := sys32("netsh.exe")
	if len(list) == 0 {
		_ = hidden(netsh, "interface", fam, "set", "dnsservers", "name="+idx, "source=dhcp")
		return
	}
	_ = hidden(netsh, "interface", fam, "set", "dnsservers", "name="+idx, "source=static", "address="+list[0], "register=primary", "validate=no")
	for i, s := range list[1:] {
		_ = hidden(netsh, "interface", fam, "add", "dnsservers", "name="+idx, "address="+s, "index="+strconv.Itoa(i+2), "validate=no")
	}
}

func writeNameServer(base, guid, v string) {
	if !guidRe.MatchString(guid) {
		return
	}
	v = strings.Join(splitNS(v), ",")
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+base+`\Parameters\Interfaces\`+guid, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_ = k.SetStringValue("NameServer", v)
}

var (
	dnsapi       = windows.NewLazySystemDLL("dnsapi.dll")
	procFlushDNS = dnsapi.NewProc("DnsFlushResolverCache")
)

func flushDNS() {
	if procFlushDNS.Find() == nil {
		procFlushDNS.Call()
	}
}
