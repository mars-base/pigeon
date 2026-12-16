package proxy

import (
	"strconv"
	"strings"
)

// Settings keys holding the outbound proxy configuration.
const (
	KeyEnabled  = "proxyEnabled"
	KeyType     = "proxyType"
	KeyHost     = "proxyHost"
	KeyPort     = "proxyPort"
	KeyUsername = "proxyUsername"

	// SecretKey names the proxy password in the encrypted secret table.
	SecretKey = "proxyPassword"
)

// SettingsSource is satisfied structurally by *store.Store.
type SettingsSource interface {
	Settings() (map[string]string, error)
	SecretSetting(key string) (string, error)
}

// Load reads the settings once and returns a dialer, or (nil, nil) when no
// proxy is enabled. Callers keep their direct path when the result is nil, so
// an unconfigured installation behaves exactly as before.
func Load(src SettingsSource) (*Dialer, error) {
	m, err := src.Settings()
	if err != nil {
		return nil, err
	}
	password, err := src.SecretSetting(SecretKey)
	if err != nil {
		return nil, err
	}
	cfg, err := FromSettings(m, password)
	if err != nil {
		return nil, err
	}
	if !cfg.Enabled() {
		return nil, nil
	}
	return &Dialer{Config: cfg}, nil
}

// LoadAccount is Load for one account that may opt out. When optIn is false it
// returns (nil, nil) without reading the settings at all, so an account that
// connects directly can never be broken by an invalid global configuration.
func LoadAccount(src SettingsSource, optIn bool) (*Dialer, error) {
	if !optIn {
		return nil, nil
	}
	return Load(src)
}

// FromSettings validates a settings map plus the proxy password and returns a
// Config. It is a pure function so the API layer can validate a candidate
// update before committing it.
func FromSettings(m map[string]string, password string) (Config, error) {
	if m[KeyEnabled] != "true" {
		return Config{}, nil
	}

	cfg := Config{
		Type:     strings.ToLower(strings.TrimSpace(m[KeyType])),
		Host:     strings.TrimSpace(m[KeyHost]),
		Username: m[KeyUsername],
		Password: password,
	}

	switch cfg.Type {
	case "socks5", "socks5h":
		cfg.Type = "socks5"
	case "http", "https":
		cfg.Type = "http"
	case "":
		return Config{}, configError("choose a proxy protocol")
	default:
		return Config{}, configError("unsupported proxy protocol %q", cfg.Type)
	}

	if cfg.Host == "" {
		return Config{}, configError("the proxy host is empty")
	}
	if len(cfg.Host) > 253 {
		return Config{}, configError("the proxy host is longer than 253 bytes")
	}
	if strings.Contains(cfg.Host, "://") {
		return Config{}, configError("enter the proxy host without a scheme, e.g. 127.0.0.1")
	}
	if strings.ContainsAny(cfg.Host, "/@") || strings.ContainsFunc(cfg.Host, isForbiddenHostByte) {
		return Config{}, configError("the proxy host contains an invalid character")
	}

	port, err := strconv.Atoi(strings.TrimSpace(m[KeyPort]))
	if err != nil {
		return Config{}, configError("the proxy port is not a number")
	}
	if port < 1 || port > 65535 {
		return Config{}, configError("the proxy port must be between 1 and 65535")
	}
	cfg.Port = port

	if len(cfg.Username) > 255 || len(cfg.Password) > 255 {
		return Config{}, configError("the username and password must be at most 255 bytes")
	}
	if strings.ContainsFunc(cfg.Username, isControlByte) || strings.ContainsFunc(cfg.Password, isControlByte) {
		return Config{}, configError("the username or password contains a control character")
	}
	return cfg, nil
}

// isForbiddenHostByte rejects whitespace and control characters, plus the
// characters that would let a host smuggle a port, a path or credentials.
func isForbiddenHostByte(r rune) bool {
	return isControlByte(r) || r == ' ' || r == '\t' || r == '\\' || r == '?' || r == '#'
}

func isControlByte(r rune) bool {
	return r < 0x20 || r == 0x7f
}
