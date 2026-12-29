package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"fortune-master/internal/bazi"
	"fortune-master/internal/prompt"
)
func (s *Server) handleAnswerBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req struct {
		Question string `json:"question"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	ans := bazi.DrawAnswerBook(req.Question)
	ctxText := prompt.FormatAnswerBookContext(ans)
	s.logUserInput(r, "answer_book", "答案之书", userProfileMeta{}, ans.Question, req, fmt.Sprintf("第%d页：%s", ans.No, ans.Answer))
	writeJSON(w, http.StatusOK, map[string]any{
		"answer":  ans,
		"context": ctxText,
	})
}

func (s *Server) handleAnswerBookInterpret(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.AnswerBookItem
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Answer) == "" {
		writeError(w, http.StatusBadRequest, "请先翻开答案之书再请大师深解")
		return
	}
	ctxText := prompt.FormatAnswerBookContext(&req)
	recID := s.logUserInput(r, "answer_book_ai", "答案深解", userProfileMeta{}, req.Question, req, req.Answer)
	s.streamSSE(w, r, recID, "answer_book", map[string]any{
		"answer":  req,
		"context": ctxText,
	}, prompt.BuildAnswerBookMessages(&req))
}

func (s *Server) handleBlindBox(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	box := bazi.OpenDailyBlindBox()
	s.logUserInput(r, "blindbox", "今日盲盒", userProfileMeta{}, "拆开今日好运盲盒", map[string]any{"date": box.Date}, fmt.Sprintf("%s（%d分）", box.Keyword, box.LuckyScore))
	writeJSON(w, http.StatusOK, map[string]any{
		"blindbox": box,
	})
}

func (s *Server) handleDreamAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req prompt.DreamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if len([]rune(req.Content)) < 4 {
		writeError(w, http.StatusBadRequest, "请简单描述一下你昨晚梦到的片段（至少 4 个字）")
		return
	}
	if strings.TrimSpace(req.Mood) == "" {
		req.Mood = "奇幻难忘"
	}
	drawnAt := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04")
	ctxText := prompt.FormatDreamContext(req, drawnAt)
	summary := fmt.Sprintf("[%s] %s", req.Mood, req.Content)
	profile := userProfileMeta{UserName: strings.TrimSpace(req.Name)}
	recID := s.logUserInput(r, "dream", "周公解梦", profile, summary, req, "梦境破译")

	s.streamSSE(w, r, recID, "dream", map[string]any{
		"dream": map[string]any{
			"name":     strings.TrimSpace(req.Name),
			"mood":     req.Mood,
			"content":  req.Content,
			"drawn_at": drawnAt,
		},
		"context": ctxText,
	}, prompt.BuildDreamMessages(req, drawnAt))
}

func (s *Server) handleNumberAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.NumberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.AnalyzeNumber(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	summary := fmt.Sprintf("[%s] %s", res.CatLabel, res.Value)
	resSummary := fmt.Sprintf("%d分（%s）· 第%d数「%s」", res.Score, res.Level, res.ShuliNum, res.ShuliTitle)
	s.logUserInput(r, "number", "号码吉凶", userProfileMeta{}, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleNameScore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.NameScoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.AnalyzeNameScore(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profile := userProfileMeta{UserName: res.Name, UserGender: res.Gender}
	summary := fmt.Sprintf("姓名测分 · %s（%s）", res.Name, res.Gender)
	resSummary := fmt.Sprintf("%d分（%s）· 三才 %s", res.Score, res.Level, res.Sancai)
	s.logUserInput(r, "name_score", "姓名测分", profile, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleNameMatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.NameMatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.AnalyzeNameMatch(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profile := userProfileMeta{UserName: res.NameA + " × " + res.NameB}
	summary := fmt.Sprintf("姓名速配 · %s · %s × %s", res.Relation, res.NameA, res.NameB)
	resSummary := fmt.Sprintf("%d分 · %s", res.Score, res.MatchType)
	s.logUserInput(r, "name_match", "姓名速配", profile, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleStarXiu(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.StarXiuRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.AnalyzeStarXiu(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profile := userProfileMeta{
		UserName:   res.Name,
		UserAge:    calcAgeStr(res.SolarDate),
		BirthSolar: res.SolarDate,
	}
	summary := fmt.Sprintf("本命星宿 · %s（%s）", res.Name, res.SolarDate)
	resSummary := fmt.Sprintf("%s（%s · %s）", res.Xiu.Name, res.Xiu.Palace, res.Xiu.Element)
	s.logUserInput(r, "star_xiu", "本命星宿", profile, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleNumberCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.NumberCompareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.CompareNumbers(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	summary := fmt.Sprintf("多号选优 · %s × %d个", res.CatLabel, len(res.Items))
	resSummary := fmt.Sprintf("首选 %s（%d分 · %s）", res.Best.Value, res.Best.Score, res.Best.Level)
	s.logUserInput(r, "number", "号码选优", userProfileMeta{}, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleXiuRelation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.XiuRelationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.AnalyzeXiuRelation(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profile := userProfileMeta{
		UserName:   res.PersonA.Name + " × " + res.PersonB.Name,
		BirthSolar: res.PersonA.SolarDate + " | " + res.PersonB.SolarDate,
	}
	summary := fmt.Sprintf("星宿关系 · %s(%s) × %s(%s)", res.PersonA.Name, res.PersonA.Xiu.Name, res.PersonB.Name, res.PersonB.Xiu.Name)
	resSummary := fmt.Sprintf("%s%s · %d分", res.Distance, res.RelationType, res.Score)
	s.logUserInput(r, "star_xiu", "星宿关系", profile, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleExtraFunDeepInterpret(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req struct {
		Kind    string          `json:"kind"` // number | number_compare | name_score | name_match | star_xiu | xiu_relation
		Context string          `json:"context"`
		Summary string          `json:"summary"`
		Profile userProfileMeta `json:"profile"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Context) == "" {
		writeError(w, http.StatusBadRequest, "请先完成测算后再请大师深解")
		return
	}
	labelMap := map[string]string{
		"number":         "号码深解",
		"number_compare": "选号深解",
		"name_score":     "姓名深解",
		"name_match":     "速配深解",
		"star_xiu":       "星宿深解",
		"xiu_relation":   "宿曜深解",
	}
	label := labelMap[req.Kind]
	if label == "" {
		label = "趣味深解"
	}
	recID := s.logUserInput(r, "fun_deep", label, req.Profile, strings.TrimSpace(req.Summary), req, label)
	s.streamSSE(w, r, recID, "fun_deep", map[string]any{
		"kind":    req.Kind,
		"context": req.Context,
	}, prompt.BuildExtraFunMessages(req.Kind, req.Context))
}

