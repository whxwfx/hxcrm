// Package ua derives a display label from a User-Agent. The result is never an identity credential.
package ua

import "strings"

// Parse returns an operating-system name, a browser name, and a client kind: browser, mobile, or api.
func Parse(raw string) (osName, browser, clientType string) {
	l := strings.ToLower(raw)
	osName, browser, clientType = "Unknown", "Unknown", "browser"
	switch {
	case strings.Contains(l, "windows"):
		osName = "Windows"
	case strings.Contains(l, "android"):
		osName = "Android"
	case strings.Contains(l, "iphone"), strings.Contains(l, "ipad"), strings.Contains(l, "ios"):
		osName = "iOS"
	case strings.Contains(l, "mac os"), strings.Contains(l, "macintosh"):
		osName = "macOS"
	case strings.Contains(l, "cros"):
		osName = "ChromeOS"
	case strings.Contains(l, "linux"):
		osName = "Linux"
	}
	switch {
	case strings.Contains(l, "edg/"), strings.Contains(l, "edge/"):
		browser = "Edge"
	case strings.Contains(l, "opr/"), strings.Contains(l, "opera"):
		browser = "Opera"
	case strings.Contains(l, "firefox"):
		browser = "Firefox"
	case strings.Contains(l, "chrome"), strings.Contains(l, "crios"):
		browser = "Chrome"
	case strings.Contains(l, "safari"):
		browser = "Safari"
	}
	switch {
	case raw == "":
		clientType = "api"
	case osName == "Android" || osName == "iOS":
		clientType = "mobile"
	}
	return
}
