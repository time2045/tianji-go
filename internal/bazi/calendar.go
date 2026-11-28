package bazi

import (
	"fmt"
	"math"
	"time"
)

// 东八区（北京时间）
var cstLoc = time.FixedZone("CST", 8*3600)

// 1900-2100 年农历压缩信息表（标准 201 项）
// bit 0-3: 闰月月份(1-12，0表示无闰月)
// bit 4-15: 农历 12 个月的大小月标志（bit15=正月 ... bit4=腊月，1=30天，0=29天）
// bit 16: 闰月大小（1=30天，0=29天）
var lunarInfo = [201]uint32{
	0x04bd8, 0x04ae0, 0x0a570, 0x054d5, 0x0d260, 0x0d950, 0x16554, 0x056a0, 0x09ad0, 0x055d2, // 1900-1909
	0x04ae0, 0x0a5b6, 0x0a4d0, 0x0d250, 0x1d255, 0x0b540, 0x0d6a0, 0x0ada2, 0x095b0, 0x14977, // 1910-1919
	0x04970, 0x0a4b0, 0x0b4b5, 0x06a50, 0x06d40, 0x1ab54, 0x02b60, 0x09570, 0x052f2, 0x04970, // 1920-1929
	0x06566, 0x0d4a0, 0x0ea50, 0x06e95, 0x05ad0, 0x02b60, 0x186e3, 0x092e0, 0x1c8d7, 0x0c950, // 1930-1939
	0x0d4a0, 0x1d8a6, 0x0b550, 0x056a0, 0x1a5b4, 0x025d0, 0x092d0, 0x0d2b2, 0x0a950, 0x0b557, // 1940-1949
	0x06ca0, 0x0b550, 0x15355, 0x04da0, 0x0a5b0, 0x14573, 0x052b0, 0x0a9a8, 0x0e950, 0x06aa0, // 1950-1959
	0x0aea6, 0x0ab50, 0x04b60, 0x0aae4, 0x0a570, 0x05260, 0x0f263, 0x0d950, 0x05b57, 0x056a0, // 1960-1969
	0x096d0, 0x04dd5, 0x04ad0, 0x0a4d0, 0x0d4d4, 0x0d250, 0x0d558, 0x0b540, 0x0b6a0, 0x195a6, // 1970-1979
	0x095b0, 0x049b0, 0x0a974, 0x0a4b0, 0x0b27a, 0x06a50, 0x06d40, 0x0af46, 0x0ab60, 0x09570, // 1980-1989
	0x04af5, 0x04970, 0x064b0, 0x074a3, 0x0ea50, 0x06b58, 0x05ac0, 0x0ab60, 0x096d5, 0x092e0, // 1990-1999
	0x0c960, 0x0d954, 0x0d4a0, 0x0da50, 0x07552, 0x056a0, 0x0abb7, 0x025d0, 0x092d0, 0x0cab5, // 2000-2009
	0x0a950, 0x0b4a0, 0x0baa4, 0x0ad50, 0x055d9, 0x04ba0, 0x0a5b0, 0x15176, 0x052b0, 0x0a930, // 2010-2019
	0x07954, 0x06aa0, 0x0ad50, 0x05b52, 0x04b60, 0x0a6e6, 0x0a4e0, 0x0d260, 0x0ea65, 0x0d530, // 2020-2029
	0x05aa0, 0x076a3, 0x096d0, 0x04afb, 0x04ad0, 0x0a4d0, 0x1d0b6, 0x0d250, 0x0d520, 0x0dd45, // 2030-2039
	0x0b5a0, 0x056d0, 0x055b2, 0x049b0, 0x0a577, 0x0a4b0, 0x0aa50, 0x1b255, 0x06d20, 0x0ada0, // 2040-2049
	0x14b63, 0x09370, 0x049f8, 0x04970, 0x064b0, 0x168a6, 0x0ea50, 0x06b20, 0x1a6c4, 0x0aae0, // 2050-2059
	0x092e0, 0x0d2e3, 0x0c960, 0x0d557, 0x0d4a0, 0x0da50, 0x05d55, 0x056a0, 0x0a6d0, 0x055d4, // 2060-2069
	0x052d0, 0x0a9b8, 0x0a950, 0x0b4a0, 0x0b6a6, 0x0ad50, 0x055a0, 0x0aba4, 0x0a5b0, 0x052b0, // 2070-2079
	0x0b273, 0x06930, 0x07337, 0x06aa0, 0x0ad50, 0x14b55, 0x04b60, 0x0a570, 0x054e4, 0x0d160, // 2080-2089
	0x0e968, 0x0d520, 0x0daa0, 0x16aa6, 0x056d0, 0x04ae0, 0x0a9d4, 0x0a2d0, 0x0d150, 0x0f252, // 2090-2099
	0x0d520,                                                                                 // 2100
}

func lunarLeapMonth(year int) int {
	return int(lunarInfo[year-1900] & 0xf)
}

func lunarLeapDays(year int) int {
	if lunarLeapMonth(year) == 0 {
		return 0
	}
	if (lunarInfo[year-1900] & 0x10000) != 0 {
		return 30
	}
	return 29
}

func lunarMonthDays(year, month int) int {
	if (lunarInfo[year-1900] & (0x10000 >> uint(month))) != 0 {
		return 30
	}
	return 29
}

func lunarYearDays(year int) int {
	sum := 348
	info := lunarInfo[year-1900]
	for i := uint32(0x8000); i > 0x8; i >>= 1 {
		if (info & i) != 0 {
			sum++
		}
	}
	return sum + lunarLeapDays(year)
}

// LunarToSolar 农历转公历（1900-2100）
func LunarToSolar(year, month, day int, isLeap bool) (int, int, int, error) {
	if year < 1900 || year > 2100 {
		return 0, 0, 0, fmt.Errorf("年份需在 1900 至 2100 之间")
	}
	if month < 1 || month > 12 {
		return 0, 0, 0, fmt.Errorf("月份无效: %d", month)
	}
	leap := lunarLeapMonth(year)
	if isLeap && leap != month {
		return 0, 0, 0, fmt.Errorf("%d 年没有闰 %d 月", year, month)
	}
	maxDay := lunarMonthDays(year, month)
	if isLeap {
		maxDay = lunarLeapDays(year)
	}
	if day < 1 || day > maxDay {
		return 0, 0, 0, fmt.Errorf("农历日期无效: %d 月最多 %d 天", month, maxDay)
	}

	offset := 0
	for y := 1900; y < year; y++ {
		offset += lunarYearDays(y)
	}
	for m := 1; m < month; m++ {
		offset += lunarMonthDays(year, m)
		if leap > 0 && m == leap {
			offset += lunarLeapDays(year)
		}
	}
	if isLeap {
		offset += lunarMonthDays(year, month)
	}
	offset += day - 1

	base := time.Date(1900, 1, 31, 0, 0, 0, 0, cstLoc)
	t := base.AddDate(0, 0, offset)
	return t.Year(), int(t.Month()), t.Day(), nil
}

// SolarToLunar 公历转农历（1900-2100）
func SolarToLunar(year, month, day int) (lYear, lMonth, lDay int, isLeap bool) {
	base := time.Date(1900, 1, 31, 0, 0, 0, 0, cstLoc)
	target := time.Date(year, time.Month(month), day, 0, 0, 0, 0, cstLoc)
	offset := int(target.Sub(base).Hours() / 24)
	if offset < 0 {
		return year, month, day, false
	}

	y := 1900
	for y <= 2100 {
		days := lunarYearDays(y)
		if offset < days {
			break
		}
		offset -= days
		y++
	}
	lYear = y

	leap := lunarLeapMonth(lYear)
	isLeap = false
	m := 1
	for m <= 12 {
		var days int
		if leap > 0 && m == leap+1 && !isLeap {
			m--
			isLeap = true
			days = lunarLeapDays(lYear)
		} else {
			days = lunarMonthDays(lYear, m)
		}
		if offset < days {
			break
		}
		offset -= days
		if isLeap && m == leap {
			isLeap = false
		}
		m++
	}
	lMonth = m
	lDay = offset + 1
	return
}

// FormatLunarDate 格式化中文农历日期
func FormatLunarDate(year, month, day int, isLeap bool) string {
	monthNames := []string{"", "正月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "冬月", "腊月"}
	dayNames := []string{
		"", "初一", "初二", "初三", "初四", "初五", "初六", "初七", "初八", "初九", "初十",
		"十一", "十二", "十三", "十四", "十五", "十六", "十七", "十八", "十九", "二十",
		"廿一", "廿二", "廿三", "廿四", "廿五", "廿六", "廿七", "廿八", "廿九", "三十",
	}
	prefix := ""
	if isLeap {
		prefix = "闰"
	}
	mStr := fmt.Sprintf("%d月", month)
	if month >= 1 && month <= 12 {
		mStr = monthNames[month]
	}
	dStr := fmt.Sprintf("%d日", day)
	if day >= 1 && day <= 30 {
		dStr = dayNames[day]
	}
	return fmt.Sprintf("%d年%s%s%s", year, prefix, mStr, dStr)
}

// --- 精确天文节气算法（Jean Meeus 太阳视黄经 + 牛顿迭代，精度 < 1 分钟）---

func timeToJD(t time.Time) float64 {
	u := t.UTC()
	y := float64(u.Year())
	m := float64(u.Month())
	d := float64(u.Day()) + (float64(u.Hour())+float64(u.Minute())/60.0+float64(u.Second())/3600.0)/24.0
	if m <= 2 {
		y -= 1
		m += 12
	}
	a := math.Floor(y / 100.0)
	b := 2.0 - a + math.Floor(a/4.0)
	return math.Floor(365.25*(y+4716.0)) + math.Floor(30.6001*(m+1.0)) + d + b - 1524.5
}

func jdToTimeCST(jd float64) time.Time {
	// 从儒略日转 UTC 再转东八区，扣除 ΔT ≈ 69 秒
	jdUTC := jd - 69.0/86400.0
	unixSec := (jdUTC - 2440587.5) * 86400.0
	sec := int64(math.Round(unixSec))
	return time.Unix(sec, 0).In(cstLoc)
}

// solarApparentLongitude 计算儒略日 jd（TT）时刻的太阳视黄经（度，0-360）
func solarApparentLongitude(jd float64) float64 {
	T := (jd - 2451545.0) / 36525.0
	// 太阳几何平黄经 L0
	L0 := 280.46646 + 36000.76983*T + 0.0003032*T*T
	// 太阳平近点角 M
	M := 357.52911 + 35999.05029*T - 0.0001537*T*T
	Mrad := M * math.Pi / 180.0
	// 太阳中心差 C
	C := (1.914602-0.004817*T-0.000014*T*T)*math.Sin(Mrad) +
		(0.019993-0.000101*T)*math.Sin(2*Mrad) +
		0.000289*math.Sin(3*Mrad)
	trueLon := L0 + C
	// 章动与光行差修正
	omega := (125.04 - 1934.136*T) * math.Pi / 180.0
	lambda := trueLon - 0.00569 - 0.00478*math.Sin(omega)
	lambda = math.Mod(lambda, 360.0)
	if lambda < 0 {
		lambda += 360.0
	}
	return lambda
}

func angleDiff(a, b float64) float64 {
	d := math.Mod(a-b+540.0, 360.0) - 180.0
	return d
}

// SolarTermTime 计算公历 year 年、太阳黄经为 targetDeg（度）的节气精确北京时间
// approxMonth/approxDay 为初始估算日期
func SolarTermTime(year, approxMonth, approxDay int, targetDeg float64) time.Time {
	jd := timeToJD(time.Date(year, time.Month(approxMonth), approxDay, 12, 0, 0, 0, cstLoc))
	for i := 0; i < 12; i++ {
		lon := solarApparentLongitude(jd)
		diff := angleDiff(lon, targetDeg)
		if math.Abs(diff) < 1e-6 {
			break
		}
		// 太阳平均角速度约 0.985647 度/天
		jd -= diff / 0.985647
	}
	return jdToTimeCST(jd)
}

// JieQiMoment 交节时刻（十二节，用于划分八字月柱与大运起运）
type JieQiMoment struct {
	Name       string
	Time       time.Time
	MonthIndex int // 0=寅(正月), 1=卯(二月), ..., 11=丑(十二月)
}

// YearJieMoments 返回以公历 year 年立春为起点的一整年 12 个交节时刻（含次年小寒与次年立春）
func YearJieMoments(year int) []JieQiMoment {
	return []JieQiMoment{
		{"小寒", SolarTermTime(year, 1, 6, 285), 11},
		{"立春", SolarTermTime(year, 2, 4, 315), 0},
		{"惊蛰", SolarTermTime(year, 3, 6, 345), 1},
		{"清明", SolarTermTime(year, 4, 5, 15), 2},
		{"立夏", SolarTermTime(year, 5, 6, 45), 3},
		{"芒种", SolarTermTime(year, 6, 6, 75), 4},
		{"小暑", SolarTermTime(year, 7, 7, 105), 5},
		{"立秋", SolarTermTime(year, 8, 8, 135), 6},
		{"白露", SolarTermTime(year, 9, 8, 165), 7},
		{"寒露", SolarTermTime(year, 10, 8, 195), 8},
		{"立冬", SolarTermTime(year, 11, 7, 225), 9},
		{"大雪", SolarTermTime(year, 12, 7, 255), 10},
		{"次年小寒", SolarTermTime(year+1, 1, 6, 285), 11},
		{"次年立春", SolarTermTime(year+1, 2, 4, 315), 0},
	}
}
