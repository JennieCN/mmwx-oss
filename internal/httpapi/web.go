package httpapi

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"mmwx-oss/web"
)

const (
	// gzipMinBytes 是启用静态资源 gzip 压缩的最小体量阈值（小于此阈值直接原样输出）。
	gzipMinBytes = 512
	// maxPooledGzipBufBytes 限制放回缓冲池的单个缓冲区上限，防止偶发大缓冲长期驻留内存。
	maxPooledGzipBufBytes = 64 << 10
)

var (
	// webAssetETags 缓存 embed.FS 内静态资源的内容哈希 ETag（编译期只读集合，条目数有限）。
	webAssetETags sync.Map

	gzipWriterPool = sync.Pool{
		New: func() any {
			zw, _ := gzip.NewWriterLevel(io.Discard, gzip.DefaultCompression)
			return zw
		},
	}

	gzipBufPool = sync.Pool{
		New: func() any {
			return bytes.NewBuffer(make([]byte, 0, 4096))
		},
	}
)

// registerWebRoutes 挂载嵌入式前端静态资源与 securechan 服务器公钥端点。
// 前端为全新实现的 SPA（无 Node 构建链），与原版前端资产无任何关联。
func (s *Server) registerWebRoutes() {
	// GET /api/securechan/server-info：公开只读端点，返回服务器静态 X25519 公钥。
	// 浏览器端双 ECDH 握手需要先取得该公钥（与原版前端内置固定公钥的做法不同，
	// 本实现每次启动随机生成静态密钥，因此必须经由此端点分发）。
	s.mux.HandleFunc("GET /api/securechan/server-info", s.handleServerInfo)

	// GET / 与 /assets/：嵌入式静态资源（go:embed，随二进制分发）。
	s.mux.HandleFunc("GET /{$}", s.handleWebIndex)
	s.mux.HandleFunc("GET /assets/", s.handleWebAsset)
}

// handleServerInfo 返回握手所需的静态公钥与运行时公钥（均 StdEncoding Base64）。
func (s *Server) handleServerInfo(w http.ResponseWriter, r *http.Request) {
	staticPub := s.scMgr.StaticPublicKey()
	runtimePub := s.scMgr.RuntimePublicKey()
	writeJSON(w, http.StatusOK, map[string]any{
		"proto":                 "v2",
		"server_static_pub_b64": base64.StdEncoding.EncodeToString(staticPub.Bytes()),
		"runtime_pub_b64":       base64.StdEncoding.EncodeToString(runtimePub),
	})
}

// handleWebIndex 返回前端入口 index.html。
func (s *Server) handleWebIndex(w http.ResponseWriter, r *http.Request) {
	s.serveWebAsset(w, r, "index.html")
}

// handleWebAsset 服务 /assets/ 下的静态文件，带基础 Content-Type 推断、ETag/304 与白名单 gzip。
func (s *Server) handleWebAsset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/assets/")
	name = strings.Trim(name, "/")
	if name == "" || strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	s.serveWebAsset(w, r, "assets/"+name)
}

// serveWebAsset 从嵌入式文件系统中读取并写出静态资源。
// embed.FS 的路径相对于 web 包目录（index.html、assets/...），无 "web/" 前缀。
func (s *Server) serveWebAsset(w http.ResponseWriter, r *http.Request, name string) {
	data, err := web.FS.ReadFile(name)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	ct := contentTypeOf(name)
	etag := assetETag(name, data)
	compressible := isGzippableAsset(name, ct, len(data))

	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", etag)
	if compressible {
		w.Header().Add("Vary", "Accept-Encoding")
	}

	if etagMatches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	if compressible && acceptsGzip(r.Header.Get("Accept-Encoding")) {
		buf := gzipBufPool.Get().(*bytes.Buffer)
		buf.Reset()

		zw := gzipWriterPool.Get().(*gzip.Writer)
		zw.Reset(buf)
		_, writeErr := zw.Write(data)
		closeErr := zw.Close()
		zw.Reset(io.Discard)
		gzipWriterPool.Put(zw)

		if writeErr == nil && closeErr == nil {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
			_, _ = w.Write(buf.Bytes())
			if buf.Cap() <= maxPooledGzipBufBytes {
				buf.Reset()
				gzipBufPool.Put(buf)
			}
			return
		}
		if buf.Cap() <= maxPooledGzipBufBytes {
			buf.Reset()
			gzipBufPool.Put(buf)
		}
	}

	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

// assetETag 计算并缓存嵌入式静态资源的内容 SHA-256 弱 ETag（幂等，不依赖 mtime）。
func assetETag(name string, data []byte) string {
	if cached, ok := webAssetETags.Load(name); ok {
		return cached.(string)
	}
	sum := sha256.Sum256(data)
	etag := `W/"` + hex.EncodeToString(sum[:8]) + `"`
	actual, _ := webAssetETags.LoadOrStore(name, etag)
	return actual.(string)
}

// isGzippableAsset 仅对 /assets/ 下 css/js/svg 白名单且体积达到阈值的静态资源启用 gzip。
func isGzippableAsset(name, contentType string, size int) bool {
	if size < gzipMinBytes || !strings.HasPrefix(name, "assets/") {
		return false
	}
	mediaType := contentType
	if idx := strings.IndexByte(mediaType, ';'); idx >= 0 {
		mediaType = mediaType[:idx]
	}
	switch strings.TrimSpace(strings.ToLower(mediaType)) {
	case "text/css", "text/javascript", "image/svg+xml":
		return true
	default:
		return false
	}
}

// acceptsGzip 解析 Accept-Encoding 头，判断客户端是否接受 gzip（忽略 q=0）。
func acceptsGzip(header string) bool {
	if header == "" {
		return false
	}
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		enc := part
		qZero := false
		if semi := strings.IndexByte(part, ';'); semi >= 0 {
			enc = strings.TrimSpace(part[:semi])
			params := part[semi+1:]
			for _, p := range strings.Split(params, ";") {
				kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
				if len(kv) == 2 && strings.EqualFold(strings.TrimSpace(kv[0]), "q") {
					if q, err := strconv.ParseFloat(strings.TrimSpace(kv[1]), 64); err == nil && q <= 0 {
						qZero = true
					}
				}
			}
		}
		if strings.EqualFold(enc, "gzip") {
			return !qZero
		}
	}
	return false
}

// etagMatches 按 RFC 9110 弱比较规则匹配 If-None-Match 与当前 ETag。
func etagMatches(ifNoneMatch, currentETag string) bool {
	if ifNoneMatch == "" || currentETag == "" {
		return false
	}
	want := stripWeakETag(currentETag)
	for _, candidate := range strings.Split(ifNoneMatch, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if candidate == "*" || stripWeakETag(candidate) == want {
			return true
		}
	}
	return false
}

func stripWeakETag(tag string) string {
	tag = strings.TrimSpace(tag)
	if strings.HasPrefix(tag, "W/") || strings.HasPrefix(tag, "w/") {
		return strings.TrimSpace(tag[2:])
	}
	return tag
}

// contentTypeOf 按扩展名推断 Content-Type。
func contentTypeOf(name string) string {
	switch {
	case strings.HasSuffix(name, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(name, ".js"), strings.HasSuffix(name, ".mjs"):
		return "text/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".json"):
		return "application/json; charset=utf-8"
	case strings.HasSuffix(name, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(name, ".png"):
		return "image/png"
	default:
		return "application/octet-stream"
	}
}
