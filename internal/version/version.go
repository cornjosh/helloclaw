// Package version provides version information for helloclaw.
package version

// Version is the current version of helloclaw.
const Version = "0.1.0"

// Name is the name of the application.
const Name = "HelloClaw"

// FullName returns the full name with version.
func FullName() string {
	return Name + " v" + Version
}
