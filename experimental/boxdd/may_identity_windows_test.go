package main

import (
	"path/filepath"
	"testing"
)

func TestMayRouteInstalledLayout(t *testing.T) {
	root := `C:\Program Files\May Route`
	dir := filepath.Join(root, "resources", "daemon")
	location, app, err := installedApplicationPath(filepath.Join(dir, "may-route-daemon.exe"))
	if err != nil || location != root || app != filepath.Join(root, "May Route.exe") {
		t.Fatalf("wrong May Route layout: %q %q %v", location, app, err)
	}
	for _, path := range []string{filepath.Join(dir, "sing-box-daemon.exe"), filepath.Join(root, daemonExecutableName)} {
		if _, _, err := installedApplicationPath(path); err == nil {
			t.Fatalf("unexpected daemon accepted: %s", path)
		}
	}
}
