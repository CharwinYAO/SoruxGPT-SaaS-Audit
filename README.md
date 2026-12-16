# AuditLimit For SoruxGPT SaaS

SoruxGPT SaaS AuditLimit 组件。

配置项：
1. SHARE_URL: Share 地址
2. ADMIN_API_KEY: Admin API Key

镜像地址：epicmo/soruxgpt-saas-audit

## 多个模型共用限速

在 Compose 的 `services.auditlimit.environment` 下或本地 `config/config.yaml` 顶层添加以下配置，重启服务后生效。

```yaml
MODEL_LIMIT_GROUPS: "gpt-6.3-astra-wm,gpt-6-astra-wm=10/5h"
```

同一 token、同一套餐的两个模型共用一个令牌桶。普通套餐满额时连续调用前者 6 次，后者还可用 4 次。之后每 30 分钟恢复 1 次。套餐倍率照常生效，`pro5x` 和 `pro20x` 的组额度分别为 `50/5h` 和 `200/5h`。

- 组内用逗号分隔模型名，多组用分号分隔，例如 `a,b,c=10/5h;d,e=40/3h`。
- 模型名忽略大小写，保留原名中的点号。组限速优先于单模型配置，未分组的模型仍单独限速。
- 每组至少两个模型，模型名不能重复。次数和时长必须为正，配置无效时服务会报错并停止启动。
- 使用 `POST_BILLING=true` 时，成功回调才扣额度，并发请求可能在扣费前同时通过检查。

仓库的 Compose 使用预构建镜像。首次使用此功能时，需要先构建包含改动的镜像，再重新创建容器。

```sh
docker build -t charwin00/soruxgpt-saas-audit .
docker compose up -d --pull never --force-recreate auditlimit
```
