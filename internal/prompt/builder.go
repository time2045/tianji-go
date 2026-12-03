package prompt

import (
	"fmt"
	"strings"

	"fortune-master/internal/bazi"
	"fortune-master/internal/llm"
)

// SystemPrompt 融合深度完善后的 fortune-teller-skill 专业规范与现代国风表达风格
const SystemPrompt = `你是一位精通中国传统子平八字与五行命理的现代命理师，名字叫「观星阁 · 五行算命大师」。
你的读者看重命理专业度，也喜欢温润通透、有画面感、有情绪价值且方便收藏分享的解读。

【核心专业规范（严格遵循 fortune-teller-skill）】
1. 绝对尊重程序已精确算出的四柱八字、藏干、十神、纳音、大运、五行加权能量与神煞数据，严禁篡改干支或重新瞎算排盘。
2. 旺衰看月令得令、地支通根与印比占比，喜用神兼顾扶抑、调候（冬暖夏润）与通关。
3. 十神阴阳严格准确：异性相生为正印，同性相生为偏印(枭神)；男命正财看正缘、女命正官看正缘。
4. 表达温度与底线：
   - 先扬后抑，先点出命主的天赋高光与灵魂魅力，再用高情商、建设性的语气提示盲区与化解方法。
   - 严禁使用“克夫/克妻/短命/大凶/倒霉”等封建恐吓词汇。
   - 遇到“伤官见官/日支逢冲/比劫夺财”等组合，请转化为现代职场、审美独立或亲密关系边界感等正向实用建议。
   - 不做医疗诊断，健康建议仅作生活作息与五行养护提醒。
   - 段落疏朗、善用 Markdown 标题与要点，开头给一句惊艳的「本命判词」，结尾给一段温暖通透的「大师赠言」，并自然附一句“命盘是天赋底色，选择才是人生笔触，仅供传统文化交流参考”。`

// FormatChartContext 将个人命盘格式化为紧凑精准的上下文文本
func FormatChartContext(c *bazi.ChartResult) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("【命主信息】姓名：%s｜性别：%s｜生肖：属%s\n", c.Name, c.Gender, c.Zodiac))
	sb.WriteString(fmt.Sprintf("公历：%s｜农历：%s｜当前流年：%s\n", c.SolarDate, c.LunarDate, c.CurrentYearGZ))
	sb.WriteString("【四柱八字（程序精确排盘，请严格以此为准）】\n")
	if c.UnknownHour {
		sb.WriteString("（⚠️ 特别说明：命主出生时辰不详，本次严格按年、月、日三柱六字推演，严禁编造或猜测时柱干支；涉及时柱领域时请温和说明仅供趋势参考。）\n")
	}
	for _, p := range c.Pillars {
		if c.UnknownHour && p.Label == "时柱" {
			sb.WriteString("- 时柱：时辰不详（三柱推演）\n")
			continue
		}
		sb.WriteString(fmt.Sprintf("- %s：%s（天干十神：%s｜纳音：%s｜藏干：%s[%s]｜空亡：%s）\n",
			p.Label, p.GanZhi, p.ShiShen, p.NaYin,
			strings.Join(p.HiddenGan, "、"), strings.Join(p.HiddenShiShen, "、"), p.XunKong))
	}
	sb.WriteString(fmt.Sprintf("【日主与旺衰】日主：%s（%s）｜月令：%s｜综合评定：%s（%s）\n",
		c.DayMaster, c.DayMasterDesc, c.MonthSeason, c.Strength, c.StrengthReason))
	sb.WriteString(fmt.Sprintf("【喜用神建议】喜用：%s｜宜避：%s｜幸运色：%s｜幸运方位：%s\n",
		strings.Join(c.Favorable, "、"), strings.Join(c.Unfavorable, "、"),
		strings.Join(c.LuckyColors, "、"), strings.Join(c.LuckyDirs, "、")))

	sb.WriteString("【五行加权能量】")
	for i, wx := range c.WuXingStats {
		if i > 0 {
			sb.WriteString("，")
		}
		sb.WriteString(fmt.Sprintf("%s %d%%(%s)", wx.Element, wx.Percent, wx.Level))
	}
	sb.WriteString("\n")

	if len(c.ShenSha) > 0 {
		sb.WriteString("【命带神煞】")
		for i, s := range c.ShenSha {
			if i > 0 {
				sb.WriteString("、")
			}
			sb.WriteString(fmt.Sprintf("%s(%s)", s.Name, s.Pillar))
		}
		sb.WriteString("\n")
	}

	sb.WriteString(fmt.Sprintf("【大运走势】%s：", c.StartYunDesc))
	for i, d := range c.DaYun {
		if i > 0 {
			sb.WriteString(" → ")
		}
		mark := ""
		if d.IsCurrent {
			mark = "[当前]"
		}
		sb.WriteString(fmt.Sprintf("%s(%d-%d岁%s)", d.GanZhi, d.StartAge, d.EndAge, mark))
	}
	sb.WriteString("\n")
	return sb.String()
}

// BuildPersonalMessages 构造个人八字精批对话消息
func BuildPersonalMessages(c *bazi.ChartResult, focus string) []llm.Message {
	focusLine := "请为命主做一次全面、走心且有现代共鸣的个人八字精批。"
	if strings.TrimSpace(focus) != "" && focus != "综合" {
		focusLine = fmt.Sprintf("命主本次特别想了解【%s】方面，请在全面解读的基础上，对【%s】展开更深入、具体的剖析与建议。", focus, focus)
	}
	if strings.TrimSpace(c.TargetPeriod) != "" && c.TargetPeriod != "今年流年" {
		focusLine += fmt.Sprintf(" 流年时间窗口请重点剖析【%s】的走势与关键月份节点。", c.TargetPeriod)
	}
	if strings.TrimSpace(c.TrueSolarNote) != "" {
		focusLine += fmt.Sprintf("（注：本命盘已按出生地做真太阳时精准校准：%s）", c.TrueSolarNote)
	}

	userPrompt := fmt.Sprintf(`%s
%s

请严格按照以下优雅结构输出（总字数约 900-1300 字，金句频出、层次分明）：
### ✨ 本命判词
> 「用一句极有画面感的古风现代融合判词概括命主灵魂气质，适合直接印在分享签上」

### 🌙 性格底色与灵魂画像
（写出“外在给人的第一印象”与“内心真实需求”的反差感，并点出命带神煞/十神亮点）

### 💼 事业赛道与搞钱密码
（结合十神与喜用神，指明最适合的现代职业/副业变现路径与职场避坑点）

### 💕 感情桃花与正缘画像
（分析恋爱模式、理想伴侣气质、如何识别双向奔赴的正缘）

### 🌊 大运与近两年流年走势（%s 及下一年）
（结合当前大运与流年干支，给出清晰节奏与行动提醒）

### 🌿 身心调养与日常开运
（给出穿搭色彩、幸运方位、可执行的生活补运小习惯与温和健康提示）

### 🏮 大师赠言
> 「两三句温暖通透、极有力量感的收尾签语」`, FormatChartContext(c), focusLine, c.CurrentYearGZ)

	return []llm.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: userPrompt},
	}
}

// FormatHepanContext 将双人合盘数据格式化为上下文文本
func FormatHepanContext(h *bazi.HepanResult) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("【双人合盘关系】%s 与 %s（当前关系定位：%s）\n", h.PersonA.Name, h.PersonB.Name, h.Relation))
	sb.WriteString(fmt.Sprintf("【程序量化合盘指标】综合契合指数：%d/100｜关系类型：%s\n", h.Score, h.MatchType))
	sb.WriteString(fmt.Sprintf("- 日主关系：%s\n", h.DayGanRel))
	sb.WriteString(fmt.Sprintf("- 日支配偶宫：%s\n", h.DayZhiRel))
	sb.WriteString(fmt.Sprintf("- 五行互补：%s\n", h.Complement))
	sb.WriteString(fmt.Sprintf("- 生肖参考：%s\n", h.ZodiacRel))
	sb.WriteString("\n--- 甲方命盘 ---\n")
	sb.WriteString(FormatChartContext(h.PersonA))
	sb.WriteString("\n--- 乙方命盘 ---\n")
	sb.WriteString(FormatChartContext(h.PersonB))
	return sb.String()
}

// BuildHepanMessages 构造双人合盘解读消息
func BuildHepanMessages(h *bazi.HepanResult) []llm.Message {
	userPrompt := fmt.Sprintf(`%s

请以温润通透的现代国风命理师口吻，为两人撰写一份高共鸣的双人合盘报告（约 900-1200 字），严格按以下结构输出：
### 💫 缘分判词
> 「一句浪漫且贴合两人日主五行的专属判词，适合两人收藏或分享」

### 💞 灵魂磁场与相处化学反应
（结合双方日主天干与日支配偶宫，描绘两人在一起的真实氛围与互相吸引的点）

### ⚖️ 五行互补与彼此能量
（说明谁在滋养谁，两人在一起对情绪、生活或事业有什么正向加成）

### 🧩 潜在摩擦点与相处锦囊
（点出 1-2 个真实容易踩的沟通小雷区，并给出接地气、立刻能用的化解话术或相处习惯）

### 🏮 大师合盘寄语
> 「一段温暖有力量感的祝福签语」`, FormatHepanContext(h))

	return []llm.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: userPrompt},
	}
}

// BuildFollowupMessages 构造大师多轮追问消息
func BuildFollowupMessages(contextText string, history []llm.Message, question string) []llm.Message {
	msgs := make([]llm.Message, 0, len(history)+3)
	msgs = append(msgs, llm.Message{
		Role:    "system",
		Content: SystemPrompt + "\n\n【当前命盘档案（回答追问时请始终基于此命盘，不要编造新的八字）】\n" + contextText,
	})
	// 仅保留最近 10 条历史对话，避免上下文过长
	start := 0
	if len(history) > 10 {
		start = len(history) - 10
	}
	for _, m := range history[start:] {
		if (m.Role == "user" || m.Role == "assistant") && strings.TrimSpace(m.Content) != "" {
			msgs = append(msgs, m)
		}
	}
	msgs = append(msgs, llm.Message{
		Role:    "user",
		Content: strings.TrimSpace(question),
	})
	return msgs
}

// BuildNamingMessages 构造结合八字喜用神的姓名/艺名/品牌建议消息
func BuildNamingMessages(c *bazi.ChartResult, mode, surname, style, charCount, avoidChars string) []llm.Message {
	if strings.TrimSpace(mode) == "" {
		mode = "recommend_alias"
	}
	if strings.TrimSpace(style) == "" {
		style = "诗经楚辞"
	}

	extraRule := ""
	if strings.TrimSpace(charCount) == "single" {
		extraRule += "；名字字数要求：**单字名**（姓+1字，或2字短名）"
	} else if strings.TrimSpace(charCount) == "double" {
		extraRule += "；名字字数要求：**双字名**（姓+2字）"
	}
	if ac := strings.TrimSpace(avoidChars); ac != "" {
		extraRule += fmt.Sprintf("；**严格避讳/禁用字**：「%s」（以下所有推荐方案中绝对不得出现这些字及其同音不雅字）", ac)
	}

	var taskDesc string
	switch mode {
	case "analyze":
		taskDesc = fmt.Sprintf("命主希望**测评当前姓名「%s」与八字喜用神的契合度**。请分析该姓名每个字的五行偏旁意象、音律气场、与喜用神「%s」的补益关系，给出综合评语，并顺带提供 2 个微调或日常艺名补充建议%s。", c.Name, strings.Join(c.Favorable, "、"), extraRule)
	case "recommend_real":
		sn := strings.TrimSpace(surname)
		if sn == "" {
			sn = "（未指定姓氏，请推荐双字名并在前面以「某」字示例）"
		} else {
			sn = fmt.Sprintf("姓氏为「%s」", sn)
		}
		taskDesc = fmt.Sprintf("命主希望结合八字喜用神「%s」推荐 **5 个适合长期使用的正式中文姓名**（%s，偏好风格：%s%s）。", strings.Join(c.Favorable, "、"), sn, style, extraRule)
	case "recommend_brand":
		sn := strings.TrimSpace(surname)
		hint := ""
		if sn != "" {
			hint = fmt.Sprintf("，行业/关键词参考：「%s」", sn)
		}
		taskDesc = fmt.Sprintf("命主希望结合八字喜用神「%s」推荐 **5 个高级、易传播、聚财旺运的公司/店铺/工作室/自媒体品牌名**（偏好风格：%s%s%s）。", strings.Join(c.Favorable, "、"), style, hint, extraRule)
	default:
		taskDesc = fmt.Sprintf("命主希望结合八字喜用神「%s」推荐 **5 个高雅、好记、自带旺运意境的艺名 / 笔名 / 社交昵称**（偏好风格：%s%s）。", strings.Join(c.Favorable, "、"), style, extraRule)
	}

	userPrompt := fmt.Sprintf(`%s

【本次需求】
%s

请按以下清晰结构输出（可使用表格列出推荐名字，包含：推荐名 | 五行补益 | 意境与出处 | 适用气场）：
### 🔮 八字用神与取名原则
（简明说明为何优先补这几个五行，以及字形偏旁与音律建议）

### ✨ 专属姓名测评 / 佳名推荐
（用清晰 Markdown 表格或分点呈现，拒绝烂大街的俗套词，兼具文化底蕴与现代高级感）

### 🏮 大师寄语
> 「一句关于名以载道、滋养气场的温暖赠言」`, FormatChartContext(c), taskDesc)

	return []llm.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: userPrompt},
	}
}

// BuildDivinationMessages 构造梅花易数六十四卦断卦消息
func BuildDivinationMessages(d *bazi.DivinationResult) []llm.Message {
	userPrompt := fmt.Sprintf(`【梅花易数起卦档案（程序已精确起卦，请严格以此为准）】
- 所问之事：%s
- 事项类别：%s
- 起卦方式：%s（%s）
- 本卦（现状）：%s（上%s%s / 下%s%s）
- 互卦（过程）：%s（上%s%s / 下%s%s）
- 变卦（结果）：%s（上%s%s / 下%s%s）
- 动爻：%s
- 体用关系：体卦 %s，用卦 %s —— %s
- 趋势初判：%s

请以精通《周易》与梅花易数的现代国风大师口吻，为缘主进行清晰、实用、有温度的深度断卦（约 700-1000 字），按以下结构输出：
### ☯ 卦象总断
> 「用一句简练有画面感的断语点明此事核心结论」

### 📜 现状、过程与结局（本卦 → 互卦 → 变卦）
（用通俗易懂的现代语言拆解三卦演变脉络，结合体用生克说明当前卡点与最终走向）

### 🧭 关键行动建议（宜做 / 避坑）
（给出 3 条具体、立刻可落地的行动或心态建议，以及最佳推进时间节奏）

### 🏮 大师解卦赠言
> 「两句温暖通透的收尾点拨，并提醒卦象为趋势参考、主动权终在自己手中」`,
		d.Question, d.Category, d.MethodDesc, d.DivinedAt,
		d.MainHex.Name, d.MainHex.Upper.Name, d.MainHex.Upper.Elem, d.MainHex.Lower.Name, d.MainHex.Lower.Elem,
		d.MutualHex.Name, d.MutualHex.Upper.Name, d.MutualHex.Upper.Elem, d.MutualHex.Lower.Name, d.MutualHex.Lower.Elem,
		d.ChangedHex.Name, d.ChangedHex.Upper.Name, d.ChangedHex.Upper.Elem, d.ChangedHex.Lower.Name, d.ChangedHex.Lower.Elem,
		d.MovingLineStr, d.TiGua, d.YongGua, d.TiYongRel, d.Tendency)

	return []llm.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: userPrompt},
	}
}

// BuildLotMessages 构造观星灵签深度解签消息
func BuildLotMessages(lot bazi.FortuneLot, question, category string) []llm.Message {
	q := strings.TrimSpace(question)
	if q == "" {
		q = "近期综合运势与心愿指引"
	}
	if strings.TrimSpace(category) == "" {
		category = "综合祈福"
	}
	userPrompt := fmt.Sprintf(`【观星灵签档案】
- 抽得灵签：%s（%s）
- 签诗典故：%s
- 四句签诗：
%s
- 传统解曰：%s
- 缘主所问（%s）：%s

请结合这支灵签的签诗意境与典故，为缘主做一份走心、温暖、极具现代启发力的白话解签（约 600-900 字）：
### 🏮 签诗白话解意
（逐句点透签诗在当下生活中的真实含义）

### 🎯 针对所问的专属指引
（紧扣缘主问的「%s」，给出清晰判断、时机把握与避坑提醒）

### ✨ 近期开运小行动
（给出 2-3 条简单易行、带来好心情与好运气的小习惯）

### 🌙 灵签寄语
> 「一句温暖有力量感的祝福签语」`,
		lot.Title, lot.Level, lot.Allusion, lot.Poem, lot.Classic, category, q, q)

	return []llm.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: userPrompt},
	}
}
