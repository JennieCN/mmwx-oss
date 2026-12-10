package childmode

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (s *Server) handleXrayInstall(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	out, err := s.runner.Run(ctx, "bash", "-c", `bash -c "$(curl -L https://github.com/XTLS/Xray-install/raw/main/install-release.sh)" @ install`)
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("xray install failed: %v (%s)", err, strings.TrimSpace(string(out))))
		return
	}
	s.writeJSON(w, http.StatusOK, "xray installed", map[string]any{
		"output": strings.TrimSpace(string(out)),
	})
}

func (s *Server) handleXrayRemove(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()

	out, err := s.runner.Run(ctx, "bash", "-c", `bash -c "$(curl -L https://github.com/XTLS/Xray-install/raw/main/install-release.sh)" @ remove`)
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("xray remove failed: %v (%s)", err, strings.TrimSpace(string(out))))
		return
	}
	s.writeJSON(w, http.StatusOK, "xray removed", map[string]any{
		"output": strings.TrimSpace(string(out)),
	})
}

func (s *Server) handleXrayConfigGet(w http.ResponseWriter, r *http.Request) {
	target := strings.TrimSpace(r.URL.Query().Get("path"))
	if target == "" {
		target = s.cfg.XrayConfigPath
	} else {
		resolved, err := resolveAllowedPath(target, s.cfg.XrayAllowedDirs)
		if err != nil {
			s.writeError(w, r, http.StatusForbidden, err.Error())
			return
		}
		target = resolved
	}

	raw, err := os.ReadFile(target)
	if err != nil {
		if os.IsNotExist(err) {
			s.writeError(w, r, http.StatusNotFound, fmt.Sprintf("config not found: %s", target))
			return
		}
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read config: %v", err))
		return
	}
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"path":   target,
		"config": string(raw),
	})
}

func (s *Server) handleXrayConfigPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Config string `json:"config"`
		Path   string `json:"path"`
	}
	if err := decodeJSONBody(w, r, 4<<20, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}

	var dummy any
	if err := json.Unmarshal([]byte(req.Config), &dummy); err != nil {
		s.writeError(w, r, http.StatusBadRequest, "Invalid JSON config")
		return
	}

	target := strings.TrimSpace(req.Path)
	if target == "" {
		target = s.cfg.XrayConfigPath
	}
	resolved, err := resolveAllowedPath(target, s.cfg.XrayAllowedDirs)
	if err != nil {
		s.writeError(w, r, http.StatusForbidden, err.Error())
		return
	}

	if err := atomicWriteFile(resolved, []byte(req.Config), 0644); err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("write config: %v", err))
		return
	}
	s.writeJSON(w, http.StatusOK, "Config saved successfully", map[string]any{
		"path": resolved,
	})
}

func (s *Server) handleXrayConfigFilesGet(w http.ResponseWriter, r *http.Request) {
	fileParam := strings.TrimSpace(r.URL.Query().Get("file"))
	if fileParam != "" {
		resolved, err := s.resolveXrayFileTarget(fileParam)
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
			"file":    filepath.Base(resolved),
			"path":    resolved,
			"content": string(raw),
		})
		return
	}

	files := make([]string, 0)
	for _, dir := range s.cfg.XrayAllowedDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
				files = append(files, entry.Name())
			}
		}
		break
	}
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"files": files,
	})
}

func (s *Server) handleXrayConfigFilesPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		File    string `json:"file"`
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := decodeJSONBody(w, r, 4<<20, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}

	targetInput := strings.TrimSpace(req.Path)
	if targetInput == "" {
		targetInput = strings.TrimSpace(req.File)
	}
	resolved, err := s.resolveXrayFileTarget(targetInput)
	if err != nil {
		s.writeError(w, r, http.StatusForbidden, err.Error())
		return
	}

	var dummy any
	if err := json.Unmarshal([]byte(req.Content), &dummy); err != nil {
		s.writeError(w, r, http.StatusBadRequest, "Invalid JSON content")
		return
	}

	if err := atomicWriteFile(resolved, []byte(req.Content), 0644); err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("write xray config file: %v", err))
		return
	}
	s.writeJSON(w, http.StatusOK, "Config file saved successfully", map[string]any{
		"file": filepath.Base(resolved),
		"path": resolved,
	})
}

func (s *Server) resolveXrayFileTarget(input string) (string, error) {
	if filepath.IsAbs(input) {
		return resolveAllowedPath(input, s.cfg.XrayAllowedDirs)
	}
	return resolveFilenameInAllowedDirs(input, s.cfg.XrayAllowedDirs)
}

func (s *Server) readXrayConfigMap() (map[string]any, error) {
	raw, err := os.ReadFile(s.cfg.XrayConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]any{}, nil
		}
		return nil, err
	}
	var cfgMap map[string]any
	if err := json.Unmarshal(raw, &cfgMap); err != nil {
		return nil, err
	}
	if cfgMap == nil {
		cfgMap = map[string]any{}
	}
	return cfgMap, nil
}

func (s *Server) writeXrayConfigMap(cfgMap map[string]any) error {
	resolved, err := resolveAllowedPath(s.cfg.XrayConfigPath, s.cfg.XrayAllowedDirs)
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(cfgMap, "", "  ")
	if err != nil {
		return err
	}
	return atomicWriteFile(resolved, append(encoded, '\n'), 0644)
}

func (s *Server) handleXraySystemConfigGet(w http.ResponseWriter, r *http.Request) {
	cfgMap, err := s.readXrayConfigMap()
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read xray config: %v", err))
		return
	}
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"metrics": cfgMap["metrics"],
		"stats":   cfgMap["stats"],
		"api":     cfgMap["api"],
	})
}

func (s *Server) handleXraySystemConfigPost(w http.ResponseWriter, r *http.Request) {
	var req map[string]any
	if err := decodeJSONBody(w, r, 1<<20, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}
	cfgMap, err := s.readXrayConfigMap()
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read xray config: %v", err))
		return
	}
	for _, key := range []string{"metrics", "stats", "api", "policy"} {
		if v, ok := req[key]; ok {
			cfgMap[key] = v
		}
	}
	if err := s.writeXrayConfigMap(cfgMap); err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("write xray config: %v", err))
		return
	}
	s.writeJSON(w, http.StatusOK, "xray system config updated", map[string]any{
		"path": s.cfg.XrayConfigPath,
	})
}

func (s *Server) handleInboundsGet(w http.ResponseWriter, r *http.Request) {
	cfgMap, err := s.readXrayConfigMap()
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read xray config: %v", err))
		return
	}
	inbounds, _ := cfgMap["inbounds"].([]any)
	if inbounds == nil {
		inbounds = []any{}
	}
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"inbounds": inbounds,
	})
}

func (s *Server) handleInboundsPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Inbounds []any `json:"inbounds"`
	}
	if err := decodeJSONBody(w, r, 2<<20, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}
	cfgMap, err := s.readXrayConfigMap()
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read xray config: %v", err))
		return
	}
	if req.Inbounds == nil {
		req.Inbounds = []any{}
	}
	cfgMap["inbounds"] = req.Inbounds
	if err := s.writeXrayConfigMap(cfgMap); err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("write xray config: %v", err))
		return
	}
	s.writeJSON(w, http.StatusOK, "inbounds updated", map[string]any{
		"count": len(req.Inbounds),
	})
}

func (s *Server) handleOutboundsGet(w http.ResponseWriter, r *http.Request) {
	cfgMap, err := s.readXrayConfigMap()
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read xray config: %v", err))
		return
	}
	outbounds, _ := cfgMap["outbounds"].([]any)
	if outbounds == nil {
		outbounds = []any{}
	}
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"outbounds": outbounds,
	})
}

func (s *Server) handleOutboundsPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Outbounds []any `json:"outbounds"`
	}
	if err := decodeJSONBody(w, r, 2<<20, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}
	cfgMap, err := s.readXrayConfigMap()
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read xray config: %v", err))
		return
	}
	if req.Outbounds == nil {
		req.Outbounds = []any{}
	}
	cfgMap["outbounds"] = req.Outbounds
	if err := s.writeXrayConfigMap(cfgMap); err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("write xray config: %v", err))
		return
	}
	s.writeJSON(w, http.StatusOK, "outbounds updated", map[string]any{
		"count": len(req.Outbounds),
	})
}

func (s *Server) handleRoutingGet(w http.ResponseWriter, r *http.Request) {
	cfgMap, err := s.readXrayConfigMap()
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read xray config: %v", err))
		return
	}
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"routing": cfgMap["routing"],
	})
}

func (s *Server) handleRoutingPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Routing any `json:"routing"`
	}
	if err := decodeJSONBody(w, r, 2<<20, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}
	cfgMap, err := s.readXrayConfigMap()
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("read xray config: %v", err))
		return
	}
	cfgMap["routing"] = req.Routing
	if err := s.writeXrayConfigMap(cfgMap); err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("write xray config: %v", err))
		return
	}
	s.writeJSON(w, http.StatusOK, "routing updated", map[string]any{
		"path": s.cfg.XrayConfigPath,
	})
}
