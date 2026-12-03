package bazi

import (
	"math/rand"
	"strings"
	"time"
)

// TarotCard 单张塔罗牌信息
type TarotCard struct {
	ID         int    `json:"id"`
	Roman      string `json:"roman"`      // 0, I, II ... XXI
	Name       string `json:"name"`       // 中文牌名
	EnName     string `json:"en_name"`    // 英文牌名
	Symbol     string `json:"symbol"`     // 视觉意象符号
	Element    string `json:"element"`    // 风/火/水/土
	Reversed   bool   `json:"reversed"`   // 是否逆位
	OrientText string `json:"orient_text"` // 正位 / 逆位
	Position   string `json:"position"`   // 过去 · 根源 / 现在 · 核心 / 未来 · 趋势
	Keyword    string `json:"keyword"`    // 对应正/逆位关键词
	UpKey      string `json:"-"`
	RevKey     string `json:"-"`
}

var majorArcana = []TarotCard{
	{ID: 0, Roman: "0", Name: "愚者", EnName: "The Fool", Symbol: "✦", Element: "风", UpKey: "全新启程 · 赤诚无畏 · 勇敢破界", RevKey: "犹豫观望 · 准备不足 · 忌冲动冒险"},
	{ID: 1, Roman: "I", Name: "魔术师", EnName: "The Magician", Symbol: "✧", Element: "风", UpKey: "资源齐备 · 创造显化 · 执行力拉满", RevKey: "自我怀疑 · 精力分散 · 宜聚焦落地"},
	{ID: 2, Roman: "II", Name: "女祭司", EnName: "The High Priestess", Symbol: "☾", Element: "水", UpKey: "直觉敏锐 · 静观其变 · 内在智慧", RevKey: "忽略直觉 · 思虑过重 · 真相待浮现"},
	{ID: 3, Roman: "III", Name: "皇后", EnName: "The Empress", Symbol: "♛", Element: "土", UpKey: "丰盛滋养 · 魅力绽放 · 爱财双收", RevKey: "过度付出 · 自我消耗 · 先学会爱己"},
	{ID: 4, Roman: "IV", Name: "皇帝", EnName: "The Emperor", Symbol: "♚", Element: "火", UpKey: "秩序掌控 · 稳重担当 · 现实落地", RevKey: "过于紧绷 · 偏执硬扛 · 宜柔中带刚"},
	{ID: 5, Roman: "V", Name: "教皇", EnName: "The Hierophant", Symbol: "☩", Element: "土", UpKey: "贵人指引 · 正道契约 · 长期稳定", RevKey: "打破陈规 · 独立思考 · 不盲从外界"},
	{ID: 6, Roman: "VI", Name: "恋人", EnName: "The Lovers", Symbol: "♥", Element: "风", UpKey: "双向奔赴 · 灵魂吸引 · 关键抉择", RevKey: "沟通错位 · 内心摇摆 · 厘清真需求"},
	{ID: 7, Roman: "VII", Name: "战车", EnName: "The Chariot", Symbol: "⚔", Element: "水", UpKey: "破局冲刺 · 势不可挡 · 掌控胜利", RevKey: "方向偏离 · 急躁失衡 · 先稳再加速"},
	{ID: 8, Roman: "VIII", Name: "力量", EnName: "Strength", Symbol: "∞", Element: "火", UpKey: "以柔克刚 · 内在定力 · 温柔掌控", RevKey: "短暂气馁 · 情绪内耗 · 重拾自信心"},
	{ID: 9, Roman: "IX", Name: "隐士", EnName: "The Hermit", Symbol: "✴", Element: "土", UpKey: "独处沉淀 · 深度觉察 · 看清真相", RevKey: "过度封闭 · 逃避现实 · 宜适度敞开"},
	{ID: 10, Roman: "X", Name: "命运之轮", EnName: "Wheel of Fortune", Symbol: "☸", Element: "火", UpKey: "转机降临 · 好运顺风 · 把握窗口", RevKey: "节奏放缓 · 旧局重演 · 顺势微调"},
	{ID: 11, Roman: "XI", Name: "正义", EnName: "Justice", Symbol: "⚖", Element: "风", UpKey: "公平因果 · 清醒决断 · 契约顺遂", RevKey: "权衡失衡 · 逃避取舍 · 客观复盘"},
	{ID: 12, Roman: "XII", Name: "倒吊人", EnName: "The Hanged Man", Symbol: "☥", Element: "水", UpKey: "换位思考 · 以退为进 · 沉淀破局", RevKey: "无谓消耗 · 执念不放 · 果断松手"},
	{ID: 13, Roman: "XIII", Name: "死神", EnName: "Death", Symbol: "☽", Element: "水", UpKey: "旧篇翻页 · 彻底蜕变 · 破旧立新", RevKey: "抗拒变化 · 留恋过往 · 放下迎新生"},
	{ID: 14, Roman: "XIV", Name: "节制", EnName: "Temperance", Symbol: "△", Element: "火", UpKey: "身心平衡 · 耐心调和 · 水到渠成", RevKey: "节奏失衡 · 急于求成 · 放慢半拍"},
	{ID: 15, Roman: "XV", Name: "恶魔", EnName: "The Devil", Symbol: "❖", Element: "土", UpKey: "强烈渴望 · 物质野心 · 看清执念", RevKey: "清醒挣脱 · 戒断内耗 · 重获自由"},
	{ID: 16, Roman: "XVI", Name: "高塔", EnName: "The Tower", Symbol: "⚡", Element: "火", UpKey: "打破假象 · 骤然觉醒 · 重建地基", RevKey: "内心震荡 · 延迟释放 · 主动微调"},
	{ID: 17, Roman: "XVII", Name: "星星", EnName: "The Star", Symbol: "★", Element: "风", UpKey: "希望降临 · 温柔疗愈 · 灵感闪耀", RevKey: "短暂迷茫 · 忽略微光 · 重拾初心"},
	{ID: 18, Roman: "XVIII", Name: "月亮", EnName: "The Moon", Symbol: "◐", Element: "水", UpKey: "直觉涌动 · 迷雾待散 · 谨慎求证", RevKey: "迷雾渐开 · 真相明朗 · 走出焦虑"},
	{ID: 19, Roman: "XIX", Name: "太阳", EnName: "The Sun", Symbol: "☀", Element: "火", UpKey: "明朗高光 · 真诚圆满 · 喜悦顺遂", RevKey: "好事多磨 · 短暂阴云 · 很快放晴"},
	{ID: 20, Roman: "XX", Name: "审判", EnName: "Judgement", Symbol: "✧", Element: "火", UpKey: "灵魂觉醒 · 好消息至 · 积累兑现", RevKey: "自我苛责 · 犹豫错失 · 勇敢回应"},
	{ID: 21, Roman: "XXI", Name: "世界", EnName: "The World", Symbol: "◎", Element: "土", UpKey: "圆满收官 · 阶段跃升 · 步入新境", RevKey: "差临门一脚 · 补齐收尾 · 即将圆满"},
}

// TarotRequest 塔罗抽牌请求
type TarotRequest struct {
	Question  string `json:"question"`
	Category  string `json:"category"`  // 感情关系 / 事业前程 / 财运机遇 / 综合抉择
	Name      string `json:"name"`      // 选填称呼
	Timeframe string `json:"timeframe"` // 时间范围：近1周 / 近1个月 / 近3个月 / 半年内
	Mode      string `json:"mode"`      // "spread" 三张牌阵 | "daily" 单张每日指引
}

// TarotResult 塔罗牌阵结果
type TarotResult struct {
	Name      string      `json:"name"`
	Question  string      `json:"question"`
	Category  string      `json:"category"`
	Timeframe string      `json:"timeframe,omitempty"`
	Mode      string      `json:"mode"`
	DrawnAt   string      `json:"drawn_at"`
	Cards     []TarotCard `json:"cards"` // 3 张或 1 张
}

// DrawTarotSpread 洗牌并抽取大阿卡纳塔罗牌（支持三张牌阵或单张每日指引，含正/逆位）
func DrawTarotSpread(req TarotRequest) *TarotResult {
	now := time.Now().In(cstLoc)
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "有缘人"
	}
	mode := strings.TrimSpace(req.Mode)
	if mode != "daily" {
		mode = "spread"
	}
	q := strings.TrimSpace(req.Question)
	if q == "" {
		if mode == "daily" {
			q = "今日核心能量与行动指引"
		} else {
			q = "近期最需要觉察的运势与方向指引"
		}
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		cat = "综合抉择"
	}
	tf := strings.TrimSpace(req.Timeframe)
	if tf == "" && mode == "daily" {
		tf = "今日"
	}

	perm := rand.Perm(len(majorArcana))
	positions := []string{"过去 · 根源", "现在 · 核心", "未来 · 趋势"}
	count := 3
	if mode == "daily" {
		positions = []string{"今日 · 核心指引"}
		count = 1
	}
	cards := make([]TarotCard, 0, count)

	for i := 0; i < count; i++ {
		c := majorArcana[perm[i]]
		c.Position = positions[i]
		// 约 35% 概率出现逆位，贴合真实抽牌体验
		c.Reversed = rand.Intn(100) < 35
		if c.Reversed {
			c.OrientText = "逆位"
			c.Keyword = c.RevKey
		} else {
			c.OrientText = "正位"
			c.Keyword = c.UpKey
		}
		cards = append(cards, c)
	}

	return &TarotResult{
		Name:      name,
		Question:  q,
		Category:  cat,
		Timeframe: tf,
		Mode:      mode,
		DrawnAt:   now.Format("2006-01-02 15:04"),
		Cards:     cards,
	}
}
