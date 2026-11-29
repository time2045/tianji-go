package bazi

import (
	"math/rand"
	"strings"
	"time"
)

// AnswerBookItem 答案之书单条神谕
type AnswerBookItem struct {
	No       int    `json:"no"`
	Answer   string `json:"answer"`
	SubText  string `json:"sub_text"`
	Tone     string `json:"tone"`     // 宜进 / 宜静 / 转机 / 洞察 / 放下
	Question string `json:"question"` // 用户所问
	DrawnAt  string `json:"drawn_at"`
}

var answerBookPool = []AnswerBookItem{
	{No: 1, Answer: "大胆去做，结果会比你想象的更好。", SubText: "风已起，不必再等万全之策。", Tone: "宜进"},
	{No: 2, Answer: "先停下来，三天后再看这件事。", SubText: "情绪退潮后，真相才会浮出水面。", Tone: "宜静"},
	{No: 3, Answer: "你心里其实早就有答案了。", SubText: "只是还在等一个替你点头的人。", Tone: "洞察"},
	{No: 4, Answer: "别回头，前面有更亮的光。", SubText: "旧人旧事只适合留在章节末尾。", Tone: "放下"},
	{No: 5, Answer: "主动迈出那一步，对方也在等你。", SubText: "沉默只会消耗彼此的勇气。", Tone: "宜进"},
	{No: 6, Answer: "这件事值得你再坚持一下。", SubText: "距离拐点只差临门一脚。", Tone: "转机"},
	{No: 7, Answer: "换个角度看，困局其实是护身符。", SubText: "没得到的，往往是在保护你。", Tone: "洞察"},
	{No: 8, Answer: "现在不是最好的时机，但很快就是。", SubText: "先把手里的筹码握稳。", Tone: "宜静"},
	{No: 9, Answer: "听从你第一秒的直觉。", SubText: "反复权衡出来的，常常是妥协。", Tone: "洞察"},
	{No: 10, Answer: "把期待放低一点，惊喜会自动找上门。", SubText: "松弛感是最好的磁铁。", Tone: "宜静"},
	{No: 11, Answer: "这件事会有一个温柔的结局。", SubText: "你付出的真诚正在悄悄回流。", Tone: "转机"},
	{No: 12, Answer: "果断说「不」，把能量留给自己。", SubText: "消耗你的人和事，不配占用你的明天。", Tone: "放下"},
	{No: 13, Answer: "去见你想见的人，去发那条消息。", SubText: "遗憾比被拒绝更难消化。", Tone: "宜进"},
	{No: 14, Answer: "慢就是快，别被别人的节奏带偏。", SubText: "你的花期和别人本就不同。", Tone: "宜静"},
	{No: 15, Answer: "贵人就在你身边，多开口求助。", SubText: "不必一个人扛下所有风雪。", Tone: "转机"},
	{No: 16, Answer: "先解决眼前最小的一步。", SubText: "行动一分钟，胜过内耗一整夜。", Tone: "宜进"},
	{No: 17, Answer: "允许自己今天什么都不做。", SubText: "休息也是前行的一部分。", Tone: "宜静"},
	{No: 18, Answer: "真相会在不经意间送到你面前。", SubText: "不必刻意试探，时间最诚实。", Tone: "洞察"},
	{No: 19, Answer: "别为了合群，委屈了自己。", SubText: "真正同频的人，欣赏你的棱角。", Tone: "洞察"},
	{No: 20, Answer: "放手一搏，哪怕输了也算赢了体验。", SubText: "年轻最大的底气，就是输得起。", Tone: "宜进"},
	{No: 21, Answer: "别急着做决定，今晚先睡个好觉。", SubText: "疲惫时做出的选择，天亮后多半会后悔。", Tone: "宜静"},
	{No: 22, Answer: "你要的好消息，正在路上。", SubText: "保持好心情，迎接即将到来的转折。", Tone: "转机"},
	{No: 23, Answer: "少说多看，静观其变对你最有利。", SubText: "底牌留到最后亮出来。", Tone: "宜静"},
	{No: 24, Answer: "彻底翻篇吧，这一页已经读完了。", SubText: "腾出双手，才能接住新的礼物。", Tone: "放下"},
	{No: 25, Answer: "相信自己，你比想象中更有分量。", SubText: "别把自己放在低位去仰望任何人。", Tone: "洞察"},
	{No: 26, Answer: "这件事需要一点幽默感，别太较真。", SubText: "笑着化解，比硬碰硬更有效。", Tone: "转机"},
	{No: 27, Answer: "现在就行动，拖延只会放大恐惧。", SubText: "推开门的那一刻，你会发现没那么难。", Tone: "宜进"},
	{No: 28, Answer: "留三分余地，给对方也给自己。", SubText: "话不说满，事不做绝，后路更宽。", Tone: "宜静"},
	{No: 29, Answer: "你正在走出低谷，最难的已经过去了。", SubText: "抬头看看，天边已经泛白。", Tone: "转机"},
	{No: 30, Answer: "问问自己：五年后你还会介意这件事吗？", SubText: "如果不会，现在就别让它偷走你的快乐。", Tone: "放下"},
	{No: 31, Answer: "是的，这就是给你的信号。", SubText: "宇宙已经把门推开了一条缝。", Tone: "宜进"},
	{No: 32, Answer: "再等一等，更好的选项还没出场。", SubText: "别因为赶时间而将就。", Tone: "宜静"},
	{No: 33, Answer: "真诚永远是必杀技，直接表达需求。", SubText: "绕弯子只会让彼此猜来猜去。", Tone: "宜进"},
	{No: 34, Answer: "把注意力从别人身上收回到自己身上。", SubText: "你发光的时候，一切都会顺理成章。", Tone: "洞察"},
	{No: 35, Answer: "顺其自然，不必强求一个标准答案。", SubText: "有些事，走着走着就清晰了。", Tone: "宜静"},
	{No: 36, Answer: "买下它 / 答应它，你值得这份偏爱。", SubText: "偶尔取悦自己，好运会加倍。", Tone: "宜进"},
	{No: 37, Answer: "暂时保持距离，会让你看得更清楚。", SubText: "靠得太近，反而容易迷失判断。", Tone: "宜静"},
	{No: 38, Answer: "一次意想不到的相遇将改变现状。", SubText: "多出门走走，别总待在熟悉的小圈子。", Tone: "转机"},
	{No: 39, Answer: "别再为还没发生的事提前焦虑。", SubText: "你担心的 90% 都不会真正发生。", Tone: "放下"},
	{No: 40, Answer: "这一次，选那个让你心跳加速的选项。", SubText: "理智帮你避险，热爱带你破局。", Tone: "宜进"},
	{No: 41, Answer: "先止损，及时转身就是最大的智慧。", SubText: "沉没成本不该绑架你的未来。", Tone: "放下"},
	{No: 42, Answer: "把这件事写下来，你会瞬间想通。", SubText: "混乱只存在于脑海，落笔即见条理。", Tone: "洞察"},
	{No: 43, Answer: "一切都在暗中替你铺路。", SubText: "看似绕的远路，其实每一步都算数。", Tone: "转机"},
	{No: 44, Answer: "别急着解释，懂你的人不需要解释。", SubText: "用结果说话，比辩解更有力量。", Tone: "宜静"},
	{No: 45, Answer: "去尝试那个你一直想做却不敢做的事。", SubText: "人生是旷野，不是轨道。", Tone: "宜进"},
	{No: 46, Answer: "守住边界，温柔但要有锋芒。", SubText: "你的善良应该留给珍惜它的人。", Tone: "洞察"},
	{No: 47, Answer: "今天宜松手，明天自会轻装上阵。", SubText: "握得太紧，反而留不住沙。", Tone: "放下"},
	{No: 48, Answer: "好运正在蓄力，耐心等待花开。", SubText: "根扎得越深，开得越稳。", Tone: "转机"},
}

// DrawAnswerBook 从答案之书抽取一条神谕
func DrawAnswerBook(question string) *AnswerBookItem {
	q := strings.TrimSpace(question)
	if q == "" {
		q = "此刻最需要听见的一句神谕"
	}
	item := answerBookPool[rand.Intn(len(answerBookPool))]
	item.Question = q
	item.DrawnAt = time.Now().In(cstLoc).Format("2006-01-02 15:04")
	return &item
}

// BlindBoxResult 今日好运盲盒结果
type BlindBoxResult struct {
	Date       string `json:"date"`
	Keyword    string `json:"keyword"`
	Title      string `json:"title"`
	LuckyScore int    `json:"lucky_score"`
	LuckyColor string `json:"lucky_color"`
	LuckyFood  string `json:"lucky_food"`
	LuckyMusic string `json:"lucky_music"`
	Suitable   string `json:"suitable"`
	Avoid      string `json:"avoid"`
	Quote      string `json:"quote"`
}

var blindBoxKeywords = []struct {
	Key   string
	Title string
	Quote string
}{
	{"顺风", "万事借东风", "今天不必硬扛，顺着感觉走反而事半功倍。"},
	{"松弛", "心静好运来", "放慢半拍，原本卡住的小事会悄悄解开。"},
	{"高光", "自带聚光灯", "勇敢表达想法，你的观点今天格外有说服力。"},
	{"偏财", "小确幸落袋", "留意身边的小机会，容易收到意外惊喜或红包。"},
	{"贵人", "逢凶化吉日", "遇到拿不准的事多问一句，会得到精准点拨。"},
	{"桃花", "魅力值拉满", "眉眼舒展，今天适合赴约、社交或发一条美美的动态。"},
	{"破局", "推开新大门", "非常适合重启搁置的计划，第一步迈出去就赢了一半。"},
	{"疗愈", "能量回血中", "今天把重心留给自己，吃顿好的、早点休息就是开运。"},
	{"灵感", "脑洞大开日", "突然闪过的念头赶紧记下来，它可能是未来的金点子。"},
	{"圆满", "心想事成签", "近期惦记的小心愿正在向你靠拢，保持好心情接住它。"},
}

var blindBoxColors = []string{"鎏金暖杏", "松烟墨绿", "月白米色", "绯红朱砂", "雾霾星蓝", "琥珀焦糖", "丁香浅紫", "曜石纯黑"}
var blindBoxFoods = []string{"热拿铁配可颂", "一碗热腾腾的汤面", "鲜甜草莓或柑橘", "暖胃小火锅", "清爽抹茶甜点", "烤红薯或板栗", "元气轻食沙拉", "桂花乌龙奶茶（少糖）"}
var blindBoxMusics = []string{"慵懒 Lo-Fi 轻爵士", "温柔民谣与吉他", "节奏轻快的 CityPop", "国风古筝纯音乐", "治愈系钢琴曲", "燃系欧美流行"}
var blindBoxSuit = []string{"整理桌面与手机相册", "给在意的人发句问候", "出门散步晒 15 分钟太阳", "买一束花或小零食犒劳自己", "把拖延已久的小事做完", "穿一件让自己心情好的衣服"}
var blindBoxAvoid = []string{"深夜反复内耗刷手机", "和不在同频道的人争辩", "空腹做重要决定", "过度透支精力熬夜", "因为不好意思而勉强答应", "拿别人的进度条焦虑自己"}

// OpenDailyBlindBox 拆开今日好运盲盒（纯本地秒出，零大模型消耗）
func OpenDailyBlindBox() *BlindBoxResult {
	now := time.Now().In(cstLoc)
	k := blindBoxKeywords[rand.Intn(len(blindBoxKeywords))]
	return &BlindBoxResult{
		Date:       now.Format("2006年01月02日"),
		Keyword:    k.Key,
		Title:      k.Title,
		LuckyScore: 82 + rand.Intn(17), // 82 ~ 98
		LuckyColor: blindBoxColors[rand.Intn(len(blindBoxColors))],
		LuckyFood:  blindBoxFoods[rand.Intn(len(blindBoxFoods))],
		LuckyMusic: blindBoxMusics[rand.Intn(len(blindBoxMusics))],
		Suitable:   blindBoxSuit[rand.Intn(len(blindBoxSuit))],
		Avoid:      blindBoxAvoid[rand.Intn(len(blindBoxAvoid))],
		Quote:      k.Quote,
	}
}
