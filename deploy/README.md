# 自托管发布与域名规范

本分支移除商业/套餐限制，并使用集中域名配置生成前后端地址与 Traefik 路由。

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
| `TRAEFIK_HOST` | `edge.by9700.dev` | Traefik 控制台（可选） |

校验规则由 `scripts/render-domains.sh` 执行：全部必须是小写 FQDN、位于同一父域名下、互不重复，且对外域名不能包含 `onecamp`。

修改域名后重新运行 GitHub Action 构建；浏览器地址在构建时写入 Web 镜像。

## 自动发布

后端 Fork 的 `.github/workflows/release-custom.yml` 是唯一发布工作流，支持手动触发或推送 `v*-custom.*` 标签。

每次发布统一构建并上传：

- `onecamp/go-service`
- `onecamp/web`
- `onecamp/collaboration-service`
- `onecamp/agent`
- `onecamp/code-runner`

Release 同时附带上述镜像压缩包、SHA256、`deploy-bundle` 压缩包与部署脚本。

## 安装或升级

DNS 将所有非 TURN 主机指向服务器公网 IP；TURN 仅 DNS 解析。放行 TCP `80/443/3478/7881` 和 UDP `3478/50000-50100`。

```bash
tar -xzf onecamp-deploy-<tag>-<arch>.tar.gz
cd onecamp-deploy-<tag>-<arch>
./deploy/install-release.sh admin@example.com
```

脚本从 Release 下载并校验全部镜像，执行 `docker load`，应用域名与预构建镜像配置，然后完成安装。已有 `.env` 时会走升级流程。

首次初始化地址：`https://app.by9700.dev/admin-setup`。
