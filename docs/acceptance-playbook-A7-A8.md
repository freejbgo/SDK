# §15 A7 / A8 — 运营台验收手册

绿场首次部署：`system_settings.registration_enabled` 迁移默认 **false**（见 `control/migrations/001_init.sql`）。仍须在运营环境 **目视 + HTTP** 留档，证明关闭注册与客户登录未被破坏。

## A7 — 关闭注册

### 控制台

| 步骤 | 操作 | 留档 |
| --- | --- | --- |
| 1 | 运营账号登录 `https://<控制面>/login` | 登录成功（非 401） |
| 2 | 进入 **运营设置**（路由 `/operator/settings`，页面 id `shield-operator-settings-page`） | 截图含 URL |
| 3 | 确认 **「开放注册」** 未勾选；若曾打开则取消勾选并 **保存** | 保存前后截图 |
| 4 | 匿名访问 `/register` 或未登录打开注册页 | 应无注册入口或不可完成注册（`RegisterView` 读 `branding.registrationEnabled`） |
| 5 | 已有客户账号登录客户后台 | 成功进入实例列表等页 |

### HTTP（可与 [acceptance-http.sh](../scripts/acceptance-http.sh) 合并留档）

```sh
export SHIELD_CA='deploy/certs/proxy.crt'   # 生产换 CA
export SHIELD_BASE_URL='https://127.0.0.1'
export ACCEPTANCE_EXPECT_REGISTER_403=1
./scripts/acceptance-http.sh
```

期望：`POST /v1/auth/register` → **403**，响应体含 `registration_closed`（见 `control/internal/httpapi/register.go`）。

手工对照：

```sh
curl -sS -o /tmp/reg-body.txt -w 'http_code=%{http_code}\n' --cacert "$SHIELD_CA" \
  -X POST "$SHIELD_BASE_URL/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d '{"email":"probe-'$(date +%s)'@example.com","password":"long-enough-password-91"}'
cat /tmp/reg-body.txt
```

| 观察 | 原始输出 |
| --- | --- |
| 控制台无注册入口 | |
| register → 403 | |
| 已有客户登录成功 | |

## A8 — 品牌刷新（仅刷新、不重编 console）

资源由运营设置写入 DB；公开页通过 `GET /v1/branding` 拉取。上传后 **浏览器硬刷新**（或新开标签）应看到新资源，**无需** `npm run build` 或重发 `console/dist`。

### 控制台可改项（运营设置页）

| 资源 | UI 操作 |
| --- | --- |
| Logo | 运营设置 → 上传 PNG → 预览更新 |
| favicon | 运营设置 → 上传 PNG/ICO → 标签页图标更新 |

### 标题类（当前控制台表单未暴露全部字段，用 API 改）

运营 token 下 `PUT /v1/operator/settings`（字段与 [operator_settings_test.go](../control/internal/httpapi/operator_settings_test.go) 一致）：

```sh
OP_TOKEN='<运营 JWT>'
curl -sS --cacert "$SHIELD_CA" -X PUT "$SHIELD_BASE_URL/v1/operator/settings" \
  -H "Authorization: Bearer $OP_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "productName": "验收产品名",
    "browserTitle": "验收浏览器标题",
    "customerConsoleTitle": "验收客户后台",
    "operatorConsoleTitle": "验收运营后台",
    "footer": "",
    "showVersion": true,
    "timezone": "Asia/Shanghai",
    "pageSize": 20,
    "registrationEnabled": false,
    "emailVerificationRequired": false,
    "trialDays": 7,
    "trialDeviceLimit": 10,
    "trialConcurrency": 100,
    "trialBandwidthMbps": 10
  }'
```

### 刷新验收清单

| 页面 | 检查 |
| --- | --- |
| `/login` | `document.title` = **browserTitle**；页眉品牌图 |
| 客户 `/instances` | **customerConsoleTitle** |
| 运营 `/operator/nodes` | **operatorConsoleTitle** |
| 任意页 | favicon 与 Logo 与上传一致 |

操作顺序建议：先改标题 API → 上传 Logo/favicon → **仅 F5/硬刷新** 各角色页面 → 截图记入 `docs/acceptance-records/A8-*.png` 说明。

| 资源 | 变更说明 | 刷新后截图/描述 |
| --- | --- | --- |
| Logo | | |
| favicon | | |
| 浏览器标题 | | |
| 客户后台标题 | | |
| 运营后台标题 | | |

## 相关

| 文档 / 脚本 | 说明 |
| --- | --- |
| [acceptance-A1-A8.md](acceptance-A1-A8.md) | 记录表 |
| [acceptance-http.sh](../scripts/acceptance-http.sh) | A7 curl 归档 |
| [acceptance-playbook-A6.md](acceptance-playbook-A6.md) | 三端 |
