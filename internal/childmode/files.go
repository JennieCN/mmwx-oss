package childmode

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var ErrPathNotAllowed = errors.New("path not allowed")

// resolveAllowedPath cleans targetPath and verifies it resides strictly inside
// one of allowedDirs. Rejects empty paths, relative escapes (..), and paths
// outside the allowlist (e.g. /etc/passwd).
func resolveAllowedPath(targetPath string, allowedDirs []string) (string, error) {
	trimmed := strings.TrimSpace(targetPath)
	if trimmed == "" {
		return "", fmt.Errorf("%w: empty path", ErrPathNotAllowed)
	}
	if strings.ContainsRune(trimmed, '\x00') {
		return "", fmt.Errorf("%w: null byte in path", ErrPathNotAllowed)
	}

	absTarget, err := filepath.Abs(filepath.Clean(trimmed))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrPathNotAllowed, err)
	}

	evalTarget := resolveWithExistingSymlinks(absTarget)

	for _, dir := range allowedDirs {
		if strings.TrimSpace(dir) == "" {
			continue
		}
		absDir, err := filepath.Abs(filepath.Clean(dir))
		if err != nil {
			continue
		}
		evalDir := resolveWithExistingSymlinks(absDir)
		rel, err := filepath.Rel(evalDir, evalTarget)
		if err != nil {
			continue
		}
		if rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return absTarget, nil
		}
	}
	return "", fmt.Errorf("%w: %s", ErrPathNotAllowed, targetPath)
}

func resolveWithExistingSymlinks(absPath string) string {
	cur := absPath
	var suffix []string
	for {
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			for i := len(suffix) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, suffix[i])
			}
			return resolved
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return absPath
		}
		suffix = append(suffix, filepath.Base(cur))
		cur = parent
	}
}

// resolveFilenameInAllowedDirs resolves a plain filename (using filepath.Base)
// into the first existing directory in allowedDirs, or the first directory if
// none exist yet. Rejects directory traversal or path separators in name.
func resolveFilenameInAllowedDirs(name string, allowedDirs []string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", fmt.Errorf("%w: empty filename", ErrPathNotAllowed)
	}
	if strings.ContainsRune(trimmed, '\x00') {
		return "", fmt.Errorf("%w: null byte in filename", ErrPathNotAllowed)
	}
	if strings.ContainsAny(trimmed, "/\\") || trimmed == "." || trimmed == ".." {
		return "", fmt.Errorf("%w: filename must not contain path separators or traversal: %s", ErrPathNotAllowed, name)
	}
	base := filepath.Base(trimmed)
	if base != trimmed || base == "." || base == ".." {
		return "", fmt.Errorf("%w: invalid filename: %s", ErrPathNotAllowed, name)
	}

	var chosenDir string
	for _, dir := range allowedDirs {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			chosenDir = dir
			break
		}
	}
	if chosenDir == "" {
		if len(allowedDirs) == 0 {
			return "", fmt.Errorf("%w: no allowed directories configured", ErrPathNotAllowed)
		}
		chosenDir = allowedDirs[0]
	}
	return resolveAllowedPath(filepath.Join(chosenDir, base), allowedDirs)
}

// atomicWriteFile writes data to targetPath via a temporary file in the same
// directory followed by Sync and Rename.
func atomicWriteFile(targetPath string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".mmwx-tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	cleanup = false
	return nil
}
