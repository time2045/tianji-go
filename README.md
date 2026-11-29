# 天机 · 观星阁（Tianji-Go）

一款基于 **Go 零 CGO 单二进制 + 纯标准库精准历法引擎 + SQLite + OpenAI 兼容流式大模型** 构建的东方命理与传统文化 Web 应用，采用新中式暗黑鎏金美学，完美适配手机端与电脑端。

## 核心功能

- **✦ 个人八字精批**：1900–2100 公农历互转与天文太阳黄经精确节气排盘（支持「时辰不详 · 三柱推演」），完整计算四柱、藏干、十神、60 甲子纳音、旬空、五行加权能量、神煞与大运，覆盖 8 大细分专项。
- **❖ 双人缘分合盘**：从日主五合/相生、日支配偶宫合冲、五行喜用互补与生肖维度量化评估契合度。
- **☯ 周易起卦（梅花易数）**：无需生辰，支持心念时间起卦与报数起卦，精准推演六十四卦本卦、互卦、变卦、动爻与体用生克。
- **✧ 观星灵签**：诚心摇签抽取古风灵签并结合所问之事深度解签。
- **📅 每日运势 & 五行赐名**：自动结合今日流日干支生成今日运势与开运日签；结合八字喜用神推荐佳名/艺名。
- **🖼️ 高清古风签图 & 长图导出**：支持一键导出命理签、合盘签、日签、卦象签、灵签及自适应高度的深度解读/追问长图（支持表格排版，手机长按即可保存）。
- **⚡ 实用效率工具**：一句话智能填表、浏览器本地历史命盘存档、实时推演状态/耗时/字数监控、大师多轮追问与 SQLite 访问记录后台（`/admin`）。

## 快速运行

1. 复制 `.env.example` 为 `.env` 并填入大模型配置：

```env
PORT=1901
LLM_BASE_URL=https://api.deepseek.com/v1
LLM_API_KEY=sk-your-api-key
LLM_MODEL=deepseek-chat
DB_PATH=data/fortune.db
ADMIN_PASSWORD=your-strong-password
```

2. 启动服务：

```bash
go run ./cmd/server
```

- 前台地址：`http://localhost:1901`
- 管理后台：`http://localhost:1901/admin`

## 免费部署方案

### 方案一：Render 云端免费部署（免信用卡，自动 HTTPS）

项目内置多阶段 [Dockerfile](./Dockerfile)，可直接通过老牌云平台 [Render](https://render.com) 免费部署（每月 750 小时、512MB 内存）：

1. 使用 GitHub 登录 [render.com](https://render.com)，点击 **New + → Web Service**。
2. 选择本仓库 **`time2045/tianji-go`**，**Language / Runtime** 选择 **Docker**，**Instance Type** 选择 **Free**。
3. 在 **Environment Variables** 中添加以下环境变量：
   ```env
   PORT=1901
   DATABASE_URL=你的Neon或Supabase免费PostgreSQL连接串（重启永不丢数据）
   LLM_BASE_URL=https://api.deepseek.com/v1
   LLM_API_KEY=你的API密钥
   LLM_MODEL=deepseek-chat
   ADMIN_PASSWORD=设置你的后台管理密码
   ```
4. 点击 **Deploy Web Service**，构建完成后即可通过分配的 `https://xxx.onrender.com` 访问前台与 `/admin` 后台。

> 说明：配置 `DATABASE_URL`（如免费 [Neon](https://neon.tech) / [Supabase](https://supabase.com)）后，所有后台记录永久保存在云端 PostgreSQL，Render 休眠或重启均不会丢失数据；未配置 `DATABASE_URL` 时自动回退为本地 SQLite。

### 方案二：Cloudflare Tunnel 本机免费穿透（不休眠、SQLite 永不丢失）

如果你希望 0 休眠、SQLite 记录永久保存在本机硬盘，只需在本机启动服务（默认监听 `1901` 端口）后，使用 Cloudflare 官方免费的 `cloudflared` 一行命令即可获得公网 HTTPS 临时/固定域名：

```bash
cloudflared tunnel --url http://localhost:1901
```

> 免责声明：所有命理与易学推演基于中国传统文化，仅供自我探索与文化娱乐交流参考。
