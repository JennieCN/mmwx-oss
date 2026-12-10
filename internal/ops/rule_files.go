package ops

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterRuleFiles registers the 3 rule-file op handlers (2 ScopeAdmin, 1 ScopeUser).
func RegisterRuleFiles(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}
	reg.Register(rpc.ScopeAdmin, "274d9658e990bccd", svc.handleAdminGetRuleFile)
	reg.Register(rpc.ScopeAdmin, "7ffeeda0fd6b967a", svc.handleAdminPutRuleFile)
	reg.Register(rpc.ScopeUser, "667c772dc4d0f8e0", svc.handleUserPutRuleFile)
}

func (s *Service) ruleFilesDir() string {
	subDir := strings.TrimSpace(s.SubscribesDir)
	if subDir == "" || subDir == "." {
		return "rule_files"
	}
	return filepath.Join(filepath.Dir(subDir), "rule_files")
}

func validateRuleFilename(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if unescaped, err := url.PathUnescape(name); err == nil && unescaped != "" {
		name = strings.TrimSpace(unescaped)
	}
	if name == "" || name == "." || name == ".." || strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return "", badRequest("invalid rule filename")
	}
	return name, nil
}

func writeRuleFileAtomic(target, content string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (s *Service) handleAdminGetRuleFile(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	file, err := validateRuleFilename(extractParamString(req, 0))
	if err != nil {
		return nil, err
	}
	target := filepath.Join(s.ruleFilesDir(), file)
	data, err := os.ReadFile(target)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, notFound("rule file not found")
		}
		return nil, internalError(err)
	}
	return map[string]any{
		"file":    file,
		"content": string(data),
	}, nil
}

func (s *Service) handleAdminPutRuleFile(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	file, err := validateRuleFilename(extractParamString(req, 0))
	if err != nil {
		return nil, err
	}
	var in struct {
		Content string `json:"content"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	target := filepath.Join(s.ruleFilesDir(), file)
	if err := writeRuleFileAtomic(target, in.Content); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"file":    file,
		"success": true,
	}, nil
}

func (s *Service) handleUserPutRuleFile(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	filename, err := validateRuleFilename(extractParamString(req, 0))
	if err != nil {
		return nil, err
	}
	username := strings.TrimSpace(req.Session.Username)
	if strings.Contains(username, "/") || strings.Contains(username, "\\") || username == "." || username == ".." {
		return nil, badRequest("invalid session username")
	}
	var in struct {
		Content string `json:"content"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	target := filepath.Join(s.ruleFilesDir(), username, filename)
	if err := writeRuleFileAtomic(target, in.Content); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"filename": filename,
		"success":  true,
	}, nil
}
