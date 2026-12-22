package gitreader

import (
	"errors"
	"net/url"
	"path"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func systemProxy(target *url.URL) (string, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer key.Close()
	enabled, _, err := key.GetIntegerValue("ProxyEnable")
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return "", err
	}
	if enabled == 0 {
		if pac, _, _ := key.GetStringValue("AutoConfigURL"); pac != "" {
			return "", errors.New("系统使用了 PAC 脚本，请在全局设置中指定代理")
		}
		return "", nil
	}
	host := strings.ToLower(target.Hostname())
	exceptions, _, _ := key.GetStringValue("ProxyOverride")
	for _, item := range strings.Split(exceptions, ";") {
		pattern := strings.ToLower(strings.TrimSpace(item))
		match, _ := path.Match(pattern, host)
		if match || (pattern == "<local>" && !strings.Contains(host, ".")) {
			return "", nil
		}
	}
	servers, _, err := key.GetStringValue("ProxyServer")
	if err != nil {
		return "", err
	}
	var fallback string
	for _, item := range strings.Split(servers, ";") {
		kind, server, scoped := strings.Cut(strings.TrimSpace(item), "=")
		if !scoped {
			server, kind = kind, target.Scheme
		}
		if server == "" {
			continue
		}
		if strings.EqualFold(kind, target.Scheme) {
			if !strings.Contains(server, "://") {
				server = "http://" + server
			}
			return server, nil
		}
		if strings.EqualFold(kind, "socks") {
			fallback = "socks5h://" + server
		}
	}
	return fallback, nil
}
