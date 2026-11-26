# OmniDesk AI

> 多租户 AI 客服与客户运营平台：全渠道接入、AI Agent 接待、知识库 RAG、CRM 分群、邮件/短信营销、质检与平台运营。

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go)
![React](https://img.shields.io/badge/React-TypeScript-61DAFB?logo=react)
![Ant Design](https://img.shields.io/badge/Ant%20Design-5.x-1677FF?logo=antdesign)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-17-4169E1?logo=postgresql)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker)

---

## 目录

- [1. 项目概览](#1-项目概览)
  - [1.1 核心能力](#11-核心能力)
  - [1.2 典型使用链路](#12-典型使用链路)
  - [1.3 使用角色](#13-使用角色)
- [2. 技术栈与架构](#2-技术栈与架构)
  - [2.1 技术栈](#21-技术栈)
  - [2.2 架构图](#22-架构图)
  - [2.3 多租户安全模型](#23-多租户安全模型)
  - [2.4 代码结构与分层约定](#24-代码结构与分层约定)
- [3. 快速开始：部署与初始化](#3-快速开始部署与初始化)
  - [3.1 前置条件与端口](#31-前置条件与端口)
  - [3.2 配置环境变量](#32-配置环境变量)
  - [3.3 一键启动](#33-一键启动)
  - [3.4 初始化流程说明](#34-初始化流程说明)
  - [3.5 本地开发启动](#35-本地开发启动)
- [4. 配置参考](#4-配置参考)
  - [4.1 环境变量分组](#41-环境变量分组)
  - [4.2 关键约束](#42-关键约束)
  - [4.3 生产环境要求](#43-生产环境要求)
- [5. 第一次登录与工作空间](#5-第一次登录与工作空间)
  - [5.1 注册与登录](#51-注册与登录)
  - [5.2 工作空间切换](#52-工作空间切换)
  - [5.3 邀请成员](#53-邀请成员)
  - [5.4 角色与权限](#54-角色与权限)
- [6. 页面地图与截图导览](#6-页面地图与截图导览)
  - [6.1 截图导览](#61-截图导览)
- [7. 功能使用指南（按页面）](#7-功能使用指南按页面)
  - [7.1 工作概览](#71-工作概览)
  - [7.2 客服工作台](#72-客服工作台)
    - [7.2.1 会话收件箱](#721-会话收件箱)
    - [7.2.2 客服运营](#722-客服运营)
    - [7.2.3 AI 质检中心](#723-ai-质检中心)
    - [7.2.4 工单中心](#724-工单中心)
  - [7.3 客户与增长](#73-客户与增长)
    - [7.3.1 客户管理与客户档案](#731-客户管理与客户档案)
    - [7.3.2 客户运营 CRM](#732-客户运营-crm)
  - [7.4 团队与协作](#74-团队与协作)
    - [7.4.1 知识库 / RAG](#741-知识库--rag)
    - [7.4.2 渠道管理](#742-渠道管理)
    - [7.4.3 自动化工作流](#743-自动化工作流)
  - [7.5 分析与配置](#75-分析与配置)
    - [7.5.1 数据分析中心](#751-数据分析中心)
    - [7.5.2 AI 模型配置](#752-ai-模型配置)
    - [7.5.3 套餐与用量](#753-套餐与用量)
    - [7.5.4 个人设置](#754-个人设置)
    - [7.5.5 SaaS 平台管理](#755-saas-平台管理)
- [8. 营销活动完整实操](#8-营销活动完整实操)
  - [8.1 配置发送渠道](#81-配置发送渠道)
  - [8.2 创建营销模板](#82-创建营销模板)
  - [8.3 创建活动与正文编辑](#83-创建活动与正文编辑)
  - [8.4 准备受众与发送](#84-准备受众与发送)
  - [8.5 统计口径与排查](#85-统计口径与排查)
- [9. 常见使用场景串联](#9-常见使用场景串联)
- [10. 开发、测试与运维命令](#10-开发测试与运维命令)
- [11. 监控与健康检查](#11-监控与健康检查)
- [12. 备份与恢复](#12-备份与恢复)
- [13. 生产上线清单与已知边界](#13-生产上线清单与已知边界)
- [14. 故障排查](#14-故障排查)
- [15. 安全提醒](#15-安全提醒)

---

## 1. 项目概览

### 1.1 核心能力

| 模块 | 能力 |
| --- | --- |
| 身份认证与多租户 | 注册、登录、Token 刷新、租户隔离、工作空间切换 |
| 成员与权限 | 用户、角色、细粒度权限（49 项 RBAC）、邀请加入 |
| 客户与会话 | 客户资料、生命周期、标签、会话、消息、内部备注与跟进 |
| 渠道接入 | Web Widget、Server API、WhatsApp、Telegram |
| AI Agent Runtime | 模型配置、Prompt 版本、Tool Calling、人工接管、运行记录 |
| 知识库与 RAG | 文档解析、分块、异步索引、混合检索与 Rerank |
| 工单与客服运营 | 工单、客服团队、坐席状态、SLA、快捷回复 |
| 数据分析与高级 CRM | 指标看板、客户分群、跟进任务、报表导出 |
| 营销触达 | 邮件（HTML 富文本）/ 短信（纯文本）活动、模板、渠道配置、打开/点击追踪 |
| AI 质检 | 评分规则、质检报告、风险标记复核 |
| SaaS 平台运营 | 全局租户、套餐、用量与平台审计 |

### 1.2 典型使用链路

```text
接入渠道 → 客户进线 → 会话收件箱（AI / 人工接待） → 客户档案沉淀
                                      ↓
                           CRM 分群 / 标签 / 跟进任务
                                      ↓
                     营销模板 + 渠道配置 → 活动 → 触达与统计
                                      ↓
                        质检 / 报表 / 工作流持续优化
```

### 1.3 使用角色

平台管理员管理租户与套餐；企业 Owner / 管理员管理工作空间、成员与配置；客服主管与坐席处理会话、工单和质检；知识库 / AI 管理员维护知识、模型与 Prompt；营销运营人员管理邮件与短信活动。实际可见菜单由当前账号权限决定。

---

## 2. 技术栈与架构

### 2.1 技术栈

- Go 1.26（`go.mod` 为版本基线）、Gin、GORM、Zap
- PostgreSQL 17 + pgvector（RLS 多租户隔离）、Redis 7（缓存 / 队列 / Outbox）
- CloudWeGo Eino + OpenAI-compatible ChatModel adapter
- SeaweedFS（S3 兼容对象存储）、Docker Compose
- React + TypeScript + Vite + Ant Design 5 + Tiptap（富文本）

### 2.2 架构图

```text
浏览器 / HTTPS
   │
React 管理前端 + 访客 Widget ── /api 代理 ── Go API (Gin)
                                      │
             认证与权限 │ 客服业务模块 │ AI 运行时
             JWT/RBAC  │ CRM/会话/工单│ Eino Agent
                                      │
                        GORM / PostgreSQL 17 + pgvector
                                      │
                 Redis（缓存/队列）  SeaweedFS（附件）  异步 Worker
```

### 2.3 多租户安全模型

JWT 标识用户，中间件建立租户上下文，PostgreSQL RLS 隔离数据，RBAC 控制操作范围。平台管理接口使用独立的 `X-Platform-Admin-Key`，不能把租户 Owner 当作平台管理员。应用连接角色不能是表所有者、超级用户或具备 `BYPASSRLS`。

### 2.4 代码结构与分层约定

当前代码采用以下强制约定（层级职责、依赖方向与租户隔离要求）：

- `internal/handler`、`internal/logic`、`internal/repo` 均为平铺目录，不再建立业务子目录。
- 三层分别使用统一 Package：`handler`、`logic`、`repo`；文件按"业务 + 层级"命名。
- API Request / Response 集中放在 `internal/contract/requestcontract.go` 与 `responsecontract.go`，不再保留 DTO 层。
- Handler 负责 HTTP 参数解析与验证；Logic 负责业务处理和结果组装；Repo 只负责数据访问。
- 所有中间件统一位于 `internal/common/middleware/`；HTTP 返回封装位于 `internal/common/http/`。
- `internal/common/ai` 是单一公共 AI Package；具体 Agent 编排及客服工具位于 `internal/worker/ai/`。
- `cmd/api` 是唯一依赖装配入口。各 Handler 接收窄化的 Logic 工厂，Logic 通过构造函数接收自身需要的 Repo 与服务依赖；不使用万能 ServiceContext。
- Customer 与 CRM 分离；Auth、RBAC、Member 分离。

新增或修改业务模块时，遵循上述层级职责、依赖方向和租户隔离要求。

---

## 3. 快速开始：部署与初始化

### 3.1 前置条件与端口

Docker Engine + Compose 插件；本地开发需要 Go 1.26+、Node.js / npm；`make` 与 `curl` 为可选工具。

默认端口（均绑定 `127.0.0.1`）：

| 服务 | 宿主机端口 | 说明 |
| --- | ---: | --- |
| Web | 3000 | 浏览器入口 |
| API | 8080 | 后端 API |
| PostgreSQL | 5432 | 数据库 |
| Redis | 6380 | 容器内为 6379 |
| SeaweedFS S3 | 8333 | 对象存储 |

### 3.2 配置环境变量

```bash
cp .env.example .env
openssl rand -hex 32   # 为各密钥分别生成不同的随机值
docker compose config  # 确认无缺失变量
```

`POSTGRES_PASSWORD`、`APP_DB_PASSWORD`、`REDIS_PASSWORD`、`S3_SECRET_KEY` 必须在 `.env` 中设置；详见[第 4 章](#4-配置参考)。

### 3.3 一键启动

```bash
docker compose up -d --build
docker compose ps
curl -i http://127.0.0.1:8080/healthz
curl -i http://127.0.0.1:8080/readyz
```

浏览器访问 `http://localhost:3000`。启动顺序：PostgreSQL / Redis 健康 → init-db 初始化空库 → API 启动 → Web 启动。

> 在本机 Docker socket 不在默认位置时，命令需显式指定，例如 `DOCKER_HOST=unix:///var/run/docker.sock docker compose up -d --build`。

### 3.4 初始化流程说明

- Schema 唯一真相源是 `migrations/init.sql`：最终结构以 `CREATE` 定义，约束写在 `CREATE TABLE` 内，不使用增量变更语句。
- `scripts/init-db.sh` 在空库上单事务执行；检测到 `tenants` 表已存在就直接跳过。**已初始化的库不会自动应用新增 SQL**，需要手动执行对应迁移文件。
- `migrations/001`–`008` 是**面向已有库的一次性增量脚本**，仓库中没有自动执行它们的代码，需按需用管理员账号通过 `psql` 手工执行（多数脚本写成可重复执行）；全新库无需再执行 —— 这些变更（含 008 的短信活动字段）已回写进 `init.sql`。
- 没有预置租户、用户或密码：工作空间由 `/login` 的注册流程创建（同时创建 owner 账号与个人空间）；seed 数据只有 `free/growth/business` 三个套餐和权限目录。邀请成员由 owner 在「团队与权限」中发起。

验证全新库初始化是否完整（不触碰现有库）：

```bash
# 在 postgres 容器内建临时库，把 init.sql 通过 stdin 灌入
docker compose exec -T postgres psql -U omnidesk -d omnidesk \
  -c "CREATE DATABASE omnidesk_verify;"
docker compose exec -T postgres psql -U omnidesk -d omnidesk_verify \
  -v ON_ERROR_STOP=1 -v app_db_user=omnidesk_app -v app_db_password=verify_temp_pass \
  -f - < migrations/init.sql
# 应输出大量 CREATE TABLE / GRANT，最后两行 INSERT 0 3 / INSERT 0 48（套餐与权限）
```

> 初始化脚本已在全新库上实测通过，覆盖 78 张业务表、73 张强制 RLS 表、默认套餐与权限。旧库如果缺少 006–008 的字段或 `account_workspaces` 的 `joined_at`，需要手工执行对应编号脚本。

### 3.5 本地开发启动

```bash
# 后端
docker compose up -d postgres redis minio
make init-db
make run

# 前端（另一个终端）
cd web && npm ci && npm run dev
```

前端开发服务器（Vite）默认监听 **5173**，把 `/api` 与 `/readyz` 代理到 `http://127.0.0.1:8080`；API 基址由 `VITE_API_BASE_URL` 覆盖，默认 `/api/v1`。注意与 Compose 的 Web 端口 3000 区分。

> 本地用 `make run` 直连基础设施时，`.env.example` 的 `REDIS_ADDR=127.0.0.1:6379` 与 Compose 宿主机映射的 **6380** 不一致，需把 `REDIS_ADDR` 改为 `127.0.0.1:6380`；容器内则由 Compose 自动覆盖为 `redis:6379`，不受影响。

---

## 4. 配置参考

### 4.1 环境变量分组

完整清单和默认值见 `.env.example`。按用途分组：

| 分组 | 关键变量 |
| --- | --- |
| 应用 | `APP_ENV` `APP_NAME` `APP_PORT` `LOG_LEVEL` |
| HTTP Server | `APP_READ_HEADER_TIMEOUT` `APP_READ_TIMEOUT` `APP_WRITE_TIMEOUT` `APP_IDLE_TIMEOUT` `APP_MAX_HEADER_BYTES` `APP_SHUTDOWN_TIMEOUT` |
| 数据库 | `POSTGRES_*`（初始化） `APP_DB_*`（API 运行账号） |
| Redis | `REDIS_ADDR` `REDIS_PASSWORD` `REDIS_DB` `REDIS_STREAM` `OUTBOX_POLL_INTERVAL` |
| 认证 | `JWT_SECRET` `JWT_ISSUER` `JWT_AUDIENCE` `JWT_ACCESS_TTL` `JWT_REFRESH_TTL` `APP_SECRET` |
| AI | `AI_CREDENTIALS_ENCRYPTION_KEY` `AI_WORKER_*` `AI_RUN_TIMEOUT` `WORKFLOW_WORKER_ENABLED` |
| 存储 | `S3_ENDPOINT` `S3_ACCESS_KEY` `S3_SECRET_KEY` `S3_BUCKET` `S3_REGION` `S3_USE_SSL` |
| 平台 / Web | `PLATFORM_ADMIN_API_KEY` `APP_WEB_URL` `PUBLIC_BASE_URL` `WEB_PORT` |
| 可选 | `METRICS_TOKEN` `SMTP_*` `BACKUP_DIR` `BACKUP_RETENTION_DAYS` |

营销渠道也可以通过页面「营销活动 → 渠道配置」创建，不必改环境变量；未指定渠道时邮件走环境变量 `SMTP_*` 默认配置。

### 4.2 关键约束

- `AI_CREDENTIALS_ENCRYPTION_KEY` 必须是 32 字节密钥（raw / 64 位 hex / base64 均可），一旦用于加密凭据就不可随意更换。
- `JWT_SECRET` 在**所有环境**都会校验：长度 ≥32 且不能是 `replace-with` / `change-me` 占位符；`JWT_ACCESS_TTL` 需在 1m–1h、`JWT_REFRESH_TTL` 在 1h–90d。
- `APP_ENV=production` 追加校验：平台管理员密钥 ≥32、数据库/Redis 密码各 ≥24 且非占位、加密密钥可解析、各 timeout ≥1s、`APP_MAX_HEADER_BYTES` ≥1024。
- 非法数字/时长/布尔值会被静默回退为默认值，不报错；排查配置时留意。
- API 连接数据库使用 `APP_DB_USER` / `APP_DB_PASSWORD`，不是初始化 Owner 账号；容器内 Redis 地址是 `redis:6379`，不是宿主机映射的 6380。
- Web 容器的 nginx 固定反向代理到 `api:8080`，**不要随意改 `APP_PORT`**，否则即使宿主机映射变了 Web 也会 502。
- `APP_SECRET` 与 `REDIS_PORT` 目前代码中未读取（保留兼容，无需配置）。

### 4.3 生产环境要求

生产环境必须：为不同用途生成独立强随机密钥，启用 HTTPS，仅暴露可信反向代理入口，数据库 / Redis 不对公网开放，`.env` 不入库并限制文件权限。

---

## 5. 第一次登录与工作空间

### 5.1 注册与登录

打开 `http://localhost:3000` 进入 `/login`：

- **登录**：输入邮箱 + 密码（后端登录接口还接受可选 `tenant_slug` 用于指定工作空间）。
- **注册**：点击底部「立即注册」，除邮箱密码外还需填写企业名称、企业标识（slug）、管理员姓名；注册会同时创建一个企业工作空间，你就是该空间的所有者（owner）。
- 未登录访问任意内部页面会跳转登录页，登录成功后自动回到原本想访问的页面。

会话保存在浏览器 `sessionStorage`（键名 `omnidesk-auth`），关闭标签页即失效；Token 过期时前端会尝试自动刷新，刷新失败则重新登录。

### 5.2 工作空间切换

侧栏顶部有工作空间下拉，可列出你所属的企业空间与个人空间。切换后会清空前端缓存并回到「工作概览」。

### 5.3 邀请成员

路径：**团队与协作 → 团队与权限 → 邀请成员**。两种方式：

1. **工作空间邀请链接**：选择加入后获得的角色（多选，至少 1 个，不能选 owner），生成链接。
2. **指定邮箱邀请**：填写邮箱、姓名、初始角色。

创建成功后出现「邀请已创建」面板：二维码、邀请链接、邀请令牌；有效期 72 小时且只能使用一次。被邀请人打开 `/accept-invitation?token=...`：

- 未登录：预览工作空间名与角色后，填写邮箱、姓名、密码（12–128 位）并确认，点击「接受邀请并加入」。
- 已登录：直接点「加入当前工作空间」。

邀请记录 Tab 可查看已发邀请、过期时间，并可撤销邀请。

### 5.4 角色与权限

系统内置 5 个角色：

| 角色 | 说明 |
| --- | --- |
| owner 所有者 | 拥有工作空间全部权限，可管理成员、账单与平台设置；**不可被停用或移除** |
| admin 管理员 | 日常运营，管理团队、会话、知识库与工作流 |
| supervisor 客服主管 | 查看会话、质检、坐席状态与绩效 |
| agent 客服坐席 | 处理分配给自己的会话、工单与客户资料 |
| viewer 只读成员 | 仅查看有权限的数据和报表，不能修改配置 |

在「角色与权限」Tab 可以创建自定义角色（代码形如 `support_lead`），并勾选 49 项细粒度权限。系统内置角色的权限不可修改；你只能授予自己拥有的权限。成员「分配角色」时不能分配 owner，所有者也不能被停用/移除。

---

## 6. 页面地图与截图导览

左侧菜单分四组，顶部面包屑显示当前页面。

| 分组 | 菜单 | 路径 | 一句话用途 |
| --- | --- | --- | --- |
| — | 工作概览 | `/` | 看客户、会话、工单、AI 的运营概况 |
| 客服工作台 | 会话收件箱 | `/inbox` | 实时接待客户会话、发消息、内部备注、快捷回复 |
| | 客服运营 | `/support` | 坐席状态/负载、团队、快捷回复、SLA 策略 |
| | AI 质检中心 | `/quality` | AI 生成质检报告、主管复核风险标记 |
| | 工单中心 | `/tickets` | 问题工单的创建、分派、状态流转与备注 |
| 客户与增长 | 客户管理 | `/customers` | 客户列表与档案入口 |
| | 客户运营 CRM | `/crm` | 生命周期、分群、跟进任务 |
| | 营销活动 | `/marketing` | 邮件/短信活动、模板、发送渠道 |
| 团队与协作 | 团队与权限 | `/team` | 成员、邀请、角色与权限 |
| | 知识库 / RAG | `/knowledge` | 文档上传、索引、检索测试 |
| | 渠道管理 | `/channels` | Web/API/WhatsApp/Telegram 接入 |
| | 自动化工作流 | `/workflows` | 事件触发 + 条件 + 动作自动执行 |
| 分析与配置 | 数据分析中心 | `/analytics` | 会话/渠道/坐席/AI/客户报表与导出 |
| | AI 模型配置 | `/ai` | 聊天/Embedding/Rerank 模型与 Prompt |
| | 套餐与用量 | `/billing` | 订阅、用量、账单（只读） |
| | 个人设置 | `/settings` | 头像、显示名、工作空间更名、改密码 |
| | SaaS 平台管理 | `/platform` | 平台管理员密钥进入，跨租户管理 |

另有 `/platform-admin` 为不带侧栏的独立平台管理入口；`/accept-invitation` 为邀请落地页。头像下拉中的「个人设置」项当前未绑定跳转，请从左侧菜单进入 `/settings`。

### 6.1 截图导览

下图按菜单分组展示各页面真实界面（1440×900 视口），可先整体扫一遍建立印象，再读第 7 章的具体操作说明。

**客服工作台**

| 会话收件箱 | 客服运营 |
| --- | --- |
| ![会话收件箱](docs/screenshots/02-inbox.png) | ![客服运营](docs/screenshots/03-support.png) |
| ![AI 质检中心](docs/screenshots/04-quality.png) | ![工单中心](docs/screenshots/05-tickets.png) |

**客户与增长**

| 客户管理 | 客户运营 CRM |
| --- | --- |
| ![客户管理](docs/screenshots/06-customers.png) | ![客户运营 CRM](docs/screenshots/07-crm.png) |
| **营销活动** | |
| ![营销活动](docs/screenshots/08-marketing.png) | |

**团队与协作**

| 团队与权限 | 知识库 / RAG |
| --- | --- |
| ![团队与权限](docs/screenshots/09-team.png) | ![知识库](docs/screenshots/10-knowledge.png) |
| ![渠道管理](docs/screenshots/11-channels.png) | ![自动化工作流](docs/screenshots/12-workflows.png) |

**分析与配置**

| 数据分析中心 | AI 模型配置 |
| --- | --- |
| ![数据分析](docs/screenshots/13-analytics.png) | ![AI 模型配置](docs/screenshots/14-ai.png) |
| ![套餐与用量](docs/screenshots/15-billing.png) | ![个人设置](docs/screenshots/16-settings.png) |
| ![SaaS 平台管理](docs/screenshots/17-platform.png) | ![工作概览](docs/screenshots/01-dashboard.png) |

> 截图来自本地演示工作空间 `habo`，数据为演示数据；不同权限账号看到的菜单和数据会不同。

---

## 7. 功能使用指南（按页面）

### 7.1 工作概览

![7.1 工作概览](docs/screenshots/01-dashboard.png)

路径 `/`。查看客户总数、近期会话、工单总览、AI 服务状态（按是否有已激活模型判断「已配置 / 待配置」）；「最近会话」展示前 6 条并可点「查看全部」跳到 `/inbox`；「平台能力」区展示 Eino、Redis Streams、RLS 等能力，并按 30 秒轮询 `/readyz`。

> 任一查询出错会提示「部分运营数据暂不可用」，通常是当前账号缺少对应模块权限。

### 7.2 客服工作台

#### 7.2.1 会话收件箱

![7.2.1 会话收件箱](docs/screenshots/02-inbox.png)

路径 `/inbox`，三栏式实时接待台：左侧会话列表，中间聊天区，右侧客户信息。

**常用操作**

- 筛选：状态（全部/开放/待处理/已解决/已关闭）、分配（全部/我的会话/未分配）、搜索客户或会话；列表每 15 秒刷新。
- 实时事件：通过 SSE 订阅会话事件，新消息自动刷新，断线后约 2.5 秒重连。
- 会话头操作：**接手会话**、**自动分配**、**分配坐席**（括号显示当前负载）、**AI 接待 / 人工接待**切换、**结束会话**（确认后释放接待容量）。
- 发消息：`Enter` 发送，`Shift + Enter` 换行；可附带 1 个附件（图片/PDF/DOCX/XLSX/TXT/CSV，最大 20 MB）。
- **内部备注**：切换到「内部备注」后发送，"不会发送给客户"，仅团队可见。
- **快捷回复**：下拉选择，或输入 `/` 唤起；`↑↓` 选择、`Enter` 替换、`Esc` 关闭。快捷回复在「客服运营 → 快捷回复」维护。
- 右栏：客户名/ID、状态、处理模式、优先级、可复制会话 ID、内部备注列表。

#### 7.2.2 客服运营

![7.2.2 客服运营](docs/screenshots/03-support.png)

路径 `/support`。顶部切换自身接待状态（在线接待 / 忙碌 / 暂时离开 / 离线），默认最大并发 5。8 项指标含开放会话、待处理、未分配、今日已解决、在线坐席、SLA 临近/超时、SLA 已超时、平均首次响应。

4 个 Tab：

- **坐席状态与负载**：状态、当前会话、今日解决、响应时长、最大并发、剩余容量。
- **团队**：创建团队（名称≤120）、管理成员（从 active 且未加入的成员中添加/移出）；团队会被工作流「分配到团队」引用。
- **快捷回复**：新增/归档；字段为标题、快捷指令（如 `/welcome`）、内容、可见范围（团队共享/仅自己）。
- **SLA 策略**：首次响应目标默认 900 秒，解决目标默认 86400 秒；可启用/设为默认，默认策略不提供删除。

#### 7.2.3 AI 质检中心

![7.2.3 AI 质检中心](docs/screenshots/04-quality.png)

路径 `/quality`。输入会话 UUID，点「分析会话并生成质检报告」（至少 2 条文本消息），分析需求理解、礼貌表达、准确性、流程合规、问题解决，使用当前租户默认聊天模型。

- 评分标准：需求理解 25% / 沟通礼貌 25% / 解决能力 30% / 流程合规 20%，权重之和必须为 100%。
- 记录表：<70 分标红，≥90 分标绿；详情抽屉可处理风险标记（严重度低/中/高/严重，状态待处理/已解决/已忽略）。
- > **重要**：AI 评分仅辅助质检，不应单独作为员工处罚或绩效结论，主管应结合完整上下文复核。

#### 7.2.4 工单中心

![7.2.4 工单中心](docs/screenshots/05-tickets.png)

路径 `/tickets`。新建工单：关联客户、主题、问题描述、优先级（低/普通/高/紧急，默认普通）。列表可直接改状态（待处理/等待中/处理中/已解决/已关闭）。详情抽屉含基本信息、问题描述、处理备注（可勾选「内部备注」仅团队可见）。

> 已关闭工单信息锁定，不可再修改。

### 7.3 客户与增长

#### 7.3.1 客户管理与客户档案

![7.3.1 客户管理与客户档案](docs/screenshots/06-customers.png)

客户管理 `/customers`：按姓名/邮箱/电话搜索，每页 20 条；「新增客户」填姓名、邮箱、电话；「查看档案」进入 `/customers/:customerID`。

客户档案页头可改生命周期阶段、改负责人、打开会话收件箱、编辑资料。6 个 Tab：

| Tab | 能做什么 |
| --- | --- |
| 客户动态 | 时间线查看事件标题、类型、操作者、时间 |
| 联系方式 | 添加邮箱/电话/其他，设为主要、删除 |
| 渠道身份 | 关联渠道身份（选渠道 + 外部 ID），解除关联 |
| 客户标签 | 移除/新建（名称≤64、颜色、说明≤255）/添加标签 |
| 内部备注 | 添加仅内部团队可见的备注（≤20000 字） |
| 自定义属性 | 添加键 / JSON 值；字符串必须加双引号 |

#### 7.3.2 客户运营 CRM

![7.3.2 客户运营 CRM](docs/screenshots/07-crm.png)

路径 `/crm`。统计 5 个生命周期阶段数量、逾期跟进、近 30 天互动客户、重复联系客户。

**分群是营销活动的受众来源**。创建分群条件：名称、说明、客户阶段、邮箱有无、客户标签、最近多少天新增、多少天未联系（0–3650）。

- 分群按保存条件自动匹配客户；
- 手工加入的客户即使不满足条件也立即出现在分群中；
- 手工移除的客户即使仍符合条件也不会再回来；
- 归档后保留记录，但不再参与匹配。

**跟进任务**：新建填客户、事项（≤180 字）、说明、负责人、优先级（低/普通/高/紧急）、提醒时间；操作「开始跟进」「完成」。生命周期 Tab 展示各阶段占比。

> 建议顺序：先在客户档案打标签 → 在 CRM 建分群 → 在营销活动里选择该分群作为受众。

### 7.4 团队与协作

#### 7.4.1 知识库 / RAG

![7.4.1 知识库 / RAG](docs/screenshots/10-knowledge.png)

路径 `/knowledge`。创建知识库，上传文档后系统生成向量并索引；检索测试输入问题查看召回片段与得分（混合召回 + Rerank）。

- 「恢复版本」会创建新版本并重新索引，**不会删除后续版本**；
- 删除文档会同时删除向量和待处理任务；
- 停用知识库后文档及历史记录保留，但不再参与检索。

> 要真正用于 AI 接待，需先在「AI 模型配置」配好 Embedding / Rerank / 聊天模型。

#### 7.4.2 渠道管理

![7.4.2 渠道管理](docs/screenshots/11-channels.png)

路径 `/channels`。新建渠道：名称、类型（Web Widget / Server API / WhatsApp Cloud API / Telegram Bot）、允许访问的域名。

- **Web 渠道必须至少配置一个允许域名**，且必须是完整 Origin（含 `https://`，不含路径）。
- 行操作按类型分流：Web → 组件设置/安装代码；WhatsApp/Telegram → 配置集成；API → 无。
- **组件设置**：标题（≤40）、副标题（≤80）、欢迎语（≤500）、主题色、位置（右下角/左下角）。
- **安装代码**：`<script>` 标签需放到网站 `</body>` 前；可打开预览、复制代码。组件使用访客专用 Token，不会暴露管理员 JWT 或集成密钥。
- **配置集成**：WhatsApp 填 Access Token、Phone Number ID、App Secret、Verify Token；Telegram 填 Bot Token、Webhook Secret；点击「加密保存」，密钥不回显。

#### 7.4.3 自动化工作流

![7.4.3 自动化工作流](docs/screenshots/12-workflows.png)

路径 `/workflows`。用事件触发 + 条件 + 动作自动执行重复客服操作。

- **8 种触发器**：会话创建、收到消息、消息入队、状态变化、优先级变化、分配坐席、取消分配、会话转接。
- **9 个条件字段**：会话状态/优先级/接待模式/是否分配、客户邮箱、渠道类型、消息内容、消息发送者、事件类型；8 种操作符（等于/不等于/大于/大于等于/小于/小于等于/包含/属于列表）。所有条件同时满足才执行。
- **7 种动作**（按顺序执行）：设置优先级（0–5）、设置状态、切换 AI/人工、分配到团队、自动分配给在线坐席、添加客户标签、更新客户生命周期。
- 运行记录可查看事件、状态（succeeded/failed/skipped/处理中）、尝试次数、错误详情；失败可「重试」。

> 安全边界：**工作流不会自动向客户发送消息**，只执行上述内部动作；配置无需写代码或 JSON。

### 7.5 分析与配置

#### 7.5.1 数据分析中心

![7.5.1 数据分析中心](docs/screenshots/13-analytics.png)

路径 `/analytics`。近 7/30/90 天预设或自定义起止日期；KPI 含新增会话、已解决会话、消息总量、AI Tokens（含调用次数），次级含处理中、平均首次响应、AI 平均延迟。

5 个 Tab：趋势分析、渠道分析、坐席绩效、AI 用量、客户分析（趋势按 UTC 日期统计）。「保存报表视图」会记录当前日期范围，点击 Tag 恢复并跳转；「CSV 导出」支持会话明细/渠道表现/坐席绩效/AI 用量。

> 权限不足需 `analytics.read`。

#### 7.5.2 AI 模型配置

![7.5.2 AI 模型配置](docs/screenshots/14-ai.png)

路径 `/ai`。配置驱动 AI 接待、知识库检索和质检的模型。

- Provider：`openai / openai-compatible / deepseek / qwen / moonshot / openrouter / cohere / ollama`。
- 用途：Embedding / Rerank / 对话生成（chat）。操作：编辑、连接测试（仅 chat）、删除。
- 编辑时 API Key **留空表示不修改现有密钥**，Provider 与用途不可更改；删除提示「停用后不会再被 AI Worker 选为默认模型」。
- **Prompt 版本**：修改已激活版本会生成新草稿版本，需重新激活才生效。

#### 7.5.3 套餐与用量

![7.5.3 套餐与用量](docs/screenshots/15-billing.png)

路径 `/billing`，只读页面：当前套餐、状态、用量明细、可用套餐、账单记录（金额按分转元）。

#### 7.5.4 个人设置

![7.5.4 个人设置](docs/screenshots/16-settings.png)

路径 `/settings`。选预设颜色头像或上传本地图片（base64）、修改显示名称（≤128）、「更名工作空间」（≤128）、修改密码（当前密码 + 新密码至少 12 位，成功后退出登录）。

#### 7.5.5 SaaS 平台管理

![7.5.5 SaaS 平台管理](docs/screenshots/17-platform.png)

路径 `/platform` 或独立入口 `/platform-admin`。平台方跨租户管理，不是租户管理员功能。

- 进入需要 `PLATFORM_ADMIN_API_KEY`，独立于租户登录；密钥只保存在当前页面内存中，刷新需重新输入。
- 页面警告：请仅在受信任的管理设备和 HTTPS 环境中使用，不要将平台密钥分享给租户用户。
- 能力：总览指标、租户搜索与状态/套餐管理、用量抽屉、可用套餐表、平台审计日志；可「退出平台管理」「刷新」。

---

## 8. 营销活动完整实操

![营销活动页面](docs/screenshots/08-marketing.png)

营销页有三个 Tab：**营销活动**、**营销模板**、**渠道配置**。

页面顶部提示：邮件按邮箱地址发送、短信按手机号发送；活动未指定渠道时使用默认渠道（环境变量或已设为默认的 SMTP 渠道）；**邮件退订仍然生效**。

### 8.1 配置发送渠道

「渠道配置」Tab → 新建渠道配置：

**公共字段**：配置名称（必填）、渠道类型（邮件 SMTP / 短信）、服务商（邮件仅 SMTP；短信可选阿里云 aliyun / 腾讯云 tencent / Twilio / 自定义 HTTP 网关 custom）。渠道类型编辑时不可更改。

**邮件字段**

| 字段 | 说明 |
| --- | --- |
| host | SMTP 主机，例如 `smtp.qq.com` |
| port | 端口，例如 `587` |
| from | 发件人，例如 `OmniDesk <your-account@example.com>` |
| user | 用户名，一般为邮箱地址；留空表示匿名发送 |
| password | 密码/授权码；**编辑时留空表示沿用原密码** |

**短信字段**

| 字段 | 说明 |
| --- | --- |
| access_key_id | Access Key ID（新建必填） |
| access_key_secret | Access Key Secret；编辑留空表示沿用原密钥 |
| sign_name | 短信签名 |
| template_code | 短信模板 CODE |
| app_id | 腾讯云 SmsSdkAppId，仅腾讯云显示 |
| sender | 发送号码；Twilio 号码，留空则使用短信签名 |
| region | 地域，可选，例如 `cn-hangzhou` |
| endpoint | 接口地址；自定义 HTTP 网关时必填 |

**默认渠道规则**

- 「默认发送配置」卡片展示当前默认的主机/端口/用户名/密码状态（只显示「已配置/未配置」，不回显）/发件人。
- 邮件渠道可「设为默认」/「取消默认」，也可「恢复环境变量」作为默认。
- 删除渠道不可恢复；若活动指定了该渠道，会回退到默认配置。

### 8.2 创建营销模板

「营销模板」Tab 字段：名称（≤160）、分类（通用/公告/促销/新客户引导/客户维护）、渠道（邮件/短信）、发送渠道 provider、主题或内部标题、正文。

- 模板**保存渠道选择**，用模板创建活动时会自动带入。
- 邮件模板正文用富文本编辑器；短信模板是纯文本框。
- 列表操作：「编辑」「删除（不可恢复）」「用于新活动」（把模板字段灌入创建弹窗并带入模板名）。

### 8.3 创建活动与正文编辑

右上「创建活动」字段：

| 字段 | 说明 |
| --- | --- |
| 活动名称 | 必填，≤160，例如「11 月客户产品更新通知」 |
| 使用营销模板 | 可选；选择后自动带入渠道、主题、正文、provider |
| 发送渠道 | 邮件 / 短信；切换会清空 provider |
| 邮件主题 / 活动标题 | 邮件时为收件人看到的主题（≤240）；短信时只是内部标识 |
| 发送渠道 provider | 邮件可留空走默认；短信从已配置短信渠道中选择 |
| 目标客户分群 | 来自 `/crm` 的分群；不选则面向所有符合条件的客户 |
| 正文 | 邮件用富文本；短信用纯文本 |

**邮件富文本编辑器能力**：正文/标题 1/2/3、加粗/斜体/下划线/删除线/行内代码、左中右对齐、有序/无序列表、引用、分割线、链接（留空取消链接）、外链图片、3×3 表格、清除格式、撤销/重做。

> 图片只接受**可公开访问的外链地址**：邮件客户端通常不显示本地/鉴权图片。编辑器会自动生成对应的纯文本正文，用于邮件的 text/plain 部分，无需重复填写。

短信正文为纯文本，按手机号发送，不追踪打开/点击。

### 8.4 准备受众与发送

活动列表的行操作按状态出现：

| 状态 | 可用操作 |
| --- | --- |
| 草稿 | 生成受众 → 提示「受众已准备：N 位客户」 |
| 待发送 / 已暂停 | 定时发送（只能选未来时间） |
| 待发送 / 发送中 / 定时发送 | 暂停 |
| 已暂停 | 恢复 |
| 待发送 / 发送中 / 已暂停 | 立即发送下一批 → 返回「本批发送 X，失败 Y，剩余 Z」 |
| 任意 | 详情 |

推荐顺序：`创建活动 → 生成受众 → （可选）定时发送 → 立即发送下一批 / 等待定时执行 → 详情看统计`。

### 8.5 统计口径与排查

列表列：活动名称+主题、状态、渠道类型、发送渠道、目标人数、成功、失败、打开、点击。详情抽屉含排队/成功/失败/打开/点击/抑制统计、正文预览、收件人发送记录（最多 200 条，含邮箱或手机号、状态、尝试次数、错误、发送时间；邮件额外显示打开/点击时间）。

- 累计打开只统计非短信活动；短信的打开/点击显示 `—`。
- 抑制（suppressed）计入统计但不展示在页头指标卡。
- 邮件退订仍然生效，已退订地址会被抑制。
- 邮件进垃圾箱：检查 SPF/DKIM/DMARC、发件域名信誉、正文外链图片与链接；本地地址不会写入邮件（`PUBLIC_BASE_URL` 本地值被忽略）。
- 短信失败：检查渠道签名/模板 CODE/App ID/密钥；腾讯云需 `app_id`，自定义网关需 `endpoint`。

---

## 9. 常见使用场景串联

| 场景 | 操作路径 |
| --- | --- |
| 新客服上线 | 团队与权限 → 邀请成员 → 分配 agent 角色 → 客服运营 → 设在线接待状态 |
| 接入官网客服 | 渠道管理 → 创建 Web 渠道（填 Origin）→ 组件设置 → 安装代码贴到网站 `</body>` 前 |
| 让 AI 回答公司知识 | AI 模型配置 → 配 chat/embedding/rerank 模型 → 知识库 → 上传文档并索引 → 收件箱切 AI 接待 |
| 自动分派 + 打标签 | 客服运营 → 建团队、快捷回复 → 客户档案 → 建标签 → 工作流 → 配置触发器/条件/动作 |
| 做一次邮件营销 | CRM → 建分群 → 营销 → 渠道配置（SMTP 或默认）→ 模板（可选）→ 创建活动 → 生成受众 → 发送 → 详情看打开点击 |
| 做一次短信营销 | 营销 → 渠道配置（短信服务商）→ 模板（可选，纯文本）→ 创建活动（短信）→ 生成受众 → 发送 → 详情看成功/失败（无打开点击） |
| 投诉会话复盘 | 工单中心 → 建工单并关联客户 → 会话收件箱 → 内部备注记录处理 → 质检中心 → 分析会话并复核风险标记 |
| 月底出报表 | 数据分析中心 → 选时间范围 → 切 Tab 看趋势/渠道/坐席/AI/客户 → 保存视图 → CSV 导出 |
| 平台方巡检租户 | `/platform-admin` → 输入平台管理员密钥 → 查看总览/租户/套餐/审计 |

---

## 10. 开发、测试与运维命令

| 命令 | 用途 |
| --- | --- |
| `make up` / `down` / `logs` | 启动 / 停止 / 查看基础设施容器 |
| `make init-db` / `db-status` | 初始化数据库 / 查看初始化状态 |
| `make run` / `build` | 本地运行 / 编译到 `bin/omnidesk-api` |
| `make test` | `go test ./...` |
| `make check` | gofmt + go vet + go test，提交前自检 |
| `./scripts/check.sh` | 同上，CI 风格全量检查 |
| `make gen` | 重新生成 `internal/model/query/` |
| `make backup` | 创建数据库备份 |
| `./scripts/backup-db.sh` | 同上，可用 `BACKUP_DIR`、`BACKUP_RETENTION_DAYS` 覆盖 |
| `CONFIRM_RESTORE=YES ./scripts/restore-db.sh <dump>` | 恢复备份（破坏性，需先停 API / Worker 并另做备份） |
| `npm --prefix web run build` | 前端类型检查 + 生产构建 |

脚本共享 `scripts/common.sh` 中的路径与日志约定；`scripts/init-db.sh` 单独挂载进初始化容器，保持自包含。

---

## 11. 监控与健康检查

| 端点 | 用途 |
| --- | --- |
| `/healthz` | 进程存活 |
| `/readyz` | PostgreSQL 与 Redis 就绪 |
| `/metrics` | Prometheus 文本格式指标（按方法、路由、状态码聚合） |

```bash
curl --fail http://127.0.0.1:8080/healthz
curl --fail http://127.0.0.1:8080/readyz
curl -H "Authorization: Bearer $METRICS_TOKEN" http://127.0.0.1:8080/metrics
```

指标为进程本地计数，重启后清零；多副本需统一采集聚合。指标不包含租户 ID、用户 ID、请求正文或查询字符串。`/metrics` 不应无保护地暴露到公网。

日志排查使用 `docker compose logs --tail=200 api postgres redis web`，按路径、状态码、`request_id` 和数据库错误定位；分享日志前删除 Token、密码、邮箱等敏感信息。

---

## 12. 备份与恢复

```bash
make backup
# 或：BACKUP_DIR=./backups BACKUP_RETENTION_DAYS=14 ./scripts/backup-db.sh
```

脚本生成 PostgreSQL custom-format dump，目录权限 700、文件权限 600，默认保留 14 天。恢复前先停止 API / Worker 并为当前库再做一份备份：

```bash
CONFIRM_RESTORE=YES ./scripts/restore-db.sh ./backups/<backup>.dump
```

生产建议每日备份、加密复制到异机、定期恢复演练，并明确 RPO / RTO。当前脚本只备份 PostgreSQL，SeaweedFS 附件需单独制定备份策略；定时任务需运维自行配置。

---

## 13. 生产上线清单与已知边界

- [ ] 域名与 HTTPS 正常，仅反向代理对公网开放
- [ ] 生产密钥全部替换，`.env` 不入库
- [ ] `docker compose config`、`make check`、前端 build 通过
- [ ] 数据库初始化完成，登录 / 刷新 / 登出、多租户隔离验证通过
- [ ] AI 模型与知识库检索、SMTP / 短信测试发送（如启用）验证通过
- [ ] 平台管理员权限、健康检查与指标采集正常
- [ ] 备份恢复演练、Worker 重启与任务恢复路径已验证

已知边界：限流为单 API 进程内存固定窗口（多副本需共享限流或边缘 WAF）；指标重启清零；无内置托管监控；备份不含对象存储；生产环境仍需实际验证 TLS、邮件投递、渠道 Webhook 签名与告警流程。

---

## 14. 故障排查

| 现象 | 排查顺序 |
| --- | --- |
| 页面打不开 | `docker compose ps`；检查 3000/8080 端口占用；查看 `web` / `api` 日志 |
| Web 返回 502 | 确认没有改动 `APP_PORT`（nginx 固定代理 `api:8080`）；查看 `api` 是否 healthy |
| 备份/恢复/`make init-db` 报 Docker 连接错误 | 这些脚本调用本机 `docker compose`，需宿主机可访问 Docker daemon；Compose 本身不挂载 `docker.sock` |
| API 启动失败 | `docker compose config`；`.env` 是否缺变量或仍是占位符；PostgreSQL / Redis 健康；数据库账号密码；加密密钥格式 |
| 初始化失败 / 新增 SQL 未生效 | 查看 `init-db` / `postgres` 日志；初始化在单事务内回滚；已初始化的库不会自动应用新迁移，需手动执行 |
| 登录 401 | 租户标识 / 邮箱 / 密码；Access / Refresh Token 状态；租户是否被暂停；前端缓存 |
| 平台控制台不可用 | `PLATFORM_ADMIN_API_KEY` 是否与容器环境一致；修改 `.env` 后是否重建 API；数据库函数与运行账号权限 |
| Redis 连接失败 | 容器内应连 `redis:6379`，不是宿主机 6380；查看 `redis` 日志 |
| 知识库索引/附件上传失败 | 对象存储服务名是 `minio` 但实现为 SeaweedFS，它没有 healthcheck；查 `minio` 日志与 `S3_*` 配置 |
| 知识库索引未完成 | Worker 运行状态；Redis；文档解析；对象存储；任务积压或重试 |
| 收件箱消息不更新 | SSE 断线会自动重连；确认网络未拦截长连接；列表另有 10–15 秒轮询兜底 |
| Web Widget 不能接入 | 创建渠道时填的 Origin 是否与网站完全一致（含 `https://`，不含路径）；安装代码是否在 `</body>` 前 |
| AI 不回复 / 质检无响应 | `/ai` 是否有已激活默认 chat 模型、连接测试是否通过；质检要求会话至少 2 条文本消息；知识库检索需 Embedding/Rerank 模型 |
| 营销邮件进垃圾箱 | 检查 SPF/DKIM/DMARC、发件域名信誉、正文外链图片与链接 |
| 短信发送失败 | 检查签名/模板 CODE/App ID/密钥；腾讯云需 `app_id`；自定义网关需 `endpoint` |
| 短信活动没有打开/点击数据 | 正常：短信无法追踪打开，列表显示 `—` |
| 渠道密钥保存后看不到明文 | 正常：凭据加密存储且永不回显；编辑时留空表示沿用原值 |
| 数据异常 / 租户串数据 | 系统使用 PostgreSQL RLS + 事务内 `app.tenant_id`，确认没有绕过应用直连数据库 |

---

## 15. 安全提醒

1. 不提交真实 `.env`、JWT、平台管理员密钥、数据库 / SMTP / 短信密钥或模型 API Key。
2. 不用 `docker compose down -v` 做普通重启，它会删除数据卷。
3. 不在未备份当前数据库时执行恢复。
4. 不把 PostgreSQL、Redis 或 API 直接暴露到公网，不把平台管理员密钥交给租户用户。
5. 不把开发环境的 `localhost` 地址当作生产公开地址；上线前必须在目标环境完成验收。
