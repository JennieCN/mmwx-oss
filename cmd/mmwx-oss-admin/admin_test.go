package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/config"
	"mmwx-oss/internal/httpapi"
	"mmwx-oss/internal/ops"
	"mmwx-oss/internal/rpc"
	"mmwx-oss/internal/securechan"
	"mmwx-oss/internal/storage"
)

func setupAdminTestServer(t *testing.T, adminUser, adminPass string) *httptest.Server {
	t.Helper()
	ctx := context.Background()

	store, err := storage.Open(ctx, config.DefaultDatabaseConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("迁移测试数据库失败: %v", err)
	}

	// 写入测试管理员账号（与面板初始化表结构一致）。
	hash, err := auth.HashPassword(adminPass)
	if err != nil {
		t.Fatalf("生成管理员密码哈希失败: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO users (username, password_hash, email, nickname, role, is_active)
		VALUES (?, ?, 'admin@example.local', 'Admin', 'admin', 1)`,
		adminUser, hash,
	); err != nil {
		t.Fatalf("写入测试管理员账号失败: %v", err)
	}

	scMgr, err := securechan.NewManager(nil, nil)
	if err != nil {
		t.Fatalf("初始化 securechan.Manager 失败: %v", err)
	}
	authMgr := auth.NewManager(store.DB)
	reg := rpc.NewRegistry()
	ops.RegisterAllWithStore(store, reg)
	apiSrv := httpapi.NewServer(store.DB, "sqlite", scMgr, authMgr, reg)

	ts := httptest.NewTLSServer(apiSrv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func TestAdminClientRoundTripTLS(t *testing.T) {
	ts := setupAdminTestServer(t, "admin", "TestPass#2026")
	ctx := context.Background()

	cli := NewClient(ts.URL, true)
	if err := cli.Handshake(ctx); err != nil {
		t.Fatalf("securechan v2 握手失败: %v", err)
	}
	if err := cli.Login(ctx, "admin", "TestPass#2026"); err != nil {
		t.Fatalf("管理员登录失败: %v", err)
	}

	// 1. 初始列表应为空
	listBefore, err := cli.ListRemotes(ctx)
	if err != nil {
		t.Fatalf("首次查询远程服务器列表失败: %v", err)
	}
	if len(listBefore.Servers) != 0 {
		t.Fatalf("期望初始服务器列表为空，实际 %d 条", len(listBefore.Servers))
	}

	// 2. 创建远程服务器并获取一次性 token 与 agent_token
	created, err := cli.CreateRemote(ctx, CreateRemoteRequest{
		Name:      "hk-edge-01",
		IPAddress: "203.0.113.10",
		Region:    "HK",
		Remark:    "测试探针节点",
	})
	if err != nil {
		t.Fatalf("创建远程服务器失败: %v", err)
	}
	if !created.Success || created.ServerID <= 0 || created.Name != "hk-edge-01" {
		t.Fatalf("创建响应异常: %+v", created)
	}
	if !strings.HasPrefix(created.Token, "mmwx_srv_") || !strings.HasPrefix(created.AgentToken, "agt_") {
		t.Fatalf("返回凭据格式异常: token=%q agent_token=%q", created.Token, created.AgentToken)
	}

	// 3. 查询列表应包含刚创建的服务器
	listAfterCreate, err := cli.ListRemotes(ctx)
	if err != nil {
		t.Fatalf("创建后查询列表失败: %v", err)
	}
	if len(listAfterCreate.Servers) != 1 {
		t.Fatalf("期望 1 条服务器记录，实际 %d", len(listAfterCreate.Servers))
	}
	got := listAfterCreate.Servers[0]
	if got.ID != created.ServerID || got.Name != "hk-edge-01" || got.IPAddress != "203.0.113.10" ||
		got.Region != "HK" || got.Remark != "测试探针节点" || got.Status != "pending" {
		t.Fatalf("列表条目字段不符: %+v", got)
	}

	// 4. 删除该远程服务器
	deleted, err := cli.DeleteRemote(ctx, DeleteRemoteRequest{ID: created.ServerID})
	if err != nil {
		t.Fatalf("删除远程服务器失败: %v", err)
	}
	if !deleted.Success || deleted.ID != created.ServerID {
		t.Fatalf("删除响应异常: %+v", deleted)
	}

	// 5. 删除后列表应回到空
	listAfterDelete, err := cli.ListRemotes(ctx)
	if err != nil {
		t.Fatalf("删除后查询列表失败: %v", err)
	}
	if len(listAfterDelete.Servers) != 0 {
		t.Fatalf("期望删除后列表为空，实际 %d 条", len(listAfterDelete.Servers))
	}
}

func TestRunCLICommandsAndEnvPassword(t *testing.T) {
	ts := setupAdminTestServer(t, "admin", "EnvSecret#99")
	ctx := context.Background()

	getenv := func(key string) string {
		if key == envAdminPassword {
			return "EnvSecret#99"
		}
		return ""
	}

	// 1. CLI create-remote（通过环境变量传入密码）
	var createOut, createErr bytes.Buffer
	err := runCLI(ctx, []string{
		"--server", ts.URL,
		"--username", "admin",
		"create-remote",
		"--name", "jp-cli-01",
		"--ip", "198.51.100.22",
		"--region", "JP",
		"--remark", "命令行创建",
	}, getenv, &createOut, &createErr)
	if err != nil {
		t.Fatalf("CLI create-remote 执行失败: %v (stderr=%s)", err, createErr.String())
	}
	var createRes CreateRemoteResponse
	if err := json.Unmarshal(createOut.Bytes(), &createRes); err != nil {
		t.Fatalf("解析 create-remote 输出 JSON 失败: %v\nraw=%s", err, createOut.String())
	}
	if !createRes.Success || createRes.ServerID <= 0 || !strings.HasPrefix(createRes.AgentToken, "agt_") {
		t.Fatalf("create-remote 输出内容异常: %+v", createRes)
	}

	// 2. CLI list-remotes
	var listOut, listErr bytes.Buffer
	err = runCLI(ctx, []string{
		"--server", ts.URL,
		"--username", "admin",
		"list-remotes",
	}, getenv, &listOut, &listErr)
	if err != nil {
		t.Fatalf("CLI list-remotes 执行失败: %v (stderr=%s)", err, listErr.String())
	}
	var listRes ListRemotesResponse
	if err := json.Unmarshal(listOut.Bytes(), &listRes); err != nil {
		t.Fatalf("解析 list-remotes 输出 JSON 失败: %v\nraw=%s", err, listOut.String())
	}
	if len(listRes.Servers) != 1 || listRes.Servers[0].ID != createRes.ServerID {
		t.Fatalf("list-remotes 输出与预期不符: %+v", listRes)
	}

	// 3. CLI delete-remote（通过 --password 显式传密码）
	var delOut, delErr bytes.Buffer
	err = runCLI(ctx, []string{
		"--server", ts.URL,
		"--username", "admin",
		"--password", "EnvSecret#99",
		"delete-remote",
		"--id", strconv.FormatInt(createRes.ServerID, 10),
	}, func(string) string { return "" }, &delOut, &delErr)
	if err != nil {
		t.Fatalf("CLI delete-remote 执行失败: %v (stderr=%s)", err, delErr.String())
	}
	var delRes DeleteRemoteResponse
	if err := json.Unmarshal(delOut.Bytes(), &delRes); err != nil {
		t.Fatalf("解析 delete-remote 输出 JSON 失败: %v\nraw=%s", err, delOut.String())
	}
	if !delRes.Success || delRes.ID != createRes.ServerID {
		t.Fatalf("delete-remote 输出异常: %+v", delRes)
	}
}

func TestAdminClientLoginFailureAndValidation(t *testing.T) {
	ts := setupAdminTestServer(t, "admin", "RightPass#1")
	ctx := context.Background()

	cli := NewClient(ts.URL, true)
	if err := cli.Handshake(ctx); err != nil {
		t.Fatalf("握手失败: %v", err)
	}
	if err := cli.Login(ctx, "admin", "WrongPass"); err == nil {
		t.Fatalf("错误密码期望登录失败，但返回 nil")
	}

	// 缺少必填参数校验
	var out, errBuf bytes.Buffer
	if err := runCLI(ctx, []string{"--server", ts.URL, "--username", "admin", "list-remotes"}, func(string) string { return "" }, &out, &errBuf); err == nil {
		t.Fatalf("缺少密码时应返回错误")
	}
	if err := runCLI(ctx, []string{"--server", ts.URL, "--username", "admin", "--password", "RightPass#1", "create-remote"}, func(string) string { return "" }, &out, &errBuf); err == nil {
		t.Fatalf("create-remote 缺少 --name 时应返回错误")
	}
	if err := runCLI(ctx, []string{"--server", ts.URL, "--username", "admin", "--password", "RightPass#1", "delete-remote", "--id", "0"}, func(string) string { return "" }, &out, &errBuf); err == nil {
		t.Fatalf("delete-remote --id<=0 时应返回错误")
	}
}
