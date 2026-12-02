// Package {{.PackageName}} is the public API for {{.AppName}}.
//
// Keep implementation details in internal/ and re-export only what callers need.
package {{.PackageName}}

// Version is the module version. Override it at build time with
// -ldflags "-X {{.ModulePath}}.Version=...".
var Version = "dev"
