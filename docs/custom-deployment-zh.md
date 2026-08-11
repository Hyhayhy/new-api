# 自定义 NewAPI 更新与部署流程

本流程用于维护本仓库的 `deploy` 分支，并将自定义 NewAPI 镜像部署到火山服务器上的宝塔 Docker Compose 应用。

当前自定义行为：完成的豆包/Seedance 视频查询会返回 `usage.total_tokens`。适配器据此将视频预扣费用重算为最终实际费用。

## 固定原则

- `main` 只同步官方代码，不放自定义修改。
- `deploy` 用于构建和部署，保留自定义视频 usage 补丁。
- 服务器当前使用 MySQL。更新 NewAPI 镜像时不要迁移到 PostgreSQL。
- 不执行 `docker compose down`，更不能执行 `docker compose down -v`。
- 不删除 `mysql_data`、`data`、`.env`、MySQL 或 Redis 容器。
- 每个发布镜像使用不可变标签，例如 `deploy-b9be02b`，不要用 `latest`。

## 仓库结构

```text
origin   https://github.com/Hyhayhy/new-api.git
upstream https://github.com/Calcium-Ion/new-api.git

main     官方同步分支
deploy   自定义部署分支
```

查看当前自定义提交：

```powershell
cd D:\api_fix\new-api
git log main..deploy --oneline
```

当前视频 usage 补丁涉及：

```text
relaykit/dto/openai_video.go
relay/channel/task/doubao/adaptor.go
```

如果官方以后已经实现同样的响应字段，不要重复保留补丁；先比较官方行为和接口响应。

## 同步官方更新

先确认本地工作区没有未提交修改：

```powershell
git status --short
```

同步官方代码到 `main`：

```powershell
git switch main
git fetch upstream --tags
git merge --ff-only upstream/main
git push origin main
```

合并官方更新到部署分支：

```powershell
git switch deploy
git merge main
```

如有冲突，优先检查上面的两个自定义文件。解决后执行：

```powershell
git add <已解决的文件>
git commit
```

验证视频相关包和独立 relaykit 模块：

```powershell
$env:GOCACHE = 'D:\api_fix\.gocache-new-api'
go test ./relay/channel/task/doubao
Push-Location relaykit
$env:GOWORK = 'off'
go build ./...
Pop-Location
```

验证通过后推送部署分支：

```powershell
git push origin deploy
```

测试缓存 `D:\api_fix\.gocache-new-api` 仅为临时文件，可在测试结束后删除。

## 本地构建镜像

前提：Docker Desktop 已启动，并配置了可用的 Docker 镜像加速器。火山服务器架构为 `x86_64`，因此构建目标固定为 `linux/amd64`。

在 `deploy` 分支执行：

```powershell
cd D:\api_fix\new-api
$tag = "deploy-$(git rev-parse --short HEAD)"
Set-Content -NoNewline VERSION $tag
docker build --platform linux/amd64 --tag "hyhayhy/new-api:$tag" .
git restore VERSION
docker image inspect "hyhayhy/new-api:$tag" --format 'OS={{.Os}} Architecture={{.Architecture}} Size={{.Size}}'
docker save --output "D:\api_fix\new-api-$tag.tar" "hyhayhy/new-api:$tag"
Get-FileHash "D:\api_fix\new-api-$tag.tar" -Algorithm SHA256
```

`VERSION` 仅用于显示本次构建版本。构建失败时也要执行：

```powershell
git restore VERSION
```

构建成功后确认源码工作区干净：

```powershell
git status --short
```

## 宝塔服务器部署

当前 Compose 目录：

```text
/www/dk_project/dk_app/newapi/newapi_Wr6f
```

通过宝塔文件管理将本地 `.tar` 文件上传到该目录。上传后在宝塔终端执行，其中 `<tag>` 替换为本次镜像标签：

```bash
cd /www/dk_project/dk_app/newapi/newapi_Wr6f
sha256sum new-api-<tag>.tar
docker load -i new-api-<tag>.tar
docker compose config --services
```

将服务器计算的 SHA256 与本地 `Get-FileHash` 输出比对。导入成功应显示：

```text
Loaded image: hyhayhy/new-api:<tag>
```

每次修改前备份 Compose 文件：

```bash
cp docker-compose.yml docker-compose.yml.before-<tag>
```

在宝塔文件管理中编辑 `docker-compose.yml`。只修改 `new-api` 服务下的 `image:` 行：

```yaml
services:
  new-api:
    image: hyhayhy/new-api:<tag>
```

不要修改 `mysql`、`redis`、`volumes`、`.env` 或数据库目录。保存后只重建 NewAPI：

```bash
docker compose up -d --no-deps new-api
docker compose ps
docker compose logs --tail=80 new-api
```

日志必须确认以下信息：

```text
using MySQL as database
New API <tag> started
```

`new-api` 首次显示 `health: starting` 属于正常启动过程。稍后再次执行 `docker compose ps`，确认健康检查通过。

## 发布验证

1. 从创作端提交一条 Seedance 视频任务。
2. 等待任务完成。
3. 查询 NewAPI 视频任务，确认响应包含：

```json
{
  "usage": {
    "total_tokens": 50638
  }
}
```

4. 查看适配器日志，确认记录了最终 Token 和最终费用，而不是保留创建时的预扣费用。
5. 对已知案例，`50638` Token、模型倍率 `5`、额度汇率 `7.3 / 500000` 时，预期原始成本为 `3.696574 CNY`。

## 回滚

如果新镜像无法启动或验证失败，恢复本次 Compose 备份并仅重建 NewAPI：

```bash
cp docker-compose.yml.before-<tag> docker-compose.yml
docker compose up -d --no-deps new-api
docker compose logs --tail=80 new-api
```

不要恢复数据库，也不要删除新旧镜像，除非确认需要。保留上一版 `.tar`、镜像标签和 Compose 备份，直到新版本全流程验证通过。

## 可选：GitHub Actions 镜像

`deploy` 分支包含 GitHub Actions 工作流，可将镜像发布到 GitHub Container Registry。由于国内服务器拉取 GHCR 可能不稳定，本地构建并上传 `.tar` 是当前主流程；GHCR 仅作为备份或后续自动化方案。
