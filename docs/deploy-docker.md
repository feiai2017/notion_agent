# notion_agent Docker 部署

## 1. 部署目标

`notion_agent` 使用 Docker Compose 部署。容器内服务监听 8080，Compose 默认映射到宿主机 `8080:8080`，推荐再使用 Nginx 监听 80 并反向代理到本机 8080。

Go 服务入口为 `./cmd/server`，Docker 镜像内编译产物为 `/app/notion-agent-server`。

## 2. 服务器环境

目标系统是 Alibaba Cloud Linux 3。该系统使用 `dnf` / `yum` 作为系统包管理工具，不使用 `apt`。

## 3. 安装 Docker

```bash
dnf install -y docker docker-compose-plugin
systemctl enable docker
systemctl start docker
docker version
docker compose version
```

如果 `docker-compose-plugin` 安装失败，可以先只安装 `docker`，再单独处理 Compose 插件。

## 4. 获取代码

方式一，使用 Git：

```bash
git clone <your-repo-url> notion_agent
cd notion_agent
```

方式二，从本地上传项目目录：

```bash
scp -r notion_agent root@<server-ip>:/opt/notion_agent
ssh root@<server-ip>
cd /opt/notion_agent
```

## 5. 配置文件

服务默认读取 `config/config.yaml`。首次部署时复制示例配置：

```bash
cp config/config.example.yaml config/config.yaml
```

然后编辑 `config/config.yaml`，填入真实配置：

```yaml
server:
  port: 8080
  base_url: "http://0.0.0.0:8080"

notion:
  token: "真实 Notion Integration Token"
  projects_db_id: "真实 Projects DB ID"
  tasks_db_id: "真实 Tasks DB ID"
```

`config/config.yaml` 是服务器上的本地配置文件，已加入 `.gitignore`。不要把真实密钥提交到 Git。Docker Compose 会把它挂载到容器的 `/app/config/config.yaml`。

## 6. 构建和启动

```bash
docker compose build
docker compose up -d
docker compose ps
docker compose logs -f notion-agent
```

## 7. 健康检查

```bash
curl http://127.0.0.1:8080/health
```

当前项目已发现 `/health` 接口，路由定义在 `internal/http/router.go`。

## 8. Nginx 反向代理

```bash
dnf install -y nginx
systemctl enable nginx
systemctl start nginx
cp deploy/nginx-notion-agent.conf /etc/nginx/conf.d/notion-agent.conf
nginx -t
systemctl reload nginx
```

需要把 `your-domain.com` 替换为真实域名或服务器 IP。

## 9. 阿里云安全组

至少开放：

- `80/tcp`

如果直接访问 8080，则还要开放：

- `8080/tcp`

推荐只开放 80，由 Nginx 转发到本机 8080。

## 10. 常用运维命令

```bash
docker compose restart notion-agent
docker compose down
docker compose logs -f notion-agent
docker compose ps
docker exec -it notion-agent sh
```

## 11. 更新部署

```bash
git pull
docker compose build
docker compose up -d
docker compose logs -f notion-agent
```

## 12. systemd 示例

如果不使用 Docker，也可以编译后用 systemd 托管：

```ini
[Unit]
Description=Notion Agent Server
After=network.target

[Service]
WorkingDirectory=/opt/notion_agent
ExecStart=/opt/notion_agent/notion-agent-server -config /opt/notion_agent/config/config.yaml
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

手动启动方式：

```bash
go run ./cmd/server -config /opt/notion_agent/config/config.yaml
```

或编译后启动：

```bash
go build -o notion-agent-server ./cmd/server
./notion-agent-server -config /opt/notion_agent/config/config.yaml
```

## 13. 常见问题

- `apt: command not found`：Alibaba Cloud Linux 3 使用 `dnf` / `yum`，不使用 `apt`。
- `docker: command not found`：Docker 未安装，或当前 shell 找不到 Docker 命令。
- `Cannot connect to the Docker daemon`：Docker daemon 未启动，执行 `systemctl start docker`。
- `bind: address already in use`：宿主机 8080 已被占用，检查占用进程或修改 Compose 端口映射。
- `curl 127.0.0.1 正常但公网访问失败`：检查 Nginx 配置、Nginx 状态和阿里云安全组入方向规则。
- `docker compose 不是有效命令`：需要安装 Docker Compose v2 插件，即 `docker-compose-plugin`。
- `Notion token 缺失`：服务启动失败，并输出 `missing notion.token in config`；请检查 `config/config.yaml`。
