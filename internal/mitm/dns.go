// 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id
package mitm

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// InterceptedDomains maps tool names to their domains for DNS interception.
var InterceptedDomains = map[string][]string{
	"antigravity": {
		"cloudcode-pa.googleapis.com",
		"daily-cloudcode-pa.googleapis.com",
	},
	"codex": {
		"chatgpt.com",
		"api.chatgpt.com",
	},
	"kiro": {
		"runtime.us-east-1.kiro.dev",
	},
	"copilot": {
		"api.githubcopilot.com",
	},
	"cursor": {
		"api.cursor.com",
		"api2.cursor.com",
	},
}

// AllDomains returns all intercepted domains across all tools.
func AllDomains() []string {
	var out []string
	for _, domains := range InterceptedDomains {
		out = append(out, domains...)
	}
	return out
}

// AddHostsEntries adds /etc/hosts entries redirecting intercepted domains to localhost.
// Uses sudo tee with stdin instead of shell interpolation to avoid command
// injection if domains ever become dynamic.
func AddHostsEntries() error {
	if runtime.GOOS == "windows" {
		return fmt.Errorf("windows MITM not yet supported")
	}
	c := exec.CommandContext(context.Background(), "sudo", "tee", "-a", "/etc/hosts")
	c.Stdin = strings.NewReader(hostsEntries())
	return c.Run()
}

// RemoveHostsEntries removes the /etc/hosts block AddHostsEntries appended.
//
// The block is filtered in Go rather than with a sed pattern: matching the
// start marker alone deleted only its own line, so every domain redirect
// survived "mitm disable", and the macOS in-place sed variant differs from
// GNU's. The file is rewritten whole through tee, the same sudo path Add uses.
func RemoveHostsEntries() error {
	if runtime.GOOS == "windows" {
		return fmt.Errorf("windows MITM not yet supported")
	}
	raw, err := os.ReadFile("/etc/hosts")
	if err != nil {
		return err
	}
	c := exec.CommandContext(context.Background(), "sudo", "tee", "/etc/hosts")
	c.Stdin = strings.NewReader(removeHostsBlock(string(raw)))
	return c.Run()
}

// removeHostsBlock drops everything from the start marker through the end
// marker, keeping every other line byte for byte.
func removeHostsBlock(content string) string {
	lines := strings.Split(content, "\n")
	kept := make([]string, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) != "# 9router-mitm" {
			kept = append(kept, lines[i])
			continue
		}
		end := -1
		for j := i + 1; j < len(lines); j++ {
			if strings.TrimSpace(lines[j]) == "# end 9router-mitm" {
				end = j
				break
			}
		}
		if end == -1 {
			// No matching end marker: leave this block (and the rest of the
			// file) untouched rather than deleting every later line.
			kept = append(kept, lines[i])
			continue
		}
		i = end
	}
	return strings.Join(kept, "\n")
}

// CheckDNSStatus verifies that all domains resolve to 127.0.0.1.
func CheckDNSStatus() (map[string]bool, error) {
	results := make(map[string]bool)
	for _, domain := range AllDomains() {
		addrs, err := net.DefaultResolver.LookupHost(context.Background(), domain)
		results[domain] = err == nil && len(addrs) > 0 && addrs[0] == "127.0.0.1"
	}
	return results, nil
}

func hostsEntries() string {
	var b strings.Builder
	b.WriteString("\n# 9router-mitm\n")
	for _, d := range AllDomains() {
		fmt.Fprintf(&b, "127.0.0.1 %s\n", d)
	}
	b.WriteString("# end 9router-mitm\n")
	return b.String()
}
