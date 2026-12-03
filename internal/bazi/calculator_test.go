package bazi

import (
	"testing"
)

func TestLiChunBoundaryAndDayPillar(t *testing.T) {
	// 2024年立春北京时间约在 2月4日 16:27
	// 立春前：仍属 2023 癸卯年、乙丑月、戊戌日
	before, err := Calculate(ChartRequest{
		CalendarType: "solar",
		Year:         2024,
		Month:        2,
		Day:          4,
		Hour:         15,
		Minute:       0,
		Gender:       "male",
	})
	if err != nil {
		t.Fatalf("Calculate before lichun failed: %v", err)
	}
	if before.Pillars[0].GanZhi != "癸卯" {
		t.Errorf("立春前年柱应为 癸卯，实际为 %s", before.Pillars[0].GanZhi)
	}
	if before.Pillars[1].GanZhi != "乙丑" {
		t.Errorf("立春前月柱应为 乙丑，实际为 %s", before.Pillars[1].GanZhi)
	}
	if before.Pillars[2].GanZhi != "戊戌" {
		t.Errorf("2024-02-04 日柱应为 戊戌，实际为 %s", before.Pillars[2].GanZhi)
	}

	// 立春后：进入 2024 甲辰年、丙寅月、戊戌日
	after, err := Calculate(ChartRequest{
		CalendarType: "solar",
		Year:         2024,
		Month:        2,
		Day:          4,
		Hour:         17,
		Minute:       0,
		Gender:       "male",
	})
	if err != nil {
		t.Fatalf("Calculate after lichun failed: %v", err)
	}
	if after.Pillars[0].GanZhi != "甲辰" {
		t.Errorf("立春后年柱应为 甲辰，实际为 %s", after.Pillars[0].GanZhi)
	}
	if after.Pillars[1].GanZhi != "丙寅" {
		t.Errorf("立春后月柱应为 丙寅，实际为 %s", after.Pillars[1].GanZhi)
	}
	if after.Pillars[2].GanZhi != "戊戌" {
		t.Errorf("2024-02-04 日柱应为 戊戌，实际为 %s", after.Pillars[2].GanZhi)
	}
}

func TestShiShenZhengYinPianYin(t *testing.T) {
	// 甲(0, 阳木) 见 癸(9, 阴水) 应为 正印；见 壬(8, 阳水) 应为 偏印
	if got := calcShiShen(0, 9); got != "正印" {
		t.Errorf("甲见癸应为正印，实际为 %s", got)
	}
	if got := calcShiShen(0, 8); got != "偏印" {
		t.Errorf("甲见壬应为偏印，实际为 %s", got)
	}
}

func TestLunarConversionAndHepan(t *testing.T) {
	// 2024年正月初一 = 2024-02-10
	y, m, d, err := LunarToSolar(2024, 1, 1, false)
	if err != nil {
		t.Fatalf("LunarToSolar failed: %v", err)
	}
	if y != 2024 || m != 2 || d != 10 {
		t.Errorf("2024农历正月初一应为 2024-02-10，实际为 %d-%02d-%02d", y, m, d)
	}

	hp, err := AnalyzeHepan(HepanRequest{
		PersonA: ChartRequest{Name: "星辰", CalendarType: "solar", Year: 1998, Month: 5, Day: 18, Hour: 10, Gender: "male"},
		PersonB: ChartRequest{Name: "月微", CalendarType: "solar", Year: 1999, Month: 10, Day: 6, Hour: 20, Gender: "female"},
		Relation: "恋爱",
	})
	if err != nil {
		t.Fatalf("AnalyzeHepan failed: %v", err)
	}
	if hp.Score < 66 || hp.Score > 98 {
		t.Errorf("合盘分数超出预期范围: %d", hp.Score)
	}
}

func TestUnknownHourAndDivination(t *testing.T) {
	c, err := Calculate(ChartRequest{
		CalendarType: "solar",
		Year:         1998,
		Month:        8,
		Day:          16,
		Hour:         -1,
		UnknownHour:  true,
		Gender:       "female",
	})
	if err != nil {
		t.Fatalf("Calculate unknown hour failed: %v", err)
	}
	if !c.UnknownHour || c.Pillars[3].GanZhi != "时辰不详" {
		t.Errorf("时辰不详标记异常: %+v", c.Pillars[3])
	}

	d := CastMeihua(DivinationRequest{
		Question: "近期适合换工作吗？",
		Category: "事业跳槽",
		Mode:     "number",
		Num1:     7,
		Num2:     12,
		Num3:     3,
	})
	if d.MainHex.Name == "" || d.ChangedHex.Name == "" || d.MovingLine != 3 {
		t.Errorf("梅花易数起卦结果异常: %+v", d)
	}

	if got := ConstellationByDate(3, 21).Code; got != "aries" {
		t.Errorf("3月21日应为白羊座，实际 %s", got)
	}

	tarot := DrawTarotSpread(TarotRequest{Question: "近期事业走势如何？", Category: "事业前程", Name: "青云"})
	if len(tarot.Cards) != 3 {
		t.Fatalf("塔罗应抽取3张牌，实际 %d", len(tarot.Cards))
	}
	seen := map[int]bool{}
	for _, tc := range tarot.Cards {
		if seen[tc.ID] {
			t.Errorf("塔罗牌出现重复: %+v", tc)
		}
		seen[tc.ID] = true
		if tc.Name == "" || tc.Position == "" || tc.OrientText == "" || tc.Keyword == "" {
			t.Errorf("塔罗牌字段不完整: %+v", tc)
		}
	}

	ans := DrawAnswerBook("明天适合表白吗？")
	if ans.No <= 0 || ans.Answer == "" {
		t.Errorf("答案之书抽取异常: %+v", ans)
	}
	box := OpenDailyBlindBox()
	if box.Keyword == "" || box.LuckyScore < 80 {
		t.Errorf("今日盲盒结果异常: %+v", box)
	}

	numRes, err := AnalyzeNumber(NumberRequest{Category: "phone", Value: "13813681988"})
	if err != nil || numRes.Score < 60 || numRes.ShuliNum <= 0 {
		t.Errorf("号码吉凶测算异常: %+v, err=%v", numRes, err)
	}
	nsRes, err := AnalyzeNameScore(NameScoreRequest{Name: "林青云", Gender: "male"})
	if err != nil || len(nsRes.Grids) != 5 || nsRes.Score < 65 {
		t.Errorf("姓名测分异常: %+v, err=%v", nsRes, err)
	}
	nmRes, err := AnalyzeNameMatch(NameMatchRequest{NameA: "林青云", NameB: "苏月微", Relation: "暧昧心动"})
	if err != nil || nmRes.Score < 65 {
		t.Errorf("姓名速配异常: %+v, err=%v", nmRes, err)
	}
	xiuRes, err := AnalyzeStarXiu(StarXiuRequest{Name: "林青云", Year: 1998, Month: 8, Day: 16})
	if err != nil || xiuRes.Xiu.Name == "" || xiuRes.Xiu.Palace == "" {
		t.Errorf("本命星宿异常: %+v, err=%v", xiuRes, err)
	}
	if got := ConstellationByDate(12, 22).Code; got != "capricorn" {
		t.Errorf("12月22日应为摩羯座，实际 %s", got)
	}
	matchRes, err := AnalyzeConstellation(ConstellationRequest{
		Mode: "match", Sign: "leo", SignB: "aquarius", Relation: "恋爱伴侣",
	})
	if err != nil || matchRes.MatchScore != 94 {
		t.Errorf("狮子×水瓶对宫配对异常: %+v, err=%v", matchRes, err)
	}
}


func TestEnhancedModules(t *testing.T) {
	// 1. 真太阳时校准测试（成都东经 104.1° 约 -64 分钟）
	ch, err := Calculate(ChartRequest{
		Name: "测试真太阳", CalendarType: "solar",
		Year: 1998, Month: 8, Day: 16, Hour: 10, Minute: 0,
		Gender: "female", City: "成都", TargetPeriod: "明年2027运势",
	})
	if err != nil {
		t.Fatalf("Calculate with city failed: %v", err)
	}
	if ch.TrueSolarNote == "" || ch.TargetPeriod != "明年2027运势" {
		t.Fatalf("expected true solar note and target period, got note=%q period=%q", ch.TrueSolarNote, ch.TargetPeriod)
	}

	// 2. 多号 PK 选优 + 喜用五行测试
	cmp, err := CompareNumbers(NumberCompareRequest{
		Category: "phone",
		Values:   []string{"13800138000", "13913681988", "18666668888"},
		WishElem: "水",
	})
	if err != nil || cmp.Best == nil || len(cmp.Items) != 3 {
		t.Fatalf("CompareNumbers failed: err=%v cmp=%+v", err, cmp)
	}

	// 3. 双人二十七宿宿命关系测试
	rel, err := AnalyzeXiuRelation(XiuRelationRequest{
		NameA: "甲", YearA: 1998, MonthA: 8, DayA: 16,
		NameB: "乙", YearB: 1999, MonthB: 10, DayB: 6,
	})
	if err != nil || rel.RelationType == "" || rel.Score < 70 {
		t.Fatalf("AnalyzeXiuRelation failed: err=%v rel=%+v", err, rel)
	}

	// 4. 塔罗单张每日指引牌测试
	td := DrawTarotSpread(TarotRequest{Mode: "daily", Name: "星友", Category: "综合抉择"})
	if len(td.Cards) != 1 || td.Mode != "daily" {
		t.Fatalf("expected 1 card in daily tarot mode, got %d", len(td.Cards))
	}
}
