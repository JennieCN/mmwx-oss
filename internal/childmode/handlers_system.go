package childmode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func (s *Server) handleSystemInfo(w http.ResponseWriter, r *http.Request) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	loadAvg := parseLoadAvg("/proc/loadavg")
	memTotal, memAvail := parseMemInfo("/proc/meminfo")

	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"hostname":      hostname,
		"os":            runtime.GOOS,
		"arch":          runtime.GOARCH,
		"loadavg":       loadAvg,
		"mem_total":     memTotal,
		"mem_available": memAvail,
		"boot_time":     s.bootTime,
	})
}

func (s *Server) handleSystemNICs(w http.ResponseWriter, r *http.Request) {
	ifaces, err := net.Interfaces()
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, fmt.Sprintf("list interfaces: %v", err))
		return
	}
	procStats := parseProcNetDev("/proc/net/dev")
	nics := make([]map[string]any, 0, len(ifaces))
	for _, iface := range ifaces {
		entry := map[string]any{
			"name":  iface.Name,
			"mtu":   iface.MTU,
			"flags": iface.Flags.String(),
			"mac":   iface.HardwareAddr.String(),
		}
		if st, ok := procStats[iface.Name]; ok {
			entry["rx_bytes"] = st[0]
			entry["tx_bytes"] = st[1]
		}
		nics = append(nics, entry)
	}
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"nics": nics,
	})
}

func (s *Server) handleServicesStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	xrayActive, xrayStatusOut := queryServiceActive(ctx, s.runner, "xray")
	nginxActive, nginxStatusOut := queryServiceActive(ctx, s.runner, "nginx")

	xrayVersion := ""
	if out, err := s.runner.Run(ctx, "xray", "version"); err == nil {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if len(lines) > 0 {
			xrayVersion = strings.TrimSpace(lines[0])
		}
	}
	nginxVersion := ""
	if out, err := s.runner.Run(ctx, "nginx", "-v"); err == nil || len(out) > 0 {
		nginxVersion = strings.TrimSpace(string(out))
	}

	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"xray": map[string]any{
			"active":  xrayActive,
			"status":  xrayStatusOut,
			"version": xrayVersion,
		},
		"nginx": map[string]any{
			"active":  nginxActive,
			"status":  nginxStatusOut,
			"version": nginxVersion,
		},
	})
}

func queryServiceActive(ctx context.Context, runner CommandRunner, service string) (bool, string) {
	out, err := runner.Run(ctx, "systemctl", "is-active", service)
	status := strings.TrimSpace(string(out))
	if err != nil {
		if status == "" {
			status = err.Error()
		}
		return false, status
	}
	return status == "active", status
}

func (s *Server) handleServiceControl(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Service string `json:"service"`
		Action  string `json:"action"`
	}
	if err := decodeJSONBody(w, r, 16<<10, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}

	service := strings.ToLower(strings.TrimSpace(req.Service))
	action := strings.ToLower(strings.TrimSpace(req.Action))

	switch service {
	case "xray", "nginx":
	default:
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("unsupported service %q (allowed: xray, nginx)", req.Service))
		return
	}

	switch action {
	case "start", "stop", "restart":
	default:
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("unsupported action %q (allowed: start, stop, restart)", req.Action))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	out, err := runSystemctl(ctx, s.runner, action, service)
	if err != nil {
		if errors.Is(err, ErrUnitNotFound) {
			s.writeError(w, r, http.StatusNotFound, err.Error())
			return
		}
		s.writeError(w, r, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeJSON(w, http.StatusOK, "service control executed", map[string]any{
		"service": service,
		"action":  action,
		"output":  out,
	})
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	xrayActive, _ := queryServiceActive(ctx, s.runner, "xray")
	xrayVersion := ""
	if out, err := s.runner.Run(ctx, "xray", "version"); err == nil {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if len(lines) > 0 {
			xrayVersion = strings.TrimSpace(lines[0])
		}
	}

	var inbounds []any
	if raw, err := os.ReadFile(s.cfg.XrayConfigPath); err == nil {
		var cfgMap map[string]any
		if json.Unmarshal(raw, &cfgMap) == nil {
			if list, ok := cfgMap["inbounds"].([]any); ok {
				inbounds = list
			}
		}
	}
	if inbounds == nil {
		inbounds = []any{}
	}

	s.writeJSON(w, http.StatusOK, "scan complete", map[string]any{
		"xray_running": xrayActive,
		"xray_version": xrayVersion,
		"inbounds":     inbounds,
	})
}

func (s *Server) handleDomainLatency(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Domains   []string `json:"domains"`
		TimeoutMs int      `json:"timeout_ms"`
	}
	if err := decodeJSONBody(w, r, 64<<10, &req); err != nil {
		s.writeError(w, r, http.StatusBadRequest, fmt.Sprintf("invalid json: %v", err))
		return
	}
	timeout := time.Duration(req.TimeoutMs) * time.Millisecond
	if timeout <= 0 || timeout > 15*time.Second {
		timeout = 3 * time.Second
	}

	results := make([]map[string]any, 0, len(req.Domains))
	for _, d := range req.Domains {
		target := strings.TrimSpace(d)
		if target == "" {
			continue
		}
		hostPort := target
		if !strings.Contains(hostPort, ":") {
			hostPort = net.JoinHostPort(target, "443")
		}
		start := time.Now()
		conn, err := net.DialTimeout("tcp", hostPort, timeout)
		elapsed := time.Since(start).Milliseconds()
		if err != nil {
			results = append(results, map[string]any{
				"domain":     target,
				"target":     hostPort,
				"success":    false,
				"latency_ms": elapsed,
				"error":      err.Error(),
			})
			continue
		}
		_ = conn.Close()
		results = append(results, map[string]any{
			"domain":     target,
			"target":     hostPort,
			"success":    true,
			"latency_ms": elapsed,
		})
	}

	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"results": results,
	})
}

func (s *Server) handleTraffic(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"stats":        map[string]any{},
		"online_users": map[string]any{},
		"nics":         parseProcNetDev("/proc/net/dev"),
	})
}

func (s *Server) handleSpeed(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, "ok", map[string]any{
		"upload_speed":   int64(0),
		"download_speed": int64(0),
		"timestamp":      time.Now().Unix(),
	})
}

func (s *Server) handleTrafficAuditNotImplemented(w http.ResponseWriter, r *http.Request) {
	s.writeError(w, r, http.StatusNotImplemented, "traffic-audit is an external mmw-agent endpoint not implemented in built-in child mode")
}

func parseLoadAvg(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(raw))
	if len(fields) >= 3 {
		return strings.Join(fields[:3], " ")
	}
	return strings.TrimSpace(string(raw))
}

func parseMemInfo(path string) (uint64, uint64) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, 0
	}
	var total, avail uint64
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		val, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		// /proc/meminfo reports kB
		switch fields[0] {
		case "MemTotal:":
			total = val * 1024
		case "MemAvailable:":
			avail = val * 1024
		}
	}
	return total, avail
}

func parseProcNetDev(path string) map[string][2]uint64 {
	res := make(map[string][2]uint64)
	raw, err := os.ReadFile(path)
	if err != nil {
		return res
	}
	lines := strings.Split(string(raw), "\n")
	for i, line := range lines {
		if i < 2 {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		iface := strings.TrimSpace(parts[0])
		fields := strings.Fields(parts[1])
		if len(fields) < 9 {
			continue
		}
		rx, _ := strconv.ParseUint(fields[0], 10, 64)
		tx, _ := strconv.ParseUint(fields[8], 10, 64)
		res[iface] = [2]uint64{rx, tx}
	}
	return res
}
