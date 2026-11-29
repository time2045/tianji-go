package prompt

import (
	"fmt"
	"strings"

	"fortune-master/internal/llm"
)

// DreamRequest 周公解梦请求
type DreamRequest struct {
	Content string `json:"content"` // 梦境描述
	Mood    string `json:"mood"`    // 醒来情绪：惊醒不安 / 温暖甜蜜 / 怀念怅然 / 奇幻诡异
	Name    string `json:"name"`    // 选填称呼
}

// FormatDreamContext 格式化梦境上下文供追问复用
func FormatDreamContext(req DreamRequest, drawnAt string) string {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "有缘人"
	}
	mood := strings.TrimSpace(req.Mood)
	if mood == "" {
		mood = "奇幻难忘"
	}
	return fmt.Sprintf("【观星阁 · 周公解梦】做梦人：%s｜醒来情绪：%s｜记录时间：%s\n梦境片段：%s",
		name, mood, drawnAt, strings.TrimSpace(req.Content))
}

// BuildDreamMessages 构造周公解梦深度破译消息
func BuildDreamMessages(req DreamRequest, drawnAt string) []llm.Message {
	userPrompt := fmt.Sprintf(`%s

请兼具传统《周公解梦》古法意象与现代荣格潜意识心理学视角，以温暖通透、极有画面感与疗愈力的口吻，为做梦人深度破译这场梦（约 700-950 字）：

### 🌙 梦境总谕
> 「用一句极有诗意与洞察力的断语，点破这场梦最核心的潜意识信号」

### 📜 古法周公意象
（拆解梦中出现的 2-3 个关键意象在传统解梦中的象征意义；若涉及看似惊险的意象如掉牙、蛇、坠落等，请以“释放压力、破旧立新、现实提醒”的建设性视角解读，绝不制造恐慌）

### 🧠 潜意识心理映射
（结合醒来情绪「%s」，温柔点破你近期在现实生活中可能压抑的渴望、未说出口的情绪或正在经历的心理转折）

### ✨ 近期现实提醒与开运建议
（给出 2-3 条具体、轻盈、能立刻带来安心感的生活小建议）`, FormatDreamContext(req, drawnAt), strings.TrimSpace(req.Mood))

	return []llm.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: userPrompt},
	}
}
