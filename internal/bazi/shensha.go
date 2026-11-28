package bazi

import "strings"

// CalcShenSha 根据四柱（或三柱）干支推算常用神煞
func CalcShenSha(pillars []Pillar) []ShenShaItem {
	if len(pillars) < 3 {
		return nil
	}
	yearZhi := pillars[0].Zhi
	dayGan := pillars[2].Gan
	dayZhi := pillars[2].Zhi

	type hit struct {
		name string
		desc string
	}

	var result []ShenShaItem
	seen := make(map[string]bool)
	add := func(name, pillarLabel, desc string) {
		key := name + ":" + pillarLabel
		if seen[key] {
			return
		}
		seen[key] = true
		result = append(result, ShenShaItem{
			Name:   name,
			Pillar: pillarLabel,
			Desc:   desc,
		})
	}

	// 1. 天乙贵人（以日干查四支）
	tianYiMap := map[string]string{
		"甲": "丑未", "戊": "丑未", "庚": "丑未",
		"乙": "子申", "己": "子申",
		"丙": "亥酉", "丁": "亥酉",
		"壬": "卯巳", "癸": "卯巳",
		"辛": "午寅",
	}
	// 2. 文昌贵人（以日干查四支）
	wenChangMap := map[string]string{
		"甲": "巳", "乙": "午", "丙": "申", "戊": "申",
		"丁": "酉", "己": "酉", "庚": "亥", "辛": "子",
		"壬": "寅", "癸": "卯",
	}
	// 3. 羊刃（阳干禄前一位，以日干查四支）
	yangRenMap := map[string]string{
		"甲": "卯", "丙": "午", "戊": "午", "庚": "酉", "壬": "子",
	}
	// 4. 桃花/咸池（以年支、日支查四支）
	taoHua := func(zhi string) string {
		switch zhi {
		case "寅", "午", "戌":
			return "卯"
		case "申", "子", "辰":
			return "酉"
		case "亥", "卯", "未":
			return "子"
		case "巳", "酉", "丑":
			return "午"
		}
		return ""
	}
	// 5. 驿马（以年支、日支查四支）
	yiMa := func(zhi string) string {
		switch zhi {
		case "寅", "午", "戌":
			return "申"
		case "申", "子", "辰":
			return "寅"
		case "亥", "卯", "未":
			return "巳"
		case "巳", "酉", "丑":
			return "亥"
		}
		return ""
	}
	// 6. 华盖（以年支、日支查四支）
	huaGai := func(zhi string) string {
		switch zhi {
		case "寅", "午", "戌":
			return "戌"
		case "申", "子", "辰":
			return "辰"
		case "亥", "卯", "未":
			return "未"
		case "巳", "酉", "丑":
			return "丑"
		}
		return ""
	}
	// 7. 将星（以年支、日支查四支）
	jiangXing := func(zhi string) string {
		switch zhi {
		case "寅", "午", "戌":
			return "午"
		case "申", "子", "辰":
			return "子"
		case "亥", "卯", "未":
			return "卯"
		case "巳", "酉", "丑":
			return "酉"
		}
		return ""
	}
	// 8. 红鸾 / 天喜（以年支查四支）
	hongLuanMap := map[string]string{
		"子": "卯", "丑": "寅", "寅": "丑", "卯": "子",
		"辰": "亥", "巳": "戌", "午": "酉", "未": "申",
		"申": "未", "酉": "午", "戌": "巳", "亥": "辰",
	}
	tianXiMap := map[string]string{
		"子": "酉", "丑": "申", "寅": "未", "卯": "午",
		"辰": "巳", "巳": "辰", "午": "卯", "未": "寅",
		"申": "丑", "酉": "子", "戌": "亥", "亥": "戌",
	}

	thYear, thDay := taoHua(yearZhi), taoHua(dayZhi)
	ymYear, ymDay := yiMa(yearZhi), yiMa(dayZhi)
	hgYear, hgDay := huaGai(yearZhi), huaGai(dayZhi)
	jxYear, jxDay := jiangXing(yearZhi), jiangXing(dayZhi)

	for _, p := range pillars {
		z := p.Zhi
		if strings.Contains(tianYiMap[dayGan], z) {
			add("天乙贵人", p.Label, "遇事易得贵人提携与长辈伯乐相助，逢凶化吉")
		}
		if strings.Contains(wenChangMap[dayGan], z) {
			add("文昌贵人", p.Label, "聪慧有灵气，利于学业考证、创作表达与思维变现")
		}
		if yangRenMap[dayGan] == z {
			add("羊刃", p.Label, "魄力与执行力极强，敢拼敢闯，宜以运动或事业攻坚化锋芒")
		}
		if z == thYear || z == thDay {
			add("桃花(咸池)", p.Label, "自带审美气质与人缘吸引力，社交与感情磁场活跃")
		}
		if z == hongLuanMap[yearZhi] {
			add("红鸾", p.Label, "主浪漫情缘、魅力加成与人生喜讯")
		}
		if z == tianXiMap[yearZhi] {
			add("天喜", p.Label, "主喜悦人缘、乐观顺遂与良缘契机")
		}
		if z == ymYear || z == ymDay {
			add("驿马", p.Label, "适合动中生财，利于远行、跨城发展、互联网或跨界突破")
		}
		if z == hgYear || z == hgDay {
			add("华盖", p.Label, "精神世界丰盈，具艺术审美与独立思考天赋，喜独处充电")
		}
		if z == jxYear || z == jxDay {
			add("将星", p.Label, "沉稳有定力，具备统筹协调与团队领导潜质")
		}
	}

	return result
}
