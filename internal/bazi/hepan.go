package bazi

import (
	"fmt"
	"strings"
)

// AnalyzeHepan 计算双人八字合盘结构化分析
func AnalyzeHepan(req HepanRequest) (*HepanResult, error) {
	if strings.TrimSpace(req.PersonA.Name) == "" {
		req.PersonA.Name = "甲方"
	}
	if strings.TrimSpace(req.PersonB.Name) == "" {
		req.PersonB.Name = "乙方"
	}
	chartA, err := Calculate(req.PersonA)
	if err != nil {
		return nil, fmt.Errorf("甲方排盘失败: %w", err)
	}
	chartB, err := Calculate(req.PersonB)
	if err != nil {
		return nil, fmt.Errorf("乙方排盘失败: %w", err)
	}

	relation := strings.TrimSpace(req.Relation)
	if relation == "" {
		relation = "灵魂伴侣/恋爱"
	}

	score := 76 // 温暖基准分，再依命理契合度加减
	var highlights []string
	var cautions []string

	// 1. 日主天干关系
	ganA, ganB := chartA.DayMasterGan, chartB.DayMasterGan
	elemA, elemB := chartA.DayMasterElem, chartB.DayMasterElem
	dayGanRel := ""
	if isTianGanHe(ganA, ganB) {
		score += 10
		dayGanRel = fmt.Sprintf("%s%s天干五合（天生强磁场，极易一见倾心）", ganA, ganB)
		highlights = append(highlights, "日主天干五合，初次交流就容易产生强烈宿命感与吸引力")
	} else if isElemSheng(elemA, elemB) {
		score += 7
		dayGanRel = fmt.Sprintf("%s(%s)生%s(%s)（一方自然滋养包容，相处温柔顺畅）", ganA, elemA, ganB, elemB)
		highlights = append(highlights, fmt.Sprintf("%s对%s有天然的包容与情绪滋养力", chartA.Name, chartB.Name))
	} else if isElemSheng(elemB, elemA) {
		score += 7
		dayGanRel = fmt.Sprintf("%s(%s)生%s(%s)（一方自然滋养包容，相处温柔顺畅）", ganB, elemB, ganA, elemA)
		highlights = append(highlights, fmt.Sprintf("%s对%s有天然的包容与情绪滋养力", chartB.Name, chartA.Name))
	} else if elemA == elemB {
		score += 5
		dayGanRel = fmt.Sprintf("同属%s行比和（三观频率相近，像挚友又像恋人）", elemA)
		highlights = append(highlights, "双方日主五行相同，聊天同频、默契来得快")
		cautions = append(cautions, "意见分歧时两人都偏有主见，记得轮流给彼此台阶")
	} else {
		score += 2
		dayGanRel = fmt.Sprintf("%s(%s)与%s(%s)相克（自带张力与互补，欢喜冤家型）", ganA, elemA, ganB, elemB)
		cautions = append(cautions, "表达方式有差异，沟通时少一点硬碰硬、多一点先共情")
	}

	// 2. 日支配偶宫关系
	zhiA, zhiB := chartA.Pillars[2].Zhi, chartB.Pillars[2].Zhi
	dayZhiRel := ""
	if isDiZhiLiuHe(zhiA, zhiB) {
		score += 9
		dayZhiRel = fmt.Sprintf("%s%s六合（生活起居与亲密节奏高度契合）", zhiA, zhiB)
		highlights = append(highlights, "日支配偶宫六合，越相处越依赖，日常舒适度极高")
	} else if isDiZhiSanHe(zhiA, zhiB) {
		score += 7
		dayZhiRel = fmt.Sprintf("%s%s三合（目标一致，相处默契度高）", zhiA, zhiB)
		highlights = append(highlights, "日支三合，彼此在生活节奏与规划上容易达成共识")
	} else if zhiA == zhiB {
		score += 4
		dayZhiRel = fmt.Sprintf("同坐%s支（习惯同步，熟悉感强）", zhiA)
	} else if isDiZhiChong(zhiA, zhiB) {
		score -= 4
		dayZhiRel = fmt.Sprintf("%s%s相冲（个性鲜明，保持适度空间更有新鲜感）", zhiA, zhiB)
		cautions = append(cautions, "日支逢冲，日常细节或作息易有小摩擦，保留各自独立兴趣空间反而更甜蜜")
	} else {
		score += 3
		dayZhiRel = fmt.Sprintf("%s与%s平和相处（细水长流，不内耗）", zhiA, zhiB)
	}

	// 3. 五行喜用神互补
	strongA := topWuXing(chartA.WuXingStats)
	strongB := topWuXing(chartB.WuXingStats)
	aNeedsB := containsStr(chartA.Favorable, strongB)
	bNeedsA := containsStr(chartB.Favorable, strongA)
	complement := ""
	switch {
	case aNeedsB && bNeedsA:
		score += 8
		complement = fmt.Sprintf("双向高能互补！%s喜%s而%s正好%s旺，%s喜%s而%s正好%s旺，彼此自带旺运光环",
			chartA.Name, strongB, chartB.Name, strongB, chartB.Name, strongA, chartA.Name, strongA)
		highlights = append(highlights, "罕见的五行喜用神双向互补，在一起容易彼此滋养、共同变好")
	case aNeedsB:
		score += 5
		complement = fmt.Sprintf("%s命局最旺的「%s」正好补足%s的喜用神，对%s情绪与运势助力很强",
			chartB.Name, strongB, chartA.Name, chartA.Name)
		highlights = append(highlights, fmt.Sprintf("%s对%s自带五行补运加持", chartB.Name, chartA.Name))
	case bNeedsA:
		score += 5
		complement = fmt.Sprintf("%s命局最旺的「%s」正好补足%s的喜用神，对%s情绪与运势助力很强",
			chartA.Name, strongA, chartB.Name, chartB.Name)
		highlights = append(highlights, fmt.Sprintf("%s对%s自带五行补运加持", chartA.Name, chartB.Name))
	default:
		score += 2
		complement = fmt.Sprintf("双方分别以%s、%s为能量主轴，通过日常共同爱好可进一步调和五行气场", strongA, strongB)
	}

	// 4. 生肖辅助（仅作少量加权）
	yzA, yzB := chartA.Pillars[0].Zhi, chartB.Pillars[0].Zhi
	zodiacRel := fmt.Sprintf("属%s × 属%s（平和相伴）", chartA.Zodiac, chartB.Zodiac)
	if isDiZhiLiuHe(yzA, yzB) || isDiZhiSanHe(yzA, yzB) {
		score += 3
		zodiacRel = fmt.Sprintf("属%s × 属%s（生肖相合，外缘与家人好感度加分）", chartA.Zodiac, chartB.Zodiac)
	} else if isDiZhiChong(yzA, yzB) {
		zodiacRel = fmt.Sprintf("属%s × 属%s（生肖虽冲，但以日柱与五行互补为核心，不必被生肖束缚）", chartA.Zodiac, chartB.Zodiac)
	}

	if score > 98 {
		score = 98
	}
	if score < 66 {
		score = 66
	}

	matchType := "细水长流 · 温润相伴型"
	switch {
	case score >= 90:
		matchType = "天作之合 · 灵魂共振型"
	case score >= 84:
		matchType = "双向奔赴 · 彼此滋养型"
	case score >= 78:
		matchType = "互补升温 · 默契成长型"
	default:
		matchType = "欢喜冤家 · 磨合生辉型"
	}

	if len(cautions) == 0 {
		cautions = append(cautions, "整体磁场顺畅，日常多保持仪式感与真诚表达即可持续升温")
	}

	return &HepanResult{
		PersonA:       chartA,
		PersonB:       chartB,
		Relation:      relation,
		Score:         score,
		MatchType:     matchType,
		DayGanRel:     dayGanRel,
		DayZhiRel:     dayZhiRel,
		ZodiacRel:     zodiacRel,
		Complement:    complement,
		Highlights:    highlights,
		CautionPoints: cautions,
	}, nil
}

func topWuXing(stats []WuXingScore) string {
	if len(stats) == 0 {
		return "土"
	}
	best := stats[0]
	for _, s := range stats[1:] {
		if s.Score > best.Score {
			best = s
		}
	}
	return best.Element
}

func isTianGanHe(a, b string) bool {
	pairs := [][2]string{{"甲", "己"}, {"乙", "庚"}, {"丙", "辛"}, {"丁", "壬"}, {"戊", "癸"}}
	for _, p := range pairs {
		if (a == p[0] && b == p[1]) || (a == p[1] && b == p[0]) {
			return true
		}
	}
	return false
}

func isElemSheng(a, b string) bool {
	return (elemIndex(a)+1)%5 == elemIndex(b)
}

func isDiZhiLiuHe(a, b string) bool {
	pairs := [][2]string{{"子", "丑"}, {"寅", "亥"}, {"卯", "戌"}, {"辰", "酉"}, {"巳", "申"}, {"午", "未"}}
	for _, p := range pairs {
		if (a == p[0] && b == p[1]) || (a == p[1] && b == p[0]) {
			return true
		}
	}
	return false
}

func isDiZhiSanHe(a, b string) bool {
	groups := []string{"申子辰", "亥卯未", "寅午戌", "巳酉丑"}
	if a == b {
		return false
	}
	for _, g := range groups {
		if strings.Contains(g, a) && strings.Contains(g, b) {
			return true
		}
	}
	return false
}

func isDiZhiChong(a, b string) bool {
	pairs := [][2]string{{"子", "午"}, {"丑", "未"}, {"寅", "申"}, {"卯", "酉"}, {"辰", "戌"}, {"巳", "亥"}}
	for _, p := range pairs {
		if (a == p[0] && b == p[1]) || (a == p[1] && b == p[0]) {
			return true
		}
	}
	return false
}
