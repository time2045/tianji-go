package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"fortune-master/internal/bazi"
	"fortune-master/internal/llm"
	"fortune-master/internal/prompt"
)
func (s *Server) handleBaziChart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.ChartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "请填写姓名（姓名与生辰同参，推演更精准）")
		return
	}
	chart, err := bazi.Calculate(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"chart":   chart,
		"context": prompt.FormatChartContext(chart),
	})
}

func (s *Server) handleBaziInterpret(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.ChartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "请填写姓名（姓名与生辰同参，推演更精准）")
		return
	}
	chart, err := bazi.Calculate(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	focus := req.Focus
	if focus == "" {
		focus = "综合"
	}
	summary := fmt.Sprintf("关注:%s", focus)
	resSummary := fmt.Sprintf("%s %s %s %s｜%s｜喜用:%s",
		chart.Pillars[0].GanZhi, chart.Pillars[1].GanZhi, chart.Pillars[2].GanZhi, chart.Pillars[3].GanZhi,
		chart.Strength, strings.Join(chart.Favorable, "、"))
	recID := s.logUserInput(r, "bazi", "八字精批", profileFromChart(chart), summary, req, resSummary)

	s.streamSSE(w, r, recID, "chart", map[string]any{
		"chart":   chart,
		"daily":   bazi.CalcDailyFortune(chart, time.Now()),
		"context": prompt.FormatChartContext(chart),
	}, prompt.BuildPersonalMessages(chart, req.Focus))
}

func (s *Server) handleBaziDaily(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.ChartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	chart, err := bazi.Calculate(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	daily := bazi.CalcDailyFortune(chart, time.Now())
	writeJSON(w, http.StatusOK, map[string]any{
		"chart": chart,
		"daily": daily,
	})
}

type namingReq struct {
	Chart      bazi.ChartRequest `json:"chart"`
	Mode       string            `json:"mode"`
	Surname    string            `json:"surname"`
	Style      string            `json:"style"`
	CharCount  string            `json:"char_count"`
	AvoidChars string            `json:"avoid_chars"`
}

func (s *Server) handleBaziNaming(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req namingReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	chart, err := bazi.Calculate(req.Chart)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	summary := fmt.Sprintf("模式:%s · 姓氏:%s · 风格:%s", req.Mode, req.Surname, req.Style)
	if strings.TrimSpace(req.AvoidChars) != "" {
		summary += " · 禁用:" + strings.TrimSpace(req.AvoidChars)
	}
	recID := s.logUserInput(r, "naming", "五行赐名", profileFromChart(chart), summary, req, "喜用:"+strings.Join(chart.Favorable, "、"))
	msgs := prompt.BuildNamingMessages(chart, req.Mode, req.Surname, req.Style, req.CharCount, req.AvoidChars)
	s.streamSSE(w, r, recID, "chart", map[string]any{
		"chart": chart,
	}, msgs)
}

func (s *Server) handleHepanAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.HepanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	nameA := strings.TrimSpace(req.PersonA.Name)
	nameB := strings.TrimSpace(req.PersonB.Name)
	if nameA == "" || nameB == "" {
		writeError(w, http.StatusBadRequest, "请填写双方的姓名后再开启缘分合盘")
		return
	}
	if nameA == nameB && req.PersonA.Gender == req.PersonB.Gender &&
		req.PersonA.CalendarType == req.PersonB.CalendarType &&
		req.PersonA.Year == req.PersonB.Year && req.PersonA.Month == req.PersonB.Month &&
		req.PersonA.Day == req.PersonB.Day && req.PersonA.Hour == req.PersonB.Hour &&
		req.PersonA.UnknownHour == req.PersonB.UnknownHour {
		writeError(w, http.StatusBadRequest, "双方姓名与生辰完全一致，请核对第二位信息")
		return
	}
	hp, err := bazi.AnalyzeHepan(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	profA := profileFromChart(hp.PersonA)
	profB := profileFromChart(hp.PersonB)
	hepanProfile := userProfileMeta{
		UserName:   hp.PersonA.Name + " × " + hp.PersonB.Name,
		UserGender: hp.PersonA.Gender + " × " + hp.PersonB.Gender,
		UserAge:    profA.UserAge + " × " + profB.UserAge,
		BirthSolar: hp.PersonA.SolarDate + " | " + hp.PersonB.SolarDate,
		BirthLunar: hp.PersonA.LunarDate + " | " + hp.PersonB.LunarDate,
		Zodiac:     hp.PersonA.Zodiac + " × " + hp.PersonB.Zodiac,
	}
	summary := fmt.Sprintf("关系:%s", hp.Relation)
	resSummary := fmt.Sprintf("契合度 %d/100｜%s", hp.Score, hp.MatchType)
	recID := s.logUserInput(r, "hepan", "缘分合盘", hepanProfile, summary, req, resSummary)

	s.streamSSE(w, r, recID, "hepan", map[string]any{
		"hepan":   hp,
		"context": prompt.FormatHepanContext(hp),
	}, prompt.BuildHepanMessages(hp))
}

func (s *Server) handleConstellationAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.ConstellationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if req.Mode == "match" {
		if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.NameB) == "" {
			writeError(w, http.StatusBadRequest, "请填写双方的姓名后再测算星座配对")
			return
		}
	}
	res, err := bazi.AnalyzeConstellation(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var profile userProfileMeta
	var summary, resSummary string
	if res.Mode == "match" && res.SignB != nil {
		ageA := calcAgeStr(res.BirthSolar)
		ageB := calcAgeStr(res.BirthSolarB)
		agePair := ""
		if ageA != "" || ageB != "" {
			agePair = strings.TrimSpace(ageA + " × " + ageB)
		}
		birthSolarPair := strings.Trim(res.BirthSolar+" | "+res.BirthSolarB, " |")
		if birthSolarPair == "" {
			birthSolarPair = res.Sign.Name + " × " + res.SignB.Name
		}
		birthLunarPair := strings.Trim(res.BirthLunar+" | "+res.BirthLunarB, " |")
		zodiacPair := strings.Trim(res.Zodiac+" × "+res.ZodiacB, " ×")
		profile = userProfileMeta{
			UserName:   res.Name + " × " + res.NameB,
			UserGender: res.Gender + " × " + res.GenderB,
			UserAge:    agePair,
			BirthSolar: birthSolarPair,
			BirthLunar: birthLunarPair,
			Zodiac:     zodiacPair,
		}
		summary = fmt.Sprintf("星座配对 · %s · %s(%s) × %s(%s)", res.Relation, res.Name, res.Sign.Name, res.NameB, res.SignB.Name)
		resSummary = fmt.Sprintf("契合度 %d/100｜%s", res.MatchScore, res.MatchType)
	} else {
		if res.BaziChart != nil {
			profile = profileFromChart(res.BaziChart)
		} else {
			solarText := res.BirthSolar
			if solarText == "" {
				solarText = res.Sign.Name + " (" + res.Sign.DateRange + ")"
			}
			profile = userProfileMeta{
				UserName:   res.Name,
				UserGender: res.Gender,
				UserAge:    calcAgeStr(res.BirthSolar),
				BirthSolar: solarText,
				BirthLunar: res.BirthLunar,
				Zodiac:     res.Zodiac,
			}
		}
		summary = fmt.Sprintf("%s%s · 关注:%s", res.Sign.Name, res.Sign.Symbol, res.Focus)
		resSummary = fmt.Sprintf("%s · %s · 今日能量 %d/100", res.Sign.Element, res.Sign.Modality, res.TodayScore)
	}

	recID := s.logUserInput(r, "constellation", "十二星座", profile, summary, req, resSummary)
	s.streamSSE(w, r, recID, "constellation", map[string]any{
		"constellation": res,
		"context":       prompt.FormatConstellationContext(res),
	}, prompt.BuildConstellationMessages(res))
}

func (s *Server) handleDivinationCast(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.DivinationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if len([]rune(strings.TrimSpace(req.Question))) < 2 {
		writeError(w, http.StatusBadRequest, "请先输入心中所问之事（至少 2 个字）")
		return
	}
	if req.Mode == "number" && (req.Num1 <= 0 || req.Num2 <= 0) {
		writeError(w, http.StatusBadRequest, "报数起卦请至少输入前两个正整数")
		return
	}
	res := bazi.CastMeihua(req)
	ctxText := fmt.Sprintf("【周易梅花易数】所问：%s｜本卦：%s｜互卦：%s｜变卦：%s｜%s｜%s",
		res.Question, res.MainHex.Name, res.MutualHex.Name, res.ChangedHex.Name, res.MovingLineStr, res.TiYongRel)
	summary := fmt.Sprintf("[%s] %s", res.Category, res.Question)
	resSummary := fmt.Sprintf("%s之%s｜%s｜%s", res.MainHex.Name, res.ChangedHex.Name, res.MovingLineStr, res.Tendency)
	recID := s.logUserInput(r, "divination", "周易起卦", userProfileMeta{}, summary, req, resSummary)

	s.streamSSE(w, r, recID, "divination", map[string]any{
		"divination": res,
		"context":    ctxText,
	}, prompt.BuildDivinationMessages(res))
}

func (s *Server) handleLotDraw(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.LotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	lot := bazi.DrawFortuneLot()
	ctxText := fmt.Sprintf("【观星灵签】%s（%s）｜典故：%s｜签诗：%s｜所问：%s",
		lot.Title, lot.Level, lot.Allusion, strings.ReplaceAll(lot.Poem, "\n", " "), req.Question)
	qText := strings.TrimSpace(req.Question)
	if qText == "" {
		qText = "综合祈福"
	}
	summary := fmt.Sprintf("[%s] %s", req.Category, qText)
	resSummary := fmt.Sprintf("%s（%s）", lot.Title, lot.Level)
	recID := s.logUserInput(r, "lot", "观星灵签", userProfileMeta{}, summary, req, resSummary)

	s.streamSSE(w, r, recID, "lot", map[string]any{
		"lot":      lot,
		"question": req.Question,
		"category": req.Category,
		"context":  ctxText,
	}, prompt.BuildLotMessages(lot, req.Question, req.Category))
}

func (s *Server) handleTarotDraw(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.TarotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if len([]rune(strings.TrimSpace(req.Question))) < 2 {
		writeError(w, http.StatusBadRequest, "请先输入你想占卜的具体问题（至少 2 个字）")
		return
	}
	tarot := bazi.DrawTarotSpread(req)
	ctxText := prompt.FormatTarotContext(tarot)

	cardNames := make([]string, 0, len(tarot.Cards))
	for _, c := range tarot.Cards {
		cardNames = append(cardNames, fmt.Sprintf("%s(%s)", c.Name, c.OrientText))
	}
	summary := fmt.Sprintf("[%s] %s", tarot.Category, tarot.Question)
	resSummary := strings.Join(cardNames, " / ")
	profile := userProfileMeta{UserName: strings.TrimSpace(req.Name)}
	recID := s.logUserInput(r, "tarot", "韦特塔罗", profile, summary, req, resSummary)

	s.streamSSE(w, r, recID, "tarot", map[string]any{
		"tarot":   tarot,
		"context": ctxText,
	}, prompt.BuildTarotMessages(tarot))
}


type chatReq struct {
	Context  string          `json:"context"`
	History  []llm.Message   `json:"history"`
	Question string          `json:"question"`
	Profile  userProfileMeta `json:"profile"`
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req chatReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if strings.TrimSpace(req.Question) == "" {
		writeError(w, http.StatusBadRequest, "请输入你想追问的问题")
		return
	}
	if strings.TrimSpace(req.Context) == "" {
		writeError(w, http.StatusBadRequest, "请先完成测算后再向大师追问")
		return
	}

	if req.Profile.UserAge == "" && req.Profile.BirthSolar != "" {
		req.Profile.UserAge = calcAgeStr(req.Profile.BirthSolar)
	}
	recID := s.logUserInput(r, "chat", "大师追问", req.Profile, strings.TrimSpace(req.Question), map[string]any{
		"question": req.Question,
		"profile":  req.Profile,
		"context":  req.Context,
	}, "追问对话")
	msgs := prompt.BuildFollowupMessages(req.Context, req.History, req.Question)
	s.streamSSE(w, r, recID, "", nil, msgs)
}

