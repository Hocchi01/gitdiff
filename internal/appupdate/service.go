package appupdate

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/Hocchi01/gitdiff/internal/gitreader"
	"github.com/Hocchi01/gitdiff/internal/version"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

const repository = "Hocchi01/gitdiff"

// Info is the small update status surface exposed to the frontend.
type Info struct {
	CurrentVersion string
	Available      bool
	Version        string
	Name           string
	Notes          string
	PublishedAt    string
	State          string
}

type Service struct {
	app       *application.App
	provider  *github.Provider
	transport *http.Transport
}

func (s *Service) Configure(app *application.App) error {
	s.app = app
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment}
	provider, err := github.New(github.Config{
		Repository:    repository,
		ChecksumAsset: "checksums.txt",
		HTTPClient:    &http.Client{Transport: transport},
	})
	if err != nil {
		return err
	}
	s.provider = provider
	s.transport = transport
	return app.Updater.Init(updater.Config{
		CurrentVersion: version.Current,
		Providers:      []updater.Provider{provider},
		Window:         updater.WindowNone,
	})
}

func (s *Service) Version() string { return version.Current }

// Check checks the public GitHub Releases feed. proxy may be empty to use the
// process environment, or a URL such as http://127.0.0.1:7890.
func (s *Service) Check(proxy string) (Info, error) {
	if s.app == nil || s.provider == nil {
		return Info{}, errors.New("更新服务尚未准备好")
	}
	if err := s.setProxy(proxy); err != nil {
		return Info{}, err
	}
	release, err := s.app.Updater.Check(context.Background())
	if err != nil {
		return Info{CurrentVersion: version.Current, State: string(s.app.Updater.State())}, err
	}
	if release == nil {
		return Info{CurrentVersion: version.Current, State: string(s.app.Updater.State())}, nil
	}
	return Info{
		CurrentVersion: version.Current,
		Available:      true,
		Version:        release.Version,
		Name:           release.Name,
		Notes:          release.Notes,
		PublishedAt:    release.PublishedAt.Format("2006-01-02"),
		State:          string(s.app.Updater.State()),
	}, nil
}

func (s *Service) DownloadAndInstall() error {
	if s.app == nil {
		return errors.New("更新服务尚未准备好")
	}
	return s.app.Updater.DownloadAndInstall(context.Background())
}

func (s *Service) Restart() error {
	if s.app == nil {
		return errors.New("更新服务尚未准备好")
	}
	return s.app.Updater.Restart(context.Background())
}

func (s *Service) State() string {
	if s.app == nil {
		return string(updater.StateUnconfigured)
	}
	return string(s.app.Updater.State())
}

func (s *Service) setProxy(raw string) error {
	raw = strings.TrimSpace(raw)
	if s.transport == nil || s.provider == nil {
		return errors.New("更新服务尚未准备好")
	}
	if raw == "" {
		system, err := gitreader.SystemProxyForURL("https://api.github.com")
		if err != nil {
			return err
		}
		raw = system
		if raw == "" {
			s.transport.Proxy = http.ProxyFromEnvironment
			return nil
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("代理地址无效，请填写协议、主机和端口")
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	default:
		return errors.New("更新暂支持 HTTP 或 HTTPS 代理")
	}
	s.transport.Proxy = http.ProxyURL(u)
	return nil
}
