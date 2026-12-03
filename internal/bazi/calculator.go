package bazi

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

var (
	tianGan    = []string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"}
	diZhi      = []string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}
	zodiacs    = []string{"鼠", "牛", "虎", "兔", "龙", "蛇", "马", "羊", "猴", "鸡", "狗", "猪"}
	ganWuXing  = []string{"木", "木", "火", "火", "土", "土", "金", "金", "水", "水"}
	zhiWuXing  = []string{"水", "土", "木", "木", "土", "火", "火", "土", "金", "金", "土", "水"}
	elemOrder  = []string{"木", "火", "土", "金", "水"}
)

// 地支藏干（本气、中气、余气）
var zhiHiddenGan = map[string][]string{
	"子": {"癸"},
	"丑": {"己", "癸", "辛"},
	"寅": {"甲", "丙", "戊"},
	"卯": {"乙"},
	"辰": {"戊", "乙", "癸"},
	"巳": {"丙", "庚", "戊"},
	"午": {"丁", "己"},
	"未": {"己", "丁", "乙"},
	"申": {"庚", "壬", "戊"},
	"酉": {"辛"},
	"戌": {"戊", "辛", "丁"},
	"亥": {"壬", "甲"},
}

// 完整六十甲子纳音表（30组对应 0..59，每两个干支共享一组纳音）
var naYinTable = []string{
	"海中金", "炉中火", "大林木", "路旁土", "剑锋金",
	"山头火", "涧下水", "城头土", "白蜡金", "杨柳木",
	"泉中水", "屋上土", "霹雳火", "松柏木", "长流水",
	"砂中金", "山下火", "平地木", "壁上土", "金箔金",
	"覆灯火", "天河水", "大驿土", "钗钏金", "桑柘木",
	"大溪水", "沙中土", "天上火", "石榴木", "大海水",
}

// 日主一句意象描述
var dayMasterDescs = map[string]string{
	"甲": "参天大树 · 正直有担当，自带向上破局的生命力",
	"乙": "柔韧藤萝 · 温润灵动，擅长借势而行、外柔内刚",
	"丙": "炽烈骄阳 · 明朗慷慨，天生自带光芒与感染力",
	"丁": "星火烛光 · 细腻内敛，洞察人心、温和而有定力",
	"戊": "厚重高山 · 沉稳守信，自带安全感与承载大局的气度",
	"己": "沃野田园 · 包容体贴，心思缜密、滋养万物的治愈系",
	"庚": "淬火名剑 · 果断飒爽，重情重义、遇强则强的破局者",
	"辛": "璀璨珠玉 · 精致优雅，审美独到、外秀内刚的质感派",
	"壬": "奔涌江河 · 聪慧豁达，格局开阔、不拘一格的造浪者",
	"癸": "清润甘露 · 灵秀通透，直觉敏锐、润物无声的思考者",
}

func ganIndex(g string) int {
	for i, v := range tianGan {
		if v == g {
			return i
		}
	}
	return 0
}

func zhiIndex(z string) int {
	for i, v := range diZhi {
		if v == z {
			return i
		}
	}
	return 0
}

func ganZhiIndex(ganIdx, zhiIdx int) int {
	// 60 甲子中满足 idx%10 == ganIdx 且 idx%12 == zhiIdx
	for i := 0; i < 60; i++ {
		if i%10 == ganIdx && i%12 == zhiIdx {
			return i
		}
	}
	return 0
}

func getNaYin(ganIdx, zhiIdx int) string {
	idx := ganZhiIndex(ganIdx, zhiIdx)
	return naYinTable[idx/2]
}

// getXunKong 计算该柱干支所属旬的空亡地支
func getXunKong(ganIdx, zhiIdx int) string {
	// 旬首地支索引 = (zhiIdx - ganIdx + 12) % 12，空亡为旬首前两位地支
	xunStart := (zhiIdx - ganIdx + 12) % 12
	k1 := (xunStart + 10) % 12
	k2 := (xunStart + 11) % 12
	return diZhi[k1] + diZhi[k2]
}

// calcShiShen 计算 targetGan 相对于 dayGan 的十神（严格校准：异性生为正印，同性生为偏印）
func calcShiShen(dayGanIdx, targetGanIdx int) string {
	dayElem := dayGanIdx / 2       // 0木 1火 2土 3金 4水
	targetElem := targetGanIdx / 2 // 0木 1火 2土 3金 4水
	sameYinYang := (dayGanIdx % 2) == (targetGanIdx % 2)

	diff := (targetElem - dayElem + 5) % 5
	switch diff {
	case 0: // 同我
		if sameYinYang {
			return "比肩"
		}
		return "劫财"
	case 1: // 我生
		if sameYinYang {
			return "食神"
		}
		return "伤官"
	case 2: // 我克
		if sameYinYang {
			return "偏财"
		}
		return "正财"
	case 3: // 克我
		if sameYinYang {
			return "七杀"
		}
		return "正官"
	case 4: // 生我
		if sameYinYang {
			return "偏印"
		}
		return "正印"
	}
	return ""
}

// elementSeasonState 返回某五行在某月支的旺相休囚死状态
func elementSeasonState(elem, monthZhi string) string {
	// 月支五行旺季：寅卯木、巳午火、申酉金、亥子水、辰戌丑未土
	var wangElem string
	switch monthZhi {
	case "寅", "卯":
		wangElem = "木"
	case "巳", "午":
		wangElem = "火"
	case "申", "酉":
		wangElem = "金"
	case "亥", "子":
		wangElem = "水"
	default:
		wangElem = "土"
	}
	idx := func(e string) int {
		for i, v := range elemOrder {
			if v == e {
				return i
			}
		}
		return 0
	}
	d := (idx(elem) - idx(wangElem) + 5) % 5
	switch d {
	case 0:
		return "旺"
	case 1:
		return "相"
	case 4:
		return "休"
	case 3:
		return "囚"
	case 2:
		return "死"
	}
	return "平"
}

// Calculate 计算完整八字命盘
func Calculate(req ChartRequest) (*ChartResult, error) {
	if req.Year < 1900 || req.Year > 2100 {
		return nil, fmt.Errorf("出生年份需在 1900 至 2100 之间")
	}
	if req.Month < 1 || req.Month > 12 || req.Day < 1 || req.Day > 31 {
		return nil, fmt.Errorf("出生月日不合法")
	}
	unknownHour := req.UnknownHour || req.Hour < 0
	calcHour := req.Hour
	if unknownHour || calcHour < 0 || calcHour > 23 {
		calcHour = 12
	}
	if req.Minute < 0 || req.Minute > 59 {
		req.Minute = 0
	}

	sYear, sMonth, sDay := req.Year, req.Month, req.Day
	if req.CalendarType == "lunar" {
		var err error
		sYear, sMonth, sDay, err = LunarToSolar(req.Year, req.Month, req.Day, req.IsLeapMonth)
		if err != nil {
			return nil, err
		}
	}

	birthTime := time.Date(sYear, time.Month(sMonth), sDay, calcHour, req.Minute, 0, 0, cstLoc)
	// 验证公历日期是否自动溢出（如 2 月 30 日）
	if birthTime.Year() != sYear || int(birthTime.Month()) != sMonth || birthTime.Day() != sDay {
		return nil, fmt.Errorf("公历日期 %d-%02d-%02d 不存在", sYear, sMonth, sDay)
	}

	// 可选：按出生地城市经度校正真太阳时（基准东经 120°）
	trueSolarNote := ""
	cityKey := strings.TrimSpace(req.City)
	if cityKey != "" && !unknownHour {
		if lng, ok := lookupCityLongitude(cityKey); ok {
			offsetMin := int(math.Round((lng - 120.0) * 4.0))
			if offsetMin != 0 {
				birthTime = birthTime.Add(time.Duration(offsetMin) * time.Minute)
				sYear, sMonth, sDay = birthTime.Year(), int(birthTime.Month()), birthTime.Day()
				calcHour = birthTime.Hour()
				sign := "+"
				if offsetMin < 0 {
					sign = ""
				}
				trueSolarNote = fmt.Sprintf("%s（东经%.1f°）真太阳时 %s%d 分钟 → %02d:%02d", cityKey, lng, sign, offsetMin, birthTime.Hour(), birthTime.Minute())
			} else {
				trueSolarNote = fmt.Sprintf("%s（东经%.1f°）与北京时间一致", cityKey, lng)
			}
		}
	}

	lYear, lMonth, lDay, lLeap := SolarToLunar(sYear, sMonth, sDay)

	// 1. 年柱（以立春精确时刻为界）
	liChun := SolarTermTime(sYear, 2, 4, 315)
	baziYear := sYear
	if birthTime.Before(liChun) {
		baziYear = sYear - 1
	}
	yearGanIdx := ((baziYear - 4) % 10 + 10) % 10
	yearZhiIdx := ((baziYear - 4) % 12 + 12) % 12

	// 2. 月柱（以十二节精确时刻为界 + 五虎遁）
	jies := YearJieMoments(sYear)
	monthOrder := 10 // 默认小寒前为上一年子月(十一月)
	var prevJie, nextJie time.Time
	for i := 0; i < len(jies); i++ {
		if !birthTime.Before(jies[i].Time) {
			monthOrder = jies[i].MonthIndex
			prevJie = jies[i].Time
			if i+1 < len(jies) {
				nextJie = jies[i+1].Time
			}
		} else {
			if nextJie.IsZero() {
				nextJie = jies[i].Time
			}
			break
		}
	}
	if prevJie.IsZero() {
		prevJie = SolarTermTime(sYear-1, 12, 7, 255)
	}
	monthZhiIdx := (monthOrder + 2) % 12 // 0->寅(2), 1->卯(3)...
	// 五虎遁：甲己(0,5)->丙(2), 乙庚(1,6)->戊(4), 丙辛(2,7)->庚(6), 丁壬(3,8)->壬(8), 戊癸(4,9)->甲(0)
	monthGanBase := ((yearGanIdx % 5) * 2 + 2) % 10
	monthGanIdx := (monthGanBase + monthOrder) % 10

	// 3. 日柱（基准：2000-01-01 为戊午日，60甲子索引 54；23:00 晚子时按次日计）
	dayCalcDate := time.Date(sYear, time.Month(sMonth), sDay, 0, 0, 0, 0, cstLoc)
	if !unknownHour && calcHour == 23 {
		dayCalcDate = dayCalcDate.AddDate(0, 0, 1)
	}
	base2000 := time.Date(2000, 1, 1, 0, 0, 0, 0, cstLoc)
	daysDiff := int(math.Round(dayCalcDate.Sub(base2000).Hours() / 24.0))
	dayGZIdx := ((54 + daysDiff) % 60 + 60) % 60
	dayGanIdx := dayGZIdx % 10
	dayZhiIdx := dayGZIdx % 12

	// 4. 时柱（五鼠遁；若时辰不详则留空标记为未知，采用三柱排盘）
	hourZhiIdx := ((calcHour + 1) / 2) % 12
	hourGanBase := ((dayGanIdx % 5) * 2) % 10
	hourGanIdx := (hourGanBase + hourZhiIdx) % 10

	makePillar := func(label string, gIdx, zIdx int, isDay bool) Pillar {
		g := tianGan[gIdx]
		z := diZhi[zIdx]
		ss := "日主"
		if !isDay {
			ss = calcShiShen(dayGanIdx, gIdx)
		}
		hiddens := zhiHiddenGan[z]
		hiddenSS := make([]string, len(hiddens))
		for i, hg := range hiddens {
			hiddenSS[i] = calcShiShen(dayGanIdx, ganIndex(hg))
		}
		return Pillar{
			Label:         label,
			Gan:           g,
			Zhi:           z,
			GanZhi:        g + z,
			GanWuXing:     ganWuXing[gIdx],
			ZhiWuXing:     zhiWuXing[zIdx],
			ShiShen:       ss,
			HiddenGan:     hiddens,
			HiddenShiShen: hiddenSS,
			NaYin:         getNaYin(gIdx, zIdx),
			XunKong:       getXunKong(gIdx, zIdx),
		}
	}

	hourPillar := makePillar("时柱", hourGanIdx, hourZhiIdx, false)
	if unknownHour {
		hourPillar = Pillar{
			Label:         "时柱",
			Gan:           "未",
			Zhi:           "知",
			GanZhi:        "时辰不详",
			GanWuXing:     "",
			ZhiWuXing:     "",
			ShiShen:       "三柱推演",
			HiddenGan:     []string{"不详"},
			HiddenShiShen: []string{},
			NaYin:         "时辰未知",
			XunKong:       "—",
		}
	}

	pillars := []Pillar{
		makePillar("年柱", yearGanIdx, yearZhiIdx, false),
		makePillar("月柱", monthGanIdx, monthZhiIdx, false),
		makePillar("日柱", dayGanIdx, dayZhiIdx, true),
		hourPillar,
	}

	// 5. 五行加权能量评估（天干 + 地支藏干本/中/余气 + 月令权重；时辰不详时仅统计前三柱）
	scores := map[string]float64{"木": 0, "火": 0, "土": 0, "金": 0, "水": 0}
	counts := map[string]int{"木": 0, "火": 0, "土": 0, "金": 0, "水": 0}
	for i, p := range pillars {
		if i == 3 && unknownHour {
			continue
		}
		counts[p.GanWuXing]++
		counts[p.ZhiWuXing]++

		// 天干分值
		ganWeight := 10.0
		if i == 2 { // 日主本身适当计权
			ganWeight = 10.0
		}
		scores[p.GanWuXing] += ganWeight

		// 地支按藏干分值（月令权重 2.2 倍）
		zhiMult := 1.0
		if i == 1 {
			zhiMult = 2.2
		}
		hiddens := p.HiddenGan
		switch len(hiddens) {
		case 1:
			scores[ganWuXing[ganIndex(hiddens[0])]] += 12.0 * zhiMult
		case 2:
			scores[ganWuXing[ganIndex(hiddens[0])]] += 9.0 * zhiMult
			scores[ganWuXing[ganIndex(hiddens[1])]] += 3.5 * zhiMult
		case 3:
			scores[ganWuXing[ganIndex(hiddens[0])]] += 7.5 * zhiMult
			scores[ganWuXing[ganIndex(hiddens[1])]] += 3.0 * zhiMult
			scores[ganWuXing[ganIndex(hiddens[2])]] += 2.0 * zhiMult
		}
	}

	totalScore := 0.0
	for _, e := range elemOrder {
		totalScore += scores[e]
	}

	wxStats := make([]WuXingScore, 0, 5)
	for _, e := range elemOrder {
		pct := int(math.Round(scores[e] / totalScore * 100.0))
		level := "中和"
		if counts[e] == 0 && scores[e] < 4 {
			level = "极弱/缺"
		} else if pct >= 30 {
			level = "偏旺"
		} else if pct <= 10 {
			level = "偏弱"
		}
		wxStats = append(wxStats, WuXingScore{
			Element: e,
			Score:   math.Round(scores[e]*10) / 10,
			Percent: pct,
			Count:   counts[e],
			Level:   level,
		})
	}

	// 6. 旺衰评估与喜用神推算
	dayElem := ganWuXing[dayGanIdx]
	motherElem := elemOrder[(elemIndex(dayElem)+4)%5] // 生我者（印）
	childElem := elemOrder[(elemIndex(dayElem)+1)%5]  // 我生者（食伤）
	wealthElem := elemOrder[(elemIndex(dayElem)+2)%5] // 我克者（财）
	officeElem := elemOrder[(elemIndex(dayElem)+3)%5] // 克我者（官杀）

	helpRatio := (scores[dayElem] + scores[motherElem]) / totalScore
	seasonState := elementSeasonState(dayElem, pillars[1].Zhi)
	deLing := seasonState == "旺" || seasonState == "相"

	var strength string
	var favorable, unfavorable []string
	switch {
	case helpRatio >= 0.56:
		strength = "身旺"
		favorable = []string{childElem, wealthElem, officeElem}
		unfavorable = []string{dayElem, motherElem}
	case helpRatio >= 0.48:
		strength = "偏旺"
		favorable = []string{wealthElem, officeElem, childElem}
		unfavorable = []string{motherElem, dayElem}
	case helpRatio >= 0.40:
		strength = "中和"
		// 中和则补最弱之五行，同时兼顾调候
		favorable = pickBalancedFavorable(scores, pillars[1].Zhi)
		unfavorable = pickStrongest(scores, 1)
	case helpRatio >= 0.30:
		strength = "偏弱"
		favorable = []string{motherElem, dayElem}
		unfavorable = []string{officeElem, wealthElem}
	default:
		strength = "身弱"
		favorable = []string{motherElem, dayElem}
		unfavorable = []string{officeElem, childElem, wealthElem}
	}

	// 调候微调：冬生（亥子丑）喜火暖局，夏生（巳午未）喜水润局
	tiaoHouNote := ""
	switch pillars[1].Zhi {
	case "亥", "子", "丑":
		tiaoHouNote = "生于寒冬，全局宜见火暖局调候"
		if !containsStr(favorable, "火") && strength != "身旺" {
			favorable = append(favorable, "火")
		}
	case "巳", "午", "未":
		tiaoHouNote = "生于炎夏，全局宜见水润泽调候"
		if !containsStr(favorable, "水") && strength != "身弱" {
			favorable = append(favorable, "水")
		}
	}
	if len(favorable) > 2 {
		favorable = favorable[:2]
	}
	if len(unfavorable) > 2 {
		unfavorable = unfavorable[:2]
	}

	lingDesc := "失令"
	if deLing {
		lingDesc = "得令"
	}
	strengthReason := fmt.Sprintf("生于%s月（日主%s处于%s地，%s），印比生扶占比约 %d%%",
		pillars[1].Zhi, dayElem, seasonState, lingDesc, int(math.Round(helpRatio*100)))
	if tiaoHouNote != "" {
		strengthReason += "；" + tiaoHouNote
	}

	// 7. 大运计算（阳男阴女顺排，阴男阳女逆排）
	isMale := req.Gender != "female"
	genderText := "男"
	if !isMale {
		genderText = "女"
	}
	isYearYang := yearGanIdx%2 == 0
	forward := (isYearYang && isMale) || (!isYearYang && !isMale)

	var diffHours float64
	if forward {
		diffHours = nextJie.Sub(birthTime).Hours()
	} else {
		diffHours = birthTime.Sub(prevJie).Hours()
	}
	if diffHours < 0 {
		diffHours = 24
	}
	// 3天=1岁（72小时=1岁）
	startAgeFloat := diffHours / 72.0
	startYears := int(math.Floor(startAgeFloat))
	startMonths := int(math.Round((startAgeFloat - float64(startYears)) * 12.0))
	if startMonths == 12 {
		startYears++
		startMonths = 0
	}
	startYunAge := startYears
	if startMonths >= 6 {
		startYunAge++
	}
	if startYunAge < 1 {
		startYunAge = 1
	}

	dirLabel := "顺排"
	if !forward {
		dirLabel = "逆排"
	}
	startYunDesc := fmt.Sprintf("出生后约 %d 岁 %d 个月起运（%s）", startYears, startMonths, dirLabel)

	nowYear := time.Now().In(cstLoc).Year()
	daYun := make([]DaYunItem, 0, 8)
	curG, curZ := monthGanIdx, monthZhiIdx
	for i := 0; i < 8; i++ {
		if forward {
			curG = (curG + 1) % 10
			curZ = (curZ + 1) % 12
		} else {
			curG = (curG + 9) % 10
			curZ = (curZ + 11) % 12
		}
		sAge := startYunAge + i*10
		eAge := sAge + 9
		sy := sYear + sAge
		ey := sYear + eAge
		daYun = append(daYun, DaYunItem{
			Index:     i + 1,
			StartYear: sy,
			EndYear:   ey,
			StartAge:  sAge,
			EndAge:    eAge,
			GanZhi:    tianGan[curG] + diZhi[curZ],
			ShiShen:   calcShiShen(dayGanIdx, curG),
			IsCurrent: nowYear >= sy && nowYear <= ey,
		})
	}

	// 当前流年干支
	nowG := ((nowYear - 4) % 10 + 10) % 10
	nowZ := ((nowYear - 4) % 12 + 12) % 12
	currentYearGZ := fmt.Sprintf("%d %s%s年", nowYear, tianGan[nowG], diZhi[nowZ])

	// 幸运元素
	colors, dirs, nums := luckyElements(favorable)

	// 神煞（时辰不详时跳过时柱避免误判）
	shenShaPillars := pillars
	if unknownHour {
		shenShaPillars = pillars[:3]
	}
	shenSha := CalcShenSha(shenShaPillars)

	// 昵称兜底
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "有缘人"
	}

	solarDateStr := fmt.Sprintf("%d年%02d月%02d日 %02d:%02d", sYear, sMonth, sDay, calcHour, req.Minute)
	if unknownHour {
		solarDateStr = fmt.Sprintf("%d年%02d月%02d日（时辰不详）", sYear, sMonth, sDay)
	}

	star := ConstellationByDate(sMonth, sDay)

	return &ChartResult{
		Name:           name,
		Gender:         genderText,
		SolarDate:      solarDateStr,
		LunarDate:      FormatLunarDate(lYear, lMonth, lDay, lLeap),
		UnknownHour:    unknownHour,
		Zodiac:         zodiacs[yearZhiIdx],
		Constellation:  star.Name + " " + star.Symbol,
		Pillars:        pillars,
		DayMaster:      tianGan[dayGanIdx] + dayElem,
		DayMasterGan:   tianGan[dayGanIdx],
		DayMasterElem:  dayElem,
		DayMasterDesc:  dayMasterDescs[tianGan[dayGanIdx]],
		DayNaYin:       pillars[2].NaYin,
		MonthSeason:    fmt.Sprintf("%s月 · %s%s", pillars[1].Zhi, dayElem, seasonState),
		Strength:       strength,
		StrengthReason: strengthReason,
		Favorable:      favorable,
		Unfavorable:    unfavorable,
		LuckyColors:    colors,
		LuckyDirs:      dirs,
		LuckyNumbers:   nums,
		WuXingStats:    wxStats,
		ShenSha:        shenSha,
		StartYunDesc:   startYunDesc,
		DaYun:          daYun,
		CurrentYearGZ:  currentYearGZ,
		PoemTag:        fmt.Sprintf("%s%s · %s", pillars[2].GanZhi, pillars[2].NaYin, strength),
		TrueSolarNote:  trueSolarNote,
		TargetPeriod:   strings.TrimSpace(req.TargetPeriod),
	}, nil
}

// 全国主要城市东经表（用于真太阳时换算，每差 1° 经度相差 4 分钟）
var cityLongitude = map[string]float64{
	"北京": 116.4, "上海": 121.5, "天津": 117.2, "重庆": 106.5,
	"广州": 113.3, "深圳": 114.1, "杭州": 120.2, "南京": 118.8,
	"苏州": 120.6, "成都": 104.1, "武汉": 114.3, "西安": 108.9,
	"长沙": 112.9, "郑州": 113.6, "济南": 117.0, "青岛": 120.4,
	"沈阳": 123.4, "大连": 121.6, "长春": 125.3, "哈尔滨": 126.6,
	"福州": 119.3, "厦门": 118.1, "合肥": 117.2, "南昌": 115.9,
	"昆明": 102.7, "贵阳": 106.7, "南宁": 108.4, "海口": 110.3,
	"太原": 112.5, "石家庄": 114.5, "呼和浩特": 111.7, "兰州": 103.8,
	"银川": 106.3, "西宁": 101.8, "拉萨": 91.1, "乌鲁木齐": 87.6,
	"香港": 114.2, "澳门": 113.5, "台北": 121.5,
}

func lookupCityLongitude(city string) (float64, bool) {
	city = strings.TrimSuffix(strings.TrimSpace(city), "市")
	if v, ok := cityLongitude[city]; ok {
		return v, true
	}
	for k, v := range cityLongitude {
		if strings.Contains(city, k) {
			return v, true
		}
	}
	return 0, false
}

func elemIndex(e string) int {
	for i, v := range elemOrder {
		if v == e {
			return i
		}
	}
	return 0
}

func containsStr(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

func pickBalancedFavorable(scores map[string]float64, monthZhi string) []string {
	type kv struct {
		k string
		v float64
	}
	var list []kv
	for _, e := range elemOrder {
		list = append(list, kv{e, scores[e]})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].v < list[j].v })
	res := []string{list[0].k, list[1].k}
	if monthZhi == "亥" || monthZhi == "子" || monthZhi == "丑" {
		if !containsStr(res, "火") {
			res[1] = "火"
		}
	}
	return res
}

func pickStrongest(scores map[string]float64, n int) []string {
	type kv struct {
		k string
		v float64
	}
	var list []kv
	for _, e := range elemOrder {
		list = append(list, kv{e, scores[e]})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].v > list[j].v })
	res := make([]string, 0, n)
	for i := 0; i < n && i < len(list); i++ {
		res = append(res, list[i].k)
	}
	return res
}

func luckyElements(fav []string) (colors, dirs, nums []string) {
	colorMap := map[string]string{"木": "青翠/森绿", "火": "朱砂红/绛紫", "土": "琥珀黄/大地棕", "金": "月光白/鎏金", "水": "玄墨黑/星夜蓝"}
	dirMap := map[string]string{"木": "东方", "火": "南方", "土": "中宫/西南", "金": "西方/西北", "水": "北方"}
	numMap := map[string]string{"木": "3、8", "火": "2、7", "土": "5、0", "金": "4、9", "水": "1、6"}
	for _, e := range fav {
		if c, ok := colorMap[e]; ok {
			colors = append(colors, c)
		}
		if d, ok := dirMap[e]; ok {
			dirs = append(dirs, d)
		}
		if n, ok := numMap[e]; ok {
			nums = append(nums, n)
		}
	}
	return
}
