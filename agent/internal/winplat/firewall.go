//go:build windows

package winplat

import "strings"

var fwRules = []struct {
	name string
	args []string
}{
	{"Qalqon - DNS bypass block (UDP)", []string{"dir=out", "action=block", "protocol=UDP", "remoteport=53,853"}},
	{"Qalqon - DNS bypass block (TCP)", []string{"dir=out", "action=block", "protocol=TCP", "remoteport=53,853"}},
	// Mashhur ochiq DoH/WARP serverlari (bizning oilaviy provayderlarimiz bu ro'yxatda emas)
	{"Qalqon - public DoH block (TCP)", []string{"dir=out", "action=block", "protocol=TCP", "remoteport=443", "remoteip=" + strings.Join(publicDoH, ",")}},
	{"Qalqon - public DoH block (UDP)", []string{"dir=out", "action=block", "protocol=UDP", "remoteport=443", "remoteip=" + strings.Join(publicDoH, ",")}},
}

var publicDoH = []string{
	"8.8.8.8", "8.8.4.4", "1.1.1.1", "1.0.0.1", "1.1.1.2", "1.0.0.2", "9.9.9.9", "149.112.112.112", "9.9.9.11",
	"208.67.222.222", "208.67.220.220", "94.140.14.14", "94.140.15.15", "76.76.2.0", "76.76.10.0",
	"45.90.28.0", "45.90.30.0", "104.16.248.249", "104.16.249.249", "223.5.5.5", "223.6.6.6", "1.12.12.12", "120.53.53.53",
	"77.88.8.8", "77.88.8.1", "194.242.2.2", "193.110.81.0", "185.253.5.0", "2001:4860:4860::6464", "2001:4860:4860::64", "185.222.222.222", "45.11.45.11", "162.159.36.1", "162.159.46.1",
	"2001:4860:4860::8888", "2001:4860:4860::8844", "2606:4700:4700::1111", "2606:4700:4700::1001", "2620:fe::fe",
}

func ruleExists(name string) bool {
	return hidden(sys32("netsh.exe"), "advfirewall", "firewall", "show", "rule", "name="+name) == nil
}

func ensureFirewall() error {
	for _, r := range fwRules {
		if ruleExists(r.name) {
			continue
		}
		args := append([]string{"advfirewall", "firewall", "add", "rule", "name=" + r.name, "enable=yes", "profile=any"}, r.args...)
		if err := hidden(sys32("netsh.exe"), args...); err != nil {
			return err
		}
	}
	return nil
}

func removeFirewall() {
	for _, r := range fwRules {
		if ruleExists(r.name) {
			_ = hidden(sys32("netsh.exe"), "advfirewall", "firewall", "delete", "rule", "name="+r.name)
		}
	}
}
