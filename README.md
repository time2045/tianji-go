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

## Zeabur 一键部署（推荐，免信用卡）

项目内置多阶段 [Dockerfile](./Dockerfile)，可直接通过 [Zeabur](https://zeabur.com) 一键部署：

1. 使用 GitHub 账号登录 [zeabur.com](https://zeabur.com)，新建一个 **Project**（建议选择亚洲区域节点）。
2. 点击 **Add Service → Git**，选择本仓库 **`time2045/tianji-go`**，Zeabur 会自动识别根目录的 `Dockerfile` 并开始构建。
3. 在服务的 **Variables（环境变量）** 页面添加以下配置：
   ```env
   PORT=1901
   DB_PATH=/app/data/fortune.db
   LLM_BASE_URL=https://api.deepseek.com/v1
   LLM_API_KEY=你的API密钥
   LLM_MODEL=deepseek-chat
   ADMIN_PASSWORD=设置你的后台管理密码
   ```
4. 在服务的 **Networking（网络）** 页面点击 **Generate Domain**，端口选择 `1901`，即可获得免费的 HTTPS 公网域名。
   - 前台地址：`https://你的域名`
   - 管理后台：`https://你的域名/admin`
5. *(可选，持久化 SQLite 记录)*：如需在重启后保留 SQLite 数据库，可在 **Volumes / Storage** 中挂载持久化卷至 `/app/data`。

> 免责声明：所有命理与易学推演基于中国传统文化，仅供自我探索与文化娱乐交流参考。
