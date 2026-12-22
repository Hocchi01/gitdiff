package gitreader

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

func validateProxy(raw string) error {
	u, err := url.Parse(raw)
	if err == nil && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(raw, "?#") && u.Path == "" {
		switch u.Scheme {
		case "http", "https", "socks5", "socks5h":
			if port, err := strconv.ParseUint(u.Port(), 10, 16); err == nil && port > 0 {
				return nil
			}
		}
	}
	return errors.New("代理地址无效，请填写协议、主机和端口，例如 http://127.0.0.1:7890")
}

// An empty override selects the OS proxy. Git's own settings take precedence
// over environment defaults, whereas a manual choice overrides both.
func proxyOptions(target, remote, override string) (env, args []string, err error) {
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" {
		return nil, nil, nil
	}
	if override != "" {
		if err := validateProxy(override); err != nil {
			return nil, nil, err
		}
		return []string{"no_proxy=", "NO_PROXY="}, []string{"-c", "remote." + remote + ".proxy=" + override}, nil
	}
	u.User, u.RawQuery, u.Fragment = nil, "", ""
	proxy, err := systemProxy(u)
	if err != nil || proxy == "" {
		return nil, nil, err
	}
	if err := validateProxy(proxy); err != nil {
		return nil, nil, err
	}
	return []string{u.Scheme + "_proxy=" + proxy, strings.ToUpper(u.Scheme) + "_PROXY=" + proxy}, nil, nil
}
