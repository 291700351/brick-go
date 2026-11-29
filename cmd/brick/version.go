// 版本号：发布时 `go install ...@v0.1.x` 会把模块版本写进 build info，
// 优先用它；本地 `go build` 时退回 vcs 信息，别再统一显示 dev。
package main

import (
	"fmt"
	"runtime/debug"
	"strings"
)

// version 仍可由 -ldflags "-X main.version=..." 覆盖。
var version = "dev"

func versionString() string {
	if version != "dev" && version != "" {
		return version
	}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	var rev, dirty string
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			if s.Value == "true" {
				dirty = "-dirty"
			}
		}
	}
	v := bi.Main.Version
	if v != "" && v != "(devel)" {
		if rev != "" {
			return fmt.Sprintf("%s (%s%s)", v, short(rev), dirty)
		}
		return v
	}
	if rev != "" {
		return short(rev) + dirty
	}
	return "dev"
}

func short(rev string) string {
	if len(rev) > 7 {
		return rev[:7]
	}
	return rev
}

func printVersion() {
	fmt.Printf("brick %s\n", versionString())
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Path != "" {
		fmt.Printf("  module: %s\n", strings.TrimSpace(bi.Main.Path))
	}
}
