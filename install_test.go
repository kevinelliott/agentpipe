//go:build linux || darwin

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallerFindsReleaseBinary(t *testing.T) {
	script, err := filepath.Abs("install.sh")
	if err != nil {
		t.Fatal(err)
	}
	// The release workflow packages the platform-suffixed binary. The older
	// plain name is also recognized. Neither fixture is ever executed.
	for _, member := range []string{"agentpipe_linux_amd64", "agentpipe", "README.txt"} {
		t.Run(member, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command("bash", "-eu", "-c", installerFixture, "fixture", script, member)
			cmd.Dir = dir
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "TMPDIR=" + dir}
			got, err := cmd.CombinedOutput()
			leftover, globErr := filepath.Glob(filepath.Join(dir, "agentpipe-install.*"))
			if globErr != nil || len(leftover) != 0 {
				t.Fatalf("installer staging directory was not cleaned: %v (%v)", leftover, globErr)
			}
			if member == "README.txt" {
				if err == nil || !strings.Contains(string(got), "No AgentPipe executable found") {
					t.Fatalf("expected missing executable error, got %v\n%s", err, got)
				}
				if _, err := os.Stat(filepath.Join(dir, "installed")); !os.IsNotExist(err) {
					t.Fatalf("installer accepted an unrelated archive member: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("install failed: %v\n%s", err, got)
			}
			if !strings.Contains(string(got), "AgentPipe installed successfully!") {
				t.Fatalf("missing completion message: %s", got)
			}
		})
	}
}

// Use the real tar reader with inert bytes. No download, sudo, executable or
// source-install fallback may run; only the supplied fixture may be installed.
const installerFixture = `
script=$1
member=$2
fixture="$PWD/release.tar.gz"
printf '%s' 'fixture bytes' > "$member"
tar -czf "$fixture" "$member"
uname() {
  case "$1" in -s) printf Linux;; -m) printf x86_64;; *) return 1;; esac
}
curl() {
  if [[ "$1" == -s ]]; then
    printf '{"tag_name":"v0.7.0"}\n'
  else
    [[ "$2" == -o && "$3" == "$TMPDIR"/* ]] || return 97
    cp "$fixture" "$3"
  fi
}
go() { return 98; }
sudo() {
  [[ "$1" == install && "$2" == -m && "$3" == 0755 ]] || return 99
  [[ "$4" == "$TMPDIR"/* && "$5" == /usr/local/bin/agentpipe ]] || return 99
  [[ "$(cat "$4")" == 'fixture bytes' ]] || return 99
  : > "$PWD/installed"
}
. "$script"
test -f "$PWD/installed"
`
