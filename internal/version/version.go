package version

// Version is the tool version. Override at build time with:
//
//	go build -ldflags "-X dbx-conn-export/internal/version.Version=x.y.z"
var Version = "0.1.0"
