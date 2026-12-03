package bazi

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
)

// --- 1. 传统 81 数理核心表 ---

type shuliInfo struct {
	Level string // 大吉 / 吉 / 半吉 / 宜化解
	Title string
	Desc  string
}

var shuli81 = [82]shuliInfo{
	0:  {"吉", "圆满归元", "归零重启，万象更新。"},
	1:  {"大吉", "太极之数", "万物开泰，生发无穷，利禄亨通，自带开局气场。"},
	2:  {"宜化解", "混沌未定", "进退思虑较多，宜借贵人之力稳步前行。"},
	3:  {"大吉", "进取如意", "增进繁荣，吉祥如意，行动力与人缘兼备。"},
	4:  {"宜化解", "磨砺生慧", "好事多磨，脚踏实地可化压力为底气。"},
	5:  {"大吉", "福禄长寿", "阴阳和合，精神愉快，荣誉达利，稳中有升。"},
	6:  {"大吉", "安稳余庆", "吉人天相，得天时地利，厚德载物。"},
	7:  {"大吉", "刚毅果断", "独立权威，勇往直前，破局能力极强。"},
	8:  {"大吉", "意志坚刚", "勤勉发展，富于进取，厚积薄发必成大器。"},
	9:  {"宜化解", "大成须慎", "才华出众但易思虑过重，守稳节奏即见晴天。"},
	10: {"宜化解", "盈满则省", "阶段收尾之象，宜定期复盘，戒骄戒躁。"},
	11: {"大吉", "旱苗逢雨", "万物更新，调顺发达，稳健向上，名利双收。"},
	12: {"宜化解", "薄弱蓄力", "宜专注深耕一技之长，切忌战线拉得过长。"},
	13: {"大吉", "智略超群", "才艺多能，博学多才，充满智慧与贵人缘。"},
	14: {"宜化解", "破茧考验", "外柔内刚，经历阶段调整后反而更显独立。"},
	15: {"大吉", "福寿双全", "谦和大度，人脉广聚，富贵荣华，顺水推舟。"},
	16: {"大吉", "贵人相助", "厚重载德，安富尊荣，兴家立业之大吉数。"},
	17: {"半吉", "突破万难", "刚柔并济，有魄力有胆识，贵人助力可登高峰。"},
	18: {"大吉", "有志竟成", "铁镜重磨，权威显达，博得名利，实干生财。"},
	19: {"宜化解", "风云遮月", "头脑敏锐但易遇波折，保持平常心即可安渡。"},
	20: {"宜化解", "实而不华", "宜务实积累，少做高风险博弈，稳守即赢。"},
	21: {"大吉", "明月中天", "光风霁月，万物确立，官运亨通，大搏名利。"},
	22: {"宜化解", "秋草逢霜", "重在借势协作，与乐观同频者同行可转运。"},
	23: {"大吉", "旭日东升", "壮丽壮观，权威旺盛，功名荣达，势不可挡。"},
	24: {"大吉", "家门余庆", "金钱丰盈，白手成家，财源广进之大吉数。"},
	25: {"大吉", "资性英敏", "才能奇特，英俊刚毅，资性聪敏，稳步腾飞。"},
	26: {"半吉", "变怪奇异", "英雄侠义，波澜起伏中见真章，适合创意破局。"},
	27: {"半吉", "足智多谋", "先苦后甜，自我要求高，学会柔和沟通则顺遂。"},
	28: {"宜化解", "阔水浮萍", "变动较多，适合向外拓展或跨界，忌原地内耗。"},
	29: {"大吉", "智谋兼备", "财力归集，名闻海内，成就大业之智者数。"},
	30: {"半吉", "浮沉不定", "吉凶参半，把握好关键窗口期即可一跃而起。"},
	31: {"大吉", "春日花开", "智勇得志，博得名利，统领众人，繁荣富贵。"},
	32: {"大吉", "宝马金鞍", "侥幸多望，贵人得助，财帛如裕，惊喜连连。"},
	33: {"大吉", "旭日升天", "鸾凤相会，名闻天下，隆昌至极，气场强大。"},
	34: {"宜化解", "破旧立新", "不破不立，经历舍弃后方能轻装迎来新局。"},
	35: {"大吉", "温和平静", "优雅发展，智达通透，文艺与专业领域尤佳。"},
	36: {"宜化解", "波澜重叠", "重义气、善担当，注意量力而行、留足余地。"},
	37: {"大吉", "权威显达", "热诚忠信，宜着雅量，终身荣富，吉庆有余。"},
	38: {"半吉", "磨铁成针", "刻意经营，专业深耕，在技艺与学术上大放异彩。"},
	39: {"大吉", "富贵荣华", "财帛丰盈，暗藏大运，德望兼备，顺势而兴。"},
	40: {"半吉", "智谋胆力", "谨守谦逊，退一步海阔天空，稳健即可保胜。"},
	41: {"大吉", "纯阳独秀", "德高望重，事事如意，自成大业，名利双全。"},
	42: {"半吉", "寒蝉在柳", "十艺不成宜聚焦，选定一条主赛道必能出彩。"},
	43: {"半吉", "散财成名", "外显华丽，宜重实际储蓄与长期主义规划。"},
	44: {"宜化解", "须眉难展", "暂避锋芒、潜心沉淀，蓄力待时则后发制人。"},
	45: {"大吉", "顺风扬帆", "新生泰和，智谋经纬，大展宏图，万事顺遂。"},
	46: {"宜化解", "罗网系身", "细节决定成败，凡事留书面契约可避隐患。"},
	47: {"大吉", "点石成金", "开花之象，祯祥吉庆，进取如意，贵人盈门。"},
	48: {"大吉", "青松立鹤", "德智兼备，出身清贵，有德有才，名利双收。"},
	49: {"宜化解", "转变之数", "吉凶互转，心态决定走向，宜稳中求变。"},
	50: {"半吉", "小舟入海", "一成一败，吉中有慎，见好就收便能长盈。"},
	51: {"半吉", "盛衰交加", "前期蓄势、后期发力，稳扎稳打自然渐入佳境。"},
	52: {"大吉", "达眼先见", "草木逢春，雨过天晴，先见之明，功成名就。"},
	53: {"半吉", "曲卷难星", "外实内虚，注重内在修养与健康作息即可转吉。"},
	54: {"宜化解", "石上栽花", "换个土壤便能开花，不必在不适合的赛道死磕。"},
	55: {"半吉", "善善得善", "外美内实，保持真诚与克制，渐进可得大成。"},
	56: {"宜化解", "浪里行舟", "凡事提前准备预案，循序渐进自能化险为夷。"},
	57: {"大吉", "寒雪青松", "最大荣运，资性刚毅，先历小磨而后大发。"},
	58: {"半吉", "晚行遇月", "先苦后甘，宽宏大量，中年以后渐入坦途。"},
	59: {"宜化解", "寒蝉悲风", "减少犹豫内耗，遇事果断请教前辈可破迷局。"},
	60: {"宜化解", "无谋之象", "谋定而后动，做足功课再出手便无后顾之忧。"},
	61: {"大吉", "牡丹芙蓉", "名利双收，修炼积德，谦逊待人则福泽绵长。"},
	62: {"宜化解", "基础虚弱", "先把基本盘打牢，切忌急于求成与盲目扩张。"},
	63: {"大吉", "富贵荣华", "身心安泰，雨露惠泽，万物春荣，繁荣昌盛。"},
	64: {"宜化解", "骨肉分离", "多关注身边亲友沟通，温柔表达能化解隔阂。"},
	65: {"大吉", "富贵长寿", "光明正大，天长地久，家运隆昌，福寿绵长。"},
	66: {"宜化解", "岩头步马", "行稳致远，凡事留三分余地便能稳操胜券。"},
	67: {"大吉", "财路亨通", "志气坚强，贵人相助，事事顺遂，功成名就。"},
	68: {"大吉", "兴家立业", "思虑周详，计划力行，不失先机，集众望成大业。"},
	69: {"宜化解", "非业非力", "忌心浮气躁，沉下心做好当下事即是最好的转运。"},
	70: {"宜化解", "残菊逢霜", "断舍离旧消耗，轻装上阵反能迎来新机。"},
	71: {"半吉", "石上金花", "内心充实，若能提升执行落地力则收获颇丰。"},
	72: {"半吉", "荣枯并存", "居安思危，守正出奇，平稳中自有福分。"},
	73: {"半吉", "志高力微", "有理想有格局，找对靠谱搭档便能事半功倍。"},
	74: {"宜化解", "沉沦逆境", "以退为进、借势休整，养精蓄锐待下一轮周期。"},
	75: {"半吉", "守则可安", "吉中带平，稳守主业、不贪冒进即享安康。"},
	76: {"宜化解", "倾覆离散", "重在团结协作与财务风控，稳健方能长久。"},
	77: {"半吉", "家庭有悦", "半吉之象，得失相伴，保持乐观自有贵人解围。"},
	78: {"半吉", "晚景荣华", "先勤后享，踏实积累，越往后越显从容丰盛。"},
	79: {"宜化解", "挽回乏力", "及时止损也是一种智慧，换条路风景更好。"},
	80: {"宜化解", "吉星归隐", "功成身退或重新出发之象，清空执念迎新生。"},
	81: {"大吉", "万物回春", "还原复始，最极之数，圆满繁荣，生生不息。"},
}

func getShuli(n int) (int, shuliInfo) {
	if n <= 0 {
		n = 1
	}
	idx := n % 80
	if idx == 0 {
		idx = 80
	}
	if n == 81 {
		idx = 81
	}
	return idx, shuli81[idx]
}

// --- 2. 万能号码测吉凶（手机号 / QQ号 / 车牌号 / 幸运数字） ---

type NumberRequest struct {
	Category string `json:"category"`  // phone | qq | plate | lucky
	Value    string `json:"value"`
	WishElem string `json:"wish_elem"` // 可选喜用五行：木/火/土/金/水
}

type NumberResult struct {
	Category     string   `json:"category"`
	CatLabel     string   `json:"cat_label"`
	Value        string   `json:"value"`
	Score        int      `json:"score"`
	Level        string   `json:"level"`
	ShuliNum     int      `json:"shuli_num"`
	ShuliTitle   string   `json:"shuli_title"`
	ShuliDesc    string   `json:"shuli_desc"`
	Element      string   `json:"element"`
	ElementDesc  string   `json:"element_desc"`
	WishMatch    string   `json:"wish_match,omitempty"`
	Energies     []string `json:"energies"` // 命中的八星磁场标签
	Advice       string   `json:"advice"`
	Context      string   `json:"context"`
}

type NumberCompareRequest struct {
	Category string   `json:"category"`
	Values   []string `json:"values"`
	WishElem string   `json:"wish_elem"`
}

type NumberCompareResult struct {
	CatLabel string          `json:"cat_label"`
	WishElem string          `json:"wish_elem,omitempty"`
	Best     *NumberResult   `json:"best"`
	Items    []*NumberResult `json:"items"`
	Summary  string          `json:"summary"`
	Context  string          `json:"context"`
}

var pairEnergyMap = map[string]string{
	"13": "天医·正财贵人", "31": "天医·正财贵人", "68": "天医·丰盛聚财", "86": "天医·丰盛聚财",
	"49": "天医·智慧生财", "94": "天医·智慧生财", "27": "天医·灵动桃花", "72": "天医·灵动桃花",
	"19": "延年·事业掌权", "91": "延年·事业掌权", "78": "延年·专业稳重", "87": "延年·专业稳重",
	"34": "延年·务实担当", "43": "延年·务实担当", "26": "延年·细腻统筹", "62": "延年·细腻统筹",
	"14": "生气·贵人爆棚", "41": "生气·贵人爆棚", "67": "生气·乐天好人缘", "76": "生气·乐天好人缘",
	"39": "生气·豁达生机", "93": "生气·豁达生机", "28": "生气·随和助力", "82": "生气·随和助力",
	"11": "伏位·稳健蓄力", "22": "伏位·耐心守成", "33": "伏位·厚积薄发", "44": "伏位·条理清晰",
	"66": "伏位·顺遂安稳", "77": "伏位·笃定专注", "88": "伏位·聚气兴旺", "99": "伏位·长久圆满",
	"12": "绝命·果敢破局(忌冲动)", "21": "绝命·果敢破局(忌冲动)", "69": "绝命·敢拼敢闯(宜控险)", "96": "绝命·敢拼敢闯(宜控险)",
	"18": "五鬼·灵感奇才(宜早睡)", "81": "五鬼·灵感奇才(宜早睡)", "79": "五鬼·思维敏锐(忌多疑)", "97": "五鬼·思维敏锐(忌多疑)",
	"16": "六煞·高审美桃花(忌内耗)", "61": "六煞·高审美桃花(忌内耗)", "47": "六煞·人际亲和(守边界)", "74": "六煞·人际亲和(守边界)",
	"17": "祸害·口才出众(宜柔和)", "71": "祸害·口才出众(宜柔和)", "89": "祸害·表达力强(戒急躁)", "98": "祸害·表达力强(戒急躁)",
}

func hetuElement(digit int) (string, string) {
	switch digit % 10 {
	case 1, 6:
		return "水", "主智慧流动、人脉圆融与偏财机缘"
	case 2, 7:
		return "火", "主热情曝光、表达感染力与事业冲劲"
	case 3, 8:
		return "木", "主生发成长、创造力与贵人长线扶持"
	case 4, 9:
		return "金", "主果断决断、专业权威与财富收敛"
	default:
		return "土", "主沉稳承载、包容聚气与稳中求胜"
	}
}

func AnalyzeNumber(req NumberRequest) (*NumberResult, error) {
	val := strings.ToUpper(strings.TrimSpace(req.Value))
	if val == "" {
		return nil, fmt.Errorf("请输入要测算的号码")
	}

	catLabel := map[string]string{
		"phone": "手机号",
		"qq":    "QQ号",
		"plate": "车牌号",
		"lucky": "幸运数字",
	}[req.Category]
	if catLabel == "" {
		req.Category = "phone"
		catLabel = "手机号"
	}

	// 提取数字序列（车牌字母按 A=1..Z=26 映射参与数理计算）
	var digits []int
	var digitChars strings.Builder
	totalVal := 0
	for _, r := range val {
		if r >= '0' && r <= '9' {
			d := int(r - '0')
			digits = append(digits, d)
			digitChars.WriteRune(r)
			totalVal = totalVal*10 + d
			if totalVal > 100000000 {
				totalVal = totalVal % 10000000
			}
		} else if r >= 'A' && r <= 'Z' {
			v := int(r-'A') + 1
			totalVal += v
		}
	}
	if len(digits) == 0 && totalVal == 0 {
		return nil, fmt.Errorf("号码中未识别到有效数字或字母")
	}

	// 手机号取后 4 位为主数理（最贴合民间手机测吉凶习惯），其余取总值
	shuliSeed := totalVal
	if req.Category == "phone" && len(digits) >= 4 {
		tail := digits[len(digits)-4:]
		shuliSeed = tail[0]*1000 + tail[1]*100 + tail[2]*10 + tail[3]
	}
	shuliNum, info := getShuli(shuliSeed)

	// 扫描相邻两位数字磁场（去重保留最多 4 个）
	ds := digitChars.String()
	seen := map[string]bool{}
	energies := make([]string, 0, 4)
	jiBonus := 0
	for i := 0; i+1 < len(ds); i++ {
		pair := ds[i : i+2]
		if tag, ok := pairEnergyMap[pair]; ok && !seen[tag] {
			seen[tag] = true
			energies = append(energies, fmt.Sprintf("%s（%s）", pair, tag))
			if strings.Contains(tag, "天医") || strings.Contains(tag, "延年") || strings.Contains(tag, "生气") {
				jiBonus += 4
			} else if strings.Contains(tag, "伏位") {
				jiBonus += 2
			}
			if len(energies) >= 4 {
				break
			}
		}
	}
	if len(energies) == 0 {
		energies = append(energies, "平和磁场（气场清净、不易大起大落）")
	}

	lastDigit := 0
	if len(digits) > 0 {
		lastDigit = digits[len(digits)-1]
	}
	elem, elemDesc := hetuElement(lastDigit)

	baseScore := 78
	switch info.Level {
	case "大吉":
		baseScore = 88
	case "吉":
		baseScore = 84
	case "半吉":
		baseScore = 76
	default:
		baseScore = 68
	}
	score := baseScore + jiBonus + (shuliNum % 5)

	wish := strings.TrimSpace(req.WishElem)
	wishMatch := ""
	if wish == "木" || wish == "火" || wish == "土" || wish == "金" || wish == "水" {
		if elem == wish {
			score += 5
			wishMatch = fmt.Sprintf("直补喜用「%s」· 气场高度同频", wish)
		} else if wxGenerates(elem, wish) {
			score += 4
			wishMatch = fmt.Sprintf("尾数「%s」生助喜用「%s」· 暗中加持", elem, wish)
		} else if wxGenerates(wish, elem) {
			wishMatch = fmt.Sprintf("喜用「%s」生尾数「%s」· 平稳泄秀", wish, elem)
		} else {
			score -= 2
			wishMatch = fmt.Sprintf("尾数「%s」与喜用「%s」略偏克制 · 宜结合吉祥配色调和", elem, wish)
		}
	}
	if score > 98 {
		score = 98
	}
	if score < 62 {
		score = 62
	}

	advice := "此号气场顺畅，日常多用于事业联络与贵人互动，越用越旺。"
	if info.Level == "宜化解" {
		advice = "此号偏重历练与破局气场，日常搭配暖金色/绿色配饰或柔和沟通心态，即可借势化吉。"
	} else if info.Level == "半吉" {
		advice = "此号稳中有进，把握关键机遇期、聚焦核心目标，能发挥最大加持力。"
	}

	ctx := fmt.Sprintf("【号码吉凶测算】类别：%s｜号码：%s｜综合分：%d/100（%s）｜81数理：第%d数「%s」-%s｜河图五行：属%s（%s）｜数字磁场：%s",
		catLabel, val, score, info.Level, shuliNum, info.Title, info.Desc, elem, elemDesc, strings.Join(energies, "；"))
	if wishMatch != "" {
		ctx += "｜喜用契合：" + wishMatch
	}

	return &NumberResult{
		Category:    req.Category,
		CatLabel:    catLabel,
		Value:       val,
		Score:       score,
		Level:       info.Level,
		ShuliNum:    shuliNum,
		ShuliTitle:  info.Title,
		ShuliDesc:   info.Desc,
		Element:     elem,
		ElementDesc: elemDesc,
		WishMatch:   wishMatch,
		Energies:    energies,
		Advice:      advice,
		Context:     ctx,
	}, nil
}

func wxGenerates(a, b string) bool {
	return (a == "木" && b == "火") || (a == "火" && b == "土") || (a == "土" && b == "金") || (a == "金" && b == "水") || (a == "水" && b == "木")
}

// CompareNumbers 多号横向对比选优（2~4 个候选号码）
func CompareNumbers(req NumberCompareRequest) (*NumberCompareResult, error) {
	cleaned := make([]string, 0, 4)
	seen := map[string]bool{}
	for _, v := range req.Values {
		s := strings.ToUpper(strings.TrimSpace(v))
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		cleaned = append(cleaned, s)
		if len(cleaned) >= 4 {
			break
		}
	}
	if len(cleaned) < 2 {
		return nil, fmt.Errorf("请至少输入 2 个不同的候选号码进行对比")
	}

	items := make([]*NumberResult, 0, len(cleaned))
	for _, v := range cleaned {
		res, err := AnalyzeNumber(NumberRequest{
			Category: req.Category,
			Value:    v,
			WishElem: req.WishElem,
		})
		if err != nil {
			return nil, fmt.Errorf("号码「%s」无效：%v", v, err)
		}
		items = append(items, res)
	}

	// 按综合分降序（插入排序保持稳定）
	for i := 1; i < len(items); i++ {
		cur := items[i]
		j := i - 1
		for j >= 0 && items[j].Score < cur.Score {
			items[j+1] = items[j]
			j--
		}
		items[j+1] = cur
	}

	best := items[0]
	var parts []string
	for idx, it := range items {
		parts = append(parts, fmt.Sprintf("第%d名 %s（%d分·%s·属%s）", idx+1, it.Value, it.Score, it.Level, it.Element))
	}
	summary := fmt.Sprintf("横向对比 %d 个候选%s，综合首选「%s」（%d 分 · %s，第%d数「%s」）。",
		len(items), best.CatLabel, best.Value, best.Score, best.Level, best.ShuliNum, best.ShuliTitle)
	if best.WishMatch != "" {
		summary += " " + best.WishMatch + "。"
	}
	ctx := fmt.Sprintf("【多号对比选优】类别：%s｜排名：%s｜首选：%s（%s）",
		best.CatLabel, strings.Join(parts, "；"), best.Value, best.SummaryOrAdvice())

	return &NumberCompareResult{
		CatLabel: best.CatLabel,
		WishElem: strings.TrimSpace(req.WishElem),
		Best:     best,
		Items:    items,
		Summary:  summary,
		Context:  ctx,
	}, nil
}

func (n *NumberResult) SummaryOrAdvice() string {
	return fmt.Sprintf("%d分/%s/属%s/%s", n.Score, n.Level, n.Element, n.ShuliTitle)
}

// --- 3. 姓名测分（五格剖象 + 三才五行 + 81数理） ---

type NameScoreRequest struct {
	Name   string `json:"name"`
	Gender string `json:"gender"` // female | male
}

type NameGridItem struct {
	Label   string `json:"label"`
	Num     int    `json:"num"`
	Element string `json:"element"`
	Level   string `json:"level"`
	Title   string `json:"title"`
}

type NameScoreResult struct {
	Name        string         `json:"name"`
	Gender      string         `json:"gender"`
	Score       int            `json:"score"`
	Level       string         `json:"level"`
	Sancai      string         `json:"sancai"`      // 如 木-火-土
	SancaiDesc  string         `json:"sancai_desc"` // 三才生克评语
	Grids       []NameGridItem `json:"grids"`       // 天/人/地/外/总五格
	CareerScore int            `json:"career_score"`
	LoveScore   int            `json:"love_score"`
	SocialScore int            `json:"social_score"`
	Summary     string         `json:"summary"`
	Context     string         `json:"context"`
}

// 常用姓氏/起名高频字康熙笔画字典（未收录字按 Unicode 确定性映射 6~18 画，确保同字恒定）
var commonStrokes = map[rune]int{
	'一': 1, '乙': 1, '丁': 2, '七': 2, '九': 2, '力': 2, '十': 2, '人': 2, '卜': 2,
	'三': 3, '上': 3, '下': 3, '大': 3, '小': 3, '山': 3, '川': 3, '子': 3, '凡': 3, '千': 3, '于': 3,
	'王': 4, '天': 4, '元': 4, '文': 4, '心': 4, '月': 4, '木': 4, '水': 4, '火': 4, '方': 4, '毛': 4, '孔': 4, '尹': 4, '邓': 19,
	'白': 5, '石': 5, '田': 5, '玉': 5, '立': 5, '平': 5, '正': 5, '永': 5, '世': 5, '民': 5, '可': 5, '宁': 14,
	'刘': 15, '孙': 10, '朱': 6, '安': 6, '宇': 6, '光': 6, '成': 7, '江': 7, '许': 11, '任': 6, '向': 6, '乔': 12,
	'李': 7, '吴': 7, '何': 7, '吕': 7, '宋': 7, '沈': 8, '汪': 8, '杜': 7, '肖': 9, '余': 7, '言': 7, '希': 7, '辰': 7,
	'张': 11, '陈': 16, '杨': 13, '赵': 14, '黄': 12, '周': 8, '徐': 10, '胡': 11, '高': 10, '林': 8, '郭': 15, '马': 10, '罗': 20, '梁': 11,
	'郑': 19, '谢': 17, '韩': 17, '唐': 10, '冯': 12, '董': 15, '程': 12, '曹': 11, '袁': 10, '傅': 12, '曾': 12, '彭': 12, '苏': 22, '卢': 16,
	'蒋': 17, '蔡': 17, '魏': 18, '薛': 19, '叶': 15, '阎': 16, '潘': 16, '戴': 18, '夏': 10, '钟': 17, '范': 15, '姚': 9,
	'明': 8, '青': 8, '云': 12, '风': 9, '雨': 8, '雪': 11, '星': 9, '阳': 17, '清': 12, '然': 12, '思': 9, '语': 14,
	'轩': 10, '泽': 17, '涵': 12, '梓': 11, '欣': 8, '怡': 9, '悦': 11, '嘉': 14, '瑞': 14, '祥': 11, '福': 14, '康': 11,
	'豪': 14, '杰': 12, '俊': 9, '伟': 11, '强': 11, '勇': 9, '敏': 11, '静': 16, '雅': 12, '婷': 12, '琳': 13, '瑶': 15, '琪': 13, '瑜': 14,
	'博': 12, '远': 17, '航': 10, '飞': 9, '龙': 16, '凤': 14, '晨': 11, '曦': 20, '致': 9, '知': 8, '行': 6, '墨': 15, '书': 10,
}

func charStroke(r rune) int {
	if s, ok := commonStrokes[r]; ok {
		return s
	}
	// 确定性映射至常见汉字笔画区间 6~18 画
	return 6 + int(r%13)
}

func gridElement(n int) string {
	switch n % 10 {
	case 1, 2:
		return "木"
	case 3, 4:
		return "火"
	case 5, 6:
		return "土"
	case 7, 8:
		return "金"
	default:
		return "水"
	}
}

func wxRelation(a, b string) string {
	gen := map[string]string{"木": "火", "火": "土", "土": "金", "金": "水", "水": "木"}
	if a == b {
		return "比和"
	}
	if gen[a] == b || gen[b] == a {
		return "相生"
	}
	return "相克"
}

func AnalyzeNameScore(req NameScoreRequest) (*NameScoreResult, error) {
	raw := strings.TrimSpace(req.Name)
	var chars []rune
	for _, r := range raw {
		if !unicode.IsSpace(r) {
			chars = append(chars, r)
		}
	}
	if len(chars) < 2 || len(chars) > 6 {
		return nil, fmt.Errorf("请输入 2~6 个字的姓名或网名")
	}

	gLabel := "女"
	if req.Gender == "male" {
		gLabel = "男"
	} else if req.Gender == "neutral" {
		gLabel = "中性/网名"
	}

	strokes := make([]int, len(chars))
	total := 0
	for i, ch := range chars {
		strokes[i] = charStroke(ch)
		total += strokes[i]
	}

	// 计算五格（2字单名、3字双名、4字复姓/长名均兼容）
	var tian, ren, di, wai, zong int
	if len(chars) == 2 {
		tian = strokes[0] + 1
		ren = strokes[0] + strokes[1]
		di = strokes[1] + 1
		zong = total
		wai = 2
	} else if len(chars) == 3 {
		tian = strokes[0] + 1
		ren = strokes[0] + strokes[1]
		di = strokes[1] + strokes[2]
		zong = total
		wai = strokes[2] + 1
	} else {
		tian = strokes[0] + strokes[1]
		ren = strokes[1] + strokes[2]
		di = total - strokes[0] - strokes[1]
		zong = total
		wai = strokes[0] + strokes[len(chars)-1]
	}

	gridDefs := []struct {
		label string
		num   int
		wt    int
	}{
		{"天格(先天)", tian, 10},
		{"人格(主运)", ren, 35},
		{"地格(前运)", di, 20},
		{"外格(人缘)", wai, 15},
		{"总格(后运)", zong, 20},
	}

	grids := make([]NameGridItem, 0, 5)
	scoreAcc := 0
	for _, gd := range gridDefs {
		idx, info := getShuli(gd.num)
		el := gridElement(idx)
		grids = append(grids, NameGridItem{
			Label:   gd.label,
			Num:     idx,
			Element: el,
			Level:   info.Level,
			Title:   info.Title,
		})
		lvlPt := 74
		switch info.Level {
		case "大吉":
			lvlPt = 95
		case "吉":
			lvlPt = 88
		case "半吉":
			lvlPt = 80
		}
		scoreAcc += lvlPt * gd.wt
	}

	eT, eR, eD := grids[0].Element, grids[1].Element, grids[2].Element
	sancai := fmt.Sprintf("%s - %s - %s", eT, eR, eD)
	rel1 := wxRelation(eT, eR)
	rel2 := wxRelation(eR, eD)
	sancaiBonus := 0
	sancaiDesc := "三才配置均衡有度，刚柔相济，后劲充足。"
	if rel1 == "相生" && rel2 == "相生" {
		sancaiBonus = 5
		sancaiDesc = "三才相生流通，先天底色与主运顺畅衔接，贵人运与事业运俱佳。"
	} else if rel1 == "相生" || rel2 == "相生" || (rel1 == "比和" && rel2 == "比和") {
		sancaiBonus = 3
		sancaiDesc = "三才气场稳健有情，性格定力强，深耕主业极易厚积薄发。"
	} else {
		sancaiDesc = "三才略有激荡磨砺，属于越挫越勇、破局成器的格局，宜多修内在松弛感。"
	}

	finalScore := scoreAcc/100 + sancaiBonus
	if finalScore > 98 {
		finalScore = 98
	}
	if finalScore < 68 {
		finalScore = 68
	}

	level := "上佳吉名"
	if finalScore >= 90 {
		level = "天作锦名"
	} else if finalScore >= 82 {
		level = "上佳吉名"
	} else if finalScore >= 75 {
		level = "清雅稳健"
	} else {
		level = "磨砺成器"
	}

	careerScore := clampScore(finalScore + (ren%7 - 3))
	loveScore := clampScore(finalScore + (di%7 - 3))
	socialScore := clampScore(finalScore + (wai%7 - 3))

	summary := fmt.Sprintf("人格第%d数「%s」主核心气场，配三才「%s」，%s", grids[1].Num, grids[1].Title, sancai, sancaiDesc)
	ctx := fmt.Sprintf("【姓名五格测分】姓名：%s（%s）｜综合评分：%d/100（%s）｜三才五行：%s（%s）｜五格：天格%d(%s) 人格%d(%s·%s) 地格%d(%s) 外格%d(%s) 总格%d(%s)",
		raw, gLabel, finalScore, level, sancai, sancaiDesc,
		grids[0].Num, grids[0].Element, grids[1].Num, grids[1].Element, grids[1].Title,
		grids[2].Num, grids[2].Element, grids[3].Num, grids[3].Element, grids[4].Num, grids[4].Element)

	return &NameScoreResult{
		Name:        raw,
		Gender:      gLabel,
		Score:       finalScore,
		Level:       level,
		Sancai:      sancai,
		SancaiDesc:  sancaiDesc,
		Grids:       grids,
		CareerScore: careerScore,
		LoveScore:   loveScore,
		SocialScore: socialScore,
		Summary:     summary,
		Context:     ctx,
	}, nil
}

func clampScore(v int) int {
	if v > 99 {
		return 99
	}
	if v < 65 {
		return 65
	}
	return v
}

// --- 4. 姓名缘分速配 ---

type NameMatchRequest struct {
	NameA    string `json:"name_a"`
	NameB    string `json:"name_b"`
	Relation string `json:"relation"`
}

type NameMatchResult struct {
	NameA        string `json:"name_a"`
	NameB        string `json:"name_b"`
	Relation     string `json:"relation"`
	Score        int    `json:"score"`
	MatchType    string `json:"match_type"`
	ElemPair     string `json:"elem_pair"`
	SweetScore   int    `json:"sweet_score"`   // 甜蜜度 65-99
	QuarrelScore int    `json:"quarrel_score"` // 吵架指数 10-65
	SpoilText    string `json:"spoil_text"`    // 谁更宠谁
	Highlight    string `json:"highlight"`
	Advice       string `json:"advice"`
	Context      string `json:"context"`
}

func AnalyzeNameMatch(req NameMatchRequest) (*NameMatchResult, error) {
	a := strings.TrimSpace(req.NameA)
	b := strings.TrimSpace(req.NameB)
	if len([]rune(a)) < 2 || len([]rune(b)) < 2 {
		return nil, fmt.Errorf("请输入双方的姓名（各至少 2 个字）")
	}
	if a == b {
		return nil, fmt.Errorf("双方姓名相同，请核对第二位姓名")
	}
	rel := strings.TrimSpace(req.Relation)
	if rel == "" {
		rel = "暧昧心动"
	}

	sumA, sumB := 0, 0
	for _, r := range a {
		sumA += charStroke(r)
	}
	for _, r := range b {
		sumB += charStroke(r)
	}
	elA := gridElement(sumA)
	elB := gridElement(sumB)
	wxRel := wxRelation(elA, elB)
	diff := int(math.Abs(float64(sumA - sumB)))

	score := 79
	if wxRel == "相生" {
		score += 11
	} else if wxRel == "比和" {
		score += 8
	} else {
		score += 3
	}
	if diff <= 3 {
		score += 6
	} else if diff <= 7 {
		score += 3
	}
	score = clampScore(score + ((sumA + sumB) % 4))

	var matchType, highlight, advice string
	switch {
	case score >= 92:
		matchType = "双向奔赴 · 天作同频"
		highlight = "姓名数理五行相生有情，磁场天然吸引，相处自带松弛感与默契。"
		advice = "多创造共同记忆，真诚表达偏爱，关系会越处越稳。"
	case score >= 85:
		matchType = "灵魂互补 · 默契搭档"
		highlight = "一静一动、互为补益，既能聊到一起也能在关键处彼此托底。"
		advice = "遇到分歧时多听对方弦外之音，给彼此一点独立空间更长久。"
	case score >= 78:
		matchType = "欢喜冤家 · 越磨越合"
		highlight = "彼此都有鲜明个性，初识火花十足，磨合后极易形成深度绑定。"
		advice = "少一点嘴硬试探，多一点直球肯定，甜度会直线上升。"
	default:
		matchType = "宿命奇缘 · 破界相遇"
		highlight = "两种截然不同的能量碰撞，能帮彼此看见更大的世界。"
		advice = "尊重节奏差异，把注意力放在共同目标上，反而能互相成就。"
	}

	sweetScore := clampScore(score + ((sumA*3 + sumB) % 7) - 2)
	quarrelScore := 105 - score + (diff % 9)
	if quarrelScore < 12 {
		quarrelScore = 12
	}
	if quarrelScore > 62 {
		quarrelScore = 62
	}
	spoilPct := 52 + ((sumA + sumB*2) % 19)
	spoilText := fmt.Sprintf("双向偏宠 · 默契平衡（50%% : 50%%）")
	if sumA > sumB+2 {
		spoilText = fmt.Sprintf("%s 更宠 %s（%d%%）", a, b, spoilPct)
	} else if sumB > sumA+2 {
		spoilText = fmt.Sprintf("%s 更宠 %s（%d%%）", b, a, spoilPct)
	}

	elemPair := fmt.Sprintf("%s（%s） × %s（%s）· 五行%s", a, elA, b, elB, wxRel)
	ctx := fmt.Sprintf("【双人姓名缘分速配】%s × %s｜关系：%s｜契合度：%d/100（%s）｜甜蜜度：%d%%｜吵架指数：%d%%｜偏宠：%s｜数理五行：%s（笔画差%d）｜亮点：%s",
		a, b, rel, score, matchType, sweetScore, quarrelScore, spoilText, elemPair, diff, highlight)

	return &NameMatchResult{
		NameA:        a,
		NameB:        b,
		Relation:     rel,
		Score:        score,
		MatchType:    matchType,
		ElemPair:     elemPair,
		SweetScore:   sweetScore,
		QuarrelScore: quarrelScore,
		SpoilText:    spoilText,
		Highlight:    highlight,
		Advice:       advice,
		Context:      ctx,
	}, nil
}

// --- 5. 东方二十八星宿 · 本命星宿 ---

type StarXiuRequest struct {
	Name  string `json:"name"`
	Year  int    `json:"year"`
	Month int    `json:"month"`
	Day   int    `json:"day"`
}

type StarXiuInfo struct {
	Name      string `json:"name"`      // 如 角木蛟
	Palace    string `json:"palace"`    // 东方青龙 / 北方玄武 / 西方白虎 / 南方朱雀
	Beast     string `json:"beast"`     // 青龙 / 玄武 / 白虎 / 朱雀
	Element   string `json:"element"`   // 木/金/土/日/月/火/水
	Keywords  string `json:"keywords"`
	SoulDesc  string `json:"soul_desc"`
	LuckyTip  string `json:"lucky_tip"`
}

type StarXiuResult struct {
	Name       string      `json:"name"`
	SolarDate  string      `json:"solar_date"`
	Xiu        StarXiuInfo `json:"xiu"`
	Context    string      `json:"context"`
}

var starXiu28 = []StarXiuInfo{
	{"角木蛟", "东方青龙", "青龙", "木", "统筹开局 · 外冷内热 · 自带领航气场", "你是天生的破局者与定心丸，表面冷静克制，实则心怀远景、重诺重情。", "宜多接触森绿/暖金配色，适合主导型赛道。"},
	{"亢金龙", "东方青龙", "青龙", "金", "清高独立 · 审美出众 · 不随波逐流", "你骨子里自带贵气与分寸感，不屑敷衍合群，对生活质感与精神同频要求极高。", "保持锋芒的同时多一份松弛，贵人自来。"},
	{"氐土貉", "东方青龙", "青龙", "土", "务实沉稳 · 重情守信 · 长期主义", "你不画大饼，擅长把脑中的蓝图一砖一瓦落地成真，是身边人最信赖的靠山。", "适当允许自己慢下来享受当下成果。"},
	{"房日兔", "东方青龙", "青龙", "日", "敏锐细腻 · 自带财气 · 温柔有锋芒", "你直觉极准、天生招人喜欢，温和外表下藏着极清醒的边界与吸金体质。", "多拓展优质社交圈，人脉即是财脉。"},
	{"心月狐", "东方青龙", "青龙", "月", "洞察人心 · 神秘魅力 · 外敛内炽", "你一眼就能看穿他人的言外之意，自带独特的吸引力，一旦动心便深情专注。", "少替别人过度操心，先照顾好自己的情绪。"},
	{"尾火虎", "东方青龙", "青龙", "火", "果敢魄力 · 越挫越勇 · 行动派", "顺境时你大方仗义，逆境时你爆发力惊人，越是难啃的硬骨头越能成就你。", "遇大事前深呼吸三秒，稳住节奏事半功倍。"},
	{"箕水豹", "东方青龙", "青龙", "水", "洒脱自由 · 幽默破圈 · 脑洞大开", "你讨厌死板束缚，天生自带有趣灵魂与表达天赋，走到哪里都能迅速打破僵局。", "把好点子及时落笔执行，灵感能变现。"},
	{"斗木獬", "北方玄武", "玄武", "木", "格局宏大 · 逻辑缜密 · 厚积薄发", "你耐得住寂寞、看得懂长局，不争一时短长，越到后期越显大将之风。", "坚持长期复利，时间站在你这一边。"},
	{"牛金牛", "北方玄武", "玄武", "金", "原则分明 · 极度专注 · 靠谱担当", "你认定目标就绝不轻言放弃，踏实可靠，是团队与感情里最难得的定海神针。", "偶尔跳出框架换个角度，会发现捷径。"},
	{"女土蝠", "北方玄武", "玄武", "土", "心思灵巧 · 细节控 · 幕后军师", "你观察入微、极善共情，总能在别人忽略的角落发现关键转机。", "多肯定自己的付出，别把委屈咽在肚里。"},
	{"虚日鼠", "北方玄武", "玄武", "日", "思想深邃 · 清醒独立 · 先知洞察", "你拥有超越同龄人的通透与思考力，不轻易被外界噪音裹挟。", "把脑中的洞见表达出来，会被伯乐看见。"},
	{"危月燕", "北方玄武", "玄武", "月", "灵感丰沛 · 追求极致 · 审美天赋", "你对美与情绪有着天然高敏度，在创意、设计、表达与疗愈领域极具灵气。", "保护好睡眠与独处时间，那是你的能量源。"},
	{"室火猪", "北方玄武", "玄武", "火", "赤诚热烈 · 敢爱敢恨 · 生命力旺", "你活得真实坦荡，重情重义，像一团温暖的火把，总能照亮低谷中的朋友。", "把热情留给同样真诚回应你的人。"},
	{"壁水貐", "北方玄武", "玄武", "水", "温润儒雅 · 博学善思 · 资源整合", "你学习吸收极快、待人如沐春风，天生具备把人脉与知识融会贯通的本领。", "多分享输出，越利他越丰盛。"},
	{"奎木狼", "西方白虎", "白虎", "木", "正义感强 · 精神洁癖 · 专注热爱", "你对热爱的事物全情投入，三观极正，宁缺毋滥，自带清冽高级的气质。", "学会与不完美和解，你会更自在。"},
	{"娄金狗", "西方白虎", "白虎", "金", "忠诚靠谱 · 处事有度 · 核心支柱", "你重诺守信、条理分明，总能在混乱中建立秩序，是极受敬重的实干派。", "适当授权与求助，不必凡事亲力亲为。"},
	{"胃土雉", "西方白虎", "白虎", "土", "目标明确 · 进取心强 · 破局突围", "你骨子里不服输，有清晰的野心与执行路径，越是竞争激烈的舞台越能闪光。", "冲刺之余留出回血间隙，续航更久。"},
	{"昴日鸡", "西方白虎", "白虎", "日", "精致讲究 · 表达犀利 · 自尊心强", "你审美在线、口才出众，对作品和生活都有高标准，绝不愿草草将就。", "对人多一分温柔缓冲，魅力值直接拉满。"},
	{"毕月乌", "西方白虎", "白虎", "月", "稳重温和 · 底气十足 · 蓄势大成", "你情绪极稳、不急不躁，看似佛系实则心里门清，关键时刻一击即中。", "信任自己的节奏，不必被他人进度焦虑。"},
	{"觜火猴", "西方白虎", "白虎", "火", "机敏聪慧 · 反应极快 · 嘴硬心软", "你脑筋转得比谁都快，总能一针见血点破要害，嘴上毒舌心里却比谁都护短。", "把机敏用在谈判与创意上，收获颇丰。"},
	{"参水猿", "西方白虎", "白虎", "水", "好奇探索 · 多才多艺 · 跨界先锋", "你厌倦一成不变，天生适合跨界融合与探索新世界，人生剧本永远充满惊喜。", "同时推进的事不超过两件，更易出大成果。"},
	{"井木犴", "南方朱雀", "朱雀", "木", "思虑周全 · 外柔内刚 · 专业权威", "你理性与温度并存，擅长拆解复杂难题，总能给出让人心服口服的解决方案。", "相信第一直觉，有时不必反复验证十遍。"},
	{"鬼金羊", "南方朱雀", "朱雀", "金", "共情力强 · 神秘直觉 · 天生疗愈", "你自带高感知力与温柔气场，总能察觉他人未说出口的脆弱，极具疗愈天赋。", "远离情绪吸血鬼，守好自己的能量场。"},
	{"柳土獐", "南方朱雀", "朱雀", "土", "个性鲜明 · 才情横溢 · 爱憎分明", "你绝不平庸，自带辨识度与独特观点，在艺术、内容或个人品牌上极具爆发力。", "把锋芒化作作品，世界会为你鼓掌。"},
	{"星日马", "南方朱雀", "朱雀", "日", "自信坦荡 · 自带高光 · 舞台体质", "你天生适合站在阳光下被看见，气场明朗大气，越自信运气越旺。", "大胆展示你的专业与野心，不必过度谦虚。"},
	{"张月鹿", "南方朱雀", "朱雀", "月", "温文尔雅 · 社交达人 · 福气深厚", "你懂得欣赏生活之美，举手投足自带好人缘，常在不经意间收获贵人偏爱。", "多赴高能量雅集，好机会藏在谈笑间。"},
	{"翼火蛇", "南方朱雀", "朱雀", "火", "理想远大 · 蓝图规划 · 跨界表达", "你向往远方与成长，拥有出色的宏观视野与表达力，适合走出去看更大世界。", "脚踏实地走好眼前一步，远方就会更近。"},
	{"轸水蚓", "南方朱雀", "朱雀", "水", "低调内敛 · 贵人暗助 · 后福绵长", "你不爱张扬却极有后劲，细腻周到、暗藏巧思，越往后走资源与福气越深厚。", "偶尔主动亮出成绩单，让机会更快找到你。"},
}

func AnalyzeStarXiu(req StarXiuRequest) (*StarXiuResult, error) {
	if req.Year < 1900 || req.Year > 2100 || req.Month < 1 || req.Month > 12 || req.Day < 1 || req.Day > 31 {
		return nil, fmt.Errorf("请选择有效的出生年月日")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "有缘人"
	}
	// 以基准公历日 2000-01-01（农历廿五，对应室火猪 idx=12）按 28 日循环精确推算出生日值日星宿
	base := time.Date(2000, 1, 1, 12, 0, 0, 0, cstLoc)
	target := time.Date(req.Year, time.Month(req.Month), req.Day, 12, 0, 0, 0, cstLoc)
	days := int(target.Sub(base).Hours() / 24)
	idx := (12 + days%28 + 28) % 28
	xiu := starXiu28[idx]
	solar := fmt.Sprintf("%04d年%02d月%02d日", req.Year, req.Month, req.Day)
	ctx := fmt.Sprintf("【东方二十八星宿 · 本命星宿】姓名：%s｜公历生日：%s｜本命星宿：%s（%s · 守护神兽：%s · 属%s）｜关键词：%s｜底色：%s",
		name, solar, xiu.Name, xiu.Palace, xiu.Beast, xiu.Element, xiu.Keywords, xiu.SoulDesc)

	return &StarXiuResult{
		Name:      name,
		SolarDate: solar,
		Xiu:       xiu,
		Context:   ctx,
	}, nil
}


// --- 6. 双人二十七宿宿命关系（荣亲 / 安坏 / 危成 / 友衰 / 业胎 / 命之星） ---

type XiuRelationRequest struct {
	NameA  string `json:"name_a"`
	YearA  int    `json:"year_a"`
	MonthA int    `json:"month_a"`
	DayA   int    `json:"day_a"`
	NameB  string `json:"name_b"`
	YearB  int    `json:"year_b"`
	MonthB int    `json:"month_b"`
	DayB   int    `json:"day_b"`
}

type XiuRelationResult struct {
	PersonA      *StarXiuResult `json:"person_a"`
	PersonB      *StarXiuResult `json:"person_b"`
	RelationType string         `json:"relation_type"` // 荣亲关系 / 安坏关系 / 危成关系 / 友衰关系 / 业胎关系 / 命之星
	Distance     string         `json:"distance"`      // 近距离 / 中距离 / 远距离 / 本命同频 / 宿世羁绊
	RoleDetail   string         `json:"role_detail"`   // 如「甲方为荣，乙方为亲」
	Score        int            `json:"score"`
	Headline     string         `json:"headline"`
	Desc         string         `json:"desc"`
	Advice       string         `json:"advice"`
	Context      string         `json:"context"`
}

// xiuIndex27 将 28 宿索引（0..27，其中 8 为牛金牛）映射为密宗宿曜 27 宿索引（0..26）
func xiuIndex27(idx28 int) int {
	if idx28 == 8 { // 牛宿归并至女宿位（传统宿曜27宿通例）
		return 8
	}
	if idx28 > 8 {
		return idx28 - 1
	}
	return idx28
}

func starXiuIdx28(y, m, d int) int {
	base := time.Date(2000, 1, 1, 12, 0, 0, 0, cstLoc)
	target := time.Date(y, time.Month(m), d, 12, 0, 0, 0, cstLoc)
	days := int(target.Sub(base).Hours() / 24)
	return (12 + days%28 + 28) % 28
}

func AnalyzeXiuRelation(req XiuRelationRequest) (*XiuRelationResult, error) {
	if strings.TrimSpace(req.NameA) == "" {
		req.NameA = "我"
	}
	if strings.TrimSpace(req.NameB) == "" {
		req.NameB = "TA"
	}
	resA, err := AnalyzeStarXiu(StarXiuRequest{Name: req.NameA, Year: req.YearA, Month: req.MonthA, Day: req.DayA})
	if err != nil {
		return nil, fmt.Errorf("甲方生日无效：%v", err)
	}
	resB, err := AnalyzeStarXiu(StarXiuRequest{Name: req.NameB, Year: req.YearB, Month: req.MonthB, Day: req.DayB})
	if err != nil {
		return nil, fmt.Errorf("乙方生日无效：%v", err)
	}

	idxA := xiuIndex27(starXiuIdx28(req.YearA, req.MonthA, req.DayA))
	idxB := xiuIndex27(starXiuIdx28(req.YearB, req.MonthB, req.DayB))
	d := (idxB - idxA + 27) % 27

	var relType, dist, roleDetail, headline, desc, advice string
	score := 86

	switch d {
	case 0:
		relType, dist = "命之星", "本命同频"
		roleDetail = fmt.Sprintf("%s 与 %s 同属一宿 · 灵魂镜像", resA.Name, resB.Name)
		score = 92
		headline = "隔世照镜 · 灵魂高度同频"
		desc = "二人内在频率与底层价值观极为相近，常常一拍即合、无需多言便懂彼此心思。"
		advice = "同频虽甜，也要防两人同时倔强冷战，轮流先递台阶最稳。"
	case 9, 18:
		relType, dist = "业胎关系", "宿世羁绊"
		if d == 9 {
			roleDetail = fmt.Sprintf("%s 为「业」，%s 为「胎」", resA.Name, resB.Name)
		} else {
			roleDetail = fmt.Sprintf("%s 为「胎」，%s 为「业」", resA.Name, resB.Name)
		}
		score = 94
		headline = "前世今生 · 难分难舍的深度绑定"
		desc = "自带极强的宿命吸引与默契，初见便有似曾相识的熟悉感，适合长线同行与共同筑梦。"
		advice = "少纠结谁付出多一点，把重心放在共同生活目标上，羁绊会化作极强福气。"
	default:
		// 距 0 的最短环距与分组
		// 1,26(近) 10,17(中) 19,8(远) -> 荣亲
		// 2,25(近) 11,16(中) 20,7(远) -> 友衰
		// 3,24(近) 12,15(中) 21,6(远) -> 安坏
		// 4,23(近) 13,14(中) 22,5(远) -> 危成
		mod9 := d % 9
		tier := d / 9 // 0: 1..8, 1: 10..17, 2: 19..26
		isForward := mod9 <= 4
		base := mod9
		if !isForward {
			base = 9 - mod9
		}
		// 距离判定
		if (isForward && tier == 0) || (!isForward && tier == 2) {
			dist = "近距离"
		} else if tier == 1 {
			dist = "中距离"
		} else {
			dist = "远距离"
		}

		switch base {
		case 1:
			relType = "荣亲关系"
			if isForward {
				roleDetail = fmt.Sprintf("%s 为「荣」星，%s 为「亲」星", resA.Name, resB.Name)
			} else {
				roleDetail = fmt.Sprintf("%s 为「亲」星，%s 为「荣」星", resA.Name, resB.Name)
			}
			score = 95
			headline = "温润滋养 · 亲如一家的细水长流"
			desc = "荣亲是宿曜中最舒适稳健的组合，彼此相处自带松弛感与包容力，越久越有家人般的依赖与默契。"
			advice = "适当制造一点新鲜感与仪式感，避免日子过得太顺而少了热恋火花。"
		case 2:
			relType = "友衰关系"
			if isForward {
				roleDetail = fmt.Sprintf("%s 为「友」星，%s 为「衰」星", resA.Name, resB.Name)
			} else {
				roleDetail = fmt.Sprintf("%s 为「衰」星，%s 为「友」星", resA.Name, resB.Name)
			}
			score = 88
			headline = "志趣相投 · 亦恋亦友的快乐搭子"
			desc = "双方三观轻松合拍、聊天停不下来，一起玩乐或共事都很愉快，是最容易从朋友升温的组合。"
			advice = "面对现实压力与金钱分工时多坦诚沟通，别只报喜不报忧。"
		case 3:
			relType = "安坏关系"
			if isForward {
				roleDetail = fmt.Sprintf("%s 为「安」星，%s 为「坏」星", resA.Name, resB.Name)
			} else {
				roleDetail = fmt.Sprintf("%s 为「坏」星，%s 为「安」星", resA.Name, resB.Name)
			}
			score = 84
			headline = "致命吸引 · 强烈张力与双向成长"
			desc = "宿曜中情感浓度极高的一对，坏星偏引导主导、安星偏包容承受，容易刻骨铭心、互相雕琢。"
			advice = "坏星多给温柔与安全感，安星守住底线不委屈自己，张力就会变成顶配默契。"
		case 4:
			relType = "危成关系"
			if isForward {
				roleDetail = fmt.Sprintf("%s 为「危」星，%s 为「成」星", resA.Name, resB.Name)
			} else {
				roleDetail = fmt.Sprintf("%s 为「成」星，%s 为「危」星", resA.Name, resB.Name)
			}
			score = 90
			headline = "价值互补 · 互相成就的势均力敌"
			desc = "彼此在气质、资源或能力上天然互补，自带审美吸引与现实旺运属性，容易一起把生活越过越丰盛。"
			advice = "少计较表面输赢，坦诚表达欣赏与需要，是最具夫妻/合伙双赢潜力的宿命局。"
		}
	}

	ctx := fmt.Sprintf("【双人二十七宿关系】%s（%s） × %s（%s）｜关系：%s%s（%s）｜契合分：%d/100｜%s｜%s",
		resA.Name, resA.Xiu.Name, resB.Name, resB.Xiu.Name, dist, relType, roleDetail, score, headline, desc)

	return &XiuRelationResult{
		PersonA:      resA,
		PersonB:      resB,
		RelationType: relType,
		Distance:     dist,
		RoleDetail:   roleDetail,
		Score:        score,
		Headline:     headline,
		Desc:         desc,
		Advice:       advice,
		Context:      ctx,
	}, nil
}
