package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const envAdminPassword = "MMWX_ADMIN_PASSWORD"

func main() {
	if err := runCLI(context.Background(), os.Args[1:], os.Getenv, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "执行失败: %v\n", err)
		os.Exit(1)
	}
}

func runCLI(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) error {
	globalFS := flag.NewFlagSet("mmwx-oss-admin", flag.ContinueOnError)
	globalFS.SetOutput(stderr)

	serverURL := globalFS.String("server", "", "面板服务地址，例如 https://100.101.181.33:12980")
	username := globalFS.String("username", "", "管理员用户名")
	password := globalFS.String("password", "", "管理员密码（留空则读取环境变量 MMWX_ADMIN_PASSWORD）")
	tlsInsecure := globalFS.Bool("tls-insecure", true, "是否跳过自签 TLS 证书校验（默认 true）")

	if err := globalFS.Parse(args); err != nil {
		return err
	}
	rest := globalFS.Args()
	if len(rest) == 0 {
		return errors.New("缺少子命令，支持: list-remotes | create-remote | delete-remote")
	}

	subcmd := strings.TrimSpace(rest[0])
	subArgs := rest[1:]

	pass := *password
	if pass == "" && getenv != nil {
		pass = getenv(envAdminPassword)
	}
	if strings.TrimSpace(*serverURL) == "" {
		return errors.New("参数 --server 不能为空")
	}
	if strings.TrimSpace(*username) == "" {
		return errors.New("参数 --username 不能为空")
	}
	if pass == "" {
		return fmt.Errorf("参数 --password 为空且环境变量 %s 未设置", envAdminPassword)
	}

	// 先解析并校验子命令参数，再发起网络握手与登录，避免无效参数触发无谓登录请求。
	var action func(cli *Client) (any, error)
	switch subcmd {
	case "list-remotes":
		fs := flag.NewFlagSet("list-remotes", flag.ContinueOnError)
		fs.SetOutput(stderr)
		if err := fs.Parse(subArgs); err != nil {
			return err
		}
		action = func(cli *Client) (any, error) {
			return cli.ListRemotes(ctx)
		}

	case "create-remote":
		fs := flag.NewFlagSet("create-remote", flag.ContinueOnError)
		fs.SetOutput(stderr)
		name := fs.String("name", "", "服务器名称（必填）")
		ipAddr := fs.String("ip", "", "服务器 IP 地址（可选）")
		domain := fs.String("domain", "", "服务器域名（可选）")
		region := fs.String("region", "", "地区标识（可选）")
		remark := fs.String("remark", "", "备注信息（可选）")
		if err := fs.Parse(subArgs); err != nil {
			return err
		}
		if strings.TrimSpace(*name) == "" {
			return errors.New("create-remote 缺少必填参数 --name")
		}
		req := CreateRemoteRequest{
			Name:      strings.TrimSpace(*name),
			IPAddress: strings.TrimSpace(*ipAddr),
			Domain:    strings.TrimSpace(*domain),
			Region:    strings.TrimSpace(*region),
			Remark:    strings.TrimSpace(*remark),
		}
		action = func(cli *Client) (any, error) {
			return cli.CreateRemote(ctx, req)
		}

	case "delete-remote":
		fs := flag.NewFlagSet("delete-remote", flag.ContinueOnError)
		fs.SetOutput(stderr)
		id := fs.Int64("id", 0, "待删除的远程服务器 ID（必填）")
		deleteNodes := fs.Bool("delete-nodes", false, "是否同步删除关联节点")
		uninstallAgent := fs.Bool("uninstall-agent", false, "是否标记卸载探针")
		if err := fs.Parse(subArgs); err != nil {
			return err
		}
		if *id <= 0 {
			return errors.New("delete-remote 参数 --id 必须大于 0")
		}
		req := DeleteRemoteRequest{
			ID:             *id,
			DeleteNodes:    *deleteNodes,
			UninstallAgent: *uninstallAgent,
		}
		action = func(cli *Client) (any, error) {
			return cli.DeleteRemote(ctx, req)
		}

	default:
		return fmt.Errorf("未知子命令 %q，支持: list-remotes | create-remote | delete-remote", subcmd)
	}

	cli := NewClient(*serverURL, *tlsInsecure)
	if err := cli.Handshake(ctx); err != nil {
		return err
	}
	if err := cli.Login(ctx, *username, pass); err != nil {
		return err
	}

	res, err := action(cli)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}
