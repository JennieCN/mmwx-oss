// Package web 通过 go:embed 将前端静态资源嵌入二进制。
package web

import "embed"

// FS 嵌入 index.html 与 assets/ 全部静态资源（无 Node 构建链，直接由 Go 提供）。
//
//go:embed index.html all:assets
var FS embed.FS
