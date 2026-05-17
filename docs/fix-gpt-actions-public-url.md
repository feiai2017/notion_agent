# 修复 GPT Actions 公网入口

当前验证结果：

- `http://47.95.229.232:8080/health` 返回 200，Go 服务在线。
- `http://47.95.229.232:8080/projects/list` 返回 200，Notion token、数据库权限和 `projects/list` 后端逻辑正常。
- `http://reborn.wang/health` 返回阿里云 `Non-compliance ICP Filing` 403 页面。
- `https://reborn.wang/health` TLS 握手被 reset，没有正常证书。

结论：GPT Actions 失败不是 `listProjects` 代码错误，而是 `reborn.wang` 没有可用的公网 HTTPS 入口。ChatGPT Actions 必须使用 HTTPS URL。

## 服务器修复步骤

登录服务器后执行：

```bash
cd /opt/notion_agent
git pull
docker compose build
docker compose up -d
curl http://127.0.0.1:8080/health
curl -X POST http://127.0.0.1:8080/projects/list \
  -H "Content-Type: application/json" \
  -d '{"limit":5}'
```

然后配置 Caddy：

```bash
dnf install -y caddy
cp deploy/Caddyfile /etc/caddy/Caddyfile
systemctl enable caddy
systemctl restart caddy
systemctl status caddy --no-pager
```

开放安全组：

- `80/tcp`
- `443/tcp`

验证：

```bash
curl -i https://reborn.wang/health
curl -i -X POST https://reborn.wang/projects/list \
  -H "Content-Type: application/json" \
  -d '{"limit":5}'
```

## 如果仍然看到 ICP 拦截

如果 `reborn.wang` 部署在中国大陆阿里云服务器上，域名必须完成 ICP 备案并接入阿里云备案，否则 80/443/8080 都可能被拦截。

可选方案：

1. 完成 `reborn.wang` ICP 备案。
2. 把服务迁移到香港或海外服务器。
3. 使用 Cloudflare Tunnel / ngrok 生成 HTTPS 域名，先给 GPT Actions 测试。

## GPT Builder 配置

Actions schema 使用：

```text
docs/gpt-actions-openapi.yaml
```

server URL 已配置为：

```text
https://reborn.wang
```

只有当下面命令返回 200 后，GPT Actions 里的 `listProjects` 才会成功：

```bash
curl -i -X POST https://reborn.wang/projects/list \
  -H "Content-Type: application/json" \
  -d '{"limit":5}'
```
