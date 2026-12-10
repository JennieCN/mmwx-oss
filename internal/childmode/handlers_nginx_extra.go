package childmode

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func (s *Server) handleNginxInstall(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	out, err := s.runner.Run(ctx, "bash", "-c", "if command -v dnf >/dev/null 2>&1; then dnf install -y nginx; elif command -v yum >/dev/null 2>&1; then yum install -y nginx; else apt-get update && apt-get install -y nginx; fi")
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("nginx install failed: %v (%s)", err, strings.TrimSpace(string(out))))
		return
	}
	s.writeJSON(w, http.StatusOK, "nginx installed", map[string]any{
		"output": strings.TrimSpace(string(out)),
	})
}

func (s *Server) handleNginxRemove(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()

	_, _ = runSystemctl(ctx, s.runner, "stop", "nginx")
	out, err := s.runner.Run(ctx, "bash", "-c", "if command -v dnf >/dev/null 2>&1; then dnf remove -y nginx; elif command -v yum >/dev/null 2>&1; then yum remove -y nginx; else apt-get remove -y nginx nginx-common; fi")
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("nginx remove failed: %v (%s)", err, strings.TrimSpace(string(out))))
		return
	}
	s.writeJSON(w, http.StatusOK, "nginx removed", map[string]any{
		"output": strings.TrimSpace(string(out)),
	})
}

func (s *Server) handleNginxConfigGet(w http.ResponseWriter, r *http.Request) {
	raw, err := os.ReadFile(s.cfg.NginxConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			s.writeError(w, r, http.StatusNotFound, fmt.Sprintf("nginx config not found: %s", s.cfg.NginxConfigPath))
			return
		}
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read nginx config: %v", err))
		return
	}
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"path":    s.cfg.NginxConfigPath,
		"content": string(raw),
	})
}

func (s *Server) handleNginxConfigPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content string `json:"content"`
		Path    string `json:"path"`
	}
	if err := decodeJSONBody(w, r, 4<<20, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}
	target := strings.TrimSpace(req.Path)
	if target == "" {
		target = s.cfg.NginxConfigPath
	}
	if err := s.writeNginxWithRollback(r.Context(), target, []byte(req.Content)); err != nil {
		if errors.Is(err, ErrPathNotAllowed) {
			s.writeError(w, r, http.StatusForbidden, err.Error())
			return
		}
		s.writeError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	s.writeJSON(w, http.StatusOK, "nginx config saved", map[string]any{
		"path": target,
	})
}

func (s *Server) handleNginxConfigFilesGet(w http.ResponseWriter, r *http.Request) {
	pathParam := strings.TrimSpace(r.URL.Query().Get("path"))
	if pathParam != "" {
		resolved, err := resolveAllowedPath(pathParam, s.cfg.NginxAllowedDirs)
		if err != nil {
			s.writeError(w, r, http.StatusForbidden, err.Error())
			return
		}
		raw, err := os.ReadFile(resolved)
		if err != nil {
			if os.IsNotExist(err) {
				s.writeError(w, r, http.StatusNotFound, fmt.Sprintf("file not found: %s", resolved))
				return
			}
			s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read file: %v", err))
			return
		}
		s.writeJSON(w, http.StatusOK, "ok", map[string]any{
			"path":    resolved,
			"content": string(raw),
		})
		return
	}

	files := make([]string, 0)
	for _, dir := range s.cfg.NginxAllowedDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				files = append(files, filepath.Join(dir, entry.Name()))
			}
		}
		break
	}
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"files": files,
	})
}

func (s *Server) handleNginxConfigFilesPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := decodeJSONBody(w, r, 4<<20, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}
	if err := s.writeNginxWithRollback(r.Context(), req.Path, []byte(req.Content)); err != nil {
		if errors.Is(err, ErrPathNotAllowed) {
			s.writeError(w, r, http.StatusForbidden, err.Error())
			return
		}
		s.writeError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	s.writeJSON(w, http.StatusOK, "nginx config file saved", map[string]any{
		"path": req.Path,
	})
}

func (s *Server) writeNginxWithRollback(ctx context.Context, targetPath string, content []byte) error {
	resolved, err := resolveAllowedPath(targetPath, s.cfg.NginxAllowedDirs)
	if err != nil {
		return err
	}

	var prevContent []byte
	var hadPrev bool
	if raw, readErr := os.ReadFile(resolved); readErr == nil {
		prevContent = raw
		hadPrev = true
		backupPath := fmt.Sprintf("%s.bak.%s", resolved, time.Now().Format("20060102150405"))
		_ = atomicWriteFile(backupPath, prevContent, 0644)
	}

	if err := atomicWriteFile(resolved, content, 0644); err != nil {
		return err
	}

	testCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if out, err := s.runner.Run(testCtx, "nginx", "-t"); err != nil {
		if hadPrev {
			_ = atomicWriteFile(resolved, prevContent, 0644)
		} else {
			_ = os.Remove(resolved)
		}
		return fmt.Errorf("Invalid nginx config: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func (s *Server) handleForwardApply(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Rules []ForwardRule `json:"rules"`
	}
	if err := decodeJSONBody(w, r, 2<<20, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}

	normalized := make([]ForwardRule, len(req.Rules))
	copy(normalized, req.Rules)
	for i := range normalized {
		if normalized[i].ID == "" {
			normalized[i].ID = fmt.Sprintf("%s->%s", normalized[i].Listen, normalized[i].Upstream)
		}
	}
	sort.Slice(normalized, func(i, j int) bool {
		if normalized[i].ID != normalized[j].ID {
			return normalized[i].ID < normalized[j].ID
		}
		return normalized[i].Listen < normalized[j].Listen
	})

	canonical, err := json.Marshal(normalized)
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("marshal rules: %v", err))
		return
	}
	sum := sha256.Sum256(canonical)
	hashHex := hex.EncodeToString(sum[:])

	s.forwardMu.Lock()
	defer s.forwardMu.Unlock()

	if s.forwardHash == hashHex && s.forwardRevision > 0 {
		s.writeJSON(w, http.StatusOK, "forward rules unchanged", map[string]any{
			"applied":   false,
			"unchanged": true,
			"revision":  s.forwardRevision,
			"checksum":  s.forwardHash,
			"rules":     s.forwardRules,
		})
		return
	}

	s.forwardRules = normalized
	s.forwardHash = hashHex
	s.forwardRevision++

	s.writeJSON(w, http.StatusOK, "forward rules applied", map[string]any{
		"applied":   true,
		"unchanged": false,
		"revision":  s.forwardRevision,
		"checksum":  s.forwardHash,
		"rules":     s.forwardRules,
	})
}

func (s *Server) handleForwardRules(w http.ResponseWriter, r *http.Request) {
	s.forwardMu.RLock()
	defer s.forwardMu.RUnlock()

	rules := s.forwardRules
	if rules == nil {
		rules = []ForwardRule{}
	}
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"revision": s.forwardRevision,
		"checksum": s.forwardHash,
		"rules":    rules,
	})
}

func (s *Server) handleCertDeploy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Domain   string `json:"domain"`
		CertPEM  string `json:"cert_pem"`
		KeyPEM   string `json:"key_pem"`
		CertPath string `json:"cert_path"`
		KeyPath  string `json:"key_path"`
		Reload   string `json:"reload"`
	}
	if err := decodeJSONBody(w, r, 4<<20, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}
	if strings.TrimSpace(req.CertPEM) == "" || strings.TrimSpace(req.KeyPEM) == "" {
		s.writeError(w, r, http.StatusBadRequest, "cert_pem and key_pem are required")
		return
	}
	if strings.TrimSpace(req.CertPath) == "" || strings.TrimSpace(req.KeyPath) == "" {
		s.writeError(w, r, http.StatusBadRequest, "cert_path and key_path are required")
		return
	}

	resolvedCert, err := resolveAllowedPath(req.CertPath, s.cfg.CertAllowedDirs)
	if err != nil {
		s.writeError(w, r, http.StatusForbidden, fmt.Sprintf("cert_path: %v", err))
		return
	}
	resolvedKey, err := resolveAllowedPath(req.KeyPath, s.cfg.CertAllowedDirs)
	if err != nil {
		s.writeError(w, r, http.StatusForbidden, fmt.Sprintf("key_path: %v", err))
		return
	}

	if err := atomicWriteFile(resolvedCert, []byte(req.CertPEM), 0644); err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("write cert: %v", err))
		return
	}
	if err := atomicWriteFile(resolvedKey, []byte(req.KeyPEM), 0600); err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("write key: %v", err))
		return
	}

	reloaded := false
	reloadTarget := strings.ToLower(strings.TrimSpace(req.Reload))
	if reloadTarget == "nginx" || reloadTarget == "xray" {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if _, err := runSystemctl(ctx, s.runner, "restart", reloadTarget); err != nil {
			s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("cert written but reload %s failed: %v", reloadTarget, err))
			return
		}
		reloaded = true
	}

	s.writeJSON(w, http.StatusOK, "certificate deployed", map[string]any{
		"domain":    req.Domain,
		"cert_path": resolvedCert,
		"key_path":  resolvedKey,
		"reloaded":  reloaded,
	})
}
