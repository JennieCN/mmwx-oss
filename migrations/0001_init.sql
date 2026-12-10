-- MMWX-OSS Phase 0 Initial Schema (Clean-room v0.6.3 compatible)
-- Tables: 148 (static=118, dynamic=133, both=103)
-- Indexes: 132, Triggers: 1
-- Tables are topologically sorted by FOREIGN KEY dependencies.

-- [1/148] announcements (source: both)
CREATE TABLE IF NOT EXISTS announcements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type TEXT NOT NULL DEFAULT 'general',
    title TEXT NOT NULL DEFAULT '',
    body TEXT NOT NULL DEFAULT '',
    node_id INTEGER NOT NULL DEFAULT 0,
    via_bot INTEGER NOT NULL DEFAULT 1,
    via_miniapp INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    bot_delivered_at TIMESTAMP
, package_ids TEXT NOT NULL DEFAULT '', bot_is_update INTEGER NOT NULL DEFAULT 0);

-- [2/148] auto_limit_events (source: both)
CREATE TABLE IF NOT EXISTS auto_limit_events (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id   INTEGER NOT NULL,
    server_name TEXT NOT NULL DEFAULT '',
    username    TEXT NOT NULL DEFAULT '',
    email       TEXT NOT NULL DEFAULT '',
    event       TEXT NOT NULL,
    rule        TEXT NOT NULL DEFAULT '',
    metric      TEXT NOT NULL DEFAULT '',
    observed    REAL NOT NULL DEFAULT 0,
    threshold   REAL NOT NULL DEFAULT 0,
    action      TEXT NOT NULL DEFAULT '',
    value       REAL NOT NULL DEFAULT 0,
    until_unix  INTEGER NOT NULL DEFAULT 0,
    reason      TEXT NOT NULL DEFAULT '',
    ts_unix     INTEGER NOT NULL
);

-- [3/148] certificates (source: both)
CREATE TABLE IF NOT EXISTS certificates (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    domain TEXT NOT NULL,
    email TEXT NOT NULL,
    provider TEXT NOT NULL DEFAULT 'letsencrypt',
    cert_path TEXT,
    key_path TEXT,
    cert_pem TEXT,
    key_pem TEXT,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'valid', 'expired', 'failed')),
    expiry_date TIMESTAMP,
    issue_date TIMESTAMP,
    auto_renew INTEGER NOT NULL DEFAULT 1,
    challenge_mode TEXT NOT NULL DEFAULT 'standalone' CHECK (challenge_mode IN ('standalone', 'webroot', 'dns', 'manual')),
    webroot_path TEXT,
    remote_server_id INTEGER NOT NULL DEFAULT 0,
    message TEXT,
    dns_provider_id INTEGER NOT NULL DEFAULT 0,
    deploy_target TEXT NOT NULL DEFAULT 'none',
    deploy_cert_path TEXT,
    deploy_key_path TEXT,
    auto_deploy INTEGER NOT NULL DEFAULT 0,
    eab_kid TEXT,
    eab_hmac_key TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(domain, remote_server_id)
);

-- [4/148] custom_rules (source: both)
CREATE TABLE IF NOT EXISTS custom_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('dns','rules','rule-providers','extend')),
    mode TEXT NOT NULL CHECK (mode IN ('replace','prepend','append')),
    content TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, created_by TEXT NOT NULL DEFAULT '',
    UNIQUE(name, type)
);

-- [5/148] deleted_nodes (source: both)
CREATE TABLE IF NOT EXISTS deleted_nodes(
		id INTEGER PRIMARY KEY,
		node_name TEXT NOT NULL DEFAULT '',
		original_server TEXT NOT NULL DEFAULT '',
		inbound_tag TEXT NOT NULL DEFAULT '',
		node_type TEXT NOT NULL DEFAULT '',
		username TEXT NOT NULL DEFAULT '',
		deleted_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);

-- [6/148] deleted_remote_servers (source: both)
CREATE TABLE IF NOT EXISTS deleted_remote_servers(
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		deleted_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);

-- [7/148] dns_providers (source: both)
CREATE TABLE IF NOT EXISTS dns_providers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    provider_type TEXT NOT NULL,
    credentials TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [8/148] federated_servers (source: both)
CREATE TABLE IF NOT EXISTS federated_servers (
		server_id INTEGER PRIMARY KEY,
		owner_url TEXT NOT NULL,
		share_token TEXT NOT NULL,
		prefix TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

-- [9/148] federation_forward_rules (source: static)
CREATE TABLE IF NOT EXISTS federation_forward_rules (
			share_id   INTEGER NOT NULL,
			server_id  INTEGER NOT NULL,
			rules      TEXT NOT NULL,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY(share_id, server_id)
		);

-- [10/148] federation_forward_tunnels (source: static)
CREATE TABLE IF NOT EXISTS federation_forward_tunnels (
			share_id   INTEGER NOT NULL,
			server_id  INTEGER NOT NULL,
			tunnels    TEXT NOT NULL,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY(share_id, server_id)
		);

-- [11/148] federation_limiter_configs (source: static)
CREATE TABLE IF NOT EXISTS federation_limiter_configs (
			share_id   INTEGER NOT NULL,
			server_id  INTEGER NOT NULL,
			configs    TEXT NOT NULL,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY(share_id, server_id)
		);

-- [12/148] federation_owner_pins (source: static)
CREATE TABLE IF NOT EXISTS federation_owner_pins (
			owner_url   TEXT PRIMARY KEY,
			public_key  TEXT NOT NULL DEFAULT '',
			backup_urls TEXT NOT NULL DEFAULT '',
			issued_at   BIGINT NOT NULL DEFAULT 0,
			prev_url    TEXT NOT NULL DEFAULT '',
			changed_at  TIMESTAMP,
			change_kind TEXT NOT NULL DEFAULT ''
		);

-- [13/148] federation_package_servers (source: both)
CREATE TABLE IF NOT EXISTS federation_package_servers (package_id INTEGER NOT NULL, server_id INTEGER NOT NULL, owner_server_id INTEGER NOT NULL, UNIQUE(package_id, owner_server_id));

-- [14/148] federation_packages (source: both)
CREATE TABLE IF NOT EXISTS federation_packages (id INTEGER PRIMARY KEY AUTOINCREMENT, owner_url TEXT NOT NULL, token TEXT NOT NULL, name TEXT NOT NULL DEFAULT '', prefix TEXT NOT NULL DEFAULT '', info TEXT NOT NULL DEFAULT '{}', last_sync_at TIMESTAMP, last_error TEXT NOT NULL DEFAULT '', created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, group_id BIGINT NOT NULL DEFAULT 0, UNIQUE(owner_url, token));

-- [15/148] firewall_tokens (source: both)
CREATE TABLE IF NOT EXISTS firewall_tokens(
		username TEXT PRIMARY KEY,
		token TEXT NOT NULL UNIQUE,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);

-- [16/148] firewall_whitelist (source: both)
CREATE TABLE IF NOT EXISTS firewall_whitelist(
		id INTEGER PRIMARY KEY,
		server_id INTEGER NOT NULL,
		username TEXT NOT NULL DEFAULT '',
		ip TEXT NOT NULL,
		note TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(server_id, ip, username));

-- [17/148] firewall_whitelist_new (source: static)
CREATE TABLE IF NOT EXISTS firewall_whitelist_new(
		id INTEGER PRIMARY KEY,
		server_id INTEGER NOT NULL,
		username TEXT NOT NULL DEFAULT '',
		ip TEXT NOT NULL,
		note TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(server_id, ip, username));

-- [18/148] forward_chain_addr_pool (source: both)
CREATE TABLE IF NOT EXISTS forward_chain_addr_pool (
    chain_id INTEGER NOT NULL,
    server_id INTEGER NOT NULL,
    seq INTEGER NOT NULL,
    kind TEXT NOT NULL DEFAULT 'ip',
    addr TEXT NOT NULL DEFAULT '',
    line_id INTEGER NOT NULL DEFAULT 0,
    weight INTEGER NOT NULL DEFAULT 1,
    dns_line TEXT NOT NULL DEFAULT '',
    enabled INTEGER NOT NULL DEFAULT 1,
    pool_mode TEXT NOT NULL DEFAULT '',
    PRIMARY KEY(chain_id, server_id, seq)
);

-- [19/148] forward_chain_branches (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_chain_branches (
    chain_id     INTEGER NOT NULL,
    hop_seq      INTEGER NOT NULL,
    server_id    INTEGER NOT NULL,
    seq          INTEGER NOT NULL,
    via_group_id INTEGER NOT NULL,
    PRIMARY KEY(chain_id, hop_seq, server_id, seq)
);

-- [20/148] forward_chain_entry_pause (source: both)
CREATE TABLE IF NOT EXISTS forward_chain_entry_pause (
    chain_id INTEGER NOT NULL,
    server_id INTEGER NOT NULL,
    paused_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY(chain_id, server_id)
);

-- [21/148] forward_chain_entry_probe (source: both)
CREATE TABLE IF NOT EXISTS forward_chain_entry_probe (
    chain_id INTEGER PRIMARY KEY,
    mode TEXT NOT NULL DEFAULT '',
    sources TEXT NOT NULL DEFAULT ''
, domestic TEXT NOT NULL DEFAULT '');

-- [22/148] forward_chain_group_engines (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_chain_group_engines (
    chain_id INTEGER NOT NULL,
    group_id INTEGER NOT NULL,
    engine   TEXT NOT NULL,
    PRIMARY KEY(chain_id, group_id)
);

-- [23/148] forward_chain_hops (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_chain_hops (
    chain_id INTEGER NOT NULL,
    seq INTEGER NOT NULL,
    group_id INTEGER NOT NULL,
    PRIMARY KEY(chain_id, seq)
);

-- [24/148] forward_chain_nodes (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_chain_nodes (
    node_id INTEGER PRIMARY KEY,
    chain_id INTEGER NOT NULL,
    port INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, terminus_addr TEXT NOT NULL DEFAULT '', protocol TEXT NOT NULL DEFAULT 'tcp', pinned_exit_server_id INTEGER NOT NULL DEFAULT 0, rate_limit_mbps REAL NOT NULL DEFAULT 0, conn_limit INTEGER NOT NULL DEFAULT 0, ip_limit INTEGER NOT NULL DEFAULT 0, owner_username TEXT NOT NULL DEFAULT '', billing_assignment_id INTEGER NOT NULL DEFAULT 0, quota_assignment_id INTEGER NOT NULL DEFAULT 0);

-- [25/148] forward_chain_paths (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_chain_paths (
    chain_id     INTEGER NOT NULL,
    hop_seq      INTEGER NOT NULL,
    path_idx     INTEGER NOT NULL,
    seq          INTEGER NOT NULL,
    via_group_id INTEGER NOT NULL DEFAULT 0,
    strategy     TEXT NOT NULL DEFAULT '',
    weight       INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY(chain_id, hop_seq, path_idx, seq)
);

-- [26/148] forward_chain_port_ranges (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_chain_port_ranges (
    chain_id  INTEGER NOT NULL,
    server_id INTEGER NOT NULL,
    port_min  INTEGER NOT NULL,
    port_max  INTEGER NOT NULL,
    PRIMARY KEY(chain_id, server_id)
);

-- [27/148] forward_chain_server_addrs (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_chain_server_addrs (
    chain_id    INTEGER NOT NULL,
    server_id   INTEGER NOT NULL,
    manual_addr TEXT NOT NULL DEFAULT '',
    probes      TEXT NOT NULL DEFAULT '',
    updated_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, family TEXT NOT NULL DEFAULT '', bind_addr TEXT NOT NULL DEFAULT '', entry_mode TEXT NOT NULL DEFAULT '', entry_addr TEXT NOT NULL DEFAULT '',
    PRIMARY KEY(chain_id, server_id)
);

-- [28/148] forward_chains (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_chains (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, port_range_start INTEGER NOT NULL DEFAULT 0, port_range_end INTEGER NOT NULL DEFAULT 0, dns_domain TEXT NOT NULL DEFAULT '', dns_domain_v6 TEXT NOT NULL DEFAULT '', dns_provider_id INTEGER NOT NULL DEFAULT 0, engine TEXT NOT NULL DEFAULT '', client_ip_passthrough INTEGER NOT NULL DEFAULT 0, sticky INTEGER NOT NULL DEFAULT 0, canvas_layout TEXT NOT NULL DEFAULT '', sort_order INTEGER NOT NULL DEFAULT 0);

-- [29/148] forward_daily_traffic (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_daily_traffic (
    chain_id INTEGER NOT NULL,
    server_id INTEGER NOT NULL,
    date TEXT NOT NULL,
    bytes_up BIGINT NOT NULL DEFAULT 0,
    bytes_down BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY(chain_id, server_id, date)
);

-- [30/148] forward_events (source: static)
CREATE TABLE IF NOT EXISTS forward_events (
			id       INTEGER PRIMARY KEY AUTOINCREMENT,
			chain_id INTEGER NOT NULL,
			at       TIMESTAMP NOT NULL,
			level    TEXT NOT NULL DEFAULT 'info',
			kind     TEXT NOT NULL DEFAULT '',
			message  TEXT NOT NULL DEFAULT '',
			detail   TEXT NOT NULL DEFAULT ''
		);

-- [31/148] forward_group_entry_schedule (source: both)
CREATE TABLE IF NOT EXISTS forward_group_entry_schedule (
    group_id INTEGER PRIMARY KEY,
    enabled INTEGER NOT NULL DEFAULT 0,
    windows TEXT NOT NULL DEFAULT '',
    updated_at INTEGER NOT NULL DEFAULT 0
);

-- [32/148] forward_group_members (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_group_members (
    group_id INTEGER NOT NULL,
    server_id INTEGER NOT NULL,
    weight INTEGER NOT NULL DEFAULT 1,
    seq INTEGER NOT NULL DEFAULT 0, dns_line TEXT NOT NULL DEFAULT '',
    PRIMARY KEY(group_id, server_id)
);

-- [33/148] forward_groups (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_groups (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    balance_strategy TEXT NOT NULL DEFAULT 'round_robin',
    dns_domain TEXT NOT NULL DEFAULT '',
    dns_provider_id INTEGER NOT NULL DEFAULT 0,
    failover_enabled INTEGER NOT NULL DEFAULT 1,
    offline_ms_threshold INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, traffic_multiplier REAL NOT NULL DEFAULT 1);

-- [34/148] forward_hop_metrics (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_hop_metrics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    rule_id TEXT NOT NULL,
    upstream_addr TEXT NOT NULL,
    healthy INTEGER NOT NULL DEFAULT 0,
    rtt_ms INTEGER NOT NULL DEFAULT 0,
    loss_permille INTEGER NOT NULL DEFAULT 0,
    jitter_ms INTEGER NOT NULL DEFAULT 0,
    bytes_up INTEGER NOT NULL DEFAULT 0,
    bytes_down INTEGER NOT NULL DEFAULT 0,
    at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [35/148] forward_hop_ports (source: dynamic)
CREATE TABLE IF NOT EXISTS forward_hop_ports (
    chain_id    INTEGER NOT NULL,
    entry_port  INTEGER NOT NULL,
    server_id   INTEGER NOT NULL,
    listen_port INTEGER NOT NULL,
    created_unix INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY(chain_id, entry_port, server_id)
);

-- [36/148] forward_iperf_history (source: static)
CREATE TABLE IF NOT EXISTS forward_iperf_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    from_server_id INTEGER NOT NULL,
    to_server_id INTEGER NOT NULL,
    proto TEXT NOT NULL DEFAULT 'tcp',
    direction TEXT NOT NULL DEFAULT 'up',
    parallel INTEGER NOT NULL DEFAULT 1,
    duration INTEGER NOT NULL DEFAULT 10,
    result TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [37/148] forward_line_endpoints (source: both)
CREATE TABLE IF NOT EXISTS forward_line_endpoints (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    peer_src_ips TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [38/148] forward_line_maps (source: both)
CREATE TABLE IF NOT EXISTS forward_line_maps (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    line_id INTEGER NOT NULL,
    server_id INTEGER NOT NULL,
    seq INTEGER NOT NULL DEFAULT 0,
    host TEXT NOT NULL DEFAULT '',
    mapping TEXT NOT NULL DEFAULT 'range',
    port_start INTEGER NOT NULL DEFAULT 0,
    port_end INTEGER NOT NULL DEFAULT 0,
    port_offset INTEGER NOT NULL DEFAULT 0,
    ext_port INTEGER NOT NULL DEFAULT 0,
    local_port INTEGER NOT NULL DEFAULT 0,
    allowed_src TEXT NOT NULL DEFAULT '',
    last_test TEXT NOT NULL DEFAULT ''
);

-- [39/148] forward_matrix_runs (source: both)
CREATE TABLE IF NOT EXISTS forward_matrix_runs (id INTEGER PRIMARY KEY AUTOINCREMENT, chain_id INTEGER NOT NULL, result TEXT NOT NULL DEFAULT '', created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);

-- [40/148] forward_server_lan_addrs (source: static)
CREATE TABLE IF NOT EXISTS forward_server_lan_addrs (
			server_id  INTEGER PRIMARY KEY,
			addrs      TEXT NOT NULL,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

-- [41/148] forward_user_ports (source: both)
CREATE TABLE IF NOT EXISTS forward_user_ports (
    parent_node_id INTEGER NOT NULL,
    username TEXT NOT NULL,
    assignment_id INTEGER NOT NULL DEFAULT 0,
    chain_id INTEGER NOT NULL,
    port INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (parent_node_id, username)
);

-- [42/148] invite_code_uses (source: both)
CREATE TABLE IF NOT EXISTS invite_code_uses (
    code       TEXT NOT NULL,
    username   TEXT NOT NULL,
    tg_id      INTEGER,
    used_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (code, username)
);

-- [43/148] invite_codes (source: both)
CREATE TABLE IF NOT EXISTS invite_codes (
    code           TEXT PRIMARY KEY,
    kind           TEXT NOT NULL CHECK (kind IN ('new', 'bind')),
    bind_username  TEXT NOT NULL DEFAULT '',
    created_by     TEXT NOT NULL,
    package_id     INTEGER,
    max_uses       INTEGER NOT NULL DEFAULT 1,
    used_count     INTEGER NOT NULL DEFAULT 0,
    expires_at     TIMESTAMP,
    revoked        INTEGER NOT NULL DEFAULT 0,
    remark         TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    duration_months INTEGER NOT NULL DEFAULT 0,
    duration_days  INTEGER NOT NULL DEFAULT 0
);

-- [44/148] ip_bans (source: dynamic)
CREATE TABLE IF NOT EXISTS ip_bans (
    ip          TEXT PRIMARY KEY,
    reason      TEXT NOT NULL DEFAULT '',
    banned_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at  TIMESTAMP,
    permanent   INTEGER NOT NULL DEFAULT 0,
    fail_count  INTEGER NOT NULL DEFAULT 0,
    released_at TIMESTAMP,
    actor       TEXT NOT NULL DEFAULT ''
);

-- [45/148] load_balancer_deployments (source: both)
CREATE TABLE IF NOT EXISTS load_balancer_deployments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    balancer_id INTEGER NOT NULL,
    server_id INTEGER NOT NULL,
    tag TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    error TEXT NOT NULL DEFAULT '',
    synced_at INTEGER NOT NULL DEFAULT 0,
    UNIQUE (balancer_id, server_id),
    UNIQUE (server_id, tag)
);

-- [46/148] load_balancers (source: both)
CREATE TABLE IF NOT EXISTS load_balancers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    strategy TEXT NOT NULL DEFAULT 'random',
    members_json TEXT NOT NULL DEFAULT '[]',
    fallback_json TEXT NOT NULL DEFAULT '',
    probe_url TEXT NOT NULL DEFAULT '',
    probe_interval TEXT NOT NULL DEFAULT '',
    ping_config_json TEXT NOT NULL DEFAULT '',
    home_server_id INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0
);

-- [47/148] mesh_accounts (source: both)
CREATE TABLE IF NOT EXISTS mesh_accounts(
		id INTEGER PRIMARY KEY,
		username TEXT NOT NULL UNIQUE,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);

-- [48/148] mesh_sites (source: both)
CREATE TABLE IF NOT EXISTS mesh_sites(
		id INTEGER PRIMARY KEY,
		account_id INTEGER NOT NULL,
		router TEXT NOT NULL DEFAULT '',
		original TEXT NOT NULL,
		mapped TEXT NOT NULL DEFAULT '',
		force_map INTEGER NOT NULL DEFAULT 0,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(account_id, router, original));

-- [49/148] node_reachability (source: both)
CREATE TABLE IF NOT EXISTS node_reachability (
    node_id INTEGER PRIMARY KEY,
    reachable INTEGER NOT NULL DEFAULT 1,
    consecutive_fail INTEGER NOT NULL DEFAULT 0,
    since TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    announced_blocked INTEGER NOT NULL DEFAULT 0
);

-- [50/148] node_traffic_snapshots (source: both)
CREATE TABLE IF NOT EXISTS node_traffic_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    tag TEXT NOT NULL,
    type TEXT NOT NULL DEFAULT 'inbound',
    date TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(server_id, tag, type, date)
);

-- [51/148] node_unlocks (source: dynamic)
CREATE TABLE IF NOT EXISTS node_unlocks (
    node_id    INTEGER NOT NULL,
    service    TEXT NOT NULL,
    status     TEXT NOT NULL DEFAULT 'failed',
    region     TEXT NOT NULL DEFAULT '',
    detail     TEXT NOT NULL DEFAULT '',
    tested_at  TIMESTAMP NOT NULL,
    PRIMARY KEY (node_id, service)
);

-- [52/148] nodes (source: both)
CREATE TABLE IF NOT EXISTS nodes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    raw_url TEXT NOT NULL,
    node_name TEXT NOT NULL,
    protocol TEXT NOT NULL,
    parsed_config TEXT NOT NULL,
    clash_config TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    tag TEXT NOT NULL DEFAULT '手动输入',
    tags TEXT NOT NULL DEFAULT '[]',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, original_server TEXT, original_domain TEXT, probe_enabled INTEGER NOT NULL DEFAULT 0, hidden INTEGER NOT NULL DEFAULT 0, inbound_tag TEXT, chain_proxy_node_id INTEGER, relay_group_name TEXT, relay_group_node_ids TEXT NOT NULL DEFAULT '[]', node_type TEXT NOT NULL DEFAULT 'physical', parent_node_id INTEGER, routed_outbound_tag TEXT, routed_outbound_json TEXT, routed_rule_marktag TEXT, routed_admin_email TEXT, routed_admin_credential TEXT, routed_owner TEXT NOT NULL DEFAULT 'shared', routed_target_node_id INTEGER, routed_balancer_tag TEXT, relay_orig_server TEXT, relay_orig_port INTEGER NOT NULL DEFAULT 0, ip_family TEXT NOT NULL DEFAULT '', addr_pinned INTEGER NOT NULL DEFAULT 0, server_id INTEGER, disabled_state TEXT NOT NULL DEFAULT '');

-- [53/148] notify_channels (source: both)
CREATE TABLE IF NOT EXISTS notify_channels (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type TEXT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    enabled INTEGER NOT NULL DEFAULT 0,
    params TEXT NOT NULL DEFAULT '{}',
    events TEXT NOT NULL DEFAULT '[]',
    last_error TEXT NOT NULL DEFAULT '',
    last_error_at INTEGER NOT NULL DEFAULT 0,
    last_ok_at INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [54/148] open_api_keys (source: both)
CREATE TABLE IF NOT EXISTS open_api_keys (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    name         TEXT NOT NULL DEFAULT '',
    key_id       TEXT NOT NULL UNIQUE,
    secret       TEXT NOT NULL,
    scopes       TEXT NOT NULL DEFAULT '[]',
    allowed_ips  TEXT NOT NULL DEFAULT '[]',
    enabled      INTEGER NOT NULL DEFAULT 1,
    expires_at   TIMESTAMP,
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMP,
    last_used_ip TEXT NOT NULL DEFAULT ''
);

-- [55/148] override_optins (source: both)
CREATE TABLE IF NOT EXISTS override_optins (
    username TEXT NOT NULL,
    kind TEXT NOT NULL,
    item_id INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (username, kind, item_id)
);

-- [56/148] override_scripts (source: both)
CREATE TABLE IF NOT EXISTS override_scripts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    name TEXT NOT NULL,
    hook TEXT NOT NULL,
    content TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- [57/148] override_shares (source: both)
CREATE TABLE IF NOT EXISTS override_shares (
    kind TEXT NOT NULL,
    item_id INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (kind, item_id)
);

-- [58/148] package_assignment_exits (source: both)
CREATE TABLE IF NOT EXISTS package_assignment_exits (
    assignment_id INTEGER PRIMARY KEY,
    username TEXT NOT NULL,
    exit_node_id INTEGER NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [59/148] package_assignment_traffic_carry (source: both)
CREATE TABLE IF NOT EXISTS package_assignment_traffic_carry (
    assignment_id INTEGER PRIMARY KEY,
    weighted_uplink REAL NOT NULL DEFAULT 0,
    weighted_downlink REAL NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [60/148] package_expire_policies (source: both)
CREATE TABLE IF NOT EXISTS package_expire_policies (package_id INTEGER PRIMARY KEY, action TEXT NOT NULL DEFAULT '', degrade_package_id INTEGER NOT NULL DEFAULT 0, grace_days INTEGER NOT NULL DEFAULT 0, updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);

-- [61/148] package_node_traffic_suspensions (source: both)
CREATE TABLE IF NOT EXISTS package_node_traffic_suspensions (
		username TEXT NOT NULL,
		package_id INTEGER NOT NULL,
		node_id INTEGER NOT NULL,
		kind TEXT NOT NULL,
		credential_json TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY(username, package_id, node_id, kind)
	);

-- [62/148] package_user_node_traffic_baselines (source: both)
CREATE TABLE IF NOT EXISTS package_user_node_traffic_baselines (
		username TEXT NOT NULL,
		package_id INTEGER NOT NULL,
		node_id INTEGER NOT NULL,
		baseline REAL NOT NULL DEFAULT 0,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, base_date TEXT NOT NULL DEFAULT '', base_offset REAL NOT NULL DEFAULT 0,
		PRIMARY KEY(username, package_id, node_id)
	);

-- [63/148] packages (source: both)
CREATE TABLE IF NOT EXISTS packages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    traffic_limit_bytes INTEGER NOT NULL DEFAULT 0,
    cycle_days INTEGER NOT NULL DEFAULT 30,
    is_reset INTEGER NOT NULL DEFAULT 0,
    reset_day INTEGER NOT NULL DEFAULT 1,
    nodes TEXT DEFAULT '[]',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, short_code TEXT DEFAULT '', node_multipliers TEXT DEFAULT '{}', node_name_overrides TEXT DEFAULT '{}', node_name_override_enabled INTEGER NOT NULL DEFAULT 0, speed_limit_mbps REAL NOT NULL DEFAULT 0, device_limit INTEGER NOT NULL DEFAULT 0, auto_speed_limit_json TEXT DEFAULT '', traffic_mode TEXT NOT NULL DEFAULT 'oneway', template_filename TEXT NOT NULL DEFAULT '', surge_template_filename TEXT NOT NULL DEFAULT '', loon_template_filename TEXT NOT NULL DEFAULT '', singbox_template_filename TEXT NOT NULL DEFAULT '', qx_template_filename TEXT NOT NULL DEFAULT '', sort_order INTEGER NOT NULL DEFAULT 0, forward_rule_limit INTEGER NOT NULL DEFAULT 0, forward_port_limit INTEGER NOT NULL DEFAULT 0, forward_speed_mbps REAL NOT NULL DEFAULT 0, forward_conn_limit INTEGER NOT NULL DEFAULT 0, forward_chains TEXT DEFAULT '[]', ip_limit INTEGER NOT NULL DEFAULT 0, ip_over_limit_action TEXT NOT NULL DEFAULT 'reject', proxy_provider_ids TEXT NOT NULL DEFAULT '[]', is_permanent INTEGER NOT NULL DEFAULT 0, user_permissions TEXT NOT NULL DEFAULT '', reset_day_mode TEXT NOT NULL DEFAULT 'binding', node_speed_limits TEXT DEFAULT '{}', node_device_limits TEXT DEFAULT '{}', node_traffic_limits TEXT DEFAULT '{}');

-- [64/148] pending_client_removals (source: static)
CREATE TABLE IF NOT EXISTS pending_client_removals (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			server_id   INTEGER NOT NULL,
			inbound_tag TEXT NOT NULL,
			email       TEXT NOT NULL,
			credential_json TEXT NOT NULL DEFAULT '',
			release_wg_lease INTEGER NOT NULL DEFAULT 0,
			created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(server_id, inbound_tag, email)
		);

-- [65/148] provider_logo_uploads (source: both)
CREATE TABLE IF NOT EXISTS provider_logo_uploads (
		name TEXT PRIMARY KEY,
		data BLOB NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

-- [66/148] remote_servers (source: both)
CREATE TABLE IF NOT EXISTS remote_servers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    token TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'connected', 'offline')),
    last_heartbeat TIMESTAMP,
    ip_address TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, boot_time TIMESTAMP, xray_boot_time TIMESTAMP, boot_count INTEGER NOT NULL DEFAULT 0, xray_boot_count INTEGER NOT NULL DEFAULT 0, token_expires_at TIMESTAMP, last_token_refresh TIMESTAMP, connection_mode TEXT NOT NULL DEFAULT 'push', pull_address TEXT NOT NULL DEFAULT '', pull_address_v6 TEXT NOT NULL DEFAULT '', domain_v6 TEXT NOT NULL DEFAULT '', pull_port INTEGER NOT NULL DEFAULT 0, pull_token TEXT NOT NULL DEFAULT '', last_pull_at TIMESTAMP, push_fail_count INTEGER NOT NULL DEFAULT 0, last_push_fail TIMESTAMP, fallback_to_pull INTEGER NOT NULL DEFAULT 0, fallback_at TIMESTAMP, current_upload_speed INTEGER NOT NULL DEFAULT 0, current_download_speed INTEGER NOT NULL DEFAULT 0, speed_updated_at TIMESTAMP, xray_running INTEGER NOT NULL DEFAULT 0, xray_version TEXT NOT NULL DEFAULT '', xray_scanned_at TIMESTAMP, listen_port INTEGER NOT NULL DEFAULT 0, traffic_limit INTEGER NOT NULL DEFAULT 0, traffic_reset_day INTEGER NOT NULL DEFAULT 0, domain TEXT NOT NULL DEFAULT '', ip_address_v6 TEXT NOT NULL DEFAULT '', ipv6_enabled INTEGER NOT NULL DEFAULT 1, observed_ip TEXT NOT NULL DEFAULT '', observed_ip_v6 TEXT NOT NULL DEFAULT '', offline_since TIMESTAMP, offline_notified INTEGER NOT NULL DEFAULT 0, long_offline_notified INTEGER NOT NULL DEFAULT 0, warp_installed INTEGER NOT NULL DEFAULT 0, same_host_as_master INTEGER NOT NULL DEFAULT 0, agent_token TEXT NOT NULL DEFAULT '', agent_token_expires_at TIMESTAMP, last_agent_token_refresh TIMESTAMP, use_443 INTEGER NOT NULL DEFAULT 0, steal_mode TEXT NOT NULL DEFAULT 'tunnel', site_type TEXT NOT NULL DEFAULT '', site_value TEXT NOT NULL DEFAULT '', time_offset_seconds INTEGER, xray_mode TEXT NOT NULL DEFAULT 'external', traffic_used_offset INTEGER NOT NULL DEFAULT 0, sort_order INTEGER NOT NULL DEFAULT 0, traffic_stats_mode TEXT NOT NULL DEFAULT 'both', traffic_source TEXT NOT NULL DEFAULT 'xray', include_in_traffic_stats INTEGER NOT NULL DEFAULT 1, notify_muted INTEGER NOT NULL DEFAULT 0, monitor_only INTEGER NOT NULL DEFAULT 0, use_alt_url INTEGER NOT NULL DEFAULT 0, remark TEXT NOT NULL DEFAULT '', traffic_stop_xray INTEGER NOT NULL DEFAULT 0, xray_hold TEXT NOT NULL DEFAULT '', xray_hold_at TIMESTAMP, traffic_reset_interval_months INTEGER NOT NULL DEFAULT 1, traffic_reset_anchor TIMESTAMP, lock_entry_ip INTEGER NOT NULL DEFAULT 0, port_range_min INTEGER NOT NULL DEFAULT 0, port_range_max INTEGER NOT NULL DEFAULT 0, system_rx_cycle INTEGER NOT NULL DEFAULT 0, system_tx_cycle INTEGER NOT NULL DEFAULT 0, system_last_seen_rx INTEGER NOT NULL DEFAULT 0, system_last_seen_tx INTEGER NOT NULL DEFAULT 0, system_boot_time_unix INTEGER NOT NULL DEFAULT 0, system_traffic_updated_at TIMESTAMP, traffic_nics TEXT NOT NULL DEFAULT '', system_nic_baselines TEXT NOT NULL DEFAULT '', ddns_enabled INTEGER NOT NULL DEFAULT 0, ddns_provider_id INTEGER NOT NULL DEFAULT 0, ddns_last_synced_at TIMESTAMP, ddns_last_error TEXT NOT NULL DEFAULT '', ddns_pending INTEGER NOT NULL DEFAULT 0, last_traffic_reset_at TIMESTAMP, region TEXT NOT NULL DEFAULT '', region_country TEXT NOT NULL DEFAULT '', region_name TEXT NOT NULL DEFAULT '', region_city TEXT NOT NULL DEFAULT '', renewal_price NUMERIC NOT NULL DEFAULT 0, renewal_cycle TEXT NOT NULL DEFAULT 'month', renewal_currency TEXT NOT NULL DEFAULT 'CNY', provider_name TEXT NOT NULL DEFAULT '', provider_url TEXT NOT NULL DEFAULT '', provider_logo_url TEXT NOT NULL DEFAULT '', provider_manual INTEGER NOT NULL DEFAULT 0, telecom_paid_peer INTEGER NOT NULL DEFAULT 0, provider_updated_at TIMESTAMP, expires_at TIMESTAMP, auto_renew INTEGER NOT NULL DEFAULT 0, fed_owner_traffic_limit INTEGER NOT NULL DEFAULT 0, fed_owner_traffic_reset_day INTEGER NOT NULL DEFAULT 0, fed_owner_reset_interval_months INTEGER NOT NULL DEFAULT 1, fed_owner_reset_anchor TIMESTAMP, fed_owner_expires_at TIMESTAMP);

-- [67/148] renewal_requests (source: both)
CREATE TABLE IF NOT EXISTS renewal_requests (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    request_token TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL,
    telegram_id INTEGER NOT NULL DEFAULT 0,
    package_id INTEGER NOT NULL,
    package_name TEXT NOT NULL DEFAULT '',
    previous_end_date TIMESTAMP,
    renew_days INTEGER NOT NULL,
    passphrase TEXT NOT NULL,
    source TEXT NOT NULL DEFAULT 'web',
    status TEXT NOT NULL DEFAULT 'pending',
    reviewed_by INTEGER NOT NULL DEFAULT 0,
    reviewed_at TIMESTAMP,
    new_end_date TIMESTAMP,
    error_message TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [68/148] reverse_tunnel_hubs (source: both)
CREATE TABLE IF NOT EXISTS reverse_tunnel_hubs (server_id INTEGER PRIMARY KEY, private_key TEXT NOT NULL, public_key TEXT NOT NULL, listen_port INTEGER NOT NULL, created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, addr TEXT NOT NULL DEFAULT '');

-- [69/148] reverse_tunnel_links (source: both)
CREATE TABLE IF NOT EXISTS reverse_tunnel_links (id INTEGER PRIMARY KEY AUTOINCREMENT, hub_server_id INTEGER NOT NULL, peer_server_id INTEGER NOT NULL, private_key TEXT NOT NULL, public_key TEXT NOT NULL, created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, addr TEXT NOT NULL DEFAULT '', UNIQUE(hub_server_id, peer_server_id));

-- [70/148] rule_providers (source: both)
CREATE TABLE IF NOT EXISTS rule_providers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL DEFAULT '',
    source TEXT NOT NULL DEFAULT 'manual',
    remote_url TEXT NOT NULL DEFAULT '',
    refresh_minutes INTEGER NOT NULL DEFAULT 1440,
    content TEXT NOT NULL DEFAULT '',
    last_fetch_at TIMESTAMP,
    last_fetch_error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [71/148] rule_template_owners (source: both)
CREATE TABLE IF NOT EXISTS rule_template_owners (filename TEXT PRIMARY KEY, created_by TEXT NOT NULL DEFAULT '');

-- [72/148] rule_template_sources (source: both)
CREATE TABLE IF NOT EXISTS rule_template_sources (filename TEXT PRIMARY KEY, source_url TEXT NOT NULL DEFAULT '');

-- [73/148] rule_versions (source: both)
CREATE TABLE IF NOT EXISTS rule_versions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL,
    version INTEGER NOT NULL,
    content TEXT NOT NULL,
    created_by TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(filename, version)
);

-- [74/148] security_events (source: dynamic)
CREATE TABLE IF NOT EXISTS security_events (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ip       TEXT NOT NULL,
    kind     TEXT NOT NULL,
    path     TEXT NOT NULL DEFAULT '',
    username TEXT NOT NULL DEFAULT '',
    detail   TEXT NOT NULL DEFAULT '',
    actor    TEXT NOT NULL DEFAULT ''
);

-- [75/148] server_daily_guard (source: both)
CREATE TABLE IF NOT EXISTS server_daily_guard (
    server_id INTEGER PRIMARY KEY,
    enabled INTEGER NOT NULL DEFAULT 0,
    limit_percent REAL NOT NULL DEFAULT 4,
    limit_bytes INTEGER NOT NULL DEFAULT 0,
    trigger_percent INTEGER NOT NULL DEFAULT 90,
    resume_percent INTEGER NOT NULL DEFAULT 70,
    state TEXT NOT NULL DEFAULT '',
    state_at INTEGER NOT NULL DEFAULT 0,
    rolling_bytes INTEGER NOT NULL DEFAULT 0,
    limit_resolved INTEGER NOT NULL DEFAULT 0,
    checked_at INTEGER NOT NULL DEFAULT 0,
    base_source TEXT NOT NULL DEFAULT '',
    base_up INTEGER NOT NULL DEFAULT 0,
    base_down INTEGER NOT NULL DEFAULT 0,
    base_at INTEGER NOT NULL DEFAULT 0
, action TEXT NOT NULL DEFAULT 'forward', resume_eta INTEGER NOT NULL DEFAULT 0);

-- [76/148] server_group_members (source: both)
CREATE TABLE IF NOT EXISTS server_group_members (
    server_id INTEGER PRIMARY KEY,
    group_id INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [77/148] server_groups (source: both)
CREATE TABLE IF NOT EXISTS server_groups (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, sort_order INTEGER NOT NULL DEFAULT 0);

-- [78/148] server_return_routes (source: dynamic)
CREATE TABLE IF NOT EXISTS server_return_routes (
    server_id  INTEGER NOT NULL,
    carrier    TEXT NOT NULL,
    region     TEXT NOT NULL DEFAULT '',
    route_type TEXT NOT NULL DEFAULT 'Unknown',
    entry_ip   TEXT NOT NULL DEFAULT '',
    entry_asn  TEXT NOT NULL DEFAULT '',
    reason     TEXT NOT NULL DEFAULT '',
    tested_at  TIMESTAMP NOT NULL,
    PRIMARY KEY (server_id, carrier)
);

-- [79/148] server_system_traffic_snapshots (source: both)
CREATE TABLE IF NOT EXISTS server_system_traffic_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    date TEXT NOT NULL,
    rx_cycle INTEGER NOT NULL DEFAULT 0,
    tx_cycle INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(server_id, date)
);

-- [80/148] server_traffic_samples (source: both)
CREATE TABLE IF NOT EXISTS server_traffic_samples (
    server_id INTEGER NOT NULL,
    bucket INTEGER NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (server_id, bucket)
);

-- [81/148] server_unlocks (source: dynamic)
CREATE TABLE IF NOT EXISTS server_unlocks (
    server_id  INTEGER NOT NULL,
    service    TEXT NOT NULL,
    status     TEXT NOT NULL DEFAULT 'failed',
    region     TEXT NOT NULL DEFAULT '',
    detail     TEXT NOT NULL DEFAULT '',
    tested_at  TIMESTAMP NOT NULL,
    PRIMARY KEY (server_id, service)
);

-- [82/148] sessions (source: both)
CREATE TABLE IF NOT EXISTS sessions (
    token TEXT PRIMARY KEY,
    username TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [83/148] share_limits (source: static)
CREATE TABLE IF NOT EXISTS share_limits (
			share_id            INTEGER PRIMARY KEY,
			traffic_quota_bytes BIGINT NOT NULL DEFAULT 0,
			traffic_reset_day   INTEGER NOT NULL DEFAULT 0,
			quota_start_at      TIMESTAMP,
			bandwidth_up_mbps   BIGINT NOT NULL DEFAULT 0,
			bandwidth_down_mbps BIGINT NOT NULL DEFAULT 0,
			user_conn_limit     INTEGER NOT NULL DEFAULT 0,
			user_ip_limit       INTEGER NOT NULL DEFAULT 0,
			user_ip_action      TEXT NOT NULL DEFAULT '',
			port_ranges         TEXT NOT NULL DEFAULT '',
			max_inbounds        INTEGER NOT NULL DEFAULT 0,
			allowed_protocols   TEXT NOT NULL DEFAULT '[]',
			deny_forward        INTEGER NOT NULL DEFAULT 0,
			deny_tunnel         INTEGER NOT NULL DEFAULT 0,
			blocked             INTEGER NOT NULL DEFAULT 0,
			blocked_at          TIMESTAMP,
			updated_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

-- [84/148] share_package_assignments (source: static)
CREATE TABLE IF NOT EXISTS share_package_assignments (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			package_id   INTEGER NOT NULL,
			label        TEXT NOT NULL DEFAULT '',
			token_hash   TEXT NOT NULL UNIQUE,
			expires_at   TIMESTAMP,
			anchor_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			reset_offset BIGINT NOT NULL DEFAULT 0,
			blocked      INTEGER NOT NULL DEFAULT 0,
			block_reason TEXT NOT NULL DEFAULT '',
			created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			revoked_at   TIMESTAMP
		);

-- [85/148] share_packages (source: static)
CREATE TABLE IF NOT EXISTS share_packages (
			id                INTEGER PRIMARY KEY AUTOINCREMENT,
			name              TEXT NOT NULL,
			description       TEXT NOT NULL DEFAULT '',
			servers           TEXT NOT NULL DEFAULT '[]',
			quota_bytes       BIGINT NOT NULL DEFAULT 0,
			reset_mode        TEXT NOT NULL DEFAULT 'monthly',
			reset_day         INTEGER NOT NULL DEFAULT 1,
			cycle_days        INTEGER NOT NULL DEFAULT 30,
			direction         TEXT NOT NULL DEFAULT 'both',
			default_days      INTEGER NOT NULL DEFAULT 30,
			grace_days        INTEGER NOT NULL DEFAULT 7,
			allow_manage_xray INTEGER NOT NULL DEFAULT 0,
			hide_multiplier   INTEGER NOT NULL DEFAULT 0,
			limits            TEXT NOT NULL DEFAULT '{}',
			created_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

-- [86/148] share_traffic_daily (source: static)
CREATE TABLE IF NOT EXISTS share_traffic_daily (
			share_id  INTEGER NOT NULL,
			server_id INTEGER NOT NULL,
			date      TEXT NOT NULL,
			src       TEXT NOT NULL,
			uplink    BIGINT NOT NULL DEFAULT 0,
			downlink  BIGINT NOT NULL DEFAULT 0,
			PRIMARY KEY(share_id, server_id, date, src)
		);

-- [87/148] shared_server_inbounds (source: static)
CREATE TABLE IF NOT EXISTS shared_server_inbounds (
		share_id    INTEGER NOT NULL,
		server_id   INTEGER NOT NULL,
		inbound_tag TEXT NOT NULL,
		created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(share_id, inbound_tag)
	);

-- [88/148] shared_server_objects (source: static)
CREATE TABLE IF NOT EXISTS shared_server_objects (
			share_id   INTEGER NOT NULL,
			server_id  INTEGER NOT NULL,
			kind       TEXT NOT NULL,
			obj_key    TEXT NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(share_id, kind, obj_key)
		);

-- [89/148] shared_servers (source: both)
CREATE TABLE IF NOT EXISTS shared_servers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		server_id INTEGER NOT NULL,
		token_hash TEXT NOT NULL UNIQUE,
		label TEXT NOT NULL DEFAULT '',
		allow_manage_xray INTEGER NOT NULL DEFAULT 0,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		revoked_at TIMESTAMP
	, assignment_id INTEGER NOT NULL DEFAULT 0, pkg_quota_blocked INTEGER NOT NULL DEFAULT 0);

-- [90/148] speed_test_results (source: both)
CREATE TABLE IF NOT EXISTS speed_test_results (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    node_id INTEGER NOT NULL,
    node_name TEXT NOT NULL DEFAULT '',
    source TEXT NOT NULL DEFAULT 'master_local',
    down_mbps REAL NOT NULL DEFAULT 0,
    latency_ms INTEGER NOT NULL DEFAULT -1,
    test_bytes INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'ok',
    error TEXT NOT NULL DEFAULT '',
    tested_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, egress_ip TEXT NOT NULL DEFAULT '');

-- [91/148] speed_testers (source: both)
CREATE TABLE IF NOT EXISTS speed_testers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL DEFAULT '',
    token_hash TEXT NOT NULL UNIQUE,
    created_by TEXT NOT NULL DEFAULT '',
    last_seen TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, caps TEXT NOT NULL DEFAULT '', prev_token_hash TEXT NOT NULL DEFAULT '', prev_token_expires_at TIMESTAMP, version TEXT NOT NULL DEFAULT '');

-- [92/148] subscribe_files (source: both)
CREATE TABLE IF NOT EXISTS subscribe_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    url TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('create','import','upload','package')),
    filename TEXT NOT NULL,
    expire_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, file_short_code TEXT NOT NULL DEFAULT '', custom_short_code TEXT NOT NULL DEFAULT '', auto_sync_custom_rules INTEGER NOT NULL DEFAULT 0, template_filename TEXT NOT NULL DEFAULT '', selected_custom_rule_ids TEXT NOT NULL DEFAULT '[]', selected_override_script_ids TEXT NOT NULL DEFAULT '[]', selected_tags TEXT NOT NULL DEFAULT '[]', selected_node_ids TEXT NOT NULL DEFAULT '[]', stats_server_ids TEXT NOT NULL DEFAULT '', traffic_limit REAL, sort_order INTEGER NOT NULL DEFAULT 0, aggregate INTEGER NOT NULL DEFAULT 0, raw_output INTEGER NOT NULL DEFAULT 0, created_by TEXT NOT NULL DEFAULT '',
    UNIQUE(name)
);

-- [93/148] subscription_links (source: both)
CREATE TABLE IF NOT EXISTS subscription_links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    type TEXT NOT NULL DEFAULT '',
    description TEXT,
    rule_filename TEXT NOT NULL,
    buttons TEXT NOT NULL DEFAULT '[]',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, short_url TEXT NOT NULL DEFAULT '',
    UNIQUE(name)
);

-- [94/148] system_config (source: both)
CREATE TABLE IF NOT EXISTS system_config (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    proxy_groups_source_url TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, client_compatibility_mode INTEGER NOT NULL DEFAULT 0, enable_short_link INTEGER NOT NULL DEFAULT 1, enable_sub_info_nodes INTEGER NOT NULL DEFAULT 0, sub_info_v2ray_only INTEGER NOT NULL DEFAULT 0, sub_info_expire_prefix TEXT NOT NULL DEFAULT '📅过期时间', sub_info_traffic_prefix TEXT NOT NULL DEFAULT '⌛剩余流量', speed_collect_interval INTEGER NOT NULL DEFAULT 3, traffic_collect_interval INTEGER NOT NULL DEFAULT 60, traffic_check_interval INTEGER NOT NULL DEFAULT 120, heartbeat_interval INTEGER NOT NULL DEFAULT 30, agent_log_enabled INTEGER NOT NULL DEFAULT 0, notify_enabled INTEGER NOT NULL DEFAULT 0, telegram_bot_token TEXT NOT NULL DEFAULT '', telegram_chat_id TEXT NOT NULL DEFAULT '', notify_login INTEGER NOT NULL DEFAULT 0, notify_subscribe_fetch INTEGER NOT NULL DEFAULT 0, notify_daily_traffic INTEGER NOT NULL DEFAULT 0, notify_server_offline INTEGER NOT NULL DEFAULT 0, notify_server_online INTEGER NOT NULL DEFAULT 0, notify_traffic_threshold INTEGER NOT NULL DEFAULT 0, notify_daily_traffic_time TEXT NOT NULL DEFAULT '08:00', notify_traffic_threshold_percent INTEGER NOT NULL DEFAULT 80, notify_traffic_threshold_80 INTEGER NOT NULL DEFAULT 0, notify_over_limit INTEGER NOT NULL DEFAULT 0, notify_package_expiring INTEGER NOT NULL DEFAULT 0, notify_package_expiring_days INTEGER NOT NULL DEFAULT 3, notify_package_expired INTEGER NOT NULL DEFAULT 0, notify_user_registered INTEGER NOT NULL DEFAULT 0, notify_telegram_bound INTEGER NOT NULL DEFAULT 0, notify_cert_result INTEGER NOT NULL DEFAULT 0, notify_agent_long_offline INTEGER NOT NULL DEFAULT 0, notify_agent_long_offline_minutes INTEGER NOT NULL DEFAULT 30, notify_device_limit_exceeded INTEGER NOT NULL DEFAULT 0, notify_server_renewal INTEGER NOT NULL DEFAULT 0, notify_node_probe_offline INTEGER NOT NULL DEFAULT 0, notify_node_probe_online INTEGER NOT NULL DEFAULT 0, notify_ip_ban INTEGER NOT NULL DEFAULT 0, notify_auto_limit INTEGER NOT NULL DEFAULT 1, enable_override_scripts INTEGER NOT NULL DEFAULT 0, subscription_output_format TEXT NOT NULL DEFAULT 'yaml', silent_mode INTEGER NOT NULL DEFAULT 0, silent_mode_timeout INTEGER NOT NULL DEFAULT 15, enable_miaomiaowu_features INTEGER NOT NULL DEFAULT 1, default_template_filename TEXT NOT NULL DEFAULT '', default_qx_template_filename TEXT NOT NULL DEFAULT '', default_singbox_template_filename TEXT NOT NULL DEFAULT '', default_loon_template_filename TEXT NOT NULL DEFAULT '', default_surge_template_filename TEXT NOT NULL DEFAULT '', node_name_multiplier_prefix_enabled INTEGER NOT NULL DEFAULT 0, node_name_multiplier_left TEXT NOT NULL DEFAULT '「', node_name_multiplier_right TEXT NOT NULL DEFAULT '」');

-- [95/148] system_settings (source: both)
CREATE TABLE IF NOT EXISTS system_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [96/148] task_runs (source: dynamic)
CREATE TABLE IF NOT EXISTS task_runs (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    task_name   TEXT NOT NULL,
    started_at  TIMESTAMP NOT NULL,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    status      TEXT NOT NULL,
    detail      TEXT NOT NULL DEFAULT ''
);

-- [97/148] templates (source: both)
CREATE TABLE IF NOT EXISTS templates (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'clash' CHECK (category IN ('clash','surge')),
    template_url TEXT NOT NULL DEFAULT '',
    rule_source TEXT NOT NULL DEFAULT '',
    use_proxy INTEGER NOT NULL DEFAULT 0,
    enable_include_all INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, created_by TEXT NOT NULL DEFAULT '',
    UNIQUE(name)
);

-- [98/148] tg_audit (source: both)
CREATE TABLE IF NOT EXISTS tg_audit (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    tg_id     INTEGER,
    username  TEXT NOT NULL DEFAULT '',
    action    TEXT NOT NULL,
    detail    TEXT NOT NULL DEFAULT '',
    at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [99/148] tg_user_expiry_reminders (source: both)
CREATE TABLE IF NOT EXISTS tg_user_expiry_reminders (
    username TEXT NOT NULL,
    assignment_id INTEGER NOT NULL,
    end_date TEXT NOT NULL,
    stage TEXT NOT NULL,
    sent_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY(username, assignment_id, end_date, stage)
);

-- [100/148] traffic_audit_hourly (source: dynamic)
CREATE TABLE IF NOT EXISTS traffic_audit_hourly (
    server_id INTEGER NOT NULL,
    hour INTEGER NOT NULL,
    username TEXT NOT NULL,
    inbound_tag TEXT NOT NULL,
    outbound_tag TEXT NOT NULL,
    host TEXT NOT NULL,
    is_ip INTEGER NOT NULL DEFAULT 0,
    category TEXT NOT NULL DEFAULT '',
    node_id INTEGER NOT NULL DEFAULT 0,
    day TEXT NOT NULL,
    hod INTEGER NOT NULL,
    visits INTEGER NOT NULL DEFAULT 0,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (server_id, hour, username, inbound_tag, outbound_tag, host)
);

-- [101/148] traffic_daily_incomplete_dates (source: both)
CREATE TABLE IF NOT EXISTS traffic_daily_incomplete_dates(date TEXT PRIMARY KEY,reason TEXT NOT NULL,created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);

-- [102/148] traffic_daily_meta (source: both)
CREATE TABLE IF NOT EXISTS traffic_daily_meta (key TEXT PRIMARY KEY,value TEXT NOT NULL,updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);

-- [103/148] traffic_daily_users_archived (source: dynamic)
CREATE TABLE IF NOT EXISTS traffic_daily_users_archived (
    username TEXT NOT NULL,
    date TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (username, date)
);

-- [104/148] traffic_records (source: both)
CREATE TABLE IF NOT EXISTS traffic_records (
    date TEXT PRIMARY KEY,
    total_limit INTEGER NOT NULL,
    total_used INTEGER NOT NULL,
    total_remaining INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [105/148] traffic_threshold_notified (source: both)
CREATE TABLE IF NOT EXISTS traffic_threshold_notified (
    server_id INTEGER PRIMARY KEY,
    notified_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [106/148] user_api_tokens (source: both)
CREATE TABLE IF NOT EXISTS user_api_tokens (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    username     TEXT NOT NULL,
    name         TEXT NOT NULL DEFAULT '',
    token_hash   TEXT NOT NULL UNIQUE,
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMP
);

-- [107/148] user_conn_ip_history (source: both)
CREATE TABLE IF NOT EXISTS user_conn_ip_history (
    username TEXT NOT NULL,
    server_id INTEGER NOT NULL,
    node_id INTEGER NOT NULL,
    ip TEXT NOT NULL,
    first_seen TIMESTAMP NOT NULL,
    last_seen TIMESTAMP NOT NULL,
    hits INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (username, server_id, node_id, ip)
);

-- [108/148] user_email_traffic_snapshots (source: both)
CREATE TABLE IF NOT EXISTS user_email_traffic_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    email TEXT NOT NULL,
    date TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(server_id, email, date)
);

-- [109/148] user_inbound_configs (source: both)
CREATE TABLE IF NOT EXISTS user_inbound_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    server_id INTEGER NOT NULL,
    inbound_tag TEXT NOT NULL,
    protocol TEXT NOT NULL,
    credential_json TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [110/148] user_merged_subscriptions (source: both)
CREATE TABLE IF NOT EXISTS user_merged_subscriptions (
    username   TEXT PRIMARY KEY,
    short_code TEXT NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [111/148] user_package_overlays (source: both)
CREATE TABLE IF NOT EXISTS user_package_overlays (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    assignment_id INTEGER NOT NULL,
    node_ids TEXT NOT NULL DEFAULT '[]',
    custom_rule_ids TEXT NOT NULL DEFAULT '[]',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(username, assignment_id)
);

-- [112/148] user_routed_outbound_actions (source: both)
CREATE TABLE IF NOT EXISTS user_routed_outbound_actions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    action TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [113/148] user_speed_peaks (source: both)
CREATE TABLE IF NOT EXISTS user_speed_peaks (
    username TEXT NOT NULL,
    server_id INTEGER NOT NULL,
    node_id INTEGER NOT NULL,
    bucket TEXT NOT NULL,
    peak_up INTEGER NOT NULL DEFAULT 0,
    peak_down INTEGER NOT NULL DEFAULT 0,
    peak_at TIMESTAMP NOT NULL,
    PRIMARY KEY (username, server_id, node_id, bucket)
);

-- [114/148] user_tokens (source: both)
CREATE TABLE IF NOT EXISTS user_tokens (
    username TEXT PRIMARY KEY,
    token TEXT NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, user_short_code TEXT NOT NULL DEFAULT '', custom_user_short_code TEXT NOT NULL DEFAULT '');

-- [115/148] user_traffic_cycle_carry (source: both)
CREATE TABLE IF NOT EXISTS user_traffic_cycle_carry (
    username TEXT PRIMARY KEY,
    weighted_uplink REAL NOT NULL DEFAULT 0,
    weighted_downlink REAL NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- [116/148] user_traffic_records (source: both)
CREATE TABLE IF NOT EXISTS user_traffic_records (
    username TEXT NOT NULL,
    date TEXT NOT NULL,
    total_limit INTEGER NOT NULL,
    total_used INTEGER NOT NULL,
    total_remaining INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (username, date)
);

-- [117/148] user_traffic_snapshots (source: both)
CREATE TABLE IF NOT EXISTS user_traffic_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    username TEXT NOT NULL,
    date TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(server_id, username, date)
);

-- [118/148] webauthn_credentials (source: both)
CREATE TABLE IF NOT EXISTS webauthn_credentials (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    credential_id TEXT NOT NULL UNIQUE,
    credential TEXT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    aaguid TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMP
);

-- [119/148] wg_devices (source: both)
CREATE TABLE IF NOT EXISTS wg_devices (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    inbound_tag TEXT NOT NULL,
    ipv4_cidr TEXT NOT NULL,
    ipv6_cidr TEXT NOT NULL,
    first_index INTEGER NOT NULL,
    last_index INTEGER NOT NULL,
    server_private_key TEXT NOT NULL,
    server_public_key TEXT NOT NULL,
    probe_private_key TEXT NOT NULL DEFAULT '',
    probe_public_key TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(server_id, inbound_tag),
    UNIQUE(server_id, ipv4_cidr)
);

-- [120/148] wg_leases (source: both)
CREATE TABLE IF NOT EXISTS wg_leases (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    device_id INTEGER NOT NULL,
    host_index INTEGER NOT NULL,
    username TEXT NOT NULL,
    assignment_id INTEGER NOT NULL DEFAULT 0,
    email TEXT NOT NULL,
    private_key TEXT NOT NULL,
    public_key TEXT NOT NULL,
    ipv4 TEXT NOT NULL,
    ipv6 TEXT NOT NULL,
    released_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(device_id, host_index),
    UNIQUE(device_id, email)
);

-- [121/148] xray_servers (source: both)
CREATE TABLE IF NOT EXISTS xray_servers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    host TEXT NOT NULL,
    port INTEGER NOT NULL,
    description TEXT,
    is_local INTEGER NOT NULL DEFAULT 0,
    is_primary INTEGER NOT NULL DEFAULT 0,
    process_id INTEGER NOT NULL DEFAULT 0,
    config_path TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, traffic_limit INTEGER NOT NULL DEFAULT 0, traffic_reset_day INTEGER NOT NULL DEFAULT 0, traffic_used_offset INTEGER NOT NULL DEFAULT 0,
    UNIQUE(host, port)
);

-- [122/148] users (source: both)
CREATE TABLE IF NOT EXISTS users (
    username TEXT PRIMARY KEY,
    password_hash TEXT NOT NULL,
    email TEXT,
    nickname TEXT,
    avatar_url TEXT,
    role TEXT NOT NULL DEFAULT 'user',
    is_active INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
, remark TEXT, is_over_limit INTEGER NOT NULL DEFAULT 0, over_limit_enforced INTEGER NOT NULL DEFAULT 0, disabled_access_enforced INTEGER NOT NULL DEFAULT 0, traffic_warned_80 INTEGER NOT NULL DEFAULT 0, totp_secret TEXT NOT NULL DEFAULT '', sort_order INTEGER NOT NULL DEFAULT 0, totp_enabled INTEGER NOT NULL DEFAULT 0, recovery_codes TEXT NOT NULL DEFAULT '[]', telegram_id INTEGER, last_package_id INTEGER, last_package_end_date TIMESTAMP, telegram_username TEXT NOT NULL DEFAULT '', telegram_bound_at TIMESTAMP, tg_notify_enabled INTEGER NOT NULL DEFAULT 0, last_reset_at TIMESTAMP, subscription_fetch TEXT NOT NULL DEFAULT 'on', subscription_fetch_until INTEGER NOT NULL DEFAULT 0, subscription_fetch_revert TEXT NOT NULL DEFAULT '', package_id INTEGER REFERENCES packages(id) ON DELETE SET NULL, package_start_date TIMESTAMP, package_end_date TIMESTAMP, is_reset INTEGER NOT NULL DEFAULT 0, reset_day INTEGER NOT NULL DEFAULT 1, speed_limit_override REAL, device_limit_override INTEGER, traffic_limit_override INTEGER, ip_limit_override INTEGER, ip_over_limit_action_override TEXT, node_speed_limit_overrides TEXT DEFAULT '{}', node_device_limit_overrides TEXT DEFAULT '{}', tg_expiry_remind_off INTEGER NOT NULL DEFAULT 0);

-- [123/148] batch_inbounds (source: both)
CREATE TABLE IF NOT EXISTS batch_inbounds (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    batch_id TEXT NOT NULL,
    tag TEXT NOT NULL,
    server_id INTEGER NOT NULL,
    protocol TEXT NOT NULL,
    port INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [124/148] batch_outbounds (source: both)
CREATE TABLE IF NOT EXISTS batch_outbounds (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    batch_id TEXT NOT NULL,
    tag TEXT NOT NULL,
    server_id INTEGER NOT NULL,
    protocol TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [125/148] node_traffic (source: both)
CREATE TABLE IF NOT EXISTS node_traffic (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    tag TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('inbound', 'outbound')),
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    total_uplink INTEGER NOT NULL DEFAULT 0,
    total_downlink INTEGER NOT NULL DEFAULT 0,
    last_uplink INTEGER NOT NULL DEFAULT 0,
    last_downlink INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(server_id, tag, type),
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [126/148] server_xray_config_snapshots (source: both)
CREATE TABLE IF NOT EXISTS server_xray_config_snapshots (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id   INTEGER NOT NULL,
    config_json TEXT    NOT NULL,
    config_hash TEXT    NOT NULL,
    source      TEXT    NOT NULL,
    status      TEXT    NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [127/148] traffic_daily_nodes (source: dynamic)
CREATE TABLE IF NOT EXISTS traffic_daily_nodes (
    server_id INTEGER NOT NULL,
    tag TEXT NOT NULL,
    type TEXT NOT NULL,
    date TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (server_id, tag, type, date),
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [128/148] traffic_daily_system_servers (source: dynamic)
CREATE TABLE IF NOT EXISTS traffic_daily_system_servers (
    server_id INTEGER NOT NULL,
    date TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (server_id, date),
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [129/148] traffic_daily_test_servers (source: both)
CREATE TABLE IF NOT EXISTS traffic_daily_test_servers (
    server_id INTEGER NOT NULL,
    date TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT '',
    rx BIGINT NOT NULL DEFAULT 0,
    tx BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (server_id, date, kind),
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [130/148] traffic_daily_user_emails (source: dynamic)
CREATE TABLE IF NOT EXISTS traffic_daily_user_emails (
    server_id INTEGER NOT NULL,
    email TEXT NOT NULL,
    attributed_username TEXT NOT NULL DEFAULT '',
    date TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    weighted_uplink REAL NOT NULL DEFAULT 0,
    weighted_downlink REAL NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (server_id, email, attributed_username, date),
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [131/148] traffic_daily_user_nodes (source: dynamic)
CREATE TABLE IF NOT EXISTS traffic_daily_user_nodes (
    server_id INTEGER NOT NULL,
    node_id INTEGER NOT NULL,
    username TEXT NOT NULL,
    date TEXT NOT NULL,
    uplink REAL NOT NULL DEFAULT 0,
    downlink REAL NOT NULL DEFAULT 0,
    weighted_uplink REAL NOT NULL DEFAULT 0,
    weighted_downlink REAL NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, node_name TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (server_id, node_id, username, date),
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [132/148] traffic_daily_users (source: dynamic)
CREATE TABLE IF NOT EXISTS traffic_daily_users (
    server_id INTEGER NOT NULL,
    username TEXT NOT NULL,
    date TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (server_id, username, date),
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [133/148] traffic_snapshots (source: both)
CREATE TABLE IF NOT EXISTS traffic_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    date TEXT NOT NULL,
    inbound_uplink INTEGER NOT NULL DEFAULT 0,
    inbound_downlink INTEGER NOT NULL DEFAULT 0,
    outbound_uplink INTEGER NOT NULL DEFAULT 0,
    outbound_downlink INTEGER NOT NULL DEFAULT 0,
    user_uplink INTEGER NOT NULL DEFAULT 0,
    user_downlink INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(server_id, date),
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [134/148] user_email_traffic (source: both)
CREATE TABLE IF NOT EXISTS user_email_traffic (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    email TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    total_uplink INTEGER NOT NULL DEFAULT 0,
    total_downlink INTEGER NOT NULL DEFAULT 0,
    last_uplink INTEGER NOT NULL DEFAULT 0,
    last_downlink INTEGER NOT NULL DEFAULT 0,
    cycle_base_uplink INTEGER NOT NULL DEFAULT 0,
    cycle_base_downlink INTEGER NOT NULL DEFAULT 0,
    weighted_uplink REAL NOT NULL DEFAULT 0,
    weighted_downlink REAL NOT NULL DEFAULT 0,
    cycle_base_weighted_uplink REAL NOT NULL DEFAULT 0,
    cycle_base_weighted_downlink REAL NOT NULL DEFAULT 0,
    attributed_username TEXT NOT NULL DEFAULT '',
    cycle_start TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(server_id, email),
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [135/148] user_traffic (source: both)
CREATE TABLE IF NOT EXISTS user_traffic (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    server_id INTEGER NOT NULL,
    username TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    total_uplink INTEGER NOT NULL DEFAULT 0,
    total_downlink INTEGER NOT NULL DEFAULT 0,
    last_uplink INTEGER NOT NULL DEFAULT 0,
    last_downlink INTEGER NOT NULL DEFAULT 0,
    cycle_start TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(server_id, username),
    FOREIGN KEY (server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [136/148] custom_rule_applications (source: both)
CREATE TABLE IF NOT EXISTS custom_rule_applications (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    subscribe_file_id INTEGER NOT NULL,
    custom_rule_id INTEGER NOT NULL,
    rule_type TEXT NOT NULL,
    rule_mode TEXT NOT NULL,
    applied_content TEXT NOT NULL,
    content_hash TEXT NOT NULL,
    applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (subscribe_file_id) REFERENCES subscribe_files(id) ON DELETE CASCADE,
    FOREIGN KEY (custom_rule_id) REFERENCES custom_rules(id) ON DELETE CASCADE,
    UNIQUE(subscribe_file_id, custom_rule_id, rule_type)
);

-- [137/148] external_subscriptions (source: both)
CREATE TABLE IF NOT EXISTS external_subscriptions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    node_count INTEGER NOT NULL DEFAULT 0,
    last_sync_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, upload INTEGER NOT NULL DEFAULT 0, download INTEGER NOT NULL DEFAULT 0, total INTEGER NOT NULL DEFAULT 0, expire TIMESTAMP, user_agent TEXT NOT NULL DEFAULT 'clash-meta/2.4.0', traffic_mode TEXT NOT NULL DEFAULT 'both',
    FOREIGN KEY(username) REFERENCES users(username) ON DELETE CASCADE,
    UNIQUE(username, url)
);

-- [138/148] routing_rule_presets (source: both)
CREATE TABLE IF NOT EXISTS routing_rule_presets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    name TEXT NOT NULL,
    rule_json TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(username) REFERENCES users(username) ON DELETE CASCADE,
    UNIQUE(username, rule_json)
);

-- [139/148] user_outbounds (source: both)
CREATE TABLE IF NOT EXISTS user_outbounds (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    server_id INTEGER NOT NULL,
    inbound_tag TEXT NOT NULL,
    outbound_tag TEXT NOT NULL,
    outbound_json TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(username) REFERENCES users(username) ON DELETE CASCADE
);

-- [140/148] user_package_assignments (source: dynamic)
CREATE TABLE IF NOT EXISTS user_package_assignments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    package_id INTEGER NOT NULL,
    package_start_date TIMESTAMP,
    package_end_date TIMESTAMP,
    is_reset INTEGER NOT NULL DEFAULT 0,
    reset_day INTEGER NOT NULL DEFAULT 1,
    last_reset_at TIMESTAMP,
    traffic_limit_override INTEGER,
    status TEXT NOT NULL DEFAULT 'active',
    is_primary INTEGER NOT NULL DEFAULT 0,
    short_code TEXT NOT NULL UNIQUE,
    traffic_warned_80 INTEGER NOT NULL DEFAULT 0,
    over_limit_enforced INTEGER NOT NULL DEFAULT 0,
    legacy_source INTEGER,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, degraded_from_package_id INTEGER NOT NULL DEFAULT 0, degraded_from_end_date TIMESTAMP, degraded_at TIMESTAMP, speed_limit_override REAL, device_limit_override INTEGER, ip_limit_override INTEGER, ip_over_limit_action_override TEXT, node_speed_limit_overrides TEXT NOT NULL DEFAULT '{}', node_device_limit_overrides TEXT NOT NULL DEFAULT '{}', cycle_started_at TIMESTAMP,
    FOREIGN KEY(username) REFERENCES users(username) ON DELETE CASCADE,
    FOREIGN KEY(package_id) REFERENCES packages(id) ON DELETE CASCADE
);

-- [141/148] user_settings (source: both)
CREATE TABLE IF NOT EXISTS user_settings (
    username TEXT PRIMARY KEY,
    force_sync_external INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, match_rule TEXT NOT NULL DEFAULT 'node_name', cache_expire_minutes INTEGER NOT NULL DEFAULT 0, sync_traffic INTEGER NOT NULL DEFAULT 0, sync_scope TEXT NOT NULL DEFAULT 'saved_only', keep_node_name INTEGER NOT NULL DEFAULT 1, custom_rules_enabled INTEGER NOT NULL DEFAULT 0, enable_short_link INTEGER NOT NULL DEFAULT 0, use_new_template_system INTEGER NOT NULL DEFAULT 1, enable_proxy_provider INTEGER NOT NULL DEFAULT 0, node_name_filter TEXT NOT NULL DEFAULT '剩余|流量|到期|订阅|时间|重置', node_order TEXT NOT NULL DEFAULT '[]', default_template_filename TEXT NOT NULL DEFAULT '', onboarding_state TEXT NOT NULL DEFAULT '', append_sub_info INTEGER NOT NULL DEFAULT 0, debug_enabled INTEGER NOT NULL DEFAULT 0, debug_log_path TEXT NOT NULL DEFAULT '', debug_started_at TIMESTAMP,
    FOREIGN KEY(username) REFERENCES users(username) ON DELETE CASCADE
);

-- [142/148] user_subaccounts (source: both)
CREATE TABLE IF NOT EXISTS user_subaccounts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    routed_node_id INTEGER NOT NULL,
    email TEXT NOT NULL,
    credential_json TEXT NOT NULL,
    is_active INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(routed_node_id, username),
    UNIQUE(routed_node_id, email),
    FOREIGN KEY(username) REFERENCES users(username) ON DELETE CASCADE
);

-- [143/148] user_subscriptions (source: both)
CREATE TABLE IF NOT EXISTS user_subscriptions (
    username TEXT NOT NULL,
    subscription_id INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (username, subscription_id),
    FOREIGN KEY(username) REFERENCES users(username) ON DELETE CASCADE,
    FOREIGN KEY(subscription_id) REFERENCES subscribe_files(id) ON DELETE CASCADE
);

-- [144/148] proxy_provider_configs (source: both)
CREATE TABLE IF NOT EXISTS proxy_provider_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    external_subscription_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    type TEXT NOT NULL DEFAULT 'http',
    interval INTEGER DEFAULT 3600,
    proxy TEXT DEFAULT 'DIRECT',
    size_limit INTEGER DEFAULT 0,
    header TEXT,
    health_check_enabled INTEGER DEFAULT 1,
    health_check_url TEXT DEFAULT 'https://www.gstatic.com/generate_204',
    health_check_interval INTEGER DEFAULT 300,
    health_check_timeout INTEGER DEFAULT 5000,
    health_check_lazy INTEGER DEFAULT 1,
    health_check_expected_status INTEGER DEFAULT 204,
    filter TEXT,
    exclude_filter TEXT,
    exclude_type TEXT,
    geo_ip_filter TEXT,
    override TEXT,
    process_mode TEXT DEFAULT 'client',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (external_subscription_id) REFERENCES external_subscriptions(id) ON DELETE CASCADE
);

-- [145/148] traffic_daily_external_subscriptions (source: both)
CREATE TABLE IF NOT EXISTS traffic_daily_external_subscriptions (
    external_subscription_id INTEGER NOT NULL,
    date TEXT NOT NULL,
    uplink INTEGER NOT NULL DEFAULT 0,
    downlink INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (external_subscription_id, date),
    FOREIGN KEY (external_subscription_id) REFERENCES external_subscriptions(id) ON DELETE CASCADE
);

-- [146/148] package_assignment_billing_emails (source: dynamic)
CREATE TABLE IF NOT EXISTS package_assignment_billing_emails (
    assignment_id INTEGER NOT NULL,
    email TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY(assignment_id,email),
    FOREIGN KEY(assignment_id) REFERENCES user_package_assignments(id) ON DELETE CASCADE
);

-- [147/148] package_assignment_inbound_configs (source: dynamic)
CREATE TABLE IF NOT EXISTS package_assignment_inbound_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    assignment_id INTEGER NOT NULL,
    username TEXT NOT NULL,
    server_id INTEGER NOT NULL,
    inbound_tag TEXT NOT NULL,
    protocol TEXT NOT NULL,
	 email TEXT NOT NULL,
    credential_json TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(assignment_id,server_id,inbound_tag),
    FOREIGN KEY(assignment_id) REFERENCES user_package_assignments(id) ON DELETE CASCADE,
    FOREIGN KEY(username) REFERENCES users(username) ON DELETE CASCADE,
    FOREIGN KEY(server_id) REFERENCES remote_servers(id) ON DELETE CASCADE
);

-- [148/148] package_assignment_subaccounts (source: dynamic)
CREATE TABLE IF NOT EXISTS package_assignment_subaccounts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    assignment_id INTEGER NOT NULL,
    username TEXT NOT NULL,
    routed_node_id INTEGER NOT NULL,
    email TEXT NOT NULL,
    credential_json TEXT NOT NULL,
    is_active INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(assignment_id,routed_node_id),
    UNIQUE(routed_node_id,email),
    FOREIGN KEY(assignment_id) REFERENCES user_package_assignments(id) ON DELETE CASCADE,
    FOREIGN KEY(username) REFERENCES users(username) ON DELETE CASCADE
);

-- Indexes
CREATE UNIQUE INDEX IF NOT EXISTS idx_auto_limit_events_idem ON auto_limit_events(server_id, email, ts_unix, event);
CREATE INDEX IF NOT EXISTS idx_auto_limit_events_ts ON auto_limit_events(ts_unix DESC);
CREATE INDEX IF NOT EXISTS idx_auto_limit_events_user_ts ON auto_limit_events(username, ts_unix DESC);
CREATE INDEX IF NOT EXISTS idx_batch_inbounds_batch_id ON batch_inbounds(batch_id);
CREATE INDEX IF NOT EXISTS idx_batch_inbounds_server_id ON batch_inbounds(server_id);
CREATE INDEX IF NOT EXISTS idx_batch_inbounds_tag ON batch_inbounds(tag);
CREATE INDEX IF NOT EXISTS idx_batch_outbounds_batch_id ON batch_outbounds(batch_id);
CREATE INDEX IF NOT EXISTS idx_batch_outbounds_server_id ON batch_outbounds(server_id);
CREATE INDEX IF NOT EXISTS idx_batch_outbounds_tag ON batch_outbounds(tag);
CREATE INDEX IF NOT EXISTS idx_certificates_domain ON certificates(domain);
CREATE INDEX IF NOT EXISTS idx_certificates_expiry_date ON certificates(expiry_date);
CREATE INDEX IF NOT EXISTS idx_certificates_remote_server_id ON certificates(remote_server_id);
CREATE INDEX IF NOT EXISTS idx_certificates_status ON certificates(status);
CREATE INDEX IF NOT EXISTS idx_custom_rule_applications_file ON custom_rule_applications(subscribe_file_id);
CREATE INDEX IF NOT EXISTS idx_custom_rule_applications_rule ON custom_rule_applications(custom_rule_id);
CREATE INDEX IF NOT EXISTS idx_custom_rules_enabled ON custom_rules(enabled);
CREATE INDEX IF NOT EXISTS idx_custom_rules_type ON custom_rules(type);
CREATE INDEX IF NOT EXISTS idx_external_subscriptions_url ON external_subscriptions(url);
CREATE INDEX IF NOT EXISTS idx_external_subscriptions_username ON external_subscriptions(username);
CREATE INDEX IF NOT EXISTS idx_forward_chain_addr_pool_line ON forward_chain_addr_pool(line_id);
CREATE INDEX IF NOT EXISTS idx_forward_chain_branches_chain ON forward_chain_branches(chain_id);
CREATE INDEX IF NOT EXISTS idx_forward_chain_hops_chain ON forward_chain_hops(chain_id);
CREATE INDEX IF NOT EXISTS idx_forward_chain_nodes_chain ON forward_chain_nodes(chain_id);
CREATE INDEX IF NOT EXISTS idx_forward_chain_paths_chain ON forward_chain_paths(chain_id);
CREATE INDEX IF NOT EXISTS idx_forward_group_members_group ON forward_group_members(group_id);
CREATE INDEX IF NOT EXISTS idx_forward_hop_metrics_at ON forward_hop_metrics(at);
CREATE INDEX IF NOT EXISTS idx_forward_hop_metrics_q ON forward_hop_metrics(server_id, rule_id, at);
CREATE INDEX IF NOT EXISTS idx_forward_hop_metrics_server_at ON forward_hop_metrics(server_id, at);
CREATE INDEX IF NOT EXISTS idx_forward_line_endpoints_server ON forward_line_endpoints(server_id);
CREATE INDEX IF NOT EXISTS idx_forward_line_maps_line ON forward_line_maps(line_id);
CREATE INDEX IF NOT EXISTS idx_forward_user_ports_chain ON forward_user_ports(chain_id);
CREATE INDEX IF NOT EXISTS idx_forward_user_ports_user ON forward_user_ports(username);
CREATE INDEX IF NOT EXISTS idx_fw_wl_user ON firewall_whitelist(username);
CREATE INDEX IF NOT EXISTS idx_invite_code_uses_username ON invite_code_uses(username);
CREATE INDEX IF NOT EXISTS idx_invite_codes_created_by ON invite_codes(created_by);
CREATE INDEX IF NOT EXISTS idx_invite_codes_kind ON invite_codes(kind);
CREATE INDEX IF NOT EXISTS idx_ip_bans_active ON ip_bans(released_at, expires_at);
CREATE INDEX IF NOT EXISTS idx_node_traffic_server_id ON node_traffic(server_id);
CREATE INDEX IF NOT EXISTS idx_node_traffic_snapshots_date ON node_traffic_snapshots(date);
CREATE INDEX IF NOT EXISTS idx_node_traffic_tag ON node_traffic(tag);
CREATE INDEX IF NOT EXISTS idx_nodes_enabled ON nodes(enabled);
CREATE INDEX IF NOT EXISTS idx_nodes_parent ON nodes(parent_node_id);
CREATE INDEX IF NOT EXISTS idx_nodes_protocol ON nodes(protocol);
CREATE INDEX IF NOT EXISTS idx_nodes_routed_admin_email ON nodes(routed_admin_email);
CREATE INDEX IF NOT EXISTS idx_nodes_server_id ON nodes(server_id);
CREATE INDEX IF NOT EXISTS idx_nodes_tag ON nodes(tag);
CREATE INDEX IF NOT EXISTS idx_nodes_type ON nodes(node_type);
CREATE INDEX IF NOT EXISTS idx_nodes_username ON nodes(username);
CREATE INDEX IF NOT EXISTS idx_override_scripts_hook ON override_scripts(hook);
CREATE INDEX IF NOT EXISTS idx_override_scripts_username ON override_scripts(username);
CREATE INDEX IF NOT EXISTS idx_package_assignment_exits_username ON package_assignment_exits(username);
CREATE INDEX IF NOT EXISTS idx_package_expire_policies_degrade ON package_expire_policies(degrade_package_id);
CREATE INDEX IF NOT EXISTS idx_packages_name ON packages(name);
CREATE INDEX IF NOT EXISTS idx_pkg_assignment_billing_email ON package_assignment_billing_emails(email);
CREATE INDEX IF NOT EXISTS idx_pkg_assignment_inbound_server ON package_assignment_inbound_configs(server_id);
CREATE INDEX IF NOT EXISTS idx_pkg_assignment_inbound_user ON package_assignment_inbound_configs(username);
CREATE INDEX IF NOT EXISTS idx_pkg_assignment_subaccounts_email ON package_assignment_subaccounts(email);
CREATE INDEX IF NOT EXISTS idx_pkg_assignment_subaccounts_user ON package_assignment_subaccounts(username);
CREATE INDEX IF NOT EXISTS idx_proxy_provider_configs_external_subscription_id ON proxy_provider_configs(external_subscription_id);
CREATE INDEX IF NOT EXISTS idx_proxy_provider_configs_username ON proxy_provider_configs(username);
CREATE INDEX IF NOT EXISTS idx_remote_servers_status ON remote_servers(status);
CREATE INDEX IF NOT EXISTS idx_remote_servers_token ON remote_servers(token);
CREATE UNIQUE INDEX IF NOT EXISTS idx_renewal_requests_pending_user ON renewal_requests(username) WHERE status IN ('pending','processing');
CREATE INDEX IF NOT EXISTS idx_renewal_requests_user_created ON renewal_requests(username, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_routing_rule_presets_username_updated
    ON routing_rule_presets(username, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_sec_events_at ON security_events(at DESC);
CREATE INDEX IF NOT EXISTS idx_sec_events_ip ON security_events(ip);
CREATE INDEX IF NOT EXISTS idx_sec_events_kind_at ON security_events(kind, at DESC);
CREATE INDEX IF NOT EXISTS idx_server_group_members_group ON server_group_members(group_id);
CREATE INDEX IF NOT EXISTS idx_server_return_routes_tested ON server_return_routes(tested_at DESC);
CREATE INDEX IF NOT EXISTS idx_server_system_traffic_snapshots_date ON server_system_traffic_snapshots(date);
CREATE INDEX IF NOT EXISTS idx_server_traffic_samples_bucket ON server_traffic_samples(bucket);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_sessions_username ON sessions(username);
CREATE INDEX IF NOT EXISTS idx_speed_test_node ON speed_test_results(node_id);
CREATE INDEX IF NOT EXISTS idx_subacc_email ON user_subaccounts(email);
CREATE INDEX IF NOT EXISTS idx_subacc_routed ON user_subaccounts(routed_node_id);
CREATE INDEX IF NOT EXISTS idx_subacc_user ON user_subaccounts(username);
CREATE UNIQUE INDEX IF NOT EXISTS idx_subscribe_files_custom_short_code ON subscribe_files(custom_short_code) WHERE custom_short_code != '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_subscribe_files_file_short_code ON subscribe_files(file_short_code) WHERE file_short_code != '';
CREATE INDEX IF NOT EXISTS idx_subscribe_files_type ON subscribe_files(type);
CREATE UNIQUE INDEX IF NOT EXISTS idx_subscription_links_short_url ON subscription_links(short_url) WHERE short_url != '';
CREATE INDEX IF NOT EXISTS idx_task_runs_name_started ON task_runs(task_name, started_at DESC);
CREATE INDEX IF NOT EXISTS idx_task_runs_started ON task_runs(started_at DESC);
CREATE INDEX IF NOT EXISTS idx_templates_category ON templates(category);
CREATE INDEX IF NOT EXISTS idx_tg_audit_at ON tg_audit(at);
CREATE INDEX IF NOT EXISTS idx_tg_audit_tg_id ON tg_audit(tg_id);
CREATE INDEX IF NOT EXISTS idx_tg_audit_username ON tg_audit(username);
CREATE INDEX IF NOT EXISTS idx_traffic_audit_hour ON traffic_audit_hourly(hour);
CREATE INDEX IF NOT EXISTS idx_traffic_audit_user ON traffic_audit_hourly(username, hour);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_external_subscriptions_date ON traffic_daily_external_subscriptions(date);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_nodes_date ON traffic_daily_nodes(date);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_system_servers_date ON traffic_daily_system_servers(date);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_test_servers_date ON traffic_daily_test_servers(date);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_user_emails_date ON traffic_daily_user_emails(date);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_user_emails_user ON traffic_daily_user_emails(attributed_username);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_user_nodes_date ON traffic_daily_user_nodes(date);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_user_nodes_node_date ON traffic_daily_user_nodes(node_id, date);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_user_nodes_user_date ON traffic_daily_user_nodes(username, date);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_users_archived_date ON traffic_daily_users_archived(date);
CREATE INDEX IF NOT EXISTS idx_traffic_daily_users_date ON traffic_daily_users(date);
CREATE INDEX IF NOT EXISTS idx_traffic_snapshots_date ON traffic_snapshots(date);
CREATE INDEX IF NOT EXISTS idx_traffic_snapshots_server_id ON traffic_snapshots(server_id);
CREATE INDEX IF NOT EXISTS idx_uroa_user_time ON user_routed_outbound_actions(username, created_at);
CREATE INDEX IF NOT EXISTS idx_user_api_tokens_username ON user_api_tokens(username);
CREATE INDEX IF NOT EXISTS idx_user_conn_ip_history_last_seen ON user_conn_ip_history(last_seen);
CREATE INDEX IF NOT EXISTS idx_user_conn_ip_history_user ON user_conn_ip_history(username);
CREATE INDEX IF NOT EXISTS idx_user_email_traffic_attributed_username ON user_email_traffic(attributed_username);
CREATE INDEX IF NOT EXISTS idx_user_email_traffic_email ON user_email_traffic(email);
CREATE INDEX IF NOT EXISTS idx_user_email_traffic_server_id ON user_email_traffic(server_id);
CREATE INDEX IF NOT EXISTS idx_user_email_traffic_snapshots_date ON user_email_traffic_snapshots(date);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_inbound_configs_uniq
		ON user_inbound_configs(username, server_id, inbound_tag);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_package_assignments_legacy ON user_package_assignments(username,legacy_source) WHERE legacy_source IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_user_package_assignments_package_status ON user_package_assignments(package_id,status);
CREATE INDEX IF NOT EXISTS idx_user_package_assignments_user_status ON user_package_assignments(username,status);
CREATE INDEX IF NOT EXISTS idx_user_speed_peaks_bucket ON user_speed_peaks(bucket);
CREATE INDEX IF NOT EXISTS idx_user_speed_peaks_user ON user_speed_peaks(username);
CREATE INDEX IF NOT EXISTS idx_user_subscriptions_subscription_id ON user_subscriptions(subscription_id);
CREATE INDEX IF NOT EXISTS idx_user_subscriptions_username ON user_subscriptions(username);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_tokens_custom_user_short_code ON user_tokens(custom_user_short_code) WHERE custom_user_short_code != '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_tokens_user_short_code ON user_tokens(user_short_code) WHERE user_short_code != '';
CREATE INDEX IF NOT EXISTS idx_user_traffic_server_id ON user_traffic(server_id);
CREATE INDEX IF NOT EXISTS idx_user_traffic_snapshots_date ON user_traffic_snapshots(date);
CREATE INDEX IF NOT EXISTS idx_user_traffic_username ON user_traffic(username);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_telegram_id ON users(telegram_id) WHERE telegram_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_webauthn_credentials_username ON webauthn_credentials(username);
CREATE INDEX IF NOT EXISTS idx_wg_leases_dev_released ON wg_leases(device_id, released_at);
CREATE INDEX IF NOT EXISTS idx_xray_servers_is_local ON xray_servers(is_local);
CREATE INDEX IF NOT EXISTS idx_xray_servers_is_primary ON xray_servers(is_primary);
CREATE INDEX IF NOT EXISTS idx_xray_snap_server_created ON server_xray_config_snapshots(server_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_xray_snap_server_status ON server_xray_config_snapshots(server_id, status);

-- Triggers
CREATE TRIGGER IF NOT EXISTS mmwx_nodes_archive_delete
		BEFORE DELETE ON nodes
		BEGIN
			INSERT INTO deleted_nodes(id,node_name,original_server,inbound_tag,node_type,username,deleted_at)
			VALUES(OLD.id,COALESCE(OLD.node_name,''),COALESCE(OLD.original_server,''),COALESCE(OLD.inbound_tag,''),COALESCE(OLD.node_type,''),COALESCE(OLD.username,''),CURRENT_TIMESTAMP)
			ON CONFLICT(id) DO UPDATE SET
				node_name=excluded.node_name, original_server=excluded.original_server,
				inbound_tag=excluded.inbound_tag, node_type=excluded.node_type,
				username=excluded.username, deleted_at=CURRENT_TIMESTAMP;
		END;
