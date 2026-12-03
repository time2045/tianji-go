package prompt

import (
	"fmt"
	"strings"

	"fortune-master/internal/bazi"
	"fortune-master/internal/llm"
)

// FormatConstellationContext 格式化星座结构化档案供追问与解读复用
func FormatConstellationContext(r *bazi.ConstellationResult) string {
	var sb strings.Builder
	if r.Mode == "match" && r.SignB != nil {
		sb.WriteString(fmt.Sprintf("【双人星座配对】%s（%s·%s%s·%s·%s） × %s（%s·%s%s·%s·%s）\n",
			r.Name, r.Gender, r.Sign.Name, r.Sign.Symbol, r.Sign.Element, r.Sign.Modality,
			r.NameB, r.GenderB, r.SignB.Name, r.SignB.Symbol, r.SignB.Element, r.SignB.Modality))
		if r.BirthSolar != "" || r.BirthSolarB != "" {
			sb.WriteString(fmt.Sprintf("双方生日：%s（%s） × %s（%s）\n", r.Name, r.BirthSolar, r.NameB, r.BirthSolarB))
		}
		sb.WriteString(fmt.Sprintf("关系定位：%s｜契合度：%d/100（%s）｜四象互动：%s\n",
			r.Relation, r.MatchScore, r.MatchType, r.ElementRel))
		sb.WriteString(fmt.Sprintf("- %s(%s)特质：%s\n", r.Name, r.Sign.Name, r.Sign.OuterInner))
		sb.WriteString(fmt.Sprintf("- %s(%s)特质：%s\n", r.NameB, r.SignB.Name, r.SignB.OuterInner))
		return sb.String()
	}

	sb.WriteString(fmt.Sprintf("【星座档案】姓名：%s｜性别：%s｜太阳星座：%s %s（%s）\n",
		r.Name, r.Gender, r.Sign.Name, r.Sign.Symbol, r.Sign.DateRange))
	sb.WriteString(fmt.Sprintf("属性：%s · %s · 守护星：%s｜核心关键词：%s\n",
		r.Sign.Element, r.Sign.Modality, r.Sign.Ruler, r.Sign.Keywords))
	if r.Period != "" {
		sb.WriteString(fmt.Sprintf("查看周期：%s｜关注重点：%s\n", r.Period, r.Focus))
	}
	sb.WriteString(fmt.Sprintf("外在×内在基调：%s\n", r.Sign.OuterInner))
	sb.WriteString(fmt.Sprintf("今日星象能量：%d/100｜幸运色：%s｜幸运数字：%s｜开运晶石：%s\n",
		r.TodayScore, r.Sign.LuckyColor, r.Sign.LuckyNum, r.Sign.LuckyStone))
	if r.BaziChart != nil {
		sb.WriteString("\n【已开启东西方融合（八字 × 星座交叉印证）】\n")
		sb.WriteString(FormatChartContext(r.BaziChart))
	}
	return sb.String()
}

// BuildConstellationMessages 构造十二星座深度解读或配对消息（融合 constellation-guide.md）
func BuildConstellationMessages(r *bazi.ConstellationResult) []llm.Message {
	ctxText := FormatConstellationContext(r)
	if r.Mode == "match" && r.SignB != nil {
		userPrompt := fmt.Sprintf(`%s

请以兼具西方占星洞察力与东方温润美学的现代命理师口吻，为这对星座组合撰写一份高共鸣、接地气的深度配对报告（约 800-1100 字）：
### ★ 星象缘分判词
> 「一句浪漫且精准戳中这对星座化学反应的专属判词」

### 💞 四象磁场与心动瞬间
（拆解两人为什么会互相吸引，在一起最舒服的相处氛围是什么）

### 🧩 真实摩擦点与高情商相处锦囊
（点出 2 个最容易踩的沟通误区——比如一个爱讲道理一个要情绪价值——并给出立刻能用的化解方式）

### 🌙 关系升温建议与大师寄语
> 「一段温暖通透的收尾祝福」`, ctxText)
		return []llm.Message{
			{Role: "system", Content: SystemPrompt},
			{Role: "user", Content: userPrompt},
		}
	}

	fusionHint := ""
	if r.BaziChart != nil {
		fusionHint = "\n- 请专门设置一节「☯ 东西方融合印证（八字五行 × 太阳星座）」，对比命主的太阳星座外在磁场与八字日主五行的内在格局，写出最戳心的灵魂反差与长期走势！"
	}
	focusHint := ""
	if r.Focus != "" && r.Focus != "综合性格" {
		focusHint = fmt.Sprintf("命主本次特别想了解【%s】，请在该维度展开更深入具体的剖析。", r.Focus)
	}
	if r.Period != "" && r.Period != "今日运势" {
		focusHint += fmt.Sprintf(" 本次运势时间范围聚焦【%s】，请围绕该周期的星象节奏给出前瞻提醒。", r.Period)
	}

	userPrompt := fmt.Sprintf(`%s
%s

请严格遵循现代占星与心理洞察规范，拒绝千篇一律的星座套话，撰写一份令人拍案叫绝的深度星座精析（约 850-1200 字）：
### ★ 本命星语判词
> 「一句极具画面感与共鸣感的专属星语判词」

### 🌙 外在人设 × 内在真实需求
（精准拆解“别人眼中的%s”与“深夜里真实的你”之间的反差，点出藏在骨子里的天赋与软肋）

### 💕 感情恋爱与心动密码
（你在亲密关系里的真实需求、最容易被什么特质吸引、以及避开感情内耗的关键）

### 💼 事业搞钱与天赋赛道
（结合四象元素与宫性，指明最适合你的变现方式、职场优势与避坑点）%s

### 🌿 情绪疗愈与近期开运指南
（给出可落地的回血小习惯、幸运穿搭色与开运提醒）

### 🏮 观星寄语
> 「两句温暖通透、自带力量感的收尾签语」`, ctxText, focusHint, r.Sign.Name, fusionHint)

	return []llm.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: userPrompt},
	}
}
