package scanner

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// MaxPort is the highest valid TCP port number.
const MaxPort = 65535

// services maps well-known TCP ports to their conventional service name.
var services = map[int]string{
	7: "echo", 19: "chargen", 20: "ftp-data", 21: "ftp", 22: "ssh",
	23: "telnet", 25: "smtp", 37: "time", 43: "whois", 53: "dns",
	67: "dhcp", 68: "dhcp", 69: "tftp", 79: "finger", 80: "http",
	88: "kerberos", 110: "pop3", 111: "rpcbind", 119: "nntp", 123: "ntp",
	135: "msrpc", 137: "netbios-ns", 139: "netbios-ssn", 143: "imap",
	161: "snmp", 179: "bgp", 389: "ldap", 443: "https", 445: "smb",
	465: "smtps", 514: "syslog", 515: "printer", 587: "submission",
	631: "ipp", 636: "ldaps", 873: "rsync", 989: "ftps-data",
	990: "ftps", 993: "imaps", 995: "pop3s", 1080: "socks",
	1194: "openvpn", 1433: "mssql", 1521: "oracle", 1723: "pptp",
	2049: "nfs", 2082: "cpanel", 2083: "cpanel-ssl", 2181: "zookeeper",
	2375: "docker", 2376: "docker-ssl", 3000: "dev-http", 3128: "squid",
	3306: "mysql", 3389: "rdp", 4444: "metasploit", 5000: "upnp",
	5432: "postgresql", 5601: "kibana", 5672: "amqp", 5900: "vnc",
	5984: "couchdb", 6379: "redis", 6443: "kubernetes", 7001: "weblogic",
	8000: "http-alt", 8080: "http-proxy", 8081: "http-alt", 8443: "https-alt",
	8888: "http-alt", 9000: "http-alt", 9090: "prometheus", 9200: "elasticsearch",
	9300: "elasticsearch", 11211: "memcached", 15672: "rabbitmq-mgmt",
	27017: "mongodb", 50000: "sap",
}

// topPorts is a curated list of the most commonly interesting TCP ports,
// used by the --top preset. Roughly modeled on nmap's most-frequent ports.
var topPorts = []int{
	21, 22, 23, 25, 53, 80, 110, 111, 135, 139, 143, 161, 179, 389,
	443, 445, 465, 514, 587, 631, 636, 873, 993, 995, 1080, 1194, 1433,
	1521, 1723, 2049, 2082, 2083, 2181, 2375, 2376, 3000, 3128, 3306,
	3389, 5000, 5432, 5601, 5672, 5900, 5984, 6379, 6443, 7001, 8000,
	8080, 8081, 8443, 8888, 9000, 9090, 9200, 9300, 11211, 15672, 27017,
}

// ServiceName returns the conventional service name for a port, or "unknown".
func ServiceName(port int) string {
	if name, ok := services[port]; ok {
		return name
	}
	return "unknown"
}

// TopPorts returns a copy of the curated common-ports preset.
func TopPorts() []int {
	out := make([]int, len(topPorts))
	copy(out, topPorts)
	sort.Ints(out)
	return out
}

// ParsePorts expands a port specification into a sorted, de-duplicated slice.
//
// Accepted syntax is a comma-separated list of single ports and inclusive
// ranges, e.g. "22,80,443", "1-1024", or "22,80,8000-8100". Whitespace around
// tokens is ignored. Every port must be in the range 1..65535.
func ParsePorts(spec string) ([]int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, fmt.Errorf("empty port specification")
	}

	seen := make(map[int]struct{})
	for _, tok := range strings.Split(spec, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}

		if lo, hi, ok := strings.Cut(tok, "-"); ok {
			start, err := parsePort(strings.TrimSpace(lo))
			if err != nil {
				return nil, err
			}
			end, err := parsePort(strings.TrimSpace(hi))
			if err != nil {
				return nil, err
			}
			if start > end {
				return nil, fmt.Errorf("invalid range %q: start is greater than end", tok)
			}
			for p := start; p <= end; p++ {
				seen[p] = struct{}{}
			}
			continue
		}

		p, err := parsePort(tok)
		if err != nil {
			return nil, err
		}
		seen[p] = struct{}{}
	}

	if len(seen) == 0 {
		return nil, fmt.Errorf("no ports in specification %q", spec)
	}

	ports := make([]int, 0, len(seen))
	for p := range seen {
		ports = append(ports, p)
	}
	sort.Ints(ports)
	return ports, nil
}

func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid port %q: not a number", s)
	}
	if n < 1 || n > MaxPort {
		return 0, fmt.Errorf("port %d out of range (must be 1-%d)", n, MaxPort)
	}
	return n, nil
}
