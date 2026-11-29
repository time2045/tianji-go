package prompt

import (
	"fmt"
	"strings"

	"fortune-master/internal/bazi"
	"fortune-master/internal/llm"
)

// FormatTarotContext 格式化塔罗三张牌阵供追问与解牌复用
func FormatTarotContext(t *bazi.TarotResult) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("【韦特塔罗 · 时间之流三张牌阵】问卜者：%s｜类别：%s｜时间：%s\n", t.Name, t.Category, t.DrawnAt))
	sb.WriteString(fmt.Sprintf("所问之事：%s\n", t.Question))
	for _, c := range t.Cards {
		sb.WriteString(fmt.Sprintf("- %s：%s %s（%s｜%s元素｜关键词：%s）\n",
			c.Position, c.Roman, c.Name, c.OrientText, c.Element, c.Keyword))
	}
	return sb.String()
}

// BuildTarotMessages 构造韦特塔罗三张牌阵深度解牌消息
func BuildTarotMessages(t *bazi.TarotResult) []llm.Message {
	userPrompt := fmt.Sprintf(`%s

请以兼具西方韦特塔罗深度洞察与温暖疗愈气质的现代解牌师口吻，紧扣问卜者的问题「%s」撰写一份极具画面感与启发力的解牌报告（约 800-1100 字）：
### 🔮 牌阵总谕
> 「用一句极有画面感与力量感的断语点明三张牌串联出的核心信息」

### 🃏 三牌逐一拆解（过去 → 现在 → 未来）
（分别结合每张牌的正/逆位意象，讲透事情的来龙去脉、当下真实情绪卡点以及未来走向；遇到逆位或高塔/死神等牌请以转化、蜕变与提醒的温暖视角解读，绝不恐吓）

### 🧭 破局行动建议（立刻可做）
（给出 3 条具体、接地气、立刻可以执行的行动或心态调整建议）

### 🌙 塔罗寄语
> 「两句温暖通透的收尾祝福，提醒塔罗照见趋势、选择权始终在自己手中」`, FormatTarotContext(t), t.Question)

	return []llm.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: userPrompt},
	}
}
