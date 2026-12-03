package bazi

import (
	"fmt"
	"strings"
	"time"
)

// ConstellationInfo 单个星座完整档案
type ConstellationInfo struct {
	Code        string `json:"code"`         // aries ... pisces
	Name        string `json:"name"`         // 白羊座
	EnName      string `json:"en_name"`      // Aries
	Symbol      string `json:"symbol"`       // ♈
	DateRange   string `json:"date_range"`   // 3月21日 - 4月19日
	Element     string `json:"element"`      // 火象 / 土象 / 风象 / 水象
	Modality    string `json:"modality"`     // 基本宫 / 固定宫 / 变动宫
	Ruler       string `json:"ruler"`        // 守护星
	Keywords    string `json:"keywords"`     // 核心关键词
	OuterInner  string `json:"outer_inner"`  // 外在人设 × 内在真实
	LoveStyle   string `json:"love_style"`   // 感情模式
	CareerStyle string `json:"career_style"` // 事业优势
	LuckyColor  string `json:"lucky_color"`
	LuckyNum    string `json:"lucky_num"`
	LuckyStone  string `json:"lucky_stone"`
	Opposite    string `json:"opposite"`     // 对宫星座代码
}

var constellations = []ConstellationInfo{
	{
		Code: "aries", Name: "白羊座", EnName: "Aries", Symbol: "♈\uFE0E", DateRange: "3月21日 - 4月19日",
		Element: "火象", Modality: "基本宫", Ruler: "火星", Keywords: "赤诚破局 · 行动力爆棚 · 嘴硬心软",
		OuterInner:  "外在风风火火、仗义直爽如满电小太阳；内心极度单纯怕被冷落，只要被真诚肯定便会加倍付出。",
		LoveStyle:   "喜欢直球明朗的偏爱，最怕猜心与冷暴力，一旦认定极其护短。",
		CareerStyle: "开荒期项目、创业、销售、运动健康与爆发型内容赛道，赢在执行力快。",
		LuckyColor: "烈焰红 / 鎏金", LuckyNum: "1、9", LuckyStone: "红玛瑙", Opposite: "libra",
	},
	{
		Code: "taurus", Name: "金牛座", EnName: "Taurus", Symbol: "♉\uFE0E", DateRange: "4月20日 - 5月20日",
		Element: "土象", Modality: "固定宫", Ruler: "金星", Keywords: "沉稳质感 · 长期主义 · 底线分明",
		OuterInner:  "外在慢热温和、情绪极稳；内心对生活质感与审美要求极高，平时好说话，触碰底线则绝不回头。",
		LoveStyle:   "慢热却极长情，爱意藏在舍得花时间、花钱与记住细节的务实行动里。",
		CareerStyle: "金融理财、长期复利、餐饮美学、设计、实体与稳健资产配置。",
		LuckyColor: "森绿 / 琥珀金", LuckyNum: "2、6", LuckyStone: "绿幽灵 / 翡翠", Opposite: "scorpio",
	},
	{
		Code: "gemini", Name: "双子座", EnName: "Gemini", Symbol: "♊\uFE0E", DateRange: "5月21日 - 6月21日",
		Element: "风象", Modality: "变动宫", Ruler: "水星", Keywords: "灵动有趣 · 智性吸引 · 双面抽离",
		OuterInner:  "外在接梗飞快、社交场里的气氛大师；内心有很强的抽离感，热闹过后极需独处充电。",
		LoveStyle:   "极度看重聊天频率与精神同频，“聊得来”比任何外在条件都重要。",
		CareerStyle: "信息整合、自媒体内容、公关传媒、教育咨询与跨界副业。",
		LuckyColor: "明黄 / 浅天蓝", LuckyNum: "3、5", LuckyStone: "黄水晶", Opposite: "sagittarius",
	},
	{
		Code: "cancer", Name: "巨蟹座", EnName: "Cancer", Symbol: "♋\uFE0E", DateRange: "6月22日 - 7月22日",
		Element: "水象", Modality: "基本宫", Ruler: "月亮", Keywords: "温柔治愈 · 外柔内刚 · 极致护短",
		OuterInner:  "外在体贴礼貌、自带温柔治愈气场；内心有坚硬保护壳与惊人韧性，真到扛事时比谁都坚定。",
		LoveStyle:   "渴望稳稳的归属感与双向奔赴，需要伴侣用明确回应与日常细节喂饱安全感。",
		CareerStyle: "品牌运营、心理咨询、教育、家居文旅、美食与精细化管理。",
		LuckyColor: "月光白 / 银灰", LuckyNum: "2、7", LuckyStone: "月光石 / 珍珠", Opposite: "capricorn",
	},
	{
		Code: "leo", Name: "狮子座", EnName: "Leo", Symbol: "♌\uFE0E", DateRange: "7月23日 - 8月22日",
		Element: "火象", Modality: "固定宫", Ruler: "太阳", Keywords: "主角气场 · 慷慨重义 · 渴望偏爱",
		OuterInner:  "外在气场全开、大方仗义、天生自带光芒；内心像渴望被夸奖的大猫，越亲密越会流露柔软。",
		LoveStyle:   "慕强且重真诚，最吃“眼里只有我 + 公开坚定偏爱”这一套，讨厌敷衍算计。",
		CareerStyle: "管理带队、个人IP、演艺创意、高端品牌与自主创业，靠影响力变现。",
		LuckyColor: "鎏金 / 朱砂红", LuckyNum: "1、5", LuckyStone: "太阳石 / 琥珀", Opposite: "aquarius",
	},
	{
		Code: "virgo", Name: "处女座", EnName: "Virgo", Symbol: "♍\uFE0E", DateRange: "8月23日 - 9月22日",
		Element: "土象", Modality: "变动宫", Ruler: "水星", Keywords: "细节掌控 · 清醒克制 · 嘴硬心软",
		OuterInner:  "外在冷静有条理、审美挑剔；内心极度善良心软，嘴上督促改进，心里早已默默为你托底。",
		LoveStyle:   "理性筛选、感性沦陷，一旦在一起极度负责，偏爱情绪稳定靠谱的伴侣。",
		CareerStyle: "技术研发、数据分析、产品策划、医疗健康、法务财务与精品主理。",
		LuckyColor: "黛青 / 米白", LuckyNum: "4、8", LuckyStone: "海蓝宝 / 白水晶", Opposite: "pisces",
	},
	{
		Code: "libra", Name: "天秤座", EnName: "Libra", Symbol: "♎\uFE0E", DateRange: "9月23日 - 10月23日",
		Element: "风象", Modality: "基本宫", Ruler: "金星", Keywords: "优雅平衡 · 审美在线 · 内心有秤",
		OuterInner:  "外在优雅得体、高情商好相处；内心其实极有主见且怕麻烦，真正认定的原则寸步不让。",
		LoveStyle:   "颜值与气质是入场券，舒适不内耗的相处氛围才是长久留住天秤的密码。",
		CareerStyle: "审美设计、时尚美妆、商务谈判、法律公关与资源撮合，人脉即财脉。",
		LuckyColor: "烟粉 / 香槟金", LuckyNum: "6、9", LuckyStone: "粉晶 / 碧玺", Opposite: "aries",
	},
	{
		Code: "scorpio", Name: "天蝎座", EnName: "Scorpio", Symbol: "♏\uFE0E", DateRange: "10月24日 - 11月22日",
		Element: "水象", Modality: "固定宫", Ruler: "冥王星", Keywords: "洞察入微 · 极致深情 · 逆风翻盘",
		OuterInner:  "外在高冷神秘、边界感极强；内心藏着滚烫深情与极致忠诚，认准便毫无保留地偏爱与托举。",
		LoveStyle:   "追求灵魂深度的绝对真诚，零容忍欺骗敷衍；适度放松控制欲则幸福感翻倍。",
		CareerStyle: "金融投资、心理洞察、核心技术攻坚、深度内容与高壁垒创业。",
		LuckyColor: "玄墨黑 / 酒红", LuckyNum: "4、9", LuckyStone: "黑曜石 / 石榴石", Opposite: "taurus",
	},
	{
		Code: "sagittarius", Name: "射手座", EnName: "Sagittarius", Symbol: "♐\uFE0E", DateRange: "11月23日 - 12月21日",
		Element: "火象", Modality: "变动宫", Ruler: "木星", Keywords: "自由通透 · 贵人自带 · 眼界开阔",
		OuterInner:  "外在乐观洒脱、幽默风趣；内心极通透清醒，真正留住射手的从不是束缚，而是同看更大世界的同路人。",
		LoveStyle:   "从玩得来、聊得开开始，最怕窒息式查岗；给足自由反而主动靠近。",
		CareerStyle: "互联网出海、文旅传媒、教育培训、知识分享与跨界自由职业。",
		LuckyColor: "绛紫 / 宝蓝", LuckyNum: "3、9", LuckyStone: "紫水晶", Opposite: "gemini",
	},
	{
		Code: "capricorn", Name: "摩羯座", EnName: "Capricorn", Symbol: "♑\uFE0E", DateRange: "12月22日 - 1月19日",
		Element: "土象", Modality: "基本宫", Ruler: "土星", Keywords: "沉稳担当 · 大器晚成 · 务实深情",
		OuterInner:  "外在克制冷静、目标感极强；内心极其慢热重情，习惯把脆弱藏在深夜，把担当留给白天。",
		LoveStyle:   "不擅甜言蜜语，却会把你写进未来五年的现实规划里，偏爱独立清醒的伴侣。",
		CareerStyle: "企业管理、金融实业、体制晋升、硬核技术与独立创业，越后期越稳富。",
		LuckyColor: "深棕 / 炭黑金", LuckyNum: "4、8", LuckyStone: "茶晶 / 黑发晶", Opposite: "cancer",
	},
	{
		Code: "aquarius", Name: "水瓶座", EnName: "Aquarius", Symbol: "♒\uFE0E", DateRange: "1月20日 - 2月18日",
		Element: "风象", Modality: "固定宫", Ruler: "天王星", Keywords: "独立清醒 · 脑洞前沿 · 灵魂共鸣",
		OuterInner:  "外在清冷疏离、不随大流；内心极度重情且理想主义，渴望被无条件尊重“做自己”的权利。",
		LoveStyle:   "从精神挚友进化为灵魂伴侣，最怕情感绑架，棋逢对手的思维碰撞最动心。",
		CareerStyle: "AI科技、独立设计、小众垂直IP、创意策划与颠覆式创新赛道。",
		LuckyColor: "星夜蓝 / 银白", LuckyNum: "1、7", LuckyStone: "海蓝宝 / 托帕石", Opposite: "leo",
	},
	{
		Code: "pisces", Name: "双鱼座", EnName: "Pisces", Symbol: "♓\uFE0E", DateRange: "2月19日 - 3月20日",
		Element: "水象", Modality: "变动宫", Ruler: "海王星", Keywords: "浪漫灵性 · 温柔通透 · 艺术天赋",
		OuterInner:  "外在温柔浪漫、极具艺术灵气；内心比外界以为的清醒得多，只是因重情才愿装糊涂。",
		LoveStyle:   "极重仪式感与情绪氛围，愿意为爱发光；守住清醒边界便能拥抱绝美良缘。",
		CareerStyle: "影视艺术、设计美学、情感内容、疗愈心理与高情绪价值品牌。",
		LuckyColor: "雾海蓝 / 浅紫", LuckyNum: "2、7", LuckyStone: "紫水晶 / 海蓝宝", Opposite: "virgo",
	},
}

// ConstellationByDate 根据公历月日精准判定十二太阳星座
func ConstellationByDate(month, day int) ConstellationInfo {
	md := month*100 + day
	switch {
	case md >= 321 && md <= 419:
		return constellations[0] // 白羊
	case md >= 420 && md <= 520:
		return constellations[1] // 金牛
	case md >= 521 && md <= 621:
		return constellations[2] // 双子
	case md >= 622 && md <= 722:
		return constellations[3] // 巨蟹
	case md >= 723 && md <= 822:
		return constellations[4] // 狮子
	case md >= 823 && md <= 922:
		return constellations[5] // 处女
	case md >= 923 && md <= 1023:
		return constellations[6] // 天秤
	case md >= 1024 && md <= 1122:
		return constellations[7] // 天蝎
	case md >= 1123 && md <= 1221:
		return constellations[8] // 射手
	case md >= 1222 || md <= 119:
		return constellations[9] // 摩羯
	case md >= 120 && md <= 218:
		return constellations[10] // 水瓶
	default:
		return constellations[11] // 双鱼
	}
}

// ConstellationByCode 按英文代码获取星座
func ConstellationByCode(code string) (ConstellationInfo, bool) {
	c := strings.ToLower(strings.TrimSpace(code))
	for _, item := range constellations {
		if item.Code == c || item.Name == strings.TrimSpace(code) {
			return item, true
		}
	}
	return constellations[0], false
}

// ConstellationRequest 星座解析/配对请求
type ConstellationRequest struct {
	Mode         string `json:"mode"`          // "personal" | "match"
	Name         string `json:"name"`          // 本人姓名（选填）
	Gender       string `json:"gender"`        // "female" | "male"
	Sign         string `json:"sign"`          // 星座代码（personal 模式或 match 甲方）
	NameB        string `json:"name_b"`        // match 乙方姓名（选填）
	GenderB      string `json:"gender_b"`      // match 乙方性别
	SignB        string `json:"sign_b"`        // match 乙方星座代码
	Relation     string `json:"relation"`      // match 关系定位
	Focus        string `json:"focus"`         // 个人关注方向：综合性格/感情恋爱/事业搞钱/近期星象
	Period       string `json:"period"`        // 运势时间维度：今日/本周/本月/年度
	WithBazi     bool   `json:"with_bazi"`     // 是否结合出生年月日
	CalendarType string `json:"calendar_type"` // solar | lunar
	Year         int    `json:"year"`
	Month        int    `json:"month"`
	Day          int    `json:"day"`
	YearB        int    `json:"year_b"`
	MonthB       int    `json:"month_b"`
	DayB         int    `json:"day_b"`
}

// ConstellationResult 星座结构化结果
type ConstellationResult struct {
	Mode       string             `json:"mode"`
	Name       string             `json:"name"`
	Gender     string             `json:"gender"`
	BirthSolar string             `json:"birth_solar,omitempty"`
	BirthLunar string             `json:"birth_lunar,omitempty"`
	Zodiac     string             `json:"zodiac,omitempty"`
	NameB      string             `json:"name_b,omitempty"`
	GenderB    string             `json:"gender_b,omitempty"`
	BirthSolarB string            `json:"birth_solar_b,omitempty"`
	BirthLunarB string            `json:"birth_lunar_b,omitempty"`
	ZodiacB    string             `json:"zodiac_b,omitempty"`
	Focus      string             `json:"focus"`
	Period     string             `json:"period,omitempty"`
	Sign       ConstellationInfo  `json:"sign"`
	SignB      *ConstellationInfo `json:"sign_b,omitempty"`
	Relation   string             `json:"relation,omitempty"`
	TodayScore int                `json:"today_score"`
	MatchScore int                `json:"match_score,omitempty"`
	MatchType  string             `json:"match_type,omitempty"`
	ElementRel string             `json:"element_rel,omitempty"`
	BaziChart  *ChartResult       `json:"bazi_chart,omitempty"`
}

// AnalyzeConstellation 生成个人星座精析或双人星座配对结构化数据
func AnalyzeConstellation(req ConstellationRequest) (*ConstellationResult, error) {
	mode := strings.TrimSpace(req.Mode)
	if mode != "match" {
		mode = "personal"
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		if mode == "match" {
			name = "本人"
		} else {
			name = "有缘人"
		}
	}
	genderText := "女"
	if req.Gender == "male" {
		genderText = "男"
	}
	focus := strings.TrimSpace(req.Focus)
	if focus == "" {
		focus = "综合性格"
	}
	period := strings.TrimSpace(req.Period)
	if period == "" {
		period = "今日运势"
	}

	var baziChart *ChartResult
	var sign ConstellationInfo
	var birthSolarA, birthLunarA, zodiacA string

	hasBirthA := req.Year >= 1900 && req.Year <= 2100 && req.Month >= 1 && req.Month <= 12 && req.Day >= 1 && req.Day <= 31
	if hasBirthA && (req.WithBazi || mode == "match") {
		c, err := Calculate(ChartRequest{
			Name:         name,
			Gender:       req.Gender,
			CalendarType: req.CalendarType,
			Year:         req.Year,
			Month:        req.Month,
			Day:          req.Day,
			Hour:         -1,
			UnknownHour:  true,
		})
		if err != nil {
			return nil, err
		}
		if mode == "personal" && req.WithBazi {
			baziChart = c
		}
		birthSolarA = fmt.Sprintf("%d年%02d月%02d日", req.Year, req.Month, req.Day)
		birthLunarA = c.LunarDate
		zodiacA = c.Zodiac
		var sy, sm, sd int
		if _, err := fmt.Sscanf(c.SolarDate, "%d年%d月%d日", &sy, &sm, &sd); err == nil {
			birthSolarA = fmt.Sprintf("%d年%02d月%02d日", sy, sm, sd)
			sign = ConstellationByDate(sm, sd)
		}
	}

	if sign.Code == "" {
		s, ok := ConstellationByCode(req.Sign)
		if !ok {
			s = constellations[0]
		}
		sign = s
	}

	now := time.Now().In(cstLoc)
	seed := now.Year()*13 + int(now.Month())*31 + now.Day()*17 + len(sign.Code)*7 + int(sign.Code[0])
	todayScore := 76 + (seed % 22)

	res := &ConstellationResult{
		Mode:       mode,
		Name:       name,
		Gender:     genderText,
		BirthSolar: birthSolarA,
		BirthLunar: birthLunarA,
		Zodiac:     zodiacA,
		Focus:      focus,
		Period:     period,
		Sign:       sign,
		TodayScore: todayScore,
		BaziChart:  baziChart,
	}

	if mode == "match" {
		nameB := strings.TrimSpace(req.NameB)
		if nameB == "" {
			nameB = "对方"
		}
		genderBText := "男"
		if req.GenderB == "female" {
			genderBText = "女"
		}
		var signB ConstellationInfo
		var birthSolarB, birthLunarB, zodiacB string
		hasBirthB := req.YearB >= 1900 && req.YearB <= 2100 && req.MonthB >= 1 && req.MonthB <= 12 && req.DayB >= 1 && req.DayB <= 31
		if hasBirthB {
			cb, err := Calculate(ChartRequest{
				Name:         nameB,
				Gender:       req.GenderB,
				CalendarType: "solar",
				Year:         req.YearB,
				Month:        req.MonthB,
				Day:          req.DayB,
				Hour:         -1,
				UnknownHour:  true,
			})
			if err == nil {
				birthSolarB = fmt.Sprintf("%d年%02d月%02d日", req.YearB, req.MonthB, req.DayB)
				birthLunarB = cb.LunarDate
				zodiacB = cb.Zodiac
				signB = ConstellationByDate(req.MonthB, req.DayB)
			}
		}
		if signB.Code == "" {
			s, ok := ConstellationByCode(req.SignB)
			if !ok {
				s = constellations[6]
			}
			signB = s
		}
		rel := strings.TrimSpace(req.Relation)
		if rel == "" {
			rel = "恋爱伴侣"
		}
		score, matchType, elemRel := calcConstellationMatch(sign, signB)
		res.NameB = nameB
		res.GenderB = genderBText
		res.BirthSolarB = birthSolarB
		res.BirthLunarB = birthLunarB
		res.ZodiacB = zodiacB
		res.SignB = &signB
		res.Relation = rel
		res.MatchScore = score
		res.MatchType = matchType
		res.ElementRel = elemRel
	}

	return res, nil
}

func calcConstellationMatch(a, b ConstellationInfo) (score int, matchType, elemRel string) {
	if a.Code == b.Code {
		return 88, "镜像同频 · 最懂彼此型", fmt.Sprintf("同为%s（%s），一眼看穿对方小心思，默契度极高", a.Element, a.Name)
	}
	if a.Opposite == b.Code {
		return 94, "对宫宿命 · 极致互补型", fmt.Sprintf("%s与%s互为180°对宫星座，天生强磁场，彼此拥有对方最向往的光芒", a.Name, b.Name)
	}
	if a.Element == b.Element {
		return 91, "同象共振 · 灵魂合拍型", fmt.Sprintf("同属%s星座，三观与情绪节奏高度同步，相处轻松不内耗", a.Element)
	}
	pair := a.Element + "+" + b.Element
	switch pair {
	case "风象+火象", "火象+风象":
		return 93, "风火相助 · 热烈双向型", "风助火势、火给风方向，在一起充满新鲜感、默契与行动力"
	case "水象+土象", "土象+水象":
		return 92, "水土相融 · 细水长流型", "土给水稳稳的安全感，水润土的温柔浪漫，越相处越依赖"
	case "火象+土象", "土象+火象":
		return 82, "快慢互补 · 务实成长型", "火象带节奏突破、土象稳底盘落地，互相体谅节奏差异便能彼此成就"
	case "风象+水象", "水象+风象":
		return 83, "理感交织 · 浪漫拉扯型", "风象清醒通透、水象深情细腻，多一点直接表达便能双向治愈"
	case "火象+水象", "水象+火象":
		return 80, "冰火碰撞 · 宿命张力型", "一热一柔自带强烈反差吸引力，学会放软语气沟通最能长久升温"
	default: // 土象+风象
		return 81, "稳灵互补 · 跨界默契型", "土象踏实兜底、风象带来灵感与自由，尊重彼此边界即可双向加分"
	}
}
