package version

// Version is the application version, injected at build time via ldflags.
// Example: go build -ldflags "-X mistcraft.cn/mistcraft-store/internal/version.Version=v1.2.3"
var Version = "v1.1.0"
