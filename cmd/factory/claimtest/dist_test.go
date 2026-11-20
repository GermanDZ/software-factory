package claimtest

import (
	"bytes"
	"debug/buildinfo"
	"debug/elf"
	"debug/macho"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// distPlatform is one binary make dist must build.
type distPlatform struct {
	goos, goarch string
}

var distPlatforms = []distPlatform{{"darwin", "arm64"}, {"linux", "amd64"}}

// distEnv is the test's environment without the variables an outer make
// passes down (so `make test` cannot change what the inner make does), with
// GOOS, GOARCH and CGO_ENABLED left for the Makefile to set.
func distEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		switch name {
		case "MAKEFLAGS", "MFLAGS", "MAKELEVEL", "MAKEOVERRIDES", "GOOS", "GOARCH", "CGO_ENABLED", "VERSION", "DIST":
			continue
		}
		env = append(env, kv)
	}
	return env
}

// distMake runs the real `make dist` on this repository with DIST set to a
// temp directory, so the checkout's dist/ is never written, and returns that
// directory.
func distMake(t *testing.T, vars ...string) string {
	t.Helper()
	dir := t.TempDir()
	args := append([]string{"-C", "../../..", "dist", "DIST=" + dir}, vars...)
	cmd := exec.Command("make", args...)
	cmd.Env = distEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("make %v: %v\n%s", args, err, out)
	}
	return dir
}

// distSetting returns the build setting key from a binary's build info.
func distSetting(info *buildinfo.BuildInfo, key string) string {
	for _, s := range info.Settings {
		if s.Key == key {
			return s.Value
		}
	}
	return ""
}

// distArch reads the executable format and machine from the file itself, so
// the check does not rest on the build info alone.
func distArch(t *testing.T, path string) distPlatform {
	t.Helper()
	if f, err := macho.Open(path); err == nil {
		defer f.Close()
		if f.Cpu == macho.CpuArm64 {
			return distPlatform{"darwin", "arm64"}
		}
		return distPlatform{"darwin", f.Cpu.String()}
	}
	if f, err := elf.Open(path); err == nil {
		defer f.Close()
		if f.Machine == elf.EM_X86_64 {
			return distPlatform{"linux", "amd64"}
		}
		return distPlatform{"linux", f.Machine.String()}
	}
	t.Fatalf("%s is neither Mach-O nor ELF", path)
	return distPlatform{}
}

// distCheck checks every binary in dir: it exists under its platform's name,
// is a static, trimmed executable for that platform, and holds want. The one
// for this machine is run, because -X on a misnamed variable is ignored
// silently and only the printed version shows it took.
func distCheck(t *testing.T, dir, want string) {
	t.Helper()
	for _, p := range distPlatforms {
		name := "factory_" + p.goos + "_" + p.goarch
		path := filepath.Join(dir, name)
		info, err := buildinfo.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got := (distPlatform{distSetting(info, "GOOS"), distSetting(info, "GOARCH")}); got != p {
			t.Errorf("%s: build info says %s/%s", name, got.goos, got.goarch)
		}
		if got := distArch(t, path); got != p {
			t.Errorf("%s: the file is a %s/%s executable", name, got.goos, got.goarch)
		}
		if got := distSetting(info, "CGO_ENABLED"); got != "0" {
			t.Errorf("%s: CGO_ENABLED=%q, want 0", name, got)
		}
		if got := distSetting(info, "-trimpath"); got != "true" {
			t.Errorf("%s: -trimpath=%q, want true", name, got)
		}
		// Under -trimpath Go leaves -ldflags out of the build info
		// (cmd/go/internal/load/pkg.go), so the version is looked for in
		// the binary's data, where -X puts the string.
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(b, []byte(want)) {
			t.Errorf("%s: the binary does not hold the version %q", name, want)
		}
		if p.goos != runtime.GOOS || p.goarch != runtime.GOARCH {
			continue
		}
		cmd := exec.Command(path, "version")
		cmd.Dir = t.TempDir()
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Errorf("%s version: %v\n%s", name, err, stderr.String())
		} else if string(out) != want+"\n" {
			t.Errorf("%s version = %q, want %q", name, out, want+"\n")
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(distPlatforms) {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("dist holds %v, want only the %d platform binaries", names, len(distPlatforms))
	}
}

func TestDist(t *testing.T) {
	t.Parallel()
	t.Run("T-005 AC-3: make dist builds darwin/arm64 and linux/amd64 into dist with the version embedded", func(t *testing.T) {
		dir := distMake(t, "VERSION=v0.0.0-dist-test")
		distCheck(t, dir, "v0.0.0-dist-test")
	})
	t.Run("the version defaults to git describe", func(t *testing.T) {
		describe := exec.Command("git", "describe", "--tags", "--always", "--dirty")
		describe.Dir = "../../.."
		out, err := describe.Output()
		if err != nil {
			t.Fatalf("git describe: %v", err)
		}
		want := strings.TrimSpace(string(out))
		dir := distMake(t)
		distCheck(t, dir, want)
	})
}
