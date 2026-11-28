package bazi

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// Trigram 八卦基础信息（先天八卦数 1-8：1乾 2兑 3离 4震 5巽 6坎 7艮 8坤）
type Trigram struct {
	Num    int      `json:"num"`
	Name   string   `json:"name"`
	Nature string   `json:"nature"` // 天泽火雷风水山地
	Elem   string   `json:"elem"`   // 五行
	Symbol string   `json:"symbol"` // ☰☱☲☳☴☵☶☷
	Lines  [3]int   `json:"lines"`  // 自下而上三爻：1阳爻 0阴爻
}

var trigrams = [9]Trigram{
	{},
	{1, "乾", "天", "金", "☰", [3]int{1, 1, 1}},
	{2, "兑", "泽", "金", "☱", [3]int{1, 1, 0}},
	{3, "离", "火", "火", "☲", [3]int{1, 0, 1}},
	{4, "震", "雷", "木", "☳", [3]int{1, 0, 0}},
	{5, "巽", "风", "木", "☴", [3]int{0, 1, 1}},
	{6, "坎", "水", "水", "☵", [3]int{0, 1, 0}},
	{7, "艮", "山", "土", "☶", [3]int{0, 0, 1}},
	{8, "坤", "地", "土", "☷", [3]int{0, 0, 0}},
}

// 六十四卦名称表 [上卦1-8][下卦1-8]
var hexagramNames = [9][9]string{
	{},
	{"", "乾为天", "天泽履", "天火同人", "天雷无妄", "天风姤", "天水讼", "天山遁", "天地否"},
	{"", "泽天夬", "兑为泽", "泽火革", "泽雷随", "泽风大过", "泽水困", "泽山咸", "泽地萃"},
	{"", "火天大有", "火泽睽", "离为火", "火雷噬嗑", "火风鼎", "火水未济", "火山旅", "火地晋"},
	{"", "雷天大壮", "雷泽归妹", "雷火丰", "震为雷", "雷风恒", "雷水解", "雷山小过", "雷地豫"},
	{"", "风天小畜", "风泽中孚", "风火家人", "风雷益", "巽为风", "风水涣", "风山渐", "风地观"},
	{"", "水天需", "水泽节", "水火既济", "水雷屯", "水风井", "坎为水", "水山蹇", "水地比"},
	{"", "山天大畜", "山泽损", "山火贲", "山雷颐", "山风蛊", "山水蒙", "艮为山", "山地剥"},
	{"", "地天泰", "地泽临", "地火明夷", "地雷复", "地风升", "地水师", "地山谦", "坤为地"},
}

// DivinationRequest 梅花易数起卦请求
type DivinationRequest struct {
	Question string `json:"question"` // 所问之事
	Category string `json:"category"` // 感情/事业/财运/抉择/寻物/综合
	Mode     string `json:"mode"`     // "random" 心念时间起卦 | "number" 报数起卦
	Num1     int    `json:"num1"`
	Num2     int    `json:"num2"`
	Num3     int    `json:"num3"`
}

// HexagramInfo 单卦信息
type HexagramInfo struct {
	Name   string  `json:"name"`
	Upper  Trigram `json:"upper"`
	Lower  Trigram `json:"lower"`
	Lines  [6]int  `json:"lines"` // 自下而上 6 爻（1阳 0阴）
}

// DivinationResult 梅花易数起卦结果
type DivinationResult struct {
	Question      string       `json:"question"`
	Category      string       `json:"category"`
	MethodDesc    string       `json:"method_desc"`
	DivinedAt     string       `json:"divined_at"`
	MainHex       HexagramInfo `json:"main_hex"`       // 本卦（现状）
	MutualHex     HexagramInfo `json:"mutual_hex"`     // 互卦（过程）
	ChangedHex    HexagramInfo `json:"changed_hex"`    // 变卦（结果）
	MovingLine    int          `json:"moving_line"`    // 动爻 1-6（自下而上）
	MovingLineStr string       `json:"moving_line_str"`
	TiGua         string       `json:"ti_gua"`         // 体卦（代表自己）
	YongGua       string       `json:"yong_gua"`       // 用卦（代表所问之事）
	TiYongRel     string       `json:"ti_yong_rel"`    // 体用生克关系
	Tendency      string       `json:"tendency"`       // 趋势初判（大吉/吉/平/宜慎）
}

func trigramByLines(l0, l1, l2 int) Trigram {
	for i := 1; i <= 8; i++ {
		if trigrams[i].Lines[0] == l0 && trigrams[i].Lines[1] == l1 && trigrams[i].Lines[2] == l2 {
			return trigrams[i]
		}
	}
	return trigrams[8]
}

func buildHexagram(upperNum, lowerNum int) HexagramInfo {
	u := trigrams[upperNum]
	l := trigrams[lowerNum]
	return HexagramInfo{
		Name:  hexagramNames[upperNum][lowerNum],
		Upper: u,
		Lower: l,
		Lines: [6]int{l.Lines[0], l.Lines[1], l.Lines[2], u.Lines[0], u.Lines[1], u.Lines[2]},
	}
}

// CastMeihua 按传统梅花易数起卦
func CastMeihua(req DivinationRequest) *DivinationResult {
	now := time.Now().In(cstLoc)
	q := strings.TrimSpace(req.Question)
	if q == "" {
		q = "近期综合运势与关键指引"
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		cat = "综合抉择"
	}

	var upperNum, lowerNum, moving int
	var methodDesc string

	if req.Mode == "number" && req.Num1 > 0 && req.Num2 > 0 {
		n1, n2, n3 := req.Num1, req.Num2, req.Num3
		if n3 <= 0 {
			n3 = n1 + n2 + now.Hour()
		}
		upperNum = ((n1 - 1) % 8) + 1
		lowerNum = ((n2 - 1) % 8) + 1
		moving = ((n3 - 1) % 6) + 1
		methodDesc = fmt.Sprintf("报数起卦（数字 %d · %d · %d）", n1, n2, n3)
	} else {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		n1 := now.Year() + int(now.Month()) + now.Day() + r.Intn(8) + 1
		n2 := n1 + now.Hour() + now.Minute() + r.Intn(8) + 1
		n3 := n2 + now.Second() + r.Intn(6) + 1
		upperNum = ((n1 - 1) % 8) + 1
		lowerNum = ((n2 - 1) % 8) + 1
		moving = ((n3 - 1) % 6) + 1
		methodDesc = "心念时间起卦（梅花易数）"
	}

	mainHex := buildHexagram(upperNum, lowerNum)

	// 互卦：下互为 2,3,4 爻，上互为 3,4,5 爻（0-based: [1,2,3] 与 [2,3,4]）
	mutualLower := trigramByLines(mainHex.Lines[1], mainHex.Lines[2], mainHex.Lines[3])
	mutualUpper := trigramByLines(mainHex.Lines[2], mainHex.Lines[3], mainHex.Lines[4])
	mutualHex := buildHexagram(mutualUpper.Num, mutualLower.Num)

	// 变卦：动爻阴阳翻转
	changedLines := mainHex.Lines
	changedLines[moving-1] = 1 - changedLines[moving-1]
	changedLower := trigramByLines(changedLines[0], changedLines[1], changedLines[2])
	changedUpper := trigramByLines(changedLines[3], changedLines[4], changedLines[5])
	changedHex := buildHexagram(changedUpper.Num, changedLower.Num)

	// 体用判断：动爻在下卦(1-3)则上卦为体、下卦为用；动爻在上卦(4-6)则下卦为体、上卦为用
	var ti, yong Trigram
	if moving <= 3 {
		ti = mainHex.Upper
		yong = mainHex.Lower
	} else {
		ti = mainHex.Lower
		yong = mainHex.Upper
	}

	rel, tendency := analyzeTiYong(ti.Elem, yong.Elem)
	lineNames := []string{"", "初爻动", "二爻动", "三爻动", "四爻动", "五爻动", "上爻动"}

	return &DivinationResult{
		Question:      q,
		Category:      cat,
		MethodDesc:    methodDesc,
		DivinedAt:     now.Format("2006-01-02 15:04"),
		MainHex:       mainHex,
		MutualHex:     mutualHex,
		ChangedHex:    changedHex,
		MovingLine:    moving,
		MovingLineStr: lineNames[moving],
		TiGua:         fmt.Sprintf("%s卦（%s）", ti.Name, ti.Elem),
		YongGua:       fmt.Sprintf("%s卦（%s）", yong.Name, yong.Elem),
		TiYongRel:     rel,
		Tendency:      tendency,
	}
}

func analyzeTiYong(tiElem, yongElem string) (rel, tendency string) {
	if tiElem == yongElem {
		return fmt.Sprintf("体用比和（同属%s行）：气场相投，顺势推进可得助力", tiElem), "上吉 · 顺遂比和"
	}
	if isElemSheng(yongElem, tiElem) {
		return fmt.Sprintf("用生体（%s生%s）：事来生我，贵人相助、不费力而有进益", yongElem, tiElem), "大吉 · 顺风得助"
	}
	if isElemSheng(tiElem, yongElem) {
		return fmt.Sprintf("体生用（%s生%s）：我需先投入心力时间，耐心耕耘终有回响", tiElem, yongElem), "中平 · 先付后得"
	}
	if isElemKe(tiElem, yongElem) {
		return fmt.Sprintf("体克用（%s克%s）：主动权在你手中，果断推进可成事", tiElem, yongElem), "中吉 · 主动可成"
	}
	return fmt.Sprintf("用克体（%s克%s）：外部阻力或变数偏多，宜稳守蓄力、待时而动", yongElem, tiElem), "宜慎 · 蓄势待机"
}

func isElemKe(a, b string) bool {
	return (elemIndex(a)+2)%5 == elemIndex(b)
}

// --- 观星灵签（摇签祈福） ---

type FortuneLot struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	Level   string `json:"level"`   // 上上签 / 上吉 / 中吉 / 中平
	Allusion string `json:"allusion"` // 典故
	Poem    string `json:"poem"`    // 四句签诗
	Classic string `json:"classic"` // 传统解曰
}

type LotRequest struct {
	Question string `json:"question"`
	Category string `json:"category"`
}

var fortuneLots = []FortuneLot{
	{1, "第一签 · 旭日东升", "上上签", "姜太公渭水遇文王", "云开雾散见青天，万里晴空照锦川。\n自有贵人相引路，一朝乘风上九霄。", "万事逢春，贵人暗助，所谋皆可顺势而发。"},
	{3, "第三签 · 春风得意", "上吉", "孟郊登科游长安", "春风十里杏花开，喜鹊枝头报好来。\n莫道前程多曲折，行到水穷见蓬莱。", "久旱逢甘霖，困局将解，宜放宽心怀迎接转机。"},
	{7, "第七签 · 锦鲤跃门", "上上签", "大禹治水龙门开", "深潭蓄势待春雷，一跃龙门气象新。\n积善之家余庆在，名利双收正逢时。", "前期积累即将迎来兑现期，事业与财运均有跃升之象。"},
	{11, "第十一签 · 良缘天定", "上吉", "月老红绳系良缘", "花好月圆夜未央，灵犀一点两相望。\n莫问前路谁作伴，真心自有好春光。", "感情与人缘气场极佳，真诚相待可遇同频之人。"},
	{16, "第十六签 · 静水深流", "中吉", "诸葛亮隆中静守", "山重水复莫心焦，静水深流自远遥。\n且把锋芒藏鞘里，东风一起定逍遥。", "当下宜蓄力深耕、切忌浮躁冒进，时机成熟自然水到渠成。"},
	{21, "第二十一签 · 枯木逢春", "上吉", "韩信登坛拜大将", "寒冬已尽暖风回，旧枝新芽次第开。\n莫叹往昔多磨砺，而今正是展翼来。", "过往低谷即将翻篇，新机会正在酝酿，宜果断抓住。"},
	{28, "第二十八签 · 玉润冰清", "中吉", "伯牙子期高山流水", "高山流水觅知音，一片冰心玉壶清。\n但守本心行正道，何须俗世论浮沉。", "贵在坚持原则与独特价值，合拍的贵人与伙伴已在路上。"},
	{33, "第三十三签 · 稳舟济川", "中平", "范蠡泛舟五湖", "轻舟已过万重山，莫向急流强攀援。\n留得三分余地处，风平浪静自平安。", "凡事留有余地，财务与决策以稳健为上，退一步海阔天空。"},
	{42, "第四十二签 · 紫气东来", "上上签", "老子出关紫气迎", "紫气东来满玉堂，祥云瑞霭护身旁。\n但行好事莫问路，福禄绵长岁岁康。", "运势上扬、心想事成，正念行动必有丰厚回响。"},
	{55, "第五十五签 · 拨云见月", "上吉", "苏轼中秋望明月", "清风拂散旧时云，皓月当空照寸心。\n迷雾渐开方向明，步履从容定乾坤。", "困扰多时的迷茫即将明朗，适合做出清晰取舍与新规划。"},
	{68, "第六十八签 · 鸿雁传书", "上吉", "张良圯桥纳履", "长空鸿雁报佳音，千里相逢一线牵。\n谦逊待人多得助，好风频借送青云。", "近期易有好消息、邀约或远方机会传来，保持开放心态。"},
	{88, "第八十八签 · 金玉满堂", "上上签", "陶朱公三致千金", "和气生财福自来，门庭清雅桂花开。\n勤勉之中藏妙法，岁稔年丰乐悠哉。", "财运与事业稳步走高，靠专业与口碑积累长久福报。"},
}

// DrawFortuneLot 诚心抽取一支观星灵签
func DrawFortuneLot() FortuneLot {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fortuneLots[r.Intn(len(fortuneLots))]
}
