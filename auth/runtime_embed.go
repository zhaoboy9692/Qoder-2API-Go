package auth

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// The UMID machine token is produced by Qoder's native SecurityGuard SDK, not
// by the COSY protocol itself. The helper is embedded here for the server
// platforms we ship, so no Qoder.app / Qoder CLI installation is needed.
//
//go:embed runtimeinfo/runtime-info-linux-amd64
var runtimeInfoLinuxAMD64 []byte

//go:embed runtimeinfo/runtime-info-darwin-arm64
var runtimeInfoDarwinARM64 []byte

//go:embed runtimeinfo/runtime-info-linux-arm64
var runtimeInfoLinuxARM64 []byte

func embeddedRuntimeInfo() []byte {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "linux/amd64":
		return runtimeInfoLinuxAMD64
	case "linux/arm64":
		return runtimeInfoLinuxARM64
	case "darwin/arm64":
		return runtimeInfoDarwinARM64
	default:
		return nil
	}
}

// materializeEmbeddedRuntimeInfo writes the platform helper to a private cache
// file and returns its path. The file name includes a hash so concurrent
// versions cannot clobber each other.
func materializeEmbeddedRuntimeInfo() (string, error) {
	data := embeddedRuntimeInfo()
	if len(data) == 0 {
		return "", fmt.Errorf("no embedded runtime-info helper for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	dir, err := os.UserCacheDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "qoder2api")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	name := fmt.Sprintf("runtime-info-%s-%s-%s", runtime.GOOS, runtime.GOARCH, hex.EncodeToString(sum[:8]))
	path := filepath.Join(dir, name)
	if info, err := os.Stat(path); err == nil && info.Size() == int64(len(data)) {
		return path, nil
	}
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	if err := os.WriteFile(tmp, data, 0o700); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	_ = os.Chmod(path, 0o700)
	return path, nil
}
