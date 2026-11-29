package prompt

import (
	"fmt"

	"fortune-master/internal/bazi"
	"fortune-master/internal/llm"
)

// FormatAnswerBookContext 格式化答案之书上下文供追问与深解复用
func FormatAnswerBookContext(a *bazi.AnswerBookItem) string {
	return fmt.Sprintf("【观星阁 · 答案之书】第 %d 页｜基调：%s｜时间：%s\n所问之事：%s\n翻得神谕：「%s」\n副注：%s",
		a.No, a.Tone, a.DrawnAt, a.Question, a.Answer, a.SubText)
}

// BuildAnswerBookMessages 构造答案之书按需深解消息
func BuildAnswerBookMessages(a *bazi.AnswerBookItem) []llm.Message {
	userPrompt := fmt.Sprintf(`%s

请以温暖通透、极具共情力与洞察力的现代疗愈师口吻，结合问卜者心中纠结的问题「%s」与刚刚翻到的神谕「%s」，写一段精炼、戳心又接地气的深度解读（约 450-650 字）：
### 📖 神谕破译
> 「用一句一针见血的话，点破这句神谕在 TA 当下处境里的真实含义」

### 💡 为什么你会翻到这一页？
（站在心理洞察与当下处境的角度，温柔拆解 TA 此刻真正纠结的底层原因）

### 🧭 接下来可以怎么做
（给出 2-3 条具体、轻巧、今天就能立刻落地的小行动建议）`, FormatAnswerBookContext(a), a.Question, a.Answer)

	return []llm.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: userPrompt},
	}
}
