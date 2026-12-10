package ops

import (
	"errors"
	"strings"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestRemoteServersRegistrationAndAuthBoundary(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	userSess := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	// 原版 674 表面中归属 remote_servers.go 的 20 个管理员 op
	adminOps := []string{
		"541e4e4bd3455498",
		"2fe76ca97401d4f9",
		"b404c0c274763ac4",
		"b5d78f0b88bc1394",
		"b77e068735dae538",
		"f16ab7378292e389",
		"11dee3943caab78f",
		"29fe39ff60cbcf00",
		"74034e2d7a49a064",
		"8c019da729fa99a1",
		"a809bbb17af94ee3",
		"e121a97376c6063e",
		"fb166d65a87ef2b8",
		"346f38df6f9e8235",
		"abbb8019e9a4d16e",
		"02ff77e350260c74",
		"068e5b5711253a01",
		"c741e9abd8b844aa",
		"cf720f050e230fc9",
		"37c9a93e0c45e751",
	}
	if len(adminOps) != 20 {
		t.Fatalf("原版 remote_servers op 数量应为 20，实际 %d", len(adminOps))
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("expected opcode %s registered in ScopeAdmin", op)
		}
		if _, ok := reg.Lookup(rpc.ScopeUser, op); ok {
			t.Fatalf("expected opcode %s NOT registered in ScopeUser", op)
		}
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, userSess, nil, nil)
		var se *rpc.StatusError
		if !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("expected 403 for user calling %s, got %v", op, err)
		}
	}

	// OSS 扩展 op（不属于原版 674 表面，单独断言注册与权限边界）
	ossExtensionOps := []string{
		"9b1c0de01a2b3c4d",
	}
	for _, op := range ossExtensionOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("期望 OSS 扩展 op %s 已注册到 ScopeAdmin", op)
		}
		if _, ok := reg.Lookup(rpc.ScopeUser, op); ok {
			t.Fatalf("期望 OSS 扩展 op %s 不应注册到 ScopeUser", op)
		}
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, userSess, map[string]any{"name": "test"}, nil)
		var se *rpc.StatusError
		if !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("期望普通用户调用扩展 op %s 返回 403，实际 %v", op, err)
		}
	}
}

func TestRemoteServersCRUDAndList(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	adm := adminSession()

	// Seed a remote_servers row directly.
	res, err := store.DB.Exec(`
		INSERT INTO remote_servers (name, token, status, ip_address, region)
		VALUES ('sg-edge-1', 'tok-sg-1', 'connected', '1.2.3.4', 'SG')`)
	if err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}
	srvID, _ := res.LastInsertId()

	// List via remote-servers-list (346f38df6f9e8235).
	listRes, err := callRPC(t, reg, rpc.ScopeAdmin, "346f38df6f9e8235", adm, nil, nil)
	if err != nil {
		t.Fatalf("list remote servers: %v", err)
	}
	listMap := listRes.(map[string]any)
	servers := listMap["servers"].([]map[string]any)
	if len(servers) != 1 || servers[0]["name"] != "sg-edge-1" {
		t.Fatalf("unexpected servers list: %+v", servers)
	}

	// Update remote server (b77e068735dae538).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "b77e068735dae538", adm, map[string]any{
		"id":     srvID,
		"name":   "sg-edge-updated",
		"region": "SGP",
		"remark": "primary",
	}, nil); err != nil {
		t.Fatalf("update remote server: %v", err)
	}

	var gotName, gotRemark string
	if err := store.DB.QueryRow(`SELECT name, remark FROM remote_servers WHERE id = ?`, srvID).Scan(&gotName, &gotRemark); err != nil {
		t.Fatalf("query updated server: %v", err)
	}
	if gotName != "sg-edge-updated" || gotRemark != "primary" {
		t.Fatalf("unexpected updated server: name=%q remark=%q", gotName, gotRemark)
	}

	// Delete remote server (a809bbb17af94ee3).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "a809bbb17af94ee3", adm, map[string]any{
		"id":           srvID,
		"delete_nodes": true,
	}, nil); err != nil {
		t.Fatalf("delete remote server: %v", err)
	}

	var count int
	if err := store.DB.QueryRow(`SELECT COUNT(*) FROM remote_servers WHERE id = ?`, srvID).Scan(&count); err != nil {
		t.Fatalf("count after delete: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected server deleted, count=%d", count)
	}
}

func TestCreateRemoteServer(t *testing.T) {
	userSess := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}
	admSess := adminSession()

	cases := []struct {
		name       string
		session    *auth.Session
		body       map[string]any
		wantStatus int
		wantName   string
		wantIP     string
		wantDomain string
		wantRegion string
		wantRemark string
	}{
		{
			name:    "完整字段建行成功",
			session: admSess,
			body: map[string]any{
				"name":       "  hk-probe-01  ",
				"ip_address": " 203.0.113.20 ",
				"domain":     " hk01.example.com ",
				"region":     " HK ",
				"remark":     " 探针节点 ",
			},
			wantName:   "hk-probe-01",
			wantIP:     "203.0.113.20",
			wantDomain: "hk01.example.com",
			wantRegion: "HK",
			wantRemark: "探针节点",
		},
		{
			name:    "仅必填名称建行成功",
			session: admSess,
			body: map[string]any{
				"name": "jp-probe-02",
			},
			wantName: "jp-probe-02",
		},
		{
			name:       "名称缺失报错",
			session:    admSess,
			body:       map[string]any{"ip_address": "1.2.3.4"},
			wantStatus: 400,
		},
		{
			name:       "名称全空白报错",
			session:    admSess,
			body:       map[string]any{"name": "   \t\n  "},
			wantStatus: 400,
		},
		{
			name:       "普通用户调用被拒",
			session:    userSess,
			body:       map[string]any{"name": "unauth-node"},
			wantStatus: 403,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, reg, _ := setupTestEnv(t)

			res, err := callRPC(t, reg, rpc.ScopeAdmin, "9b1c0de01a2b3c4d", tc.session, tc.body, nil)
			if tc.wantStatus != 0 {
				var se *rpc.StatusError
				if !errors.As(err, &se) || se.Status != tc.wantStatus {
					t.Fatalf("期望状态码 %d，实际 err=%v", tc.wantStatus, err)
				}
				var cnt int
				if qErr := store.DB.QueryRow(`SELECT COUNT(*) FROM remote_servers`).Scan(&cnt); qErr != nil {
					t.Fatalf("查询 remote_servers 计数失败: %v", qErr)
				}
				if cnt != 0 {
					t.Fatalf("失败场景不应写入数据库，实际行数=%d", cnt)
				}
				return
			}

			if err != nil {
				t.Fatalf("创建远程服务器失败: %v", err)
			}
			m, ok := res.(map[string]any)
			if !ok {
				t.Fatalf("期望返回 map[string]any，实际 %T", res)
			}
			if m["success"] != true {
				t.Fatalf("期望 success=true，实际 %+v", m)
			}
			srvID, _ := m["server_id"].(int64)
			if srvID <= 0 {
				t.Fatalf("期望 server_id > 0，实际 %+v", m["server_id"])
			}
			gotRespName, _ := m["name"].(string)
			gotTok, _ := m["token"].(string)
			gotAgentTok, _ := m["agent_token"].(string)
			if gotRespName != tc.wantName {
				t.Fatalf("响应 name 不符：got=%q want=%q", gotRespName, tc.wantName)
			}
			if !strings.HasPrefix(gotTok, "mmwx_srv_") || len(gotTok) <= len("mmwx_srv_") {
				t.Fatalf("响应 token 格式异常：%q", gotTok)
			}
			if !strings.HasPrefix(gotAgentTok, "agt_") || len(gotAgentTok) <= len("agt_") {
				t.Fatalf("响应 agent_token 格式异常：%q", gotAgentTok)
			}

			// 校验数据库落库结果
			var dbName, dbTok, dbAgentTok, dbStatus, dbIP, dbDomain, dbRegion, dbRemark string
			var dbSortOrder int
			if err := store.DB.QueryRow(`
				SELECT name, token, agent_token, status, COALESCE(ip_address, ''),
				       COALESCE(domain, ''), COALESCE(region, ''), COALESCE(remark, ''), sort_order
				FROM remote_servers WHERE id = ?`, srvID).Scan(
				&dbName, &dbTok, &dbAgentTok, &dbStatus, &dbIP, &dbDomain, &dbRegion, &dbRemark, &dbSortOrder,
			); err != nil {
				t.Fatalf("回读 remote_servers 失败: %v", err)
			}
			if dbStatus != "pending" {
				t.Fatalf("期望初始 status='pending'，实际 %q", dbStatus)
			}
			if dbName != tc.wantName || dbTok != gotTok || dbAgentTok != gotAgentTok {
				t.Fatalf("落库关键字段不符: name=%q token=%q agent_token=%q", dbName, dbTok, dbAgentTok)
			}
			if dbIP != tc.wantIP || dbDomain != tc.wantDomain || dbRegion != tc.wantRegion || dbRemark != tc.wantRemark || dbSortOrder != 0 {
				t.Fatalf("落库可选字段不符: ip=%q domain=%q region=%q remark=%q sort_order=%d",
					dbIP, dbDomain, dbRegion, dbRemark, dbSortOrder)
			}
		})
	}
}
