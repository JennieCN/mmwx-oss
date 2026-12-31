package ops

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
	"mmwx-oss/internal/storage"
	"mmwx-oss/internal/subscription"
)

// Options configures business operation handlers.
type Options struct {
	SubscribesDir string
	ForwardSync   ForwardSyncFunc
	AuthMgr       *auth.Manager
}

// Service holds shared dependencies for all business op handlers.
type Service struct {
	Store         *storage.Store
	SubscribesDir string
	Renderer      *subscription.Renderer
	AuthMgr       *auth.Manager
}

// RegisterAll registers all Phase 1-A2 business op handlers into reg
// (defaulting to rpc.DefaultRegistry when reg is nil).
// Call RegisterAllWithStore when a *storage.Store is available at startup.
func RegisterAll(reg *rpc.Registry) *Service {
	return RegisterAllWithStore(nil, reg)
}

// RegisterAllWithStore registers all Phase 1-A2 business op handlers into reg
// bound to store, and returns the Service.
func RegisterAllWithStore(store *storage.Store, reg *rpc.Registry, opts ...Options) *Service {
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	subDir := strings.TrimSpace(opt.SubscribesDir)
	if subDir == "" {
		subDir = subscription.DefaultSubDir
	}
	var db = func() *sql.DB {
		if store != nil {
			return store.DB
		}
		return nil
	}()
	svc := &Service{
		Store:         store,
		SubscribesDir: subDir,
		Renderer:      subscription.NewRenderer(db, subDir),
		AuthMgr:       opt.AuthMgr,
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	svc.registerUserOps(reg)
	svc.registerPackageOps(reg)
	svc.registerNodeOps(reg)
	svc.registerAssignmentOps(reg)
	svc.registerSubscribeFileOps(reg)
	svc.registerTrafficOps(reg)
	svc.registerSharePackageOps(reg)
	svc.registerFederationOps(reg)
	svc.registerAnnouncementOps(reg)
	if opt.ForwardSync != nil {
		RegisterForwardChains(svc, reg, opt.ForwardSync)
	} else {
		RegisterForwardChains(svc, reg)
	}
	RegisterCustomRules(svc, reg)
	RegisterRuleTemplates(svc, reg)
	RegisterRuleFiles(svc, reg)
	RegisterExternalSubscriptions(svc, reg)
	RegisterCertificates(svc, reg)
	RegisterSecurity(svc, reg)
	RegisterPanelSettings(svc, reg)
	RegisterMasterStatus(svc, reg)
	RegisterNodesExtra(svc, reg)
	RegisterRemoteServers(svc, reg)
	RegisterAgentSystem(svc, reg)
	RegisterTrafficLedger(svc, reg)
	RegisterUserSubscriptions(svc, reg)
	RegisterUserProfileExt(svc, reg)
	RegisterInfraMisc(svc, reg)
	RegisterSystemMisc(svc, reg)
	RegisterSystemSettingsLongtail(svc, reg)
	RegisterXrayServersLongtail(svc, reg)
	RegisterUserNodesLongtail(svc, reg)
	RegisterUserPanelLongtail(svc, reg)
	RegisterForwardAdminLongtail(svc, reg)

	return svc
}

// decodeBody decodes req.Params as a JSON object into dst.
// If req.Params is a JSON array (e.g. from inline !base64([params, query])),
// it leaves dst untouched unless empty.
func decodeBody(req *rpc.Request, dst any) error {
	if req == nil || len(req.Params) == 0 {
		return nil
	}
	trimmed := strings.TrimSpace(string(req.Params))
	if trimmed == "" || trimmed == "null" || strings.HasPrefix(trimmed, "[") {
		return nil
	}
	if err := json.Unmarshal(req.Params, dst); err != nil {
		return rpc.NewStatusError(400, map[string]any{"error": "invalid request body: " + err.Error()})
	}
	return nil
}

// extractParamString extracts a string from req.Params when it is a JSON array,
// or from a JSON object's "params" array field.
func extractParamString(req *rpc.Request, idx int) string {
	if req == nil || len(req.Params) == 0 {
		return ""
	}
	var arr []any
	if err := json.Unmarshal(req.Params, &arr); err == nil {
		if idx >= 0 && idx < len(arr) {
			return anyToString(arr[idx])
		}
		return ""
	}
	var obj map[string]any
	if err := json.Unmarshal(req.Params, &obj); err == nil {
		if rawParams, ok := obj["params"].([]any); ok && idx >= 0 && idx < len(rawParams) {
			return anyToString(rawParams[idx])
		}
	}
	return ""
}

// extractParamInt64 extracts an int64 from positional params or fallback query key.
func extractParamInt64(req *rpc.Request, idx int, queryKey string) int64 {
	if s := extractParamString(req, idx); s != "" {
		if v, err := strconv.ParseInt(s, 10, 64); err == nil {
			return v
		}
	}
	if queryKey != "" {
		if s := extractQueryValue(req, queryKey); s != "" {
			if v, err := strconv.ParseInt(s, 10, 64); err == nil {
				return v
			}
		}
	}
	return 0
}

// extractQueryValue parses req.Query (either a JSON query string like "a=1&b=2"
// or a JSON object {"a":"1"}) and returns the value for key.
func extractQueryValue(req *rpc.Request, key string) string {
	if req == nil || len(req.Query) == 0 {
		return ""
	}
	var qs string
	if err := json.Unmarshal(req.Query, &qs); err == nil && qs != "" {
		qs = strings.TrimPrefix(qs, "?")
		if vals, err := url.ParseQuery(qs); err == nil {
			return vals.Get(key)
		}
	}
	var qm map[string]any
	if err := json.Unmarshal(req.Query, &qm); err == nil {
		if v, ok := qm[key]; ok {
			return anyToString(v)
		}
	}
	return ""
}

func anyToString(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return strconv.FormatInt(int64(val), 10)
	case int64:
		return strconv.FormatInt(val, 10)
	case int:
		return strconv.Itoa(val)
	default:
		return ""
	}
}

func requireAdmin(req *rpc.Request) error {
	if req == nil || req.Session == nil {
		return rpc.NewStatusError(401, map[string]any{"error": "authentication required"})
	}
	if !strings.EqualFold(req.Session.Role, "admin") {
		return rpc.NewStatusError(403, map[string]any{"error": "admin role required"})
	}
	return nil
}

func requireSession(req *rpc.Request) error {
	if req == nil || req.Session == nil || strings.TrimSpace(req.Session.Username) == "" {
		return rpc.NewStatusError(401, map[string]any{"error": "authentication required"})
	}
	return nil
}

func badRequest(msg string) error {
	return rpc.NewStatusError(400, map[string]any{"error": msg})
}

func notFound(msg string) error {
	return rpc.NewStatusError(404, map[string]any{"error": msg})
}

func internalError(err error) error {
	if err == nil {
		return nil
	}
	var se *rpc.StatusError
	if errors.As(err, &se) {
		return se
	}
	return rpc.NewStatusError(500, map[string]any{"error": err.Error()})
}
