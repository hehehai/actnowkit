//go:build darwin

package notchshare

import (
	"context"
	"os/exec"
	"regexp"
	"time"
)

var bundleRe = regexp.MustCompile(`bundleID="([^"]+)"`)

// Running are the bundle ids of the apps running (lsappinfo), for Legacy.
// Off the main thread: it runs a program (about 20 ms).
func Running() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/lsappinfo", "list").Output()
	if err != nil {
		return nil
	}
	var ids []string
	for _, m := range bundleRe.FindAllSubmatch(out, -1) {
		ids = append(ids, string(m[1]))
	}
	return ids
}
