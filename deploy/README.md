# 低配自托管发布与域名规范

本分支移除商业/套餐限制，默认采用**宿主机 Nginx + 最小核心栈**：不启动 Traefik、OpenSearch Dashboards、ClamAV、LiveKit、Egress、Ollama、Whisper 和转录 Agent。AI Agents 通过第三方 API/Key 工作。

## 域名配置

唯一权威文件：`deploy/domains.env`。

| 配置键 | 当前值 | 用途 |
|---|---|---|
| `WORKSPACE_HOST` | `app.by9700.dev` | Web 工作区 |
| `API_HOST` | `core.by9700.dev` | 后端 API |
| `MQTT_HOST` | `mqtt.by9700.dev` | 实时消息（WSS `/mqtt`） |
| `COLLAB_HOST` | `collab.by9700.dev` | 文档协作（WSS） |
| `FILES_HOST` | `files.by9700.dev` | MinIO 对象存储 |
| `RTC_HOST` | `rtc.by9700.dev` | LiveKit 信令 |
| `TURN_HOST` | `turn.by9700.dev` | TURN/TURNS，仅 DNS，不可代理 |
| `TRAEFIK_HOST` | `edge.by9700.dev` | 仅启用 `edge` profile 时使用；默认不启动 |

校验规则由 `scripts/render-domains.sh` 执行：全部必须是小写 FQDN、位于同一父域名下、互不重复，且对外域名不能包含 `onecamp`。

修改域名后重新运行 GitHub Action 构建；浏览器地址在构建时写入 Web 镜像。

## 自动发布

后端 Fork 的 `.github/workflows/release-custom.yml` 是唯一发布工作流，支持手动触发或推送 `v*-custom.*` 标签。

每次发布并行构建：

- `onecamp/go-service`
- `onecamp/web`
- `onecamp/collaboration-service`
- `onecamp/code-runner`（可选，不随核心镜像默认加载）

Release 同时附带上述镜像压缩包、SHA256、`deploy-bundle` 压缩包、Nginx 配置模板与部署脚本。

## 最小核心栈

常驻服务：`postgres`、`zero`、`alpha`、`redis`、`minio`、`minio-init`、`opensearch-node1`、`emqx`、`go-service`、`collaboration-service`、`web`。

核心服务只发布到本机回环端口：Web `23000`、API `23001`、文档协作 `23002`、MQTT WebSocket `23003`、MinIO `23004`，由宿主机 Nginx 在 80/443 统一反向代理。

`traefik`（`edge`）、`opensearch-dashboards`（`observability`）、`livekit`（`calls`）、`egress`（`recording`）均为可选 profile，默认不启动。

## 安装或升级

由现有 Nginx 提供 80/443；模板位于 `deploy/nginx/by9700.dev.conf`，证书名为 `by9700-ring`。

```bash
tar -xzf onecamp-deploy-<tag>-<arch>.tar.gz
cd onecamp-deploy-<tag>-<arch>
./deploy/install-release.sh admin@example.com
```

脚本从 Release 下载并校验核心镜像，执行 `docker load`，应用域名与预构建镜像配置，然后完成安装。已有 `.env` 时会走升级流程。

需要 AI Agent 执行代码时按需启动沙箱：

```bash
./deploy/start-code-runner.sh
make code-runner-down
```

首次初始化地址：`https://app.by9700.dev/admin-setup`。
