// Package appinfo holds build-time metadata injected through -ldflags.
package appinfo

import "strings"

var (
	Name      string
	Version   string
	BuildTime string
)

// EnvPrefix is the prefix used for environment-variable flag overrides.
func EnvPrefix() string {
	return strings.ToUpper(Name)
}
