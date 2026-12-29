<div align="center">

# ✦ 天机 · 观星阁（Tianji-Go）

**东方命理美学 × 纯 Go 零 CGO 精准历法引擎 × OpenAI 兼容流式大模型**

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Zero CGO](https://img.shields.io/badge/Build-Zero%20CGO%20Single%20Binary-D4AF37?style=flat-square)](./Dockerfile)
[![Storage](https://img.shields.io/badge/DB-SQLite%20%2F%20PostgreSQL-4169E1?style=flat-square)](./internal/store)
[![License](https://img.shields.io/badge/License-MITNC--1.1-B83226?style=flat-square)](./LICENSE)

**简体中文** | [English](./README_EN.md)

</div>

---

> 一款采用**新中式暗黑鎏金美学**构建的全栈东方命理与传统文化探索 Web 应用。单二进制零外部运行依赖、全端响应式适配（PC / 手机端），支持**纯算法 0 秒秒出排盘/评分/签图**与**按需 AI 大师深度流式精批**。

---

## ✦ 界面预览

<div align="center">
  <img src="./docs/screenshots/home.png" alt="观星阁首页 · 八字精批与我的档案" width="88%" />
  <p><sub>首页「✦ 命理星象」· 八字真太阳时排盘、一句话智能填表与跨模块「我的档案」一键回填</sub></p>
</div>

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./docs/screenshots/star-xiu.png" alt="二十八星宿与双人宿曜关系" />
      <sub><b>❂ 二十八星宿 · 双人宿曜关系</b>（荣亲 / 安坏 / 危成 / 业胎纯算法秒出）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./docs/screenshots/tarot.png" alt="韦特塔罗 3D 鎏金选牌" />
      <sub><b>☽ 韦特塔罗 · 3D 鎏金翻牌</b>（支持自由反悔重选与单张每日指引）</sub>
    </td>
  </tr>
</table>

---

## ✦ 核心功能矩阵

全站 14 项玩法收纳于 4 大极简主导航，兼顾专业深度与轻量趣味：

| 主板块 | 子玩法 | 核心亮点 |
| :--- | :--- | :--- |
| **✦ 命理星象** | **八字精批** | 1900–2100 公农历互转、天文太阳黄经精确节气、35 城真太阳时经度校准、时辰不详三柱推演、大运/神煞/十神/纳音、2026/2027 流年与流月聚焦 |
| | **十二星座** | 太阳星座全析、今日/本周/本月/年度周期切换、支持勾选「结合八字双维融合印证」 |
| | **姓名测分** | 五格剖象 + 三才五行 + 81 数理秒出评分（支持男名/女名/中性网名），低于 75 分自动附改字微调建议 |
| | **本命星宿** | 东方二十八星宿与四象神兽底色；内置**双人二十七宿关系**（命之星 / 荣亲 / 友衰 / 安坏 / 危成 / 业胎及远中近距离） |
| **❖ 缘分合盘** | **八字合盘** | 日主五合、配偶宫合冲、喜用五行互补与生肖量化评估，支持「相亲初识」「前任复合」及专属链接邀 TA 来测 |
| | **星座配对** | 双方生日自动匹配星座，四象磁场量化契合度 + 专属邀请链接 |
| | **姓名速配** | 2 秒纯算法测缘分值、甜蜜度 / 吵架指数 / 偏宠倾向进度条，支持随机匹配历史名人 |
| **☾ 占卜问事** | **韦特塔罗** | 3D 鎏金翻牌（支持反悔重选）、三张时间之流 / 单张每日指引切换、时间范围限定 |
| | **周易起卦** | 三枚古铜钱摇卦动画，支持时间起卦与**梅花易数报数起卦**，精确推演本卦/互卦/变卦与体用生克 |
| | **万能号码** | 手机号 / QQ 号 / 车牌号 / 幸运数字 81 数理 + 八星磁场 + 河图五行，支持 **2~4 号横向 PK 选优**与喜用五行匹配 |
| | **周公解梦** | 传统解梦意象 × 现代潜意识分析，结合 5 种醒来情绪（含「反复梦到」）深度破译 |
| **✧ 灵签趣玩** | **观星灵签** | 摇签筒动画 + 手机摇一摇抽签，按祈福方向深度解签 |
| | **答案之书** | 暗金宣纸翻页显字 + 所求方向快捷标签 + 按需 AI 深解 |
| | **今日好运盲盒** | 0 输入秒开今日好运关键词与开运 BGM，**连续打卡满 7 天解锁「鎏金大吉」限定签框** |

### 跨模块体验与工程亮点
- **我的档案一键填表**：本地保存 1~3 位常用人档案（姓名/性别/生辰/城市/手机号），全站各面板一点即填。
- **高清古风签图 & 自适应长图**：全部模块支持生成 750×1280 暗黑鎏金签图（附扫码测同款二维码与朋友圈配文），长图按需懒加载 `share-card.js`，手机长按即可保存。
- **多轮追问 & 五行赐名**：绑定当前命盘上下文深度追问；支持艺名/正式名/店铺品牌起名、单双字与禁用字避讳。
- **生产级健壮架构**：
  - **主备大模型自动容灾**（`LLM_FALLBACK_*`）+ 30 分钟确定性排盘缓存 + **并发 `singleflight` 去重防重复扣费**；
  - **移动端 SSE 断线自动无损续读**（`/api/record/reply`）；
  - **无状态 HMAC-SHA256 管理员鉴权**（云端重启免重登）+ 5 次输错锁定防爆破；
  - **异步微攒批访问日志**、国内三源高精度 IP 归属地、IP 防刷限流、优雅停机、全局 Panic 恢复与 `?v=` 不可变强缓存；
  - **可视化管理后台 (`/admin`)**：近 7 日测算趋势图、AI 成功率、好评率统计、批量删除与防公式注入 CSV 导出。

---

## ✦ 项目架构

```text
tianji-go/
├── cmd/server/                 # 程序入口与优雅停机
├── internal/
│   ├── bazi/                   # 纯 Go 零依赖历法、八字、合盘、星座、塔罗、梅花易数、号码/姓名/星宿引擎
│   ├── prompt/                 # 分模块结构化 AI 提示词构建器
│   ├── llm/                    # OpenAI 兼容 SSE 流式客户端与主备容灾切换
│   ├── store/                  # SQLite（纯 Go 零 CGO）与 PostgreSQL 双引擎持久化
│   └── server/                 # 模块化 HTTP 服务（server / handler_mingli / handler_fun / handler_admin / sse / cache / ratelimit / middleware）
├── fortune-teller-skill/       # 东方命理与术数参考知识库（八字/十神/神煞/合盘/星座/塔罗/号码/姓名/星宿）
├── web/                        # 内嵌静态前端（index.html / admin.html / ui-widgets.js / app.js / 懒加载 share-card.js）
├── scripts/check.ps1           # 发布校验门禁（go vet + go test + DOM ID 核对 + JS 语法检查）
└── Dockerfile                  # 多阶段构建极简生产镜像
```

---

## ✦ 快速运行

### 1. 配置环境变量

复制 `.env.example` 为 `.env` 并填入配置（未配置 API Key 时仍可免费体验全部纯算法排盘、评分与签图）：

```env
PORT=1901
LLM_BASE_URL=https://api.deepseek.com/v1
LLM_API_KEY=sk-your-api-key
LLM_MODEL=deepseek-chat

# 可选：备用大模型自动容灾
# LLM_FALLBACK_BASE_URL=
# LLM_FALLBACK_API_KEY=
# LLM_FALLBACK_MODEL=

# 存储：配置 DATABASE_URL 自动启用 PostgreSQL，留空自动回退本地 SQLite
DB_PATH=data/fortune.db
# DATABASE_URL=postgres://user:pass@host/dbname?sslmode=require

ADMIN_USERNAME=admin
ADMIN_PASSWORD=your-strong-password
```

### 2. 本地启动与测试

```bash
# 启动服务
go run ./cmd/server

# 运行后端单元测试
go test -v ./...

# Windows 一键发布前全量校验（go vet + go test + DOM ID 校验 + JS 语法校验）
powershell -ExecutionPolicy Bypass -File scripts/check.ps1
```

- 前台体验：`http://localhost:1901`
- 管理后台：`http://localhost:1901/admin`

---

## ✦ 免费部署方案

### 方案一：Render + Neon 云端免费部署（免信用卡，自动 HTTPS）

项目内置多阶段 [Dockerfile](./Dockerfile)，可直接通过 [Render](https://render.com)（免费 Web Service）+ [Neon](https://neon.tech)（免费 Serverless PostgreSQL）持久化部署：

1. 在 Render 点击 **New + → Web Service**，选择仓库 **`time2045/tianji-go`**，Runtime 选择 **Docker**。
2. 在 **Environment Variables** 中填入 `PORT=1901`、`DATABASE_URL`、`LLM_*`、`ADMIN_USERNAME`、`ADMIN_PASSWORD`。
3. 点击 **Deploy Web Service** 即可获得公网 HTTPS 访问地址，重启或休眠均不丢失任何记录与管理员登录态。

### 方案二：Cloudflare Tunnel 本机零休眠穿透

本机启动服务后，一行命令即可将 `localhost:1901` 安全映射为公网 HTTPS：

```bash
cloudflared tunnel --url http://localhost:1901
```

---

## ✦ 开源协议（License）

本项目采用 **[MIT + No Capture License (MITNC-1.1)](./LICENSE)**（SPDX: `LicenseRef-MITNC-1.1`）发布。使用、修改或分发本项目前，请完整阅读根目录的 [LICENSE](./LICENSE) 文件。

> **免责声明**：本项目所有命理、星象与易学推演均基于中国传统文化与娱乐算法，仅供自我探索与文化交流参考，请理性看待。
