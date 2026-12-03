package hook

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/text/gstr"
)

var probePaths = []string{"/health", "/ready", "/version"}

// {ctxId} 302 "GET https host /path HTTP/1.1" 0.009, 1.2.3.4, "referer", "ua"
var accessLogRe = regexp.MustCompile(`(\{[0-9a-fA-F]+\})\s+(\d+)\s+"(GET|POST|PUT|PATCH|DELETE|OPTIONS|HEAD)\s+([^"]+)"\s+([0-9.]+),\s*([^,\s]+)`)

func IsProbePath(path string) bool {
	return gstr.InArray(probePaths, normalizeAccessPath(path))
}

func normalizeAccessPath(path string) string {
	path = strings.TrimSpace(path)
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	return strings.TrimRight(path, "/")
}

func requestPath(request string) string {
	for _, field := range strings.Fields(request) {
		if strings.HasPrefix(field, "/") {
			return field
		}
	}
	return ""
}

func durationMS(sec string) int {
	f, err := strconv.ParseFloat(strings.TrimSpace(sec), 64)
	if err != nil || f <= 0 {
		return 0
	}
	ms := int(math.Round(f * 1000))
	if ms < 0 {
		return 0
	}
	return ms
}

func IsNoisyAccessPath(method, path string) bool {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "OPTIONS" || method == "HEAD" {
		return true
	}
	path = normalizeAccessPath(path)
	if IsProbePath(path) {
		return true
	}
	return strings.HasPrefix(path, "/media/assets/") || path == "/media/assets"
}

func IsProbeAccessLogContent(content string) bool {
	method, path, ok := parseAccessLog(content)
	if ok {
		return IsNoisyAccessPath(method, path)
	}
	for _, path := range probePaths {
		if strings.Contains(content, " "+path+" ") ||
			strings.Contains(content, " "+path+"?") ||
			strings.Contains(content, " "+path+"\"") {
			return true
		}
	}
	return strings.Contains(content, " /media/assets/")
}

func parseAccessLog(content string) (method, path string, ok bool) {
	match := accessLogRe.FindStringSubmatch(strings.TrimSpace(content))
	if len(match) < 7 {
		return "", "", false
	}
	path = requestPath(match[3] + " " + match[4])
	if path == "" {
		return "", "", false
	}
	return match[3], path, true
}

func CompactAccessLog(content string) (string, bool) {
	match := accessLogRe.FindStringSubmatch(strings.TrimSpace(content))
	if len(match) < 7 {
		return content, false
	}
	path := normalizeAccessPath(requestPath(match[3] + " " + match[4]))
	if path == "" {
		path = "-"
	}
	ip := strings.TrimSpace(match[6])
	if ip == "" {
		ip = "-"
	}
	return fmt.Sprintf("%s %s %s 耗时%dms %s", match[3], path, match[2], durationMS(match[5]), ip), true
}

// SkipProbeAccessLog drops noisy GoFrame access lines and strips referer/UA from the rest.
func SkipProbeAccessLog(ctx context.Context, in *glog.HandlerInput) {
	content := in.Content
	if content == "" {
		parts := make([]string, 0, len(in.Values))
		for _, value := range in.Values {
			text := strings.TrimSpace(fmt.Sprint(value))
			if text != "" {
				parts = append(parts, text)
			}
		}
		content = strings.Join(parts, " ")
	}
	if IsProbeAccessLogContent(content) {
		return
	}
	if compact, ok := CompactAccessLog(content); ok {
		in.Content = compact
		in.Values = []any{compact}
	}
	in.Next(ctx)
}
