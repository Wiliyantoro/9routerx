package executor

import (
	"os"
	"runtime"
	"strings"

	"github.com/yanstd888/9routerx/internal/providers"
)

// kimiAppVersion mirrors the package version decolua's getAppPackageVersion()
// reports in X-Msh-Version. Kimi accepts any plausible client build; the value
// only has to look like a real client, so one pin is enough.
const kimiAppVersion = "0.6.2"

// withKimiTelemetryHeaders stamps the X-Msh block decolua's buildKimiHeaders
// sends on every inference request. Existing headers win: a connection that
// already pins one of these values keeps it.
func withKimiTelemetryHeaders(cfg providers.ProviderConfig, connData map[string]any) providers.ProviderConfig {
	headers := make(map[string]string, len(cfg.StaticHeaders)+5)
	for key, value := range cfg.StaticHeaders {
		headers[key] = value
	}
	deviceID, _ := connData["deviceId"].(string)
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		deviceID = "unknown"
	}
	for key, value := range map[string]string{
		"X-Msh-Platform":     "9router",
		"X-Msh-Version":      kimiAppVersion,
		"X-Msh-Device-Name":  kimiDeviceName(),
		"X-Msh-Device-Model": kimiDeviceModel(),
		"X-Msh-Device-Id":    headerASCII(deviceID),
	} {
		if !hasHeaderFold(headers, key) {
			headers[key] = value
		}
	}
	cfg.StaticHeaders = headers
	return cfg
}

func hasHeaderFold(headers map[string]string, name string) bool {
	for key := range headers {
		if strings.EqualFold(key, name) {
			return true
		}
	}
	return false
}

func kimiDeviceName() string {
	name, err := os.Hostname()
	name = strings.TrimSpace(name)
	if err != nil || name == "" {
		return "unknown"
	}
	return headerASCII(name)
}

// kimiDeviceModel follows decolua's "<OS> <arch>" shape.
func kimiDeviceModel() string {
	osName := runtime.GOOS
	switch runtime.GOOS {
	case "windows":
		osName = "Windows"
	case "darwin":
		osName = "macOS"
	case "linux":
		osName = "Linux"
	}
	return headerASCII(osName + " " + runtime.GOARCH)
}

func headerASCII(value string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e {
			return -1
		}
		return r
	}, value)
}
