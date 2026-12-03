package bazi

// ChartRequest 排盘请求参数
type ChartRequest struct {
	Name         string `json:"name"`          // 昵称（可选，用于展示与分享签）
	CalendarType string `json:"calendar_type"` // "solar" 公历 | "lunar" 农历
	Year         int    `json:"year"`
	Month        int    `json:"month"`
	Day          int    `json:"day"`
	Hour         int    `json:"hour"`          // 0-23，-1 表示时辰不详
	Minute       int    `json:"minute"`        // 0-59
	UnknownHour  bool   `json:"unknown_hour"`  // true 表示出生时辰不详（采用三柱排盘）
	IsLeapMonth  bool   `json:"is_leap_month"` // 农历闰月标志
	Gender       string `json:"gender"`        // "male" 男 | "female" 女
	Focus        string `json:"focus"`         // 重点关注方向（可选：综合/事业财运/感情桃花/今年运势）
	City         string `json:"city"`          // 出生地城市（可选，用于真太阳时经度校正）
	TargetPeriod string `json:"target_period"` // 流年/流月聚焦（可选：今年流年/明年运势/本月流月）
}

// Pillar 单柱信息
type Pillar struct {
	Label         string   `json:"label"`          // 年柱/月柱/日柱/时柱
	Gan           string   `json:"gan"`            // 天干
	Zhi           string   `json:"zhi"`            // 地支
	GanZhi        string   `json:"gan_zhi"`        // 干支组合
	GanWuXing     string   `json:"gan_wuxing"`     // 天干五行
	ZhiWuXing     string   `json:"zhi_wuxing"`     // 地支五行
	ShiShen       string   `json:"shishen"`        // 天干十神（日柱为“日主”）
	HiddenGan     []string `json:"hidden_gan"`     // 地支藏干
	HiddenShiShen []string `json:"hidden_shishen"` // 藏干十神
	NaYin         string   `json:"nayin"`          // 纳音
	XunKong       string   `json:"xunkong"`        // 旬空（空亡）
}

// DaYunItem 单步大运
type DaYunItem struct {
	Index     int    `json:"index"`
	StartYear int    `json:"start_year"`
	EndYear   int    `json:"end_year"`
	StartAge  int    `json:"start_age"`
	EndAge    int    `json:"end_age"`
	GanZhi    string `json:"gan_zhi"`
	ShiShen   string `json:"shishen"`
	IsCurrent bool   `json:"is_current"`
}

// WuXingScore 五行能量评估项
type WuXingScore struct {
	Element string  `json:"element"` // 木火土金水
	Score   float64 `json:"score"`   // 加权分值
	Percent int     `json:"percent"` // 占比百分比
	Count   int     `json:"count"`   // 表面干支出现次数
	Level   string  `json:"level"`   // 偏旺/中和/偏弱/缺失
}

// ShenShaItem 神煞条目
type ShenShaItem struct {
	Name   string `json:"name"`
	Pillar string `json:"pillar"` // 所在柱位（年/月/日/时）
	Desc   string `json:"desc"`
}

// ChartResult 完整个人命盘结果
type ChartResult struct {
	Name           string        `json:"name"`
	Gender         string        `json:"gender"` // 男 / 女
	SolarDate      string        `json:"solar_date"`
	LunarDate      string        `json:"lunar_date"`
	UnknownHour    bool          `json:"unknown_hour"`
	Zodiac         string        `json:"zodiac"`        // 生肖
	Constellation  string        `json:"constellation"` // 太阳星座（如：狮子座 ♌）
	Pillars        []Pillar      `json:"pillars"`
	DayMaster      string        `json:"day_master"`      // 如 "甲木"
	DayMasterGan   string        `json:"day_master_gan"`  // 如 "甲"
	DayMasterElem  string        `json:"day_master_elem"` // 如 "木"
	DayMasterDesc  string        `json:"day_master_desc"` // 一句话日主意象
	DayNaYin       string        `json:"day_nayin"`
	MonthSeason    string        `json:"month_season"`    // 月令旺相休囚死状态
	Strength       string        `json:"strength"`        // 身旺 / 偏旺 / 中和 / 偏弱 / 身弱
	StrengthReason string        `json:"strength_reason"` // 得令/得地/得势简述
	Favorable      []string      `json:"favorable"`       // 喜用五行
	Unfavorable    []string      `json:"unfavorable"`     // 忌神五行
	LuckyColors    []string      `json:"lucky_colors"`
	LuckyDirs      []string      `json:"lucky_dirs"`
	LuckyNumbers   []string      `json:"lucky_numbers"`
	WuXingStats    []WuXingScore `json:"wuxing_stats"`
	ShenSha        []ShenShaItem `json:"shensha"`
	StartYunDesc   string        `json:"start_yun_desc"` // 起运描述
	DaYun          []DaYunItem   `json:"dayun"`
	CurrentYearGZ  string        `json:"current_year_gz"` // 当前流年干支
	PoemTag        string        `json:"poem_tag"`        // 古风短签标题
	TrueSolarNote  string        `json:"true_solar_note,omitempty"`
	TargetPeriod   string        `json:"target_period,omitempty"`
}

// HepanRequest 双人合盘请求
type HepanRequest struct {
	PersonA ChartRequest `json:"person_a"`
	PersonB ChartRequest `json:"person_b"`
	Relation string      `json:"relation"` // 暧昧/恋爱/夫妻/搭档/朋友
}

// HepanResult 双人合盘结构化结果
type HepanResult struct {
	PersonA       *ChartResult `json:"person_a"`
	PersonB       *ChartResult `json:"person_b"`
	Relation      string       `json:"relation"`
	Score         int          `json:"score"`         // 综合契合指数 60-99
	MatchType     string       `json:"match_type"`    // 关系标签
	DayGanRel     string       `json:"day_gan_rel"`   // 日主天干关系
	DayZhiRel     string       `json:"day_zhi_rel"`   // 日支配偶宫关系
	ZodiacRel     string       `json:"zodiac_rel"`    // 生肖关系
	Complement    string       `json:"complement"`    // 五行喜用互补说明
	Highlights    []string     `json:"highlights"`    // 合盘亮点
	CautionPoints []string     `json:"caution_points"` // 需磨合点
}
