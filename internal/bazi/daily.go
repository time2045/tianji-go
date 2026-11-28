package bazi

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// DailyFortuneResult 每日运势与开运指南
type DailyFortuneResult struct {
	DateSolar    string   `json:"date_solar"`
	DateLunar    string   `json:"date_lunar"`
	DayGanZhi    string   `json:"day_gan_zhi"`
	DayWuXing    string   `json:"day_wuxing"`
	DayShiShen   string   `json:"day_shishen"`   // 今日天干对命主的十神
	ZhiRelation  string   `json:"zhi_relation"`  // 今日地支与命主日支关系
	Score        int      `json:"score"`         // 今日运势分 68-98
	Level        string   `json:"level"`         // 上上签 / 上吉 / 中吉 / 平吉
	Summary      string   `json:"summary"`       // 今日一句总评
	LuckyColor   string   `json:"lucky_color"`   // 今日幸运穿搭色
	LuckyHour    string   `json:"lucky_hour"`    // 今日吉时
	Suitable     []string `json:"suitable"`      // 今日宜
	Avoid        []string `json:"avoid"`         // 今日忌
	Quote        string   `json:"quote"`         // 今日开运签语
}

// CalcDailyFortune 结合命主八字计算今日（北京时间）运势
func CalcDailyFortune(chart *ChartResult, now time.Time) *DailyFortuneResult {
	t := now.In(cstLoc)
	y, m, d := t.Year(), int(t.Month()), t.Day()
	ly, lm, ld, lleap := SolarToLunar(y, m, d)

	// 计算今日日柱（基准 2000-01-01 = 戊午 54）
	todayDate := time.Date(y, time.Month(m), d, 0, 0, 0, 0, cstLoc)
	base2000 := time.Date(2000, 1, 1, 0, 0, 0, 0, cstLoc)
	daysDiff := int(math.Round(todayDate.Sub(base2000).Hours() / 24.0))
	gzIdx := ((54 + daysDiff) % 60 + 60) % 60
	todayGanIdx := gzIdx % 10
	todayZhiIdx := gzIdx % 12
	todayGan := tianGan[todayGanIdx]
	todayZhi := diZhi[todayZhiIdx]
	todayGanElem := ganWuXing[todayGanIdx]
	todayZhiElem := zhiWuXing[todayZhiIdx]

	dayMasterIdx := ganIndex(chart.DayMasterGan)
	dayZhi := chart.Pillars[2].Zhi
	ss := calcShiShen(dayMasterIdx, todayGanIdx)

	score := 78
	var reasons []string

	// 1. 今日干支五行是否命中喜用神
	if containsStr(chart.Favorable, todayGanElem) {
		score += 9
		reasons = append(reasons, fmt.Sprintf("今日天干%s(%s)正合你喜用五行，贵人与机会顺畅", todayGan, todayGanElem))
	} else if containsStr(chart.Unfavorable, todayGanElem) {
		score -= 4
	}
	if containsStr(chart.Favorable, todayZhiElem) {
		score += 6
	}

	// 2. 今日地支与命主日支关系
	zhiRel := fmt.Sprintf("日支%s与今日%s平和相伴", dayZhi, todayZhi)
	if isDiZhiLiuHe(dayZhi, todayZhi) {
		score += 8
		zhiRel = fmt.Sprintf("今日%s与你日支%s六合（人缘与合作运大旺）", todayZhi, dayZhi)
		reasons = append(reasons, "地支六合加持，适合沟通谈事、约会或推进重要合作")
	} else if isDiZhiSanHe(dayZhi, todayZhi) {
		score += 5
		zhiRel = fmt.Sprintf("今日%s与你日支%s三合（团队与贵人助力佳）", todayZhi, dayZhi)
	} else if isDiZhiChong(dayZhi, todayZhi) {
		score -= 6
		zhiRel = fmt.Sprintf("今日%s与你日支%s相冲（宜稳中求进，忌急躁冲动）", todayZhi, dayZhi)
		reasons = append(reasons, "日支逢冲主变动，重大决定宜放缓一步、以静制动")
	}

	// 3. 十神主题加权与宜忌
	suit, avoid, theme, quote := dailyShiShenAdvice(ss)
	if ss == "正财" || ss == "偏财" || ss == "食神" || ss == "正印" || ss == "正官" {
		score += 3
	}

	if score > 98 {
		score = 98
	}
	if score < 68 {
		score = 68
	}

	level := "中吉"
	switch {
	case score >= 90:
		level = "上上签"
	case score >= 83:
		level = "上吉"
	case score >= 75:
		level = "中吉"
	default:
		level = "平吉"
	}

	summary := theme
	if len(reasons) > 0 {
		summary = theme + "；" + strings.Join(reasons, "，") + "。"
	}

	// 幸运色取命主第一喜用神色
	luckyColor := "月光白 / 鎏金"
	if len(chart.LuckyColors) > 0 {
		luckyColor = chart.LuckyColors[0]
	}

	// 吉时：取与命主日支六合或三合之主时辰
	luckyHour := pickLuckyHour(chart.Favorable)

	return &DailyFortuneResult{
		DateSolar:   fmt.Sprintf("%d年%02d月%02d日", y, m, d),
		DateLunar:   FormatLunarDate(ly, lm, ld, lleap),
		DayGanZhi:   todayGan + todayZhi,
		DayWuXing:   todayGanElem + todayZhiElem,
		DayShiShen:  ss,
		ZhiRelation: zhiRel,
		Score:       score,
		Level:       level,
		Summary:     summary,
		LuckyColor:  luckyColor,
		LuckyHour:   luckyHour,
		Suitable:    suit,
		Avoid:       avoid,
		Quote:       quote,
	}
}

func dailyShiShenAdvice(ss string) (suit, avoid []string, theme, quote string) {
	switch ss {
	case "正财":
		return []string{"推进主业", "复盘财务", "务实签约"}, []string{"盲目投机", "冲动消费"},
			"今日正财主事，踏实耕耘易见实质回报", "一分耕耘一分收成，今日稳扎稳打便是最好的捷径。"
	case "偏财":
		return []string{"拓展人脉", "洽谈副业", "主动破冰"}, []string{"贪多嚼不烂", "大额借贷"},
			"今日偏财流转，社交活跃且易得意外灵感与机会", "风起于青萍之末，保持松弛与敏锐，好运自会敲门。"
	case "食神":
		return []string{"内容创作", "享受美食", "放松疗愈"}, []string{"过度拖延", "钻牛角尖"},
			"今日食神生辉，心情舒展、审美与表达在线", "把节奏放慢半拍，悦己之时，灵感与福气皆会聚拢。"
	case "伤官":
		return []string{"创意输出", "突破旧局", "展示才华"}, []string{"口直伤人", "硬顶规则"},
			"今日伤官透出，脑洞与表达欲极强，适合亮出个性", "锋芒藏于温润之中，既能惊艳众人，亦可从容收放。"
	case "正官":
		return []string{"汇报沟通", "立规建制", "考证学习"}, []string{"敷衍了事", "临时爽约"},
			"今日正官临日，条理清晰、易获上级或长辈认可", "守正笃实，今日你的专业与分寸感就是最好的名片。"
	case "七杀":
		return []string{"攻坚难题", "断舍离", "运动排压"}, []string{"情绪上头", "意气用事"},
			"今日七杀激发魄力，适合快刀斩乱麻处理积压事务", "压力是淬火的炉膛，稳住心神，今日可破一局。"
	case "正印":
		return []string{"阅读充电", "请教贵人", "休养生息"}, []string{"胡思乱想", "熬夜透支"},
			"今日正印护持，心境安稳、易得长辈或贵人指点", "静能生慧，今日宜向内滋养，自有春风化雨之喜。"
	case "偏印":
		return []string{"深度思考", "研究专长", "独处复盘"}, []string{"过度敏感", "无效社交"},
			"今日偏印启智，直觉敏锐、适合钻研冷门或专业问题", "不必迎合喧嚣，你的独特视角本就是稀缺天赋。"
	case "比肩":
		return []string{"平级合作", "坚持自我", "制定计划"}, []string{"固执己见", "攀比内耗"},
			"今日比肩助身，行动力与主见增强，宜专注自身节奏", "守住自己的定力，不疾不徐，自有同频之人并肩。"
	default: // 劫财
		return []string{"社群交流", "团队协作", "清理杂务"}, []string{"冲动花钱", "轻信口头承诺"},
			"今日劫财活跃，人情往来多，宜热情待人且守好钱包", "广结善缘而不失底线，今日以和为贵、量入为出。"
	}
}

func pickLuckyHour(fav []string) string {
	elem := "木"
	if len(fav) > 0 {
		elem = fav[0]
	}
	switch elem {
	case "木":
		return "卯时 (05:00-07:00) · 寅时 (03:00-05:00)"
	case "火":
		return "巳时 (09:00-11:00) · 午时 (11:00-13:00)"
	case "土":
		return "辰时 (07:00-09:00) · 未时 (13:00-15:00)"
	case "金":
		return "申时 (15:00-17:00) · 酉时 (17:00-19:00)"
	default:
		return "亥时 (21:00-23:00) · 子时 (23:00-01:00)"
	}
}
