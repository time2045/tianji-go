package prompt

import (
	"fmt"
	"strings"

	"fortune-master/internal/bazi"
	"fortune-master/internal/llm"
)

// FormatTarotContext 格式化塔罗牌阵供追问与解牌复用
func FormatTarotContext(t *bazi.TarotResult) string {
	var sb strings.Builder
	title := "韦特塔罗 · 时间之流三张牌阵"
	if t.Mode == "daily" || len(t.Cards) == 1 {
		title = "韦特塔罗 · 单张每日指引牌"
	}
	tfStr := ""
	if strings.TrimSpace(t.Timeframe) != "" {
		tfStr = fmt.Sprintf("｜时间范围：%s", t.Timeframe)
	}
	sb.WriteString(fmt.Sprintf("【%s】问卜者：%s｜类别：%s%s｜时间：%s\n", title, t.Name, t.Category, tfStr, t.DrawnAt))
	sb.WriteString(fmt.Sprintf("所问之事：%s\n", t.Question))
	for _, c := range t.Cards {
		sb.WriteString(fmt.Sprintf("- %s：%s %s（%s｜%s元素｜关键词：%s）\n",
			c.Position, c.Roman, c.Name, c.OrientText, c.Element, c.Keyword))
	}
	return sb.String()
}

// BuildTarotMessages 构造韦特塔罗深度解牌消息（兼容三张牌阵与单张每日指引牌）
func BuildTarotMessages(t *bazi.TarotResult) []llm.Message {
	if t.Mode == "daily" || len(t.Cards) == 1 {
		userPrompt := fmt.Sprintf(`%s

请以温暖敏锐的现代塔罗解牌师口吻，为问卜者的单张每日指引牌撰写一份轻盈精准的专属解读（约 450-650 字）：
### 🔮 今日牌面总谕
> 「用一句极有画面感与力量感的断语点明这张牌给今天的提醒」

### 🃏 牌面深意与能量聚焦
（结合牌面正/逆位意象与元素特质，紧扣所问「%s」，说明今天最值得把握的机会或情绪觉察点）

### 🧭 今日宜做与宜避
（给出 2 条今日宜做的小行动 + 1 条宜避开的雷区，温暖实用）`, FormatTarotContext(t), t.Question)
		return []llm.Message{
			{Role: "system", Content: SystemPrompt},
			{Role: "user", Content: userPrompt},
		}
	}

	tfHint := ""
	if strings.TrimSpace(t.Timeframe) != "" {
		tfHint = fmt.Sprintf("（推演时间窗口严格聚焦在【%s】以内）", t.Timeframe)
	}
	userPrompt := fmt.Sprintf(`%s

请以兼具西方韦特塔罗深度洞察与温暖疗愈气质的现代解牌师口吻，紧扣问卜者的问题「%s」%s撰写一份极具画面感与启发力的解牌报告（约 800-1100 字）：
### 🔮 牌阵总谕
> 「用一句极有画面感与力量感的断语点明三张牌串联出的核心信息」

### 🃏 三牌逐一拆解（过去 → 现在 → 未来）
（分别结合每张牌的正/逆位意象，讲透事情的来龙去脉、当下真实情绪卡点以及未来走向；遇到逆位或高塔/死神等牌请以转化、蜕变与提醒的温暖视角解读，绝不恐吓）

### 🧭 破局行动建议（立刻可做）
（给出 3 条具体、接地气、立刻可以执行的行动或心态调整建议）

### 🌙 塔罗寄语
> 「两句温暖通透的收尾祝福，提醒塔罗照见趋势、选择权始终在自己手中」`, FormatTarotContext(t), t.Question, tfHint)

	return []llm.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: userPrompt},
	}
}
