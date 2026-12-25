package main

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// Setting names. The environment uses them in upper case: LISTEN_ADDRESS.
const (
	listenAddressKey = "listen_address"
	adminAddressKey  = "admin_address"
	goalsURLKey      = "goals_url"
	ledgerURLKey     = "ledger_url"
	typstBinaryKey   = "typst_binary"
	fontsDirKey      = "fonts_dir"
	timeZoneKey      = "time_zone"
	logLevelKey      = "log_level"
	environmentKey   = "environment"
	sentryDSNKey     = "sentry_dsn"
)

const (
	defaultListenAddress = ":8083"
	defaultAdminAddress  = "127.0.0.1:9093"
	defaultGoalsURL      = "http://127.0.0.1:8082"
	defaultLedgerURL     = "http://127.0.0.1:8081"
	defaultTypstBinary   = "bin/typst"
	defaultFontsDir      = "fonts"
	defaultTimeZone      = "America/Sao_Paulo"
	defaultLogLevel      = "info"
	defaultEnvironment   = "development"
)

// Errors that [readConfig] reports, one per invalid setting.
var (
	errInvalidAddress  = errors.New("invalid address")
	errInvalidURL      = errors.New("invalid URL")
	errInvalidTimeZone = errors.New("invalid time zone")
	errInvalidLogLevel = errors.New("invalid log level")
)

// config holds validated settings; build it with [readConfig].
type config struct {
	listenAddress string // host:port of the public API
	adminAddress  string // host:port of metrics and profiles: never public
	typstBinary   string
	fontsDir      string // where the fonts of the design system are
	ledgerURL     *url.URL
	goalsURL      *url.URL
	location      *time.Location // decides which day it is
	environment   string         // where the service runs, such as "production"
	sentryDSN     string         // empty turns the error reporting off
	logLevel      logrus.Level
}

// readConfig reads and validates every setting. The environment wins over the file.
//
// Parameters:
//   - path: optional configuration file, or "" to read only the environment
//
// The error joins every invalid setting, so that one run shows them all.
func readConfig(path string) (*config, error) {
	settings, err := readSettings(path)
	if err != nil {
		return nil, err
	}

	level, levelErr := parseLogLevel(settings.GetString(logLevelKey))
	ledgerURL, ledgerErr := parseURL(ledgerURLKey, settings.GetString(ledgerURLKey))
	goalsURL, goalsErr := parseURL(goalsURLKey, settings.GetString(goalsURLKey))
	location, locationErr := parseTimeZone(settings.GetString(timeZoneKey))
	loaded := &config{
		listenAddress: settings.GetString(listenAddressKey),
		adminAddress:  settings.GetString(adminAddressKey),
		typstBinary:   settings.GetString(typstBinaryKey),
		fontsDir:      settings.GetString(fontsDirKey),
		ledgerURL:     ledgerURL,
		goalsURL:      goalsURL,
		location:      location,
		environment:   settings.GetString(environmentKey),
		sentryDSN:     settings.GetString(sentryDSNKey),
		logLevel:      level,
	}

	err = errors.Join(
		levelErr,
		ledgerErr,
		goalsErr,
		locationErr,
		checkAddress(listenAddressKey, loaded.listenAddress),
		checkAddress(adminAddressKey, loaded.adminAddress),
	)
	if err != nil {
		return nil, err
	}
	return loaded, nil
}

func readSettings(path string) (*viper.Viper, error) {
	settings := viper.New()
	settings.SetDefault(listenAddressKey, defaultListenAddress)
	settings.SetDefault(adminAddressKey, defaultAdminAddress)
	settings.SetDefault(goalsURLKey, defaultGoalsURL)
	settings.SetDefault(ledgerURLKey, defaultLedgerURL)
	settings.SetDefault(typstBinaryKey, defaultTypstBinary)
	settings.SetDefault(fontsDirKey, defaultFontsDir)
	settings.SetDefault(timeZoneKey, defaultTimeZone)
	settings.SetDefault(logLevelKey, defaultLogLevel)
	settings.SetDefault(environmentKey, defaultEnvironment)
	settings.AutomaticEnv()

	if path == "" {
		return settings, nil
	}
	settings.SetConfigFile(path)
	if err := settings.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read configuration file: %w", err)
	}
	return settings, nil
}

func parseLogLevel(name string) (logrus.Level, error) {
	level, err := logrus.ParseLevel(name)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", errInvalidLogLevel, err)
	}
	return level, nil
}

func parseTimeZone(name string) (*time.Location, error) {
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errInvalidTimeZone, err)
	}
	return location, nil
}

func parseURL(key, address string) (*url.URL, error) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("%w: %s", errInvalidURL, key)
	}
	return parsed, nil
}

func checkAddress(key, address string) error {
	if _, _, err := net.SplitHostPort(address); err != nil {
		return fmt.Errorf("%w: %s=%q", errInvalidAddress, key, address)
	}
	return nil
}
