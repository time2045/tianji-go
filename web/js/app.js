(function () {
  const HISTORY_KEY = 'gx_bazi_history_v1';
  const VISITOR_KEY = 'gx_visitor_id_v1';
  const SOURCE_KEY = 'gx_visit_source_v1';

  function getVisitorId() {
    try {
      let id = localStorage.getItem(VISITOR_KEY);
      if (!id) {
        id = 'v_' + Date.now().toString(36) + '_' + Math.random().toString(36).slice(2, 8);
        localStorage.setItem(VISITOR_KEY, id);
      }
      return id;
    } catch (_) {
      return '';
    }
  }

  function getVisitSource() {
    try {
      const params = new URLSearchParams(window.location.search);
      const from = (params.get('from') || params.get('utm_source') || params.get('channel') || '').trim();
      if (from) {
        sessionStorage.setItem(SOURCE_KEY, from.slice(0, 32));
        return from.slice(0, 32);
      }
      return sessionStorage.getItem(SOURCE_KEY) || '';
    } catch (_) {
      return '';
    }
  }

  function toHeaderSafe(str) {
    return String(str || '').replace(/[^\x20-\x7E]/g, '').trim();
  }

  function getClientMetaHeaders() {
    const isMobile = window.innerWidth <= 720;
    const screenInfo = `${isMobile ? 'Mobile' : 'Desktop'} ${window.innerWidth}x${window.innerHeight}`;
    let tz = '';
    try { tz = Intl.DateTimeFormat().resolvedOptions().timeZone || ''; } catch (_) {}
    const src = getVisitSource();
    return {
      'X-Visitor-Id': toHeaderSafe(getVisitorId()),
      'X-Source': src ? encodeURIComponent(src) : '',
      'X-Screen': screenInfo,
      'X-Timezone': toHeaderSafe(tz),
    };
  }

  function trackEvent(event, detail) {
    try {
      fetch('/api/track', {
        method: 'POST',
        headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
        body: JSON.stringify({ event, detail: detail || '' }),
        keepalive: true,
      }).catch(() => {});
    } catch (_) {}
  }

  const HOURS = [
    { val: -1, label: '我不知道（时辰不详 · 三柱推演）' },
    { val: 0, label: '早子时 (00:00 - 00:59)' },
    { val: 2, label: '丑时 (01:00 - 02:59)' },
    { val: 4, label: '寅时 (03:00 - 04:59)' },
    { val: 6, label: '卯时 (05:00 - 06:59)' },
    { val: 8, label: '辰时 (07:00 - 08:59)' },
    { val: 10, label: '巳时 (09:00 - 10:59)' },
    { val: 12, label: '午时 (11:00 - 12:59)' },
    { val: 14, label: '未时 (13:00 - 14:59)' },
    { val: 16, label: '申时 (15:00 - 16:59)' },
    { val: 18, label: '酉时 (17:00 - 18:59)' },
    { val: 20, label: '戌时 (19:00 - 20:59)' },
    { val: 22, label: '亥时 (21:00 - 22:59)' },
    { val: 23, label: '晚子时 (23:00 - 23:59)' },
  ];

  const ZODIACS = [
    { code: 'aries', name: '白羊座', sym: '♈\uFE0E', elem: '火象' },
    { code: 'taurus', name: '金牛座', sym: '♉\uFE0E', elem: '土象' },
    { code: 'gemini', name: '双子座', sym: '♊\uFE0E', elem: '风象' },
    { code: 'cancer', name: '巨蟹座', sym: '♋\uFE0E', elem: '水象' },
    { code: 'leo', name: '狮子座', sym: '♌\uFE0E', elem: '火象' },
    { code: 'virgo', name: '处女座', sym: '♍\uFE0E', elem: '土象' },
    { code: 'libra', name: '天秤座', sym: '♎\uFE0E', elem: '风象' },
    { code: 'scorpio', name: '天蝎座', sym: '♏\uFE0E', elem: '水象' },
    { code: 'sagittarius', name: '射手座', sym: '♐\uFE0E', elem: '火象' },
    { code: 'capricorn', name: '摩羯座', sym: '♑\uFE0E', elem: '土象' },
    { code: 'aquarius', name: '水瓶座', sym: '♒\uFE0E', elem: '风象' },
    { code: 'pisces', name: '双鱼座', sym: '♓\uFE0E', elem: '水象' },
  ];

  const state = {
    mode: 'personal',
    lastPersonalReq: null,
    currentChart: null,
    currentDaily: null,
    currentHepan: null,
    currentConstellation: null,
    selectedSign: 'leo',
    currentTarot: null,
    currentDivination: null,
    currentLot: null,
    currentLotQuestion: '',
    currentAnswer: null,
    currentBlindBox: null,
    currentDream: null,
    currentNumber: null,
    currentNameScore: null,
    currentNameMatch: null,
    currentStarXiu: null,
    homeDailyChart: null,
    homeDailyData: null,
    tarotPicked: [],
    currentContext: '',
    aiText: '',
    reasoningText: '',
    namingText: '',
    chatHistory: [],
    qaPairs: [],
    streaming: false,
    timerId: null,
    startedAt: 0,
    shareQRImg: null,
    lastRecID: 0,
  };

  const $ = (id) => document.getElementById(id);

  function escHtml(s) {
    return String(s || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  let appToastTimer = null;
  function showAppToast(msg, isErr = true) {
    const el = $('app-toast');
    if (!el) return;
    const msgEl = $('app-toast-msg');
    const sealEl = $('app-toast-seal');
    if (msgEl) msgEl.textContent = msg;
    if (sealEl) sealEl.textContent = isErr ? '!' : '✦';
    el.classList.toggle('is-err', !!isErr);
    el.classList.add('show');
    clearTimeout(appToastTimer);
    appToastTimer = setTimeout(() => el.classList.remove('show'), 2600);
  }

  function warnInput(inputId, msg) {
    showAppToast(msg, true);
    const el = $(inputId);
    if (el) {
      el.classList.add('input-invalid');
      el.focus();
      setTimeout(() => el.classList.remove('input-invalid'), 1800);
    }
  }

  function clearCurrentResults() {
    state.currentChart = null;
    state.currentDaily = null;
    state.currentHepan = null;
    state.currentConstellation = null;
    state.currentTarot = null;
    state.currentDivination = null;
    state.currentLot = null;
    state.currentLotQuestion = '';
    state.currentDream = null;
  }

  function initDateSelectors(prefix, defYear, defMonth, defDay, defHour) {
    const ySel = $(`${prefix}-year`);
    const mSel = $(`${prefix}-month`);
    const dSel = $(`${prefix}-day`);
    const hSel = $(`${prefix}-hour`);

    if (ySel) {
      for (let y = 2026; y >= 1940; y--) {
        const opt = document.createElement('option');
        opt.value = y;
        opt.textContent = `${y}年`;
        if (y === defYear) opt.selected = true;
        ySel.appendChild(opt);
      }
    }
    if (mSel) {
      for (let m = 1; m <= 12; m++) {
        const opt = document.createElement('option');
        opt.value = m;
        opt.textContent = `${m}月`;
        if (m === defMonth) opt.selected = true;
        mSel.appendChild(opt);
      }
    }
    if (dSel) {
      for (let d = 1; d <= 31; d++) {
        const opt = document.createElement('option');
        opt.value = d;
        opt.textContent = `${d}日`;
        if (d === defDay) opt.selected = true;
        dSel.appendChild(opt);
      }
    }
    if (hSel) {
      HOURS.forEach((h) => {
        const opt = document.createElement('option');
        opt.value = h.val;
        opt.textContent = h.label;
        if (h.val === defHour) opt.selected = true;
        hSel.appendChild(opt);
      });
    }
  }

  function setGroupValue(groupName, val) {
    const group = document.querySelector(`.segmented[data-group="${groupName}"]`);
    if (!group) return;
    group.querySelectorAll('.seg-btn').forEach((b) => {
      b.classList.toggle('active', b.dataset.value === val);
    });
    if (groupName === 'p-cal') {
      $('p-leap-wrap').classList.toggle('hidden', val !== 'lunar');
    }
  }

  function getGroupValue(groupName) {
    const active = document.querySelector(`.segmented[data-group="${groupName}"] .seg-btn.active`);
    return active ? active.dataset.value : '';
  }

  function getPillValue(containerId) {
    const active = document.querySelector(`#${containerId} .pill.active`);
    return active ? active.dataset.value : '';
  }

  // --- 一句话智能填表解析 ---
  function mapHourToSelectVal(h) {
    if (h === 23) return 23;
    if (h === 0) return 0;
    const idx = Math.floor((h + 1) / 2) % 12;
    const vals = [0, 2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22];
    return vals[idx];
  }

  function parseSmartBirthText(raw) {
    const text = (raw || '').trim();
    if (!text) return { ok: false, msg: '请先粘贴或输入包含出生日期的一句话' };

    const res = {};
    // 性别
    if (/(女|坤造|姑娘|小姐|女生)/.test(text)) res.gender = 'female';
    else if (/(男|乾造|先生|男生)/.test(text)) res.gender = 'male';

    // 公农历与闰月
    if (/(农历|阴历|旧历)/.test(text)) res.cal = 'lunar';
    else if (/(公历|阳历|新历)/.test(text)) res.cal = 'solar';
    res.isLeap = /闰/.test(text);

    // 年月日
    let m = text.match(/(\d{4})\s*[年\-/.]\s*(\d{1,2})\s*[月\-/.]\s*(\d{1,2})\s*日?/);
    if (!m) {
      m = text.match(/(\d{4})\s+(\d{1,2})\s+(\d{1,2})/);
    }
    if (m) {
      const y = parseInt(m[1], 10);
      const mo = parseInt(m[2], 10);
      const d = parseInt(m[3], 10);
      if (y >= 1940 && y <= 2026) res.year = y;
      if (mo >= 1 && mo <= 12) res.month = mo;
      if (d >= 1 && d <= 31) res.day = d;
    }

    // 时辰（支持“不知道/不详”、十二地支、数字小时）
    if (/(不知道|不详|忘了|不清楚)/.test(text)) {
      res.hour = -1;
    }
    const shichenMap = {
      '早子': 0, '晚子': 23, '子时': 0, '丑时': 2, '寅时': 4, '卯时': 6,
      '辰时': 8, '巳时': 10, '午时': 12, '未时': 14, '申时': 16, '酉时': 18,
      '戌时': 20, '亥时': 22,
    };
    if (res.hour === undefined) {
      for (const [k, v] of Object.entries(shichenMap)) {
        if (text.includes(k)) {
          res.hour = v;
          break;
        }
      }
    }
    if (res.hour === undefined) {
      const hm = text.match(/(凌晨|早上|上午|中午|下午|傍晚|晚上|夜里)?\s*(\d{1,2})\s*(?:点|时|:|：)/);
      if (hm) {
        let h = parseInt(hm[2], 10);
        const period = hm[1] || '';
        if ((period === '下午' || period === '傍晚' || period === '晚上' || period === '夜里') && h >= 1 && h <= 11) {
          h += 12;
        } else if (period === '中午' && h >= 1 && h <= 4) {
          h += 12;
        } else if (period === '凌晨' && h === 12) {
          h = 0;
        }
        if (h >= 0 && h <= 23) res.hour = mapHourToSelectVal(h);
      }
    }

    // 尝试提取姓名（去除日期、数字、关键词后剩余的 2-4 位纯中文）
    const stripped = text
      .replace(/\d{4}\s*[年\-/.]\s*\d{1,2}\s*[月\-/.]\s*\d{1,2}\s*日?/g, ' ')
      .replace(/(凌晨|早上|上午|中午|下午|傍晚|晚上|夜里)?\s*\d{1,2}\s*(?:点|时|:|：)\s*\d{0,2}\s*分?/g, ' ')
      .replace(/(农历|阴历|旧历|公历|阳历|新历|闰月|闰|乾造|坤造|女生|男生|女|男|早子|晚子|[子丑寅卯辰巳午未申酉戌亥]时|出生|生辰|帮测|姓名|名字)/g, ' ');
    const nameMatch = stripped.match(/[\u4e00-\u9fa5]{2,4}/);
    if (nameMatch) res.name = nameMatch[0];

    if (!res.year && !res.gender && res.hour === undefined) {
      return { ok: false, msg: '未识别出有效生辰，请尝试如：女 1998年农历8月16 早上10点 张敏' };
    }

    if (res.name) $('p-name').value = res.name;
    if (res.gender) setGroupValue('p-gender', res.gender);
    if (res.cal) setGroupValue('p-cal', res.cal);
    if (res.cal === 'lunar') $('p-leap').checked = !!res.isLeap;
    if (res.year) $('p-year').value = String(res.year);
    if (res.month) $('p-month').value = String(res.month);
    if (res.day) $('p-day').value = String(res.day);
    if (res.hour !== undefined) $('p-hour').value = String(res.hour);
    syncCustomSelects();

    const summary = [
      res.name ? `姓名:${res.name}` : '',
      res.gender ? (res.gender === 'female' ? '女' : '男') : '',
      res.cal ? (res.cal === 'lunar' ? '农历' : '公历') : '',
      res.year ? `${res.year}-${res.month}-${res.day}` : '',
      res.hour !== undefined ? (res.hour < 0 ? '时辰不详' : `${res.hour}时档`) : '',
    ].filter(Boolean).join(' · ');

    return { ok: true, msg: `已自动填入：${summary}` };
  }

  // --- 历史命盘本地存档 ---
  function loadHistory() {
    try {
      const raw = localStorage.getItem(HISTORY_KEY);
      const arr = JSON.parse(raw || '[]');
      return Array.isArray(arr) ? arr : [];
    } catch (_) {
      return [];
    }
  }

  function saveHistoryItem(req, chart) {
    const list = loadHistory();
    const id = `${req.calendar_type}_${req.year}_${req.month}_${req.day}_${req.hour}_${req.gender}_${req.name || ''}`;
    const item = {
      id,
      req,
      label: `${chart.name} · ${chart.gender} · ${req.year}.${req.month}.${req.day}`,
      dayMaster: chart.day_master,
      ts: Date.now(),
    };
    const filtered = list.filter((x) => x.id !== id);
    filtered.unshift(item);
    try {
      localStorage.setItem(HISTORY_KEY, JSON.stringify(filtered.slice(0, 20)));
    } catch (_) {}
    renderHistoryBar();
  }

  function renderHistoryBar() {
    const list = loadHistory();
    const bar = $('history-bar');
    const wrap = $('history-list');
    if (!list.length) {
      bar.classList.add('hidden');
      return;
    }
    bar.classList.remove('hidden');
    wrap.innerHTML = '';
    list.forEach((item) => {
      const chip = document.createElement('div');
      chip.className = 'history-chip';
      const txt = document.createElement('span');
      txt.textContent = `${item.label} (${item.dayMaster})`;
      txt.addEventListener('click', () => {
        const r = item.req;
        $('p-name').value = r.name || '';
        setGroupValue('p-gender', r.gender || 'female');
        setGroupValue('p-cal', r.calendar_type || 'solar');
        $('p-leap').checked = !!r.is_leap_month;
        $('p-year').value = String(r.year);
        $('p-month').value = String(r.month);
        $('p-day').value = String(r.day);
        $('p-hour').value = String(r.hour);
        syncCustomSelects();
      });
      const del = document.createElement('span');
      del.className = 'history-del';
      del.textContent = '×';
      del.title = '删除此条记录';
      del.addEventListener('click', (e) => {
        e.stopPropagation();
        const next = loadHistory().filter((x) => x.id !== item.id);
        try { localStorage.setItem(HISTORY_KEY, JSON.stringify(next)); } catch (_) {}
        renderHistoryBar();
      });
      chip.appendChild(txt);
      chip.appendChild(del);
      wrap.appendChild(chip);
    });
  }

  // --- 一键复制纯文本（兼容手机与非 HTTPS 环境）---
  async function copyPlainText(text, btnEl) {
    if (!text) return;
    const clean = text.replace(/\r/g, '').trim();
    let ok = false;
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(clean);
        ok = true;
      }
    } catch (_) {}
    if (!ok) {
      const ta = document.createElement('textarea');
      ta.value = clean;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      try { ok = document.execCommand('copy'); } catch (_) {}
      document.body.removeChild(ta);
    }
    if (btnEl) {
      const origin = btnEl.textContent;
      btnEl.textContent = ok ? '已复制 ✓' : '复制失败';
      setTimeout(() => { btnEl.textContent = origin; }, 1600);
    }
    if (ok) trackEvent('copy', `复制文本 (${clean.length}字)`);
  }

  const NAV_CATEGORIES = {
    mingli: [
      { mode: 'personal', label: '✦ 八字精批' },
      { mode: 'constellation', label: '★ 十二星座' },
      { mode: 'name_score', label: '◈ 姓名测分' },
      { mode: 'star_xiu', label: '❂ 本命星宿' },
    ],
    hepan: [
      { mode: 'hepan', label: '❖ 八字合盘' },
      { mode: 'constellation_match', label: '✦ 星座配对' },
      { mode: 'name_match', label: '◈ 姓名速配' },
    ],
    divine: [
      { mode: 'tarot', label: '☾ 韦特塔罗' },
      { mode: 'divination', label: '☯ 周易起卦' },
      { mode: 'number', label: '◈ 号码吉凶' },
    ],
    fun: [
      { mode: 'lot', label: '✧ 观星灵签' },
      { mode: 'answer', label: '◈ 答案之书' },
      { mode: 'blindbox', label: '❂ 今日盲盒' },
      { mode: 'dream', label: '☽ 周公解梦' },
    ],
  };

  function setConstellationSubMode(isMatch) {
    const group = document.querySelector('.segmented[data-group="c-mode"]');
    if (group) {
      group.querySelectorAll('.seg-btn').forEach((b) => {
        b.classList.toggle('active', b.dataset.value === (isMatch ? 'match' : 'personal'));
      });
    }
    $('c-personal-signs').classList.toggle('hidden', isMatch);
    document.querySelectorAll('.c-only-personal').forEach((el) => el.classList.toggle('hidden', isMatch));
    document.querySelectorAll('.c-only-match').forEach((el) => el.classList.toggle('hidden', !isMatch));
  }

  function switchSubMode(mode) {
    state.mode = mode;
    const isCon = mode === 'constellation' || mode === 'constellation_match';
    if (isCon) {
      setConstellationSubMode(mode === 'constellation_match');
    }
    $('panel-personal').classList.toggle('hidden', mode !== 'personal');
    $('panel-hepan').classList.toggle('hidden', mode !== 'hepan');
    $('panel-constellation').classList.toggle('hidden', !isCon);
    $('panel-tarot').classList.toggle('hidden', mode !== 'tarot');
    $('panel-divination').classList.toggle('hidden', mode !== 'divination');
    $('panel-lot').classList.toggle('hidden', mode !== 'lot');
    $('panel-answer').classList.toggle('hidden', mode !== 'answer');
    $('panel-blindbox').classList.toggle('hidden', mode !== 'blindbox');
    $('panel-dream').classList.toggle('hidden', mode !== 'dream');
    $('panel-number').classList.toggle('hidden', mode !== 'number');
    $('panel-name-score').classList.toggle('hidden', mode !== 'name_score');
    $('panel-name-match').classList.toggle('hidden', mode !== 'name_match');
    $('panel-star-xiu').classList.toggle('hidden', mode !== 'star_xiu');

    const hasRes =
      (mode === 'personal' && state.currentChart) ||
      (mode === 'hepan' && state.currentHepan) ||
      (isCon && state.currentConstellation) ||
      (mode === 'tarot' && state.currentTarot) ||
      (mode === 'divination' && state.currentDivination) ||
      (mode === 'lot' && state.currentLot) ||
      (mode === 'dream' && state.currentDream) ||
      (mode === 'answer' && state.currentAnswer && state.aiText) ||
      ((mode === 'number' || mode === 'name_score' || mode === 'name_match' || mode === 'star_xiu') && state.aiText && state.currentContext);
    $('result-area').classList.toggle('hidden', !hasRes);
    syncBackToTop();
  }

  function renderSubTabs(catKey, activeMode) {
    const items = NAV_CATEGORIES[catKey] || NAV_CATEGORIES.mingli;
    const targetMode = activeMode || items[0].mode;
    const wrap = $('sub-tabs');
    wrap.innerHTML = items.map((it) => `
      <button type="button" class="sub-tab ${it.mode === targetMode ? 'active' : ''}" data-mode="${it.mode}">${it.label}</button>
    `).join('');
    wrap.querySelectorAll('.sub-tab').forEach((btn) => {
      btn.addEventListener('click', () => {
        wrap.querySelectorAll('.sub-tab').forEach((b) => b.classList.remove('active'));
        btn.classList.add('active');
        switchSubMode(btn.dataset.mode);
      });
    });
    switchSubMode(targetMode);
  }

  function bindControls() {
    // 顶部四大极简主导航 + 二级子玩法胶囊
    document.querySelectorAll('.mode-tab').forEach((btn) => {
      btn.addEventListener('click', () => {
        document.querySelectorAll('.mode-tab').forEach((b) => {
          b.classList.remove('active');
          b.setAttribute('aria-selected', 'false');
        });
        btn.classList.add('active');
        btn.setAttribute('aria-selected', 'true');
        renderSubTabs(btn.dataset.cat);
      });
    });
    renderSubTabs('mingli', 'personal');

    // 分段按钮
    document.querySelectorAll('.segmented').forEach((group) => {
      group.querySelectorAll('.seg-btn').forEach((btn) => {
        btn.addEventListener('click', () => {
          group.querySelectorAll('.seg-btn').forEach((b) => b.classList.remove('active'));
          btn.classList.add('active');
          if (group.dataset.group === 'p-cal') {
            $('p-leap-wrap').classList.toggle('hidden', btn.dataset.value !== 'lunar');
          }
          if (group.dataset.group === 'd-mode') {
            $('d-numbers-wrap').classList.toggle('hidden', btn.dataset.value !== 'number');
          }
          if (group.dataset.group === 'c-mode') {
            const isMatch = btn.dataset.value === 'match';
            $('c-personal-signs').classList.toggle('hidden', isMatch);
            document.querySelectorAll('.c-only-personal').forEach((el) => el.classList.toggle('hidden', isMatch));
            document.querySelectorAll('.c-only-match').forEach((el) => el.classList.toggle('hidden', !isMatch));
          }
          if (group.dataset.group === 't-mode') {
            const isDaily = btn.dataset.value === 'daily';
            resetTarotPickStage();
            const need = isDaily ? 1 : 3;
            const lbl = $('t-pick-label');
            if (lbl) lbl.innerHTML = `点选 ${need} 张牌（<strong id="t-picked-count" style="color:var(--gold-bright)">0</strong> / ${need}）`;
            const submitSpan = $('btn-tarot-submit').querySelector('span:last-child');
            if (submitSpan) submitSpan.textContent = isDaily ? '洗牌起阵 · 抽取今日单张指引牌' : '洗牌起阵 · 一键抽取三张塔罗牌';
          }
          if (group.dataset.group === 'num-mode') {
            const isCmp = btn.dataset.value === 'compare';
            $('num-single-wrap').classList.toggle('hidden', isCmp);
            $('num-cmp-wrap').classList.toggle('hidden', !isCmp);
            const submitSpan = $('btn-number-submit').querySelector('span:last-child');
            if (submitSpan) submitSpan.textContent = isCmp ? '◈ 一键 PK 选出最佳号码' : '◈ 立即测算号码吉凶';
          }
          if (group.dataset.group === 'xiu-mode') {
            const isRel = btn.dataset.value === 'relation';
            document.querySelectorAll('.xiu-only-rel').forEach((el) => el.classList.toggle('hidden', !isRel));
            const aLbl = $('xiu-a-label');
            if (aLbl) aLbl.innerHTML = (isRel ? '我的姓名' : '姓名') + ' <span class="req-star" title="必填" aria-hidden="true"></span>';
            const submitSpan = $('btn-xiu-submit').querySelector('span:last-child');
            if (submitSpan) submitSpan.textContent = isRel ? '❂ 测算我与 TA 的宿曜星宿关系' : '❂ 揭晓东方二十八本命星宿';
          }
        });
      });
    });

    // 胶囊选择
    document.querySelectorAll('.pill-group').forEach((group) => {
      group.querySelectorAll('.pill').forEach((btn) => {
        btn.addEventListener('click', () => {
          group.querySelectorAll('.pill').forEach((b) => b.classList.remove('active'));
          btn.classList.add('active');
        });
      });
    });

    // 智能填表
    $('btn-smart-parse').addEventListener('click', () => {
      const r = parseSmartBirthText($('smart-input').value);
      const tip = $('smart-parse-tip');
      tip.textContent = r.msg;
      tip.classList.remove('hidden', 'warn');
      if (!r.ok) tip.classList.add('warn');
    });

    // 清空历史
    $('btn-clear-history').addEventListener('click', () => {
      try { localStorage.removeItem(HISTORY_KEY); } catch (_) {}
      renderHistoryBar();
      if ($('home-daily-bar')) $('home-daily-bar').classList.add('hidden');
      state.homeDailyChart = null;
      state.homeDailyData = null;
      showAppToast('已清空本地测算存档', false);
    });

    $('btn-personal-submit').addEventListener('click', runPersonalReading);
    $('btn-hepan-submit').addEventListener('click', runHepanReading);
    $('btn-constellation-submit').addEventListener('click', runConstellationAnalyze);
    $('btn-tarot-submit').addEventListener('click', runTarotDraw);
    $('btn-divination-submit').addEventListener('click', runDivinationCast);
    $('btn-lot-submit').addEventListener('click', runLotDraw);
    $('btn-answer-submit').addEventListener('click', runAnswerBook);
    $('btn-answer-again').addEventListener('click', runAnswerBook);
    $('btn-answer-ai').addEventListener('click', runAnswerBookAI);
    $('btn-blindbox-submit').addEventListener('click', runBlindBox);
    $('btn-blindbox-again').addEventListener('click', runBlindBox);
    $('btn-dream-submit').addEventListener('click', runDreamAnalyze);
    $('btn-number-submit').addEventListener('click', runNumberAnalyze);
    $('btn-number-ai').addEventListener('click', () => runExtraFunDeep(state.currentNumberKind || 'number', 'btn-number-ai'));
    $('btn-ns-submit').addEventListener('click', runNameScore);
    $('btn-ns-ai').addEventListener('click', () => runExtraFunDeep('name_score', 'btn-ns-ai'));
    $('btn-nm-submit').addEventListener('click', runNameMatch);
    $('btn-nm-ai').addEventListener('click', () => runExtraFunDeep('name_match', 'btn-nm-ai'));
    $('btn-xiu-submit').addEventListener('click', runStarXiu);
    $('btn-xiu-ai').addEventListener('click', () => runExtraFunDeep(state.currentXiuKind || 'star_xiu', 'btn-xiu-ai'));
    if ($('btn-nm-random')) {
      const famousNames = ['李白', '苏轼', '李清照', '林徽因', '纳兰性德', '王维', '辛弃疾', '张爱玲', '陆游', '上官婉儿', '诸葛亮', '周瑜'];
      $('btn-nm-random').addEventListener('click', () => {
        const cur = $('nm-b').value.trim();
        const pool = famousNames.filter((n) => n !== cur);
        $('nm-b').value = pool[Math.floor(Math.random() * pool.length)] || '李清照';
      });
    }
    document.querySelectorAll('#ans-quick-tags .quick-q').forEach((btn) => {
      btn.addEventListener('click', () => {
        $('ans-question').value = btn.dataset.ans || '';
      });
    });
    if ($('btn-pv-add')) $('btn-pv-add').addEventListener('click', openProfileModal);
    if ($('btn-pv-close')) $('btn-pv-close').addEventListener('click', closeProfileModal);
    if ($('pv-backdrop')) $('pv-backdrop').addEventListener('click', closeProfileModal);
    if ($('btn-pv-save')) $('btn-pv-save').addEventListener('click', saveProfileFromModal);
    $('btn-run-naming').addEventListener('click', runNamingReading);
    $('btn-invite-hepan').addEventListener('click', copyHepanInviteLink);
    $('btn-invite-conmatch').addEventListener('click', copyConMatchInviteLink);
    $('btn-hd-card').addEventListener('click', () => {
      if (state.homeDailyChart && state.homeDailyData) {
        state.currentChart = state.homeDailyChart;
        state.currentDaily = state.homeDailyData;
        openShareModal('daily');
      }
    });
    $('btn-copy-caption').addEventListener('click', () => {
      copyPlainText($('share-caption-text').textContent, $('btn-copy-caption'));
    });

    // 周公解梦快捷标签填入
    document.querySelectorAll('#dr-quick-tags .quick-q').forEach((btn) => {
      btn.addEventListener('click', () => {
        $('dr-content').value = btn.dataset.dream || '';
      });
    });

    // 用户满意度轻反馈条
    document.querySelectorAll('#feedback-bar .fb-btn').forEach((btn) => {
      btn.addEventListener('click', () => {
        const score = parseInt(btn.dataset.score, 10);
        document.querySelectorAll('#feedback-bar .fb-btn').forEach((b) => b.classList.toggle('active', b === btn));
        if (score === 3) {
          $('fb-note-wrap').classList.remove('hidden');
          $('fb-note-input').focus();
        } else {
          $('fb-note-wrap').classList.add('hidden');
          submitFeedback(score, '');
        }
      });
    });
    if ($('btn-fb-submit')) {
      $('btn-fb-submit').addEventListener('click', () => {
        submitFeedback(3, $('fb-note-input').value.trim());
      });
    }

    // 塔罗亲手抽牌 3D 翻牌交互（再次点击已选牌可翻回取消，自由换选）
    function syncTarotPickUI() {
      const romanOrder = ['Ⅰ', 'Ⅱ', 'Ⅲ'];
      document.querySelectorAll('#tarot-pick-stage .tarot-back-card').forEach((c) => {
        const pos = state.tarotPicked.indexOf(c.dataset.idx);
        const isPicked = pos !== -1;
        c.classList.toggle('picked', isPicked);
        const flippedEl = c.querySelector('.tb-flipped');
        if (flippedEl) flippedEl.textContent = isPicked ? romanOrder[pos] : '✦';
      });
      $('t-picked-count').textContent = String(state.tarotPicked.length);
    }

    document.querySelectorAll('#tarot-pick-stage .tarot-back-card').forEach((card) => {
      card.addEventListener('click', () => {
        if (state.streaming) return;
        const idx = card.dataset.idx;
        const existPos = state.tarotPicked.indexOf(idx);
        if (existPos !== -1) {
          state.tarotPicked.splice(existPos, 1);
          syncTarotPickUI();
          return;
        }
        const need = getGroupValue('t-mode') === 'daily' ? 1 : 3;
        if (state.tarotPicked.length >= need) {
          showAppToast(`已选满 ${need} 张，点击已选牌可取消重选`, false);
          return;
        }
        state.tarotPicked.push(idx);
        syncTarotPickUI();
      });
    });

    $('c-with-bazi').addEventListener('change', (e) => {
      $('c-birth-wrap').classList.toggle('hidden', !e.target.checked);
    });

    // 复制文本
    $('btn-copy-reading').addEventListener('click', () => copyPlainText(state.aiText, $('btn-copy-reading')));
    $('btn-copy-naming').addEventListener('click', () => copyPlainText(state.namingText, $('btn-copy-naming')));

    // 追问
    $('chat-form').addEventListener('submit', (e) => {
      e.preventDefault();
      const q = $('chat-input').value.trim();
      if (!q || state.streaming) return;
      $('chat-input').value = '';
      sendFollowup(q);
    });

    // 分享弹窗
    $('btn-open-share').addEventListener('click', () => openShareModal('personal'));
    $('btn-open-hepan-share').addEventListener('click', () => openShareModal('hepan'));
    $('btn-export-daily').addEventListener('click', () => openShareModal('daily'));
    $('btn-export-constellation').addEventListener('click', () => openShareModal('constellation'));
    $('btn-export-tarot').addEventListener('click', () => openShareModal('tarot'));
    $('btn-export-divination').addEventListener('click', () => openShareModal('divination'));
    $('btn-export-lot').addEventListener('click', () => openShareModal('lot'));
    $('btn-export-answer').addEventListener('click', () => openShareModal('answer'));
    $('btn-export-blindbox').addEventListener('click', () => openShareModal('blindbox'));
    $('btn-export-dream').addEventListener('click', () => openShareModal('dream'));
    $('btn-export-number').addEventListener('click', () => openShareModal('number'));
    $('btn-export-ns').addEventListener('click', () => openShareModal('name_score'));
    $('btn-export-nm').addEventListener('click', () => openShareModal('name_match'));
    $('btn-export-xiu').addEventListener('click', () => openShareModal('star_xiu'));
    $('btn-export-reading').addEventListener('click', () => openShareModal('reading'));
    $('btn-export-naming').addEventListener('click', () => openShareModal('naming'));
    $('btn-export-chat-all').addEventListener('click', () => openShareModal('chat_all'));
    $('btn-close-modal').addEventListener('click', closeShareModal);
    $('modal-backdrop').addEventListener('click', closeShareModal);
    $('btn-refresh-card').addEventListener('click', renderCurrentShareCard);
    $('share-with-qr').addEventListener('change', renderCurrentShareCard);
    $('btn-download-card').addEventListener('click', () => {
      const canvas = $('share-canvas');
      const filename = buildExportFilename(currentShareType);
      const link = document.createElement('a');
      link.download = filename;
      link.href = canvas.toDataURL('image/png');
      link.click();
      trackEvent('export', filename);
    });
  }

  // --- 完整安全 Markdown 渲染器（支持表格与行间空行容错、分割线、多级标题、引用、有序/无序列表）---
  function isMdTableRow(line) {
    return /^\|.*\|$/.test(line) && line.split('|').length >= 3;
  }

  function isMdTableSep(line) {
    return /^\|[\s:-]+(\|[\s:-]+)+\|?$/.test(line);
  }

  function splitMdCells(line) {
    return line
      .replace(/^\|/, '')
      .replace(/\|$/, '')
      .split('|')
      .map((c) => inlineFmt(c.trim()));
  }

  function renderMarkdown(md) {
    if (!md) return '';
    const esc = md
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;');

    const lines = esc.replace(/\r/g, '').split('\n');
    let html = '';
    let listType = '';
    const closeList = () => {
      if (listType) {
        html += `</${listType}>`;
        listType = '';
      }
    };

    let i = 0;
    while (i < lines.length) {
      const line = lines[i].trim();
      if (!line) {
        closeList();
        i++;
        continue;
      }

      if (isMdTableRow(line)) {
        const tableLines = [];
        let j = i;
        while (j < lines.length) {
          const cur = lines[j].trim();
          if (cur === '') {
            let k = j + 1;
            while (k < lines.length && lines[k].trim() === '') k++;
            if (k < lines.length && isMdTableRow(lines[k].trim())) {
              j = k;
              continue;
            }
            break;
          }
          if (isMdTableRow(cur)) {
            tableLines.push(cur);
            j++;
          } else {
            break;
          }
        }
        if (tableLines.length >= 2) {
          closeList();
          const headers = splitMdCells(tableLines[0]);
          const thead = '<thead><tr>' + headers.map((h) => `<th>${h}</th>`).join('') + '</tr></thead>';
          let tbody = '<tbody>';
          for (let r = 1; r < tableLines.length; r++) {
            if (isMdTableSep(tableLines[r])) continue;
            const cells = splitMdCells(tableLines[r]);
            tbody += '<tr>' + headers.map((_, ci) => `<td>${cells[ci] || ''}</td>`).join('') + '</tr>';
          }
          tbody += '</tbody>';
          html += `<div class="md-table-wrap"><table class="md-table">${thead}${tbody}</table></div>`;
          i = j;
          continue;
        }
      }

      if (/^[-*_]{3,}$/.test(line)) {
        closeList();
        html += '<hr />';
      } else if (line.startsWith('#### ')) {
        closeList();
        html += `<h4>${inlineFmt(line.slice(5))}</h4>`;
      } else if (line.startsWith('### ')) {
        closeList();
        html += `<h3>${inlineFmt(line.slice(4))}</h3>`;
      } else if (line.startsWith('## ')) {
        closeList();
        html += `<h3>${inlineFmt(line.slice(3))}</h3>`;
      } else if (line.startsWith('# ')) {
        closeList();
        html += `<h3>${inlineFmt(line.slice(2))}</h3>`;
      } else if (line.startsWith('&gt; ')) {
        closeList();
        html += `<blockquote>${inlineFmt(line.slice(5))}</blockquote>`;
      } else if (line.startsWith('- ') || line.startsWith('* ') || line.startsWith('• ')) {
        if (listType !== 'ul') { closeList(); html += '<ul>'; listType = 'ul'; }
        html += `<li>${inlineFmt(line.slice(2))}</li>`;
      } else if (/^\d+\.\s+/.test(line)) {
        if (listType !== 'ol') { closeList(); html += '<ol>'; listType = 'ol'; }
        html += `<li>${inlineFmt(line.replace(/^\d+\.\s+/, ''))}</li>`;
      } else {
        closeList();
        html += `<p>${inlineFmt(line)}</p>`;
      }
      i++;
    }
    closeList();
    return html;
  }

  function inlineFmt(str) {
    return str
      .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
      .replace(/\*(.+?)\*/g, '<em>$1</em>')
      .replace(/`([^`]+)`/g, '<code>$1</code>');
  }

  // 通用 POST SSE 读取器
  async function fetchSSE(url, payload, handlers) {
    const resp = await fetch(url, {
      method: 'POST',
      headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
      body: JSON.stringify(payload),
    });

    if (!resp.ok) {
      let msg = `请求失败 (${resp.status})`;
      try {
        const j = await resp.json();
        if (j.error) msg = j.error;
      } catch (_) {}
      throw new Error(msg);
    }

    const reader = resp.body.getReader();
    const decoder = new TextDecoder('utf-8');
    let buffer = '';

    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });

      const parts = buffer.split('\n\n');
      buffer = parts.pop() || '';

      for (const block of parts) {
        let evName = 'message';
        let dataStr = '';
        for (const line of block.split('\n')) {
          if (line.startsWith('event:')) evName = line.slice(6).trim();
          if (line.startsWith('data:')) dataStr += line.slice(5).trim();
        }
        if (!dataStr) continue;
        let parsed = dataStr;
        try { parsed = JSON.parse(dataStr); } catch (_) {}
        if (evName === 'done' && parsed && parsed.ok && parsed.rec_id) {
          showFeedbackBar(parsed.rec_id);
        }
        if (handlers[evName]) handlers[evName](parsed);
      }
    }
  }

  function hideAllSummaryCards() {
    $('personal-chart-card').classList.add('hidden');
    $('daily-card').classList.add('hidden');
    $('naming-card').classList.add('hidden');
    $('hepan-chart-card').classList.add('hidden');
    $('constellation-card').classList.add('hidden');
    $('tarot-card').classList.add('hidden');
    $('divination-card').classList.add('hidden');
    $('lot-card').classList.add('hidden');
    $('dream-card').classList.add('hidden');
  }

  function renderPersonalChart(chart, daily) {
    hideAllSummaryCards();
    $('personal-chart-card').classList.remove('hidden');
    $('naming-card').classList.remove('hidden');

    $('chart-title').textContent = `${chart.name} 的专属八字命盘`;
    $('chart-meta').textContent = `${chart.gender}命 · 属${chart.zodiac}${chart.constellation ? ' · ' + chart.constellation : ''} · 公历 ${chart.solar_date} · 农历 ${chart.lunar_date}`;

    $('daymaster-banner').innerHTML = `
      <div>
        <div class="dm-main">${chart.day_master}日主 · ${chart.day_nayin}</div>
        <div class="dm-desc">${chart.day_master_desc}</div>
      </div>
      <div class="dm-tags">
        <span class="dm-tag">${chart.month_season}</span>
        <span class="dm-tag">${chart.strength}</span>
        <span class="dm-tag">喜用：${chart.favorable.join('、')}</span>
      </div>
    `;

    $('pillars-grid').innerHTML = chart.pillars
      .map((p, idx) => `
        <div class="pillar-col ${idx === 2 ? 'is-day' : ''}">
          <div class="p-label">${p.label}</div>
          <div class="p-shishen">${p.shishen}</div>
          <div class="p-gz">
            <span class="p-char wx-${p.gan_wuxing}">${p.gan}</span>
            <span class="p-char wx-${p.zhi_wuxing}">${p.zhi}</span>
          </div>
          <div class="p-hidden">藏干 ${p.hidden_gan.join(' ')}</div>
          <div class="p-nayin">${p.nayin}</div>
          <div class="p-kong">空亡 ${p.xunkong}</div>
        </div>
      `)
      .join('');

    $('wuxing-bars').innerHTML = chart.wuxing_stats
      .map((wx) => `
        <div class="wx-row">
          <span class="wx-${wx.element}" style="font-weight:700">${wx.element}</span>
          <div class="wx-track"><div class="wx-fill fill-${wx.element}" style="width:${Math.max(4, wx.percent)}%"></div></div>
          <span>${wx.percent}%</span>
          <span class="wx-level">${wx.level}</span>
        </div>
      `)
      .join('');

    $('lucky-box').innerHTML = `
      <div class="lucky-item"><span class="lucky-k">旺衰评定</span><span class="lucky-v">${chart.strength}</span></div>
      <div class="lucky-item"><span class="lucky-k">喜用五行</span><span class="lucky-v">${chart.favorable.join('、')}</span></div>
      <div class="lucky-item"><span class="lucky-k">幸运颜色</span><span class="lucky-v">${chart.lucky_colors.join(' / ')}</span></div>
      <div class="lucky-item"><span class="lucky-k">幸运方位</span><span class="lucky-v">${chart.lucky_dirs.join(' / ')}</span></div>
      <div class="lucky-item"><span class="lucky-k">幸运数字</span><span class="lucky-v">${chart.lucky_numbers.join(' / ')}</span></div>
    `;

    if (chart.shensha && chart.shensha.length > 0) {
      $('shensha-block').classList.remove('hidden');
      $('shensha-list').innerHTML = chart.shensha
        .map((s) => `<span class="shensha-chip" title="${s.desc}"><strong>${s.name}</strong> · ${s.pillar}</span>`)
        .join('');
    } else {
      $('shensha-block').classList.add('hidden');
    }

    $('start-yun-desc').textContent = chart.start_yun_desc;
    $('dayun-track').innerHTML = chart.dayun
      .map((d) => `
        <div class="dayun-node ${d.is_current ? 'current' : ''}">
          <div class="dy-age">${d.start_age}-${d.end_age}岁</div>
          <div class="dy-gz">${d.gan_zhi}</div>
          <div class="dy-ss">${d.shishen}</div>
        </div>
      `)
      .join('');

    // 渲染今日运势
    if (daily) {
      $('daily-card').classList.remove('hidden');
      $('daily-meta').textContent = `${daily.date_solar} · 农历 ${daily.date_lunar} · 流日 ${daily.day_gan_zhi}（${daily.day_shishen}）`;
      $('daily-body').innerHTML = `
        <div class="daily-hero">
          <div>
            <div class="dm-main">${daily.level} · 今日主星「${daily.day_shishen}」</div>
            <div class="dm-desc">${daily.summary}</div>
          </div>
          <div class="daily-score-box">
            <span class="daily-score-num">${daily.score}</span>
            <span class="score-unit">/ 100</span>
          </div>
        </div>
        <div class="daily-grid">
          <div class="metric-box">
            <div class="metric-k">✦ 今日宜</div>
            <div class="daily-pill-row">${(daily.suitable || []).map((x) => `<span class="tag-suit">${x}</span>`).join('')}</div>
          </div>
          <div class="metric-box">
            <div class="metric-k">✦ 今日忌</div>
            <div class="daily-pill-row">${(daily.avoid || []).map((x) => `<span class="tag-avoid">${x}</span>`).join('')}</div>
          </div>
          <div class="metric-box">
            <div class="metric-k">✦ 地支感应</div>
            <div class="metric-v">${daily.zhi_relation}</div>
          </div>
          <div class="metric-box">
            <div class="metric-k">✦ 今日吉时 & 开运穿搭</div>
            <div class="metric-v">${daily.lucky_hour} ｜ 穿搭：${daily.lucky_color}</div>
          </div>
        </div>
        <div class="daily-quote">「 ${daily.quote} 」</div>
      `;
    } else {
      $('daily-card').classList.add('hidden');
    }

    setQuickQuestions([
      '2026丙午年我最关键的机会与避坑点是什么？',
      '我的正缘长什么样？大概什么时候容易遇到？',
      '结合我的十神，我最适合做什么副业或赛道搞钱？',
      '我平时最容易陷入什么情绪内耗，怎么化解？',
    ]);
  }

  function renderHepanChart(hp) {
    hideAllSummaryCards();
    $('hepan-chart-card').classList.remove('hidden');

    $('hepan-title').textContent = `${hp.person_a.name} × ${hp.person_b.name} · 缘分合盘`;
    $('hepan-meta').textContent = `关系定位：${hp.relation} · ${hp.person_a.day_master}(${hp.person_a.day_nayin}) × ${hp.person_b.day_master}(${hp.person_b.day_nayin})`;

    $('hepan-score-hero').innerHTML = `
      <div>
        <div class="dm-main">${hp.match_type}</div>
        <div class="dm-desc">${hp.complement}</div>
      </div>
      <div class="score-circle">
        <span class="score-num">${hp.score}</span>
        <span class="score-unit">/ 100 契合度</span>
      </div>
    `;

    $('hepan-metrics').innerHTML = `
      <div class="metric-box"><div class="metric-k">✦ 日主灵魂磁场</div><div class="metric-v">${hp.day_gan_rel}</div></div>
      <div class="metric-box"><div class="metric-k">✦ 日支相处节奏</div><div class="metric-v">${hp.day_zhi_rel}</div></div>
      <div class="metric-box"><div class="metric-k">✦ 生肖外缘参考</div><div class="metric-v">${hp.zodiac_rel}</div></div>
      <div class="metric-box"><div class="metric-k">✦ 相处小贴士</div><div class="metric-v">${(hp.caution_points || []).join('；')}</div></div>
    `;

    setQuickQuestions([
      '我们俩吵架时一般是什么触发点？怎么最快哄好对方？',
      '我们在一起后，谁更旺对方的事业和财运？',
      '2026年我们俩的感情走势如何？适合推进关系吗？',
    ]);
  }

  function setQuickQuestions(list) {
    $('quick-questions').innerHTML = list
      .map((q) => `<button type="button" class="quick-q">${q}</button>`)
      .join('');
    $('quick-questions').querySelectorAll('.quick-q').forEach((btn) => {
      btn.addEventListener('click', () => {
        if (state.streaming) return;
        sendFollowup(btn.textContent);
      });
    });
  }

  async function runPersonalReading() {
    if (state.streaming) return;
    const pName = $('p-name').value.trim();
    if (!pName) {
      warnInput('p-name', '请填写姓名');
      return;
    }
    const pHour = parseInt($('p-hour').value, 10);
    const payload = {
      name: pName,
      gender: getGroupValue('p-gender'),
      calendar_type: getGroupValue('p-cal'),
      year: parseInt($('p-year').value, 10),
      month: parseInt($('p-month').value, 10),
      day: parseInt($('p-day').value, 10),
      hour: pHour,
      unknown_hour: pHour < 0,
      minute: 0,
      is_leap_month: $('p-leap').checked,
      focus: getPillValue('p-focus-group'),
      city: $('p-city') ? $('p-city').value : '',
      target_period: getPillValue('p-period-group'),
    };
    state.lastPersonalReq = payload;

    prepareReadingUI('btn-personal-submit');
    try {
      await fetchSSE('/api/bazi/interpret', payload, {
        chart: (data) => {
          clearCurrentResults();
          state.currentChart = data.chart;
          state.currentDaily = data.daily || null;
          state.currentContext = data.context;
          saveHistoryItem(payload, data.chart);
          renderPersonalChart(data.chart, data.daily);
          $('result-area').scrollIntoView({ behavior: 'smooth', block: 'start' });
        },
        status: (s) => updateAIStatusBar('running', s.message || '大师正在推演...'),
        reasoning: (d) => appendReasoning(d.text || ''),
        delta: (d) => {
          onWritingStarted();
          state.aiText += d.text || '';
          $('ai-output').innerHTML = renderMarkdown(state.aiText);
          $('ai-char-count').textContent = `正文 ${state.aiText.length} 字`;
          $('btn-export-reading').classList.remove('hidden');
          $('btn-copy-reading').classList.remove('hidden');
        },
        error: (err) => handleStreamError(err),
        done: (d) => {
          if (d && d.ok) {
            $('ai-status').textContent = '精批完成';
            updateAIStatusBar('done', '大师精批已完成，支持复制文本或导出高清长图');
            $('btn-export-reading').classList.remove('hidden');
            $('btn-copy-reading').classList.remove('hidden');
            state.chatHistory.push({ role: 'assistant', content: state.aiText });
          }
        },
      });
    } catch (err) {
      $('ai-status').textContent = '推演异常';
      updateAIStatusBar('error', '当前网络或推演服务偶发波动，请稍候片刻后重试');
      renderRetryBox('当前网络或推演服务偶发波动，请稍候片刻后点击下方按钮重新推演');
    } finally {
      finishReadingUI('btn-personal-submit');
    }
  }

  async function runHepanReading() {
    if (state.streaming) return;
    const nameA = $('a-name').value.trim();
    const nameB = $('b-name').value.trim();
    if (!nameA) {
      warnInput('a-name', '请填写第一位姓名');
      return;
    }
    if (!nameB) {
      warnInput('b-name', '请填写对方姓名');
      return;
    }
    const aHour = parseInt($('a-hour').value, 10);
    const bHour = parseInt($('b-hour').value, 10);
    const payload = {
      relation: getPillValue('h-relation-group'),
      person_a: {
        name: nameA,
        gender: getGroupValue('a-gender'),
        calendar_type: getGroupValue('a-cal'),
        year: parseInt($('a-year').value, 10),
        month: parseInt($('a-month').value, 10),
        day: parseInt($('a-day').value, 10),
        hour: aHour,
        unknown_hour: aHour < 0,
        minute: 0,
      },
      person_b: {
        name: nameB,
        gender: getGroupValue('b-gender'),
        calendar_type: getGroupValue('b-cal'),
        year: parseInt($('b-year').value, 10),
        month: parseInt($('b-month').value, 10),
        day: parseInt($('b-day').value, 10),
        hour: bHour,
        unknown_hour: bHour < 0,
        minute: 0,
      },
    };
    const pa = payload.person_a, pb = payload.person_b;
    if (pa.name === pb.name && pa.gender === pb.gender && pa.calendar_type === pb.calendar_type &&
        pa.year === pb.year && pa.month === pb.month && pa.day === pb.day && pa.hour === pb.hour) {
      warnInput('b-name', '双方姓名与生辰完全一致，请核对第二位的资料');
      return;
    }

    prepareReadingUI('btn-hepan-submit');
    try {
      await fetchSSE('/api/hepan/analyze', payload, {
        hepan: (data) => {
          clearCurrentResults();
          state.currentHepan = data.hepan;
          state.currentContext = data.context;
          renderHepanChart(data.hepan);
          $('result-area').scrollIntoView({ behavior: 'smooth', block: 'start' });
        },
        status: (s) => updateAIStatusBar('running', s.message || '大师正在合盘推演...'),
        reasoning: (d) => appendReasoning(d.text || ''),
        delta: (d) => {
          onWritingStarted();
          state.aiText += d.text || '';
          $('ai-output').innerHTML = renderMarkdown(state.aiText);
          $('ai-char-count').textContent = `正文 ${state.aiText.length} 字`;
          $('btn-export-reading').classList.remove('hidden');
          $('btn-copy-reading').classList.remove('hidden');
        },
        error: (err) => handleStreamError(err),
        done: (d) => {
          if (d && d.ok) {
            $('ai-status').textContent = '合盘完成';
            updateAIStatusBar('done', '双人合盘精批已完成，支持复制文本或导出高清长图');
            $('btn-export-reading').classList.remove('hidden');
            $('btn-copy-reading').classList.remove('hidden');
            state.chatHistory.push({ role: 'assistant', content: state.aiText });
          }
        },
      });
    } catch (err) {
      $('ai-status').textContent = '推演异常';
      updateAIStatusBar('error', '当前网络或推演服务偶发波动，请稍候片刻后重试');
      renderRetryBox('当前网络或推演服务偶发波动，请稍候片刻后点击下方按钮重新推演');
    } finally {
      finishReadingUI('btn-hepan-submit');
    }
  }

  // --- 十二星座精析 & 双人配对 ---
  function initConstellationUI() {
    const grid = $('c-sign-grid');
    if (grid) {
      grid.innerHTML = ZODIACS.map((z) => `
        <button type="button" class="zodiac-item ${z.code === state.selectedSign ? 'active' : ''}" data-code="${z.code}">
          <span class="z-sym">${z.sym}</span>
          <span class="z-name">${z.name}</span>
          <span class="z-elem">${z.elem}</span>
        </button>
      `).join('');
      grid.querySelectorAll('.zodiac-item').forEach((btn) => {
        btn.addEventListener('click', () => {
          grid.querySelectorAll('.zodiac-item').forEach((b) => b.classList.remove('active'));
          btn.classList.add('active');
          state.selectedSign = btn.dataset.code;
        });
      });
    }

    const fillSelect = (id, defCode) => {
      const sel = $(id);
      if (!sel) return;
      sel.innerHTML = '';
      ZODIACS.forEach((z) => {
        const opt = document.createElement('option');
        opt.value = z.code;
        opt.textContent = `${z.sym} ${z.name}（${z.elem}）`;
        if (z.code === defCode) opt.selected = true;
        sel.appendChild(opt);
      });
    };
    fillSelect('c-match-a', 'leo');
    fillSelect('c-match-b', 'aquarius');

    // 初始化个人融合八字及双人星座配对的公历年月日
    const fillYMD = (prefix, defY, defM, defD) => {
      const ySel = $(`${prefix}-year`), mSel = $(`${prefix}-month`), dSel = $(`${prefix}-day`);
      if (!ySel || !mSel || !dSel) return;
      for (let y = 2026; y >= 1950; y--) {
        const o = document.createElement('option');
        o.value = y; o.textContent = `${y}年`;
        if (y === defY) o.selected = true;
        ySel.appendChild(o);
      }
      for (let m = 1; m <= 12; m++) {
        const o = document.createElement('option');
        o.value = m; o.textContent = `${m}月`;
        if (m === defM) o.selected = true;
        mSel.appendChild(o);
      }
      for (let d = 1; d <= 31; d++) {
        const o = document.createElement('option');
        o.value = d; o.textContent = `${d}日`;
        if (d === defD) o.selected = true;
        dSel.appendChild(o);
      }
    };
    fillYMD('c', 1998, 8, 16);
    fillYMD('cm-a', 1998, 8, 16);
    fillYMD('cm-b', 1999, 2, 10);

    // 根据公历月日自动同步配对星座下拉框
    const calcSignCode = (m, d) => {
      const md = m * 100 + d;
      if (md >= 321 && md <= 419) return 'aries';
      if (md >= 420 && md <= 520) return 'taurus';
      if (md >= 521 && md <= 621) return 'gemini';
      if (md >= 622 && md <= 722) return 'cancer';
      if (md >= 723 && md <= 822) return 'leo';
      if (md >= 823 && md <= 922) return 'virgo';
      if (md >= 923 && md <= 1023) return 'libra';
      if (md >= 1024 && md <= 1122) return 'scorpio';
      if (md >= 1123 && md <= 1221) return 'sagittarius';
      if (md >= 1222 || md <= 119) return 'capricorn';
      if (md >= 120 && md <= 218) return 'aquarius';
      return 'pisces';
    };
    const bindSignSync = (prefix, signSelectId) => {
      const syncSign = () => {
        const m = parseInt($(`${prefix}-month`).value, 10) || 1;
        const d = parseInt($(`${prefix}-day`).value, 10) || 1;
        $(signSelectId).value = calcSignCode(m, d);
        syncCustomSelects();
      };
      $(`${prefix}-month`).addEventListener('change', syncSign);
      $(`${prefix}-day`).addEventListener('change', syncSign);
    };
    bindSignSync('cm-a', 'c-match-a');
    bindSignSync('cm-b', 'c-match-b');
  }

  function renderConstellationCardUI(res) {
    hideAllSummaryCards();
    $('constellation-card').classList.remove('hidden');

    if (res.mode === 'match' && res.sign_b) {
      $('con-title').textContent = `${res.name}（${res.sign.symbol}${res.sign.name}） × ${res.name_b}（${res.sign_b.symbol}${res.sign_b.name}）`;
      $('con-meta').textContent = `关系定位：${res.relation} · ${res.gender} × ${res.gender_b} · ${res.sign.element} × ${res.sign_b.element}`;
      $('con-body').innerHTML = `
        <div class="hepan-score-hero">
          <div>
            <div class="dm-main">${res.match_type}</div>
            <div class="dm-desc">${res.element_rel}</div>
          </div>
          <div class="score-circle">
            <span class="score-num">${res.match_score}</span>
            <span class="score-unit">/ 100 契合度</span>
          </div>
        </div>
        <div class="hepan-metrics">
          <div class="metric-box"><div class="metric-k">✦ ${res.sign.name}底色</div><div class="metric-v">${res.sign.outer_inner}</div></div>
          <div class="metric-box"><div class="metric-k">✦ ${res.sign_b.name}底色</div><div class="metric-v">${res.sign_b.outer_inner}</div></div>
        </div>
      `;
      setQuickQuestions([
        '我们这两个星座吵架时最容易踩什么雷？怎么最快和好？',
        '怎么给对方提供TA最想要的情绪价值？',
      ]);
      return;
    }

    $('con-title').textContent = `${res.sign.symbol} ${res.sign.name} · ${res.sign.en_name}`;
    const baziMeta = res.bazi_chart ? ` · 融合八字日主：${res.bazi_chart.day_master}（${res.bazi_chart.strength}）` : '';
    $('con-meta').textContent = `${res.sign.date_range} · ${res.sign.element} · ${res.sign.modality} · 守护星：${res.sign.ruler}${baziMeta}`;
    $('con-body').innerHTML = `
      <div class="daily-hero">
        <div>
          <div class="dm-main">${res.sign.keywords}</div>
          <div class="dm-desc">${res.sign.outer_inner}</div>
        </div>
        <div class="daily-score-box">
          <span class="daily-score-num">${res.today_score}</span>
          <span class="score-unit">/ 100 今日星能</span>
        </div>
      </div>
      <div class="hepan-metrics">
        <div class="metric-box"><div class="metric-k">✦ 感情恋爱模式</div><div class="metric-v">${res.sign.love_style}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 事业搞钱优势</div><div class="metric-v">${res.sign.career_style}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 幸运色 & 数字</div><div class="metric-v">${res.sign.lucky_color} ｜ 幸运数 ${res.sign.lucky_num}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 开运晶石</div><div class="metric-v">${res.sign.lucky_stone}</div></div>
      </div>
    `;
    setQuickQuestions([
      `作为${res.sign.name}，我最适合和什么性格的人谈长期恋爱？`,
      `${res.sign.name}最近最容易陷入什么情绪内耗？怎么快速回血？`,
      `我接下来几个月在事业和财运上有什么星象机会？`,
    ]);
  }

  async function runConstellationAnalyze() {
    if (state.streaming) return;
    const mode = getGroupValue('c-mode') || 'personal';
    const withBazi = mode === 'personal' && $('c-with-bazi').checked;
    const isMatch = mode === 'match';
    if (isMatch) {
      if (!$('cm-a-name').value.trim()) {
        warnInput('cm-a-name', '请填写第一位姓名');
        return;
      }
      if (!$('cm-b-name').value.trim()) {
        warnInput('cm-b-name', '请填写对方姓名');
        return;
      }
    }
    const payload = {
      mode,
      name: isMatch ? $('cm-a-name').value.trim() : $('c-name').value.trim(),
      gender: isMatch ? (getGroupValue('cm-a-gender') || 'female') : (getGroupValue('c-gender') || 'female'),
      sign: isMatch ? $('c-match-a').value : state.selectedSign,
      name_b: isMatch ? $('cm-b-name').value.trim() : '',
      gender_b: isMatch ? (getGroupValue('cm-b-gender') || 'male') : '',
      sign_b: isMatch ? $('c-match-b').value : '',
      relation: getPillValue('c-rel-group'),
      focus: getPillValue('c-focus-group'),
      period: getPillValue('c-period-group'),
      with_bazi: withBazi,
      calendar_type: 'solar',
      year: isMatch ? parseInt($('cm-a-year').value, 10) : (withBazi ? parseInt($('c-year').value, 10) : 0),
      month: isMatch ? parseInt($('cm-a-month').value, 10) : (withBazi ? parseInt($('c-month').value, 10) : 0),
      day: isMatch ? parseInt($('cm-a-day').value, 10) : (withBazi ? parseInt($('c-day').value, 10) : 0),
      year_b: isMatch ? parseInt($('cm-b-year').value, 10) : 0,
      month_b: isMatch ? parseInt($('cm-b-month').value, 10) : 0,
      day_b: isMatch ? parseInt($('cm-b-day').value, 10) : 0,
    };

    prepareReadingUI('btn-constellation-submit');
    try {
      await fetchSSE('/api/constellation/analyze', payload, {
        constellation: (data) => {
          clearCurrentResults();
          state.currentConstellation = data.constellation;
          state.currentContext = data.context;
          renderConstellationCardUI(data.constellation);
          $('result-area').scrollIntoView({ behavior: 'smooth', block: 'start' });
        },
        status: (s) => updateAIStatusBar('running', s.message || '大师正在观星解读...'),
        reasoning: (d) => appendReasoning(d.text || ''),
        delta: (d) => {
          onWritingStarted();
          state.aiText += d.text || '';
          $('ai-output').innerHTML = renderMarkdown(state.aiText);
          $('ai-char-count').textContent = `正文 ${state.aiText.length} 字`;
          $('btn-export-reading').classList.remove('hidden');
          $('btn-copy-reading').classList.remove('hidden');
        },
        error: (err) => handleStreamError(err),
        done: (d) => {
          if (d && d.ok) {
            $('ai-status').textContent = '星析完成';
            updateAIStatusBar('done', '十二星座深度解读已完成，支持复制文本或导出高清长图');
            state.chatHistory.push({ role: 'assistant', content: state.aiText });
          }
        },
      });
    } catch (err) {
      $('ai-status').textContent = '解读异常';
      updateAIStatusBar('error', '当前网络或推演服务偶发波动，请稍候片刻后重试');
      renderRetryBox('当前网络或推演服务偶发波动，请稍候片刻后点击下方按钮重新推演');
    } finally {
      finishReadingUI('btn-constellation-submit');
    }
  }

  // --- 韦特塔罗三张牌阵 ---
  function renderTarotCardUI(t) {
    hideAllSummaryCards();
    $('tarot-card').classList.remove('hidden');
    $('tarot-title').textContent = `韦特塔罗 · ${t.category || '时间之流'}`;
    $('tarot-meta').textContent = `${t.name || '有缘人'} · 抽牌时间 ${t.drawn_at || ''} · 22张大阿卡纳`;

    const cardsHtml = (t.cards || []).map((c) => `
      <div class="tarot-card-item ${c.reversed ? 'is-reversed' : ''}">
        <div class="tarot-pos">${c.position}</div>
        <div class="tarot-roman">${c.roman} · ${c.element}元素</div>
        <div class="tarot-symbol">${c.symbol || '✦'}</div>
        <div class="tarot-orient">${c.orient_text}</div>
        <div class="tarot-name">${c.name}</div>
        <div class="tarot-en">${c.en_name}</div>
        <div class="tarot-key">${c.keyword}</div>
      </div>
    `).join('');

    $('tarot-body').innerHTML = `
      <div class="tarot-grid">${cardsHtml}</div>
      <div class="hepan-metrics">
        <div class="metric-box"><div class="metric-k">✦ 所问之事</div><div class="metric-v">${escHtml(t.question)}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 牌阵脉络</div><div class="metric-v">${(t.cards || []).map((c) => `${escHtml(c.name)}(${escHtml(c.orient_text)})`).join(' → ')}</div></div>
      </div>
    `;

    setQuickQuestions([
      '未来这张牌提示的转机，大概会在什么时候显现？',
      '针对现在这张牌的卡点，我本周具体该做什么？',
      '在这件事里，我最容易忽略的隐藏盲区是什么？',
    ]);
  }

  function resetTarotPickStage() {
    state.tarotPicked = [];
    $('t-picked-count').textContent = '0';
    document.querySelectorAll('#tarot-pick-stage .tarot-back-card').forEach((c) => c.classList.remove('picked'));
  }

  async function runTarotDraw() {
    if (state.streaming) return;
    const tMode = getGroupValue('t-mode') || 'spread';
    const needCards = tMode === 'daily' ? 1 : 3;
    const q = $('t-question').value.trim();
    if (tMode !== 'daily' && q.length < 2) {
      warnInput('t-question', '请输入占卜问题');
      return;
    }
    state.streaming = true;
    $('btn-tarot-submit').disabled = true;
    if (state.tarotPicked.length < needCards) {
      const cards = Array.from(document.querySelectorAll('#tarot-pick-stage .tarot-back-card'));
      const romanOrder = ['Ⅰ', 'Ⅱ', 'Ⅲ'];
      const candidates = ['3', '1', '5', '0', '2', '4', '6'].filter((id) => !state.tarotPicked.includes(id));
      while (state.tarotPicked.length < needCards && candidates.length) {
        const nextId = candidates.shift();
        state.tarotPicked.push(nextId);
        const cardEl = cards.find((c) => c.dataset.idx === nextId);
        if (cardEl) {
          const flippedEl = cardEl.querySelector('.tb-flipped');
          if (flippedEl) flippedEl.textContent = romanOrder[state.tarotPicked.length - 1] || '✦';
          cardEl.classList.add('picked');
        }
        if ($('t-picked-count')) $('t-picked-count').textContent = String(state.tarotPicked.length);
        await new Promise((r) => setTimeout(r, 170));
      }
      await new Promise((r) => setTimeout(r, 240));
    }
    const payload = {
      mode: tMode,
      timeframe: getPillValue('t-tf-group'),
      category: getPillValue('t-cat-group'),
      name: $('t-name').value.trim(),
      question: q,
    };

    prepareReadingUI('btn-tarot-submit');
    try {
      await fetchSSE('/api/tarot/draw', payload, {
        tarot: (data) => {
          clearCurrentResults();
          state.currentTarot = data.tarot;
          state.currentContext = data.context;
          renderTarotCardUI(data.tarot);
          $('result-area').scrollIntoView({ behavior: 'smooth', block: 'start' });
        },
        status: (s) => updateAIStatusBar('running', s.message || '大师正在深度解读三张塔罗牌...'),
        reasoning: (d) => appendReasoning(d.text || ''),
        delta: (d) => {
          onWritingStarted();
          state.aiText += d.text || '';
          $('ai-output').innerHTML = renderMarkdown(state.aiText);
          $('ai-char-count').textContent = `正文 ${state.aiText.length} 字`;
          $('btn-export-reading').classList.remove('hidden');
          $('btn-copy-reading').classList.remove('hidden');
        },
        error: (err) => handleStreamError(err),
        done: (d) => {
          if (d && d.ok) {
            $('ai-status').textContent = '解牌完成';
            updateAIStatusBar('done', '韦特塔罗三张牌阵解读完成，支持复制文本或导出高清塔罗签');
            state.chatHistory.push({ role: 'assistant', content: state.aiText });
          }
        },
      });
    } catch (err) {
      $('ai-status').textContent = '抽牌异常';
      updateAIStatusBar('error', '当前网络或推演服务偶发波动，请稍候片刻后重试');
      renderRetryBox('当前网络或推演服务偶发波动，请稍候片刻后点击下方按钮重新推演');
    } finally {
      finishReadingUI('btn-tarot-submit');
    }
  }

  // --- 周易梅花易数起卦 ---
  function renderHexHTML(role, hex, movingLine, isMain) {
    let linesHtml = '';
    for (let i = 5; i >= 0; i--) {
      const isYang = hex.lines[i] === 1;
      const isMove = isMain && movingLine === i + 1;
      linesHtml += isYang
        ? `<div class="yao-line yang ${isMove ? 'moving' : ''}"><span class="yao-seg"></span></div>`
        : `<div class="yao-line yin ${isMove ? 'moving' : ''}"><span class="yao-seg"></span><span class="yao-seg"></span></div>`;
    }
    return `
      <div class="hex-box ${isMain ? 'is-main' : ''}">
        <div class="hex-role">${role}</div>
        <div class="hex-name">${hex.name}</div>
        <div class="hex-lines">${linesHtml}</div>
        <div class="hex-sub">上${hex.upper.name}${hex.upper.elem} · 下${hex.lower.name}${hex.lower.elem}</div>
      </div>
    `;
  }

  function renderDivinationCardUI(d) {
    hideAllSummaryCards();
    $('divination-card').classList.remove('hidden');
    $('div-title').textContent = `${d.main_hex.name} 之 ${d.changed_hex.name}`;
    $('div-meta').textContent = `${d.method_desc} · ${d.divined_at} · ${d.moving_line_str} · ${d.tendency}`;
    $('div-body').innerHTML = `
      <div class="hex-grid">
        ${renderHexHTML('本卦 · 现状', d.main_hex, d.moving_line, true)}
        ${renderHexHTML('互卦 · 过程', d.mutual_hex, d.moving_line, false)}
        ${renderHexHTML('变卦 · 结局', d.changed_hex, d.moving_line, false)}
      </div>
      <div class="hepan-metrics">
        <div class="metric-box"><div class="metric-k">✦ 所问之事</div><div class="metric-v">${escHtml(d.question)}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 体用生克</div><div class="metric-v">体${escHtml(d.ti_gua)} × 用${escHtml(d.yong_gua)} — ${escHtml(d.ti_yong_rel)}</div></div>
      </div>
    `;
    setQuickQuestions([
      '这件事大概在什么时间节点会有明确结果？',
      '如果想让结果更顺利，我最应该主动做什么？',
      '这卦里暗藏的最大变数或坑在哪里？',
    ]);
  }

  async function runDivinationCast() {
    if (state.streaming) return;
    const q = $('d-question').value.trim();
    if (q.length < 2) {
      warnInput('d-question', '请输入所问之事');
      return;
    }
    const mode = getGroupValue('d-mode');
    if (mode === 'number') {
      const n1 = parseInt($('d-num1').value, 10) || 0;
      const n2 = parseInt($('d-num2').value, 10) || 0;
      if (n1 <= 0) {
        warnInput('d-num1', '请输入数一（正整数）');
        return;
      }
      if (n2 <= 0) {
        warnInput('d-num2', '请输入数二（正整数）');
        return;
      }
    }
    state.streaming = true;
    $('btn-divination-submit').disabled = true;
    const coinStage = $('coin-stage');
    if (coinStage) {
      coinStage.classList.remove('is-tossing');
      requestAnimationFrame(() => coinStage.classList.add('is-tossing'));
      await new Promise((r) => setTimeout(r, 900));
    }
    const payload = {
      category: getPillValue('d-cat-group'),
      question: $('d-question').value.trim(),
      mode: getGroupValue('d-mode'),
      num1: parseInt($('d-num1').value, 10) || 0,
      num2: parseInt($('d-num2').value, 10) || 0,
      num3: parseInt($('d-num3').value, 10) || 0,
    };

    prepareReadingUI('btn-divination-submit');
    try {
      await fetchSSE('/api/divination/cast', payload, {
        divination: (data) => {
          clearCurrentResults();
          state.currentDivination = data.divination;
          state.currentContext = data.context;
          renderDivinationCardUI(data.divination);
          $('result-area').scrollIntoView({ behavior: 'smooth', block: 'start' });
        },
        status: (s) => updateAIStatusBar('running', s.message || '大师正在依卦断吉凶...'),
        reasoning: (d) => appendReasoning(d.text || ''),
        delta: (d) => {
          onWritingStarted();
          state.aiText += d.text || '';
          $('ai-output').innerHTML = renderMarkdown(state.aiText);
          $('ai-char-count').textContent = `正文 ${state.aiText.length} 字`;
          $('btn-export-reading').classList.remove('hidden');
          $('btn-copy-reading').classList.remove('hidden');
        },
        error: (err) => handleStreamError(err),
        done: (d) => {
          if (d && d.ok) {
            $('ai-status').textContent = '解卦完成';
            updateAIStatusBar('done', '梅花易数解卦完成，支持复制文本或导出高清长图');
            state.chatHistory.push({ role: 'assistant', content: state.aiText });
          }
        },
      });
    } catch (err) {
      $('ai-status').textContent = '起卦异常';
      updateAIStatusBar('error', '当前网络或推演服务偶发波动，请稍候片刻后重试');
      renderRetryBox('当前网络或推演服务偶发波动，请稍候片刻后点击下方按钮重新推演');
    } finally {
      finishReadingUI('btn-divination-submit');
    }
  }

  // --- 观星灵签抽签 ---
  function renderLotCardUI(lot, question, category) {
    hideAllSummaryCards();
    $('lot-card').classList.remove('hidden');
    $('lot-title').textContent = lot.title;
    $('lot-meta').textContent = `祈福方向：${category || '综合运势'} · 典故：${lot.allusion}`;
    $('lot-body').innerHTML = `
      <div class="lot-banner">
        <div class="lot-level-badge">${lot.level}</div>
        <div class="lot-poem">${lot.poem}</div>
        <div class="lot-allusion">传统解曰：${lot.classic}</div>
      </div>
    `;
    setQuickQuestions([
      '这支签对我的感情/事业具体有什么启示？',
      '抽到这支签，我近期最该避开什么雷区？',
    ]);
  }

  async function runLotDraw() {
    if (state.streaming) return;
    state.streaming = true;
    $('btn-lot-submit').disabled = true;
    const tube = $('lot-tube-wrap');
    const tip = $('lot-ritual-tip');
    if ($('lot-stick-pop')) $('lot-stick-pop').textContent = '灵签';
    if (tube) {
      tube.classList.remove('is-shaking', 'is-popped');
      requestAnimationFrame(() => tube.classList.add('is-shaking'));
      if (tip) tip.textContent = '正在摇动鎏金签筒，静候灵签落下...';
      await new Promise((r) => setTimeout(r, 1020));
      tube.classList.remove('is-shaking');
      tube.classList.add('is-popped');
      if (tip) tip.textContent = '✦ 灵签已落！正在为你展开签诗与大师解签...';
      await new Promise((r) => setTimeout(r, 420));
    }
    const payload = {
      category: getPillValue('l-cat-group'),
      question: $('l-question').value.trim(),
    };

    prepareReadingUI('btn-lot-submit');
    try {
      await fetchSSE('/api/lot/draw', payload, {
        lot: (data) => {
          clearCurrentResults();
          state.currentLot = data.lot;
          if ($('lot-stick-pop') && data.lot && data.lot.level) {
            $('lot-stick-pop').textContent = data.lot.level;
          }
          state.currentLotQuestion = data.question || '';
          state.currentContext = data.context;
          renderLotCardUI(data.lot, data.question, data.category);
          $('result-area').scrollIntoView({ behavior: 'smooth', block: 'start' });
        },
        status: (s) => updateAIStatusBar('running', s.message || '大师正在细解灵签...'),
        reasoning: (d) => appendReasoning(d.text || ''),
        delta: (d) => {
          onWritingStarted();
          state.aiText += d.text || '';
          $('ai-output').innerHTML = renderMarkdown(state.aiText);
          $('ai-char-count').textContent = `正文 ${state.aiText.length} 字`;
          $('btn-export-reading').classList.remove('hidden');
          $('btn-copy-reading').classList.remove('hidden');
        },
        error: (err) => handleStreamError(err),
        done: (d) => {
          if (d && d.ok) {
            $('ai-status').textContent = '解签完成';
            updateAIStatusBar('done', '观星灵签解读完成，支持复制文本或导出高清长图');
            state.chatHistory.push({ role: 'assistant', content: state.aiText });
          }
        },
      });
    } catch (err) {
      $('ai-status').textContent = '抽签异常';
      updateAIStatusBar('error', '当前网络或推演服务偶发波动，请稍候片刻后重试');
      renderRetryBox('当前网络或推演服务偶发波动，请稍候片刻后点击下方按钮重新推演');
    } finally {
      finishReadingUI('btn-lot-submit');
    }
  }

  // --- 答案之书（翻页动画 + 即时神谕 + 按需 AI 深解）---
  async function runAnswerBook() {
    if (state.streaming) return;
    const btn = $('btn-answer-submit');
    const book = $('mystic-book');
    const tip = $('ans-ritual-tip');
    btn.disabled = true;
    if ($('book-page-no')) $('book-page-no').textContent = '观星神谕';
    if ($('book-page-text')) $('book-page-text').textContent = '感应中…';
    if (book) {
      book.classList.remove('is-opening');
      requestAnimationFrame(() => book.classList.add('is-opening'));
    }
    if (tip) tip.textContent = '正在感应此刻心念，翻开命运之页...';

    try {
      const [resp] = await Promise.all([
        fetch('/api/fun/answer-book', {
          method: 'POST',
          headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
          body: JSON.stringify({ question: $('ans-question').value.trim() }),
        }),
        new Promise((r) => setTimeout(r, 750)),
      ]);
      const data = await resp.json();
      if (!resp.ok || !data.answer) throw new Error(data.error || '翻页失败');
      state.currentAnswer = data.answer;
      state.currentContext = data.context;
      if ($('book-page-no')) $('book-page-no').textContent = `第 ${data.answer.no} 页`;
      if ($('book-page-text')) $('book-page-text').textContent = data.answer.answer;
      $('ans-tone-badge').textContent = data.answer.tone || '神谕';
      $('ans-meta').textContent = `第 ${data.answer.no} 页 · ${data.answer.drawn_at}`;
      $('ans-main-text').textContent = `「 ${data.answer.answer} 」`;
      $('ans-sub-text').textContent = data.answer.sub_text || '';
      $('answer-result-box').classList.remove('hidden');
      if (tip) tip.textContent = '✦ 答案已显现，可保存古风签图或请大师深度破译';
    } catch (_) {
      if (tip) tip.textContent = '网络偶发波动，请再点一次翻开答案之书';
    } finally {
      btn.disabled = false;
    }
  }

  async function runAnswerBookAI() {
    if (state.streaming || !state.currentAnswer) return;
    hideAllSummaryCards();
    prepareReadingUI('btn-answer-ai');
    try {
      await fetchSSE('/api/fun/answer-book/interpret', state.currentAnswer, {
        answer_book: (data) => {
          state.currentContext = data.context;
          setQuickQuestions([
            '这句神谕对我目前最具体的行动提醒是什么？',
            '如果我按这个方向走，近期需要注意什么？',
          ]);
          $('result-area').scrollIntoView({ behavior: 'smooth', block: 'start' });
        },
        status: (s) => updateAIStatusBar('running', s.message || '大师正在深度破译神谕...'),
        reasoning: (d) => appendReasoning(d.text || ''),
        delta: (d) => {
          onWritingStarted();
          state.aiText += d.text || '';
          $('ai-output').innerHTML = renderMarkdown(state.aiText);
          $('ai-char-count').textContent = `正文 ${state.aiText.length} 字`;
          $('btn-export-reading').classList.remove('hidden');
          $('btn-copy-reading').classList.remove('hidden');
        },
        error: (err) => handleStreamError(err),
        done: (d) => {
          if (d && d.ok) {
            $('ai-status').textContent = '破译完成';
            updateAIStatusBar('done', '答案之书深解已完成，支持复制文本或导出长图');
            state.chatHistory.push({ role: 'assistant', content: state.aiText });
          }
        },
      });
    } catch (_) {
      $('ai-status').textContent = '解读异常';
      updateAIStatusBar('error', '当前网络或推演服务偶发波动，请稍候片刻后重试');
      renderRetryBox('当前网络或推演服务偶发波动，请稍候片刻后点击下方按钮重新推演');
    } finally {
      finishReadingUI('btn-answer-ai');
    }
  }

  // --- 今日好运盲盒（零输入秒拆开盒动画）---
  async function runBlindBox() {
    const btn = $('btn-blindbox-submit');
    const boxEl = $('gift-box');
    const tip = $('bb-ritual-tip');
    btn.disabled = true;
    if ($('gift-pop-word')) $('gift-pop-word').textContent = '✦';
    if (boxEl) {
      boxEl.classList.remove('is-opening', 'is-opened');
      requestAnimationFrame(() => boxEl.classList.add('is-opening'));
    }
    if (tip) tip.textContent = '正在拆开今日专属好运盲盒...';

    try {
      const [resp] = await Promise.all([
        fetch('/api/fun/blindbox', {
          method: 'POST',
          headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
          body: '{}',
        }),
        new Promise((r) => setTimeout(r, 620)),
      ]);
      const data = await resp.json();
      if (!resp.ok || !data.blindbox) throw new Error(data.error || '开盒失败');
      if (boxEl) {
        boxEl.classList.remove('is-opening');
        boxEl.classList.add('is-opened');
      }
      const b = data.blindbox;
      state.currentBlindBox = b;
      if ($('gift-pop-word')) $('gift-pop-word').textContent = b.keyword || '顺风';
      $('bb-date').textContent = `${b.date} · 今日专属盲盒`;
      $('bb-keyword').textContent = b.keyword;
      $('bb-title').textContent = `✦ ${b.title}`;
      $('bb-score').textContent = String(b.lucky_score);
      $('bb-grid').innerHTML = `
        <div class="metric-box"><div class="metric-k">✦ 今日宜</div><div class="metric-v">${escHtml(b.suitable)}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 今日忌</div><div class="metric-v">${escHtml(b.avoid)}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 开运穿搭色</div><div class="metric-v">${escHtml(b.lucky_color)}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 今日宜吃</div><div class="metric-v">${escHtml(b.lucky_food)}</div></div>
        <div class="metric-box" style="grid-column:1/-1;"><div class="metric-k">✦ 开运 BGM</div><div class="metric-v">${escHtml(b.lucky_music)}</div></div>
      `;
      $('bb-quote').textContent = `「 ${b.quote} 」`;
      $('blindbox-result-box').classList.remove('hidden');
      const streak = recordBlindBoxStreak();
      state.blindBoxStreak = streak;
      renderBlindBoxStreak();
      if (tip) tip.textContent = streak >= 7
        ? `✦ 连续打卡第 ${streak} 天！已解锁「鎏金大吉」限定盲盒签框`
        : `✦ 今日好运已送达（已连续接好运 ${streak} 天，满 7 天解锁限定签框）`;
    } catch (_) {
      if (tip) tip.textContent = '网络偶发波动，请再点一次拆盲盒';
    } finally {
      btn.disabled = false;
    }
  }

  // --- 周公解梦 · 梦境破译 ---
  function renderDreamCardUI(d) {
    hideAllSummaryCards();
    $('dream-card').classList.remove('hidden');
    $('dream-title').textContent = `${d.name || '有缘人'} 的梦境手账`;
    $('dream-meta').textContent = `醒来情绪：${d.mood || '奇幻难忘'} · 记录时间 ${d.drawn_at || ''}`;
    $('dream-body').innerHTML = `
      <div class="hepan-metrics">
        <div class="metric-box" style="grid-column:1/-1;"><div class="metric-k">🌙 梦境片段</div><div class="metric-v">${escHtml(d.content)}</div></div>
      </div>
    `;
    setQuickQuestions([
      '这个梦是在提醒我近期现实里需要注意什么？',
      '为什么我最近会反复梦到类似的人或场景？',
    ]);
  }

  async function runDreamAnalyze() {
    if (state.streaming) return;
    const content = $('dr-content').value.trim();
    if (content.length < 4) {
      warnInput('dr-content', '请描述梦境片段（至少 4 字）');
      return;
    }
    const payload = {
      name: $('dr-name').value.trim(),
      mood: getPillValue('dr-mood-group'),
      content,
    };

    prepareReadingUI('btn-dream-submit');
    try {
      await fetchSSE('/api/fun/dream', payload, {
        dream: (data) => {
          clearCurrentResults();
          state.currentDream = data.dream;
          state.currentContext = data.context;
          renderDreamCardUI(data.dream);
          $('result-area').scrollIntoView({ behavior: 'smooth', block: 'start' });
        },
        status: (s) => updateAIStatusBar('running', s.message || '大师正在破译梦境意象...'),
        reasoning: (d) => appendReasoning(d.text || ''),
        delta: (d) => {
          onWritingStarted();
          state.aiText += d.text || '';
          $('ai-output').innerHTML = renderMarkdown(state.aiText);
          $('ai-char-count').textContent = `正文 ${state.aiText.length} 字`;
          $('btn-export-reading').classList.remove('hidden');
          $('btn-copy-reading').classList.remove('hidden');
        },
        error: (err) => handleStreamError(err),
        done: (d) => {
          if (d && d.ok) {
            $('ai-status').textContent = '解梦完成';
            updateAIStatusBar('done', '周公解梦破译完成，支持复制文本或导出梦境手账签');
            state.chatHistory.push({ role: 'assistant', content: state.aiText });
          }
        },
      });
    } catch (_) {
      $('ai-status').textContent = '解梦异常';
      updateAIStatusBar('error', '当前网络或推演服务偶发波动，请稍候片刻后重试');
      renderRetryBox('当前网络或推演服务偶发波动，请稍候片刻后点击下方按钮重新推演');
    } finally {
      finishReadingUI('btn-dream-submit');
    }
  }

  // --- 四大轻量高趣味测算（纯后端秒出 + 按需大师深解）---
  async function runNumberAnalyze() {
    const mode = getGroupValue('num-mode') || 'single';
    const cat = getPillValue('num-cat-group');
    const wishElem = getPillValue('num-wish-group');
    const btn = $('btn-number-submit');

    if (mode === 'compare') {
      const vals = ['num-cmp-1', 'num-cmp-2', 'num-cmp-3', 'num-cmp-4']
        .map((id) => ($(id) ? $(id).value.trim() : ''))
        .filter(Boolean);
      if (vals.length < 2) {
        warnInput('num-cmp-1', '请至少输入 2 个候选号码进行 PK');
        return;
      }
      btn.disabled = true;
      try {
        const resp = await fetch('/api/fun/number-compare', {
          method: 'POST',
          headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
          body: JSON.stringify({ category: cat, values: vals, wish_elem: wishElem }),
        });
        const data = await resp.json();
        if (!resp.ok || !data.result) {
          showAppToast(data.error || '对比失败');
          return;
        }
        const r = data.result;
        const best = r.best;
        state.currentNumberKind = 'number_compare';
        state.currentNumber = best;
        state.currentNumberCompare = r;
        state.currentContext = r.context;
        $('num-res-meta').textContent = `多号 PK 选优 · ${r.cat_label}（共 ${r.items.length} 个候选）`;
        $('num-res-val').textContent = `首选：${best.value}`;
        $('num-res-shuli').textContent = `第 ${best.shuli_num} 数「${best.shuli_title}」· 属${best.element}`;
        $('num-res-score').textContent = String(best.score);
        $('num-res-level').textContent = '推荐首选';
        const rankHtml = r.items.map((it, i) => `
          <div class="metric-box ${i === 0 ? 'metric-best' : ''}">
            <div class="metric-k">${i === 0 ? '★ 首选第 1 名' : `第 ${i + 1} 名`} · ${escHtml(it.level)}</div>
            <div class="metric-v"><strong>${escHtml(it.value)}</strong>（${it.score} 分 · 属${escHtml(it.element)} · 第${it.shuli_num}数「${escHtml(it.shuli_title)}」）${it.wish_match ? `<br/><span style="color:var(--gold-bright);font-size:12px;">${escHtml(it.wish_match)}</span>` : ''}</div>
          </div>
        `).join('');
        $('num-res-grid').innerHTML = rankHtml;
        $('num-res-advice').textContent = `「 ${r.summary} 」`;
        $('number-result-box').classList.remove('hidden');
      } catch (_) {
        showAppToast('网络波动，请重试');
      } finally {
        btn.disabled = false;
      }
      return;
    }

    const val = $('num-value').value.trim();
    if (!val) {
      warnInput('num-value', '请输入号码');
      return;
    }
    btn.disabled = true;
    try {
      const resp = await fetch('/api/fun/number', {
        method: 'POST',
        headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
        body: JSON.stringify({ category: cat, value: val, wish_elem: wishElem }),
      });
      const data = await resp.json();
      if (!resp.ok || !data.result) {
        showAppToast(data.error || '测算失败');
        return;
      }
      const r = data.result;
      state.currentNumberKind = 'number';
      state.currentNumber = r;
      state.currentNumberCompare = null;
      state.currentContext = r.context;
      $('num-res-meta').textContent = `${r.cat_label} · 河图五行属${r.element}`;
      $('num-res-val').textContent = r.value;
      $('num-res-shuli').textContent = `第 ${r.shuli_num} 数「${r.shuli_title}」`;
      $('num-res-score').textContent = String(r.score);
      $('num-res-level').textContent = r.level;
      $('num-res-grid').innerHTML = `
        <div class="metric-box"><div class="metric-k">✦ 81 数理释义</div><div class="metric-v">${escHtml(r.shuli_desc)}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 五行气场</div><div class="metric-v">属${escHtml(r.element)} · ${escHtml(r.element_desc)}</div></div>
        ${r.wish_match ? `<div class="metric-box" style="grid-column:1/-1;"><div class="metric-k">✦ 喜用五行契合</div><div class="metric-v" style="color:var(--gold-bright);">${escHtml(r.wish_match)}</div></div>` : ''}
        <div class="metric-box" style="grid-column:1/-1;"><div class="metric-k">✦ 数字能量磁场</div><div class="metric-v">${(r.energies || []).map(escHtml).join(' ｜ ')}</div></div>
      `;
      $('num-res-advice').textContent = `「 ${r.advice} 」`;
      $('number-result-box').classList.remove('hidden');
    } catch (_) {
      showAppToast('网络波动，请重试');
    } finally {
      btn.disabled = false;
    }
  }

  async function runNameScore() {
    const name = $('ns-name').value.trim();
    if (name.length < 2) {
      warnInput('ns-name', '请输入 2~6 字姓名');
      return;
    }
    const btn = $('btn-ns-submit');
    btn.disabled = true;
    try {
      const resp = await fetch('/api/fun/name-score', {
        method: 'POST',
        headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
        body: JSON.stringify({ name, gender: getGroupValue('ns-gender') || 'female' }),
      });
      const data = await resp.json();
      if (!resp.ok || !data.result) {
        showAppToast(data.error || '测分失败');
        return;
      }
      const r = data.result;
      state.currentNameScore = r;
      state.currentContext = r.context;
      $('ns-res-sancai').textContent = `三才配置：${r.sancai} · ${r.gender}`;
      $('ns-res-name').textContent = r.name;
      $('ns-res-level').textContent = `✦ ${r.level}`;
      $('ns-res-score').textContent = String(r.score);
      const gridText = (r.grids || []).map((g) => `${g.label} ${g.num}(${g.element}·${g.level})`).join(' ｜ ');
      $('ns-res-grid').innerHTML = `
        <div class="metric-box"><div class="metric-k">✦ 事业 / 感情 / 人缘</div><div class="metric-v">事业 ${r.career_score} ｜ 感情 ${r.love_score} ｜ 人缘 ${r.social_score}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 三才生克</div><div class="metric-v">${escHtml(r.sancai_desc)}</div></div>
        <div class="metric-box" style="grid-column:1/-1;"><div class="metric-k">✦ 五格剖象</div><div class="metric-v">${escHtml(gridText)}</div></div>
      `;
      $('ns-res-summary').textContent = `「 ${r.summary} 」`;
      $('ns-result-box').classList.remove('hidden');
    } catch (_) {
      showAppToast('网络波动，请重试');
    } finally {
      btn.disabled = false;
    }
  }

  async function runNameMatch() {
    const a = $('nm-a').value.trim();
    const b = $('nm-b').value.trim();
    if (a.length < 2) {
      warnInput('nm-a', '请填写第一位姓名');
      return;
    }
    if (b.length < 2) {
      warnInput('nm-b', '请填写对方姓名');
      return;
    }
    if (a === b) {
      warnInput('nm-b', '双方姓名相同，请核对');
      return;
    }
    const btn = $('btn-nm-submit');
    btn.disabled = true;
    try {
      const resp = await fetch('/api/fun/name-match', {
        method: 'POST',
        headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
        body: JSON.stringify({ name_a: a, name_b: b, relation: getPillValue('nm-rel-group') }),
      });
      const data = await resp.json();
      if (!resp.ok || !data.result) {
        showAppToast(data.error || '速配失败');
        return;
      }
      const r = data.result;
      state.currentNameMatch = r;
      state.currentContext = r.context;
      $('nm-res-rel').textContent = `当前关系：${r.relation}`;
      $('nm-res-pair').textContent = `${r.name_a} × ${r.name_b}`;
      $('nm-res-type').textContent = `✦ ${r.match_type}`;
      $('nm-res-score').textContent = String(r.score);
      $('nm-res-grid').innerHTML = `
        <div class="metric-box"><div class="metric-k">✦ 数理五行</div><div class="metric-v">${escHtml(r.elem_pair)}</div></div>
        <div class="metric-box"><div class="metric-k">✦ 默契亮点</div><div class="metric-v">${escHtml(r.highlight)}</div></div>
      `;
      if ($('nm-fun-meters')) {
        const sweet = r.sweet_score || 88;
        const quarrel = r.quarrel_score || 24;
        const spoil = r.spoil_text || '双向偏宠 · 默契平衡';
        $('nm-fun-meters').innerHTML = `
          <div class="nm-meter-row">
            <span class="nm-meter-lbl">✦ 甜蜜度</span>
            <div class="nm-meter-bar"><span style="width:${sweet}%;"></span></div>
            <span class="nm-meter-val">${sweet}%</span>
          </div>
          <div class="nm-meter-row">
            <span class="nm-meter-lbl">✦ 吵架指数</span>
            <div class="nm-meter-bar warn"><span style="width:${quarrel}%;"></span></div>
            <span class="nm-meter-val">${quarrel}%</span>
          </div>
          <div class="nm-spoil-tag">◈ 偏宠倾向：${escHtml(spoil)}</div>
        `;
      }
      $('nm-res-advice').textContent = `「 ${r.advice} 」`;
      $('nm-result-box').classList.remove('hidden');
    } catch (_) {
      showAppToast('网络波动，请重试');
    } finally {
      btn.disabled = false;
    }
  }

  async function runStarXiu() {
    const mode = getGroupValue('xiu-mode') || 'single';
    const name = $('xiu-name').value.trim();
    if (!name) {
      warnInput('xiu-name', '请填写姓名');
      return;
    }
    const btn = $('btn-xiu-submit');

    if (mode === 'relation') {
      const nameB = $('xiu-b-name').value.trim();
      if (!nameB) {
        warnInput('xiu-b-name', '请填写对方姓名');
        return;
      }
      btn.disabled = true;
      try {
        const resp = await fetch('/api/fun/xiu-relation', {
          method: 'POST',
          headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
          body: JSON.stringify({
            name_a: name,
            year_a: parseInt($('xiu-year').value, 10),
            month_a: parseInt($('xiu-month').value, 10),
            day_a: parseInt($('xiu-day').value, 10),
            name_b: nameB,
            year_b: parseInt($('xiu-b-year').value, 10),
            month_b: parseInt($('xiu-b-month').value, 10),
            day_b: parseInt($('xiu-b-day').value, 10),
          }),
        });
        const data = await resp.json();
        if (!resp.ok || !data.result) {
          showAppToast(data.error || '宿曜测算失败');
          return;
        }
        const r = data.result;
        state.currentXiuKind = 'xiu_relation';
        state.currentXiuRelation = r;
        state.currentStarXiu = null;
        state.currentContext = r.context;
        $('xiu-res-palace').textContent = `${r.person_a.name}（${r.person_a.xiu.name}） × ${r.person_b.name}（${r.person_b.xiu.name}）`;
        $('xiu-res-name').textContent = `${r.distance}${r.relation_type}`;
        $('xiu-res-keys').textContent = `✦ ${r.headline}`;
        $('xiu-res-beast').textContent = String(r.score);
        $('xiu-res-elem').textContent = '宿曜契合分';
        $('xiu-res-grid').innerHTML = `
          <div class="metric-box"><div class="metric-k">✦ 宿曜角色</div><div class="metric-v">${escHtml(r.role_detail)}</div></div>
          <div class="metric-box"><div class="metric-k">✦ 双方四象</div><div class="metric-v">${escHtml(r.person_a.xiu.palace)} × ${escHtml(r.person_b.xiu.palace)}</div></div>
          <div class="metric-box" style="grid-column:1/-1;"><div class="metric-k">✦ 相处化学反应</div><div class="metric-v">${escHtml(r.desc)}</div></div>
        `;
        $('xiu-res-tip').textContent = `「 ${r.advice} 」`;
        $('xiu-result-box').classList.remove('hidden');
      } catch (_) {
        showAppToast('网络波动，请重试');
      } finally {
        btn.disabled = false;
      }
      return;
    }

    btn.disabled = true;
    try {
      const resp = await fetch('/api/fun/star-xiu', {
        method: 'POST',
        headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
        body: JSON.stringify({
          name,
          year: parseInt($('xiu-year').value, 10),
          month: parseInt($('xiu-month').value, 10),
          day: parseInt($('xiu-day').value, 10),
        }),
      });
      const data = await resp.json();
      if (!resp.ok || !data.result) {
        showAppToast(data.error || '测算失败');
        return;
      }
      const r = data.result;
      state.currentXiuKind = 'star_xiu';
      state.currentStarXiu = r;
      state.currentXiuRelation = null;
      state.currentContext = r.context;
      $('xiu-res-palace').textContent = `${r.name} · ${r.solar_date} · ${r.xiu.palace}`;
      $('xiu-res-name').textContent = r.xiu.name;
      $('xiu-res-keys').textContent = `✦ ${r.xiu.keywords}`;
      $('xiu-res-beast').textContent = r.xiu.beast;
      $('xiu-res-elem').textContent = `属${r.xiu.element}`;
      $('xiu-res-grid').innerHTML = `
        <div class="metric-box" style="grid-column:1/-1;"><div class="metric-k">✦ 灵魂底色</div><div class="metric-v">${escHtml(r.xiu.soul_desc)}</div></div>
      `;
      $('xiu-res-tip').textContent = `「 ${r.xiu.lucky_tip} 」`;
      $('xiu-result-box').classList.remove('hidden');
    } catch (_) {
      showAppToast('网络波动，请重试');
    } finally {
      btn.disabled = false;
    }
  }

  async function runExtraFunDeep(kind, btnId) {
    if (state.streaming) return;
    let ctx = '', summary = '', profile = {};
    if (kind === 'number_compare' && state.currentNumberCompare) {
      ctx = state.currentNumberCompare.context;
      summary = `多号选优 首选 ${state.currentNumberCompare.best.value}`;
    } else if (kind === 'number' && state.currentNumber) {
      ctx = state.currentNumber.context;
      summary = `${state.currentNumber.cat_label} ${state.currentNumber.value}`;
    } else if (kind === 'name_score' && state.currentNameScore) {
      ctx = state.currentNameScore.context;
      summary = `姓名深解 ${state.currentNameScore.name}`;
      profile = { user_name: state.currentNameScore.name, user_gender: state.currentNameScore.gender };
    } else if (kind === 'name_match' && state.currentNameMatch) {
      ctx = state.currentNameMatch.context;
      summary = `${state.currentNameMatch.name_a} × ${state.currentNameMatch.name_b}`;
      profile = { user_name: summary };
    } else if (kind === 'xiu_relation' && state.currentXiuRelation) {
      ctx = state.currentXiuRelation.context;
      summary = `${state.currentXiuRelation.person_a.name} × ${state.currentXiuRelation.person_b.name} · ${state.currentXiuRelation.relation_type}`;
      profile = { user_name: `${state.currentXiuRelation.person_a.name} × ${state.currentXiuRelation.person_b.name}` };
    } else if (kind === 'star_xiu' && state.currentStarXiu) {
      ctx = state.currentStarXiu.context;
      summary = `${state.currentStarXiu.name} · ${state.currentStarXiu.xiu.name}`;
      profile = { user_name: state.currentStarXiu.name, birth_solar: state.currentStarXiu.solar_date };
    }
    if (!ctx) return;
    hideAllSummaryCards();
    prepareReadingUI(btnId);
    try {
      await fetchSSE('/api/fun/deep-interpret', { kind, context: ctx, summary, profile }, {
        fun_deep: (data) => {
          state.currentContext = data.context;
          setQuickQuestions(['结合这个结果，近期最值得我把握的机会是什么？', '日常有哪些简单易行的增运小习惯？']);
          $('result-area').scrollIntoView({ behavior: 'smooth', block: 'start' });
        },
        status: (s) => updateAIStatusBar('running', s.message || '大师正在深度点评...'),
        reasoning: (d) => appendReasoning(d.text || ''),
        delta: (d) => {
          onWritingStarted();
          state.aiText += d.text || '';
          $('ai-output').innerHTML = renderMarkdown(state.aiText);
          $('ai-char-count').textContent = `正文 ${state.aiText.length} 字`;
          $('btn-export-reading').classList.remove('hidden');
          $('btn-copy-reading').classList.remove('hidden');
        },
        error: (err) => handleStreamError(err),
        done: (d) => {
          if (d && d.ok) {
            $('ai-status').textContent = '解读完成';
            updateAIStatusBar('done', '大师深度点评已完成，支持复制或导出长图');
            state.chatHistory.push({ role: 'assistant', content: state.aiText });
          }
        },
      });
    } catch (_) {
      $('ai-status').textContent = '解读异常';
      updateAIStatusBar('error', '当前网络或推演服务偶发波动，请稍候片刻后重试');
      renderRetryBox('当前网络或推演服务偶发波动，请稍候片刻后点击下方按钮重新推演');
    } finally {
      finishReadingUI(btnId);
    }
  }

  // --- 💌 邀 TA 合盘（零登录 URL 分享邀请链接）---
  function encodeInvite(obj) {
    try {
      const json = JSON.stringify(obj);
      return btoa(unescape(encodeURIComponent(json))).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
    } catch (_) {
      return '';
    }
  }

  function decodeInvite(str) {
    try {
      let s = str.replace(/-/g, '+').replace(/_/g, '/');
      while (s.length % 4) s += '=';
      return JSON.parse(decodeURIComponent(escape(atob(s))));
    } catch (_) {
      return null;
    }
  }

  function copyHepanInviteLink() {
    const nameA = $('a-name').value.trim();
    if (!nameA) {
      warnInput('a-name', '请先填写第一位姓名，再生成邀请链接');
      return;
    }
    const info = {
      t: 'hepan',
      n: nameA,
      g: getGroupValue('a-gender') || 'female',
      c: getGroupValue('a-cal') || 'solar',
      y: parseInt($('a-year').value, 10),
      m: parseInt($('a-month').value, 10),
      d: parseInt($('a-day').value, 10),
      h: parseInt($('a-hour').value, 10),
      r: getPillValue('h-relation-group') || '暧昧升温',
    };
    const code = encodeInvite(info);
    if (!code) return;
    const url = `${window.location.origin}/?invite=${code}&from=invite`;
    copyPlainText(`我在观星阁填好了我的八字，点开只需填你的生日，一秒测测咱俩的缘分契合度 ✨ ${url}`, $('btn-invite-hepan'));
    showAppToast('已复制专属邀请链接，快发给 TA 吧', false);
  }

  function copyConMatchInviteLink() {
    const nameA = $('cm-a-name').value.trim();
    if (!nameA) {
      warnInput('cm-a-name', '请先填写第一位姓名，再生成邀请链接');
      return;
    }
    const info = {
      t: 'con',
      n: nameA,
      g: getGroupValue('cm-a-gender') || 'female',
      y: parseInt($('cm-a-year').value, 10),
      m: parseInt($('cm-a-month').value, 10),
      d: parseInt($('cm-a-day').value, 10),
      s: $('c-match-a').value || 'leo',
      r: getPillValue('c-rel-group') || '暧昧心动',
    };
    const code = encodeInvite(info);
    if (!code) return;
    const url = `${window.location.origin}/?invite=${code}&from=invite`;
    copyPlainText(`我在观星阁选好了我的星座，点开填你的生日/星座，测测咱俩的星盘契合度 ✨ ${url}`, $('btn-invite-conmatch'));
    showAppToast('已复制专属邀请链接，快发给 TA 吧', false);
  }

  function applyInviteFromURL() {
    try {
      const params = new URLSearchParams(window.location.search);
      const raw = params.get('invite');
      if (!raw) return;
      const info = decodeInvite(raw);
      if (!info || !info.t) return;

      document.querySelectorAll('.mode-tab').forEach((b) => {
        const active = b.dataset.cat === 'hepan';
        b.classList.toggle('active', active);
        b.setAttribute('aria-selected', active ? 'true' : 'false');
      });

      if (info.t === 'hepan') {
        renderSubTabs('hepan', 'hepan');
        if (info.n) $('a-name').value = info.n;
        if (info.g) setGroupValue('a-gender', info.g);
        if (info.c) setGroupValue('a-cal', info.c);
        if (info.y) $('a-year').value = String(info.y);
        if (info.m) $('a-month').value = String(info.m);
        if (info.d) $('a-day').value = String(info.d);
        if (typeof info.h === 'number') $('a-hour').value = String(info.h);
        if (info.r) {
          document.querySelectorAll('#h-relation-group .pill').forEach((p) => p.classList.toggle('active', p.dataset.value === info.r));
        }
        syncAllCustomSelects();
        $('invite-banner-text').textContent = `💌 「${info.n || '好友'}」邀请你一起测八字缘分合盘！已自动填好 TA 的资料，只需填写下方「第二位」你的生日即可开测`;
        $('invite-banner').classList.remove('hidden');
      } else if (info.t === 'con') {
        renderSubTabs('hepan', 'constellation_match');
        if (info.n) $('cm-a-name').value = info.n;
        if (info.g) setGroupValue('cm-a-gender', info.g);
        if (info.y) $('cm-a-year').value = String(info.y);
        if (info.m) $('cm-a-month').value = String(info.m);
        if (info.d) $('cm-a-day').value = String(info.d);
        if (info.s) $('c-match-a').value = info.s;
        if (info.r) {
          document.querySelectorAll('#c-rel-group .pill').forEach((p) => p.classList.toggle('active', p.dataset.value === info.r));
        }
        syncAllCustomSelects();
        $('invite-banner-text').textContent = `💌 「${info.n || '好友'}」邀请你一起测双人星座配对！已自动填好 TA 的星座，只需填写「第二位」你的信息即可开测`;
        $('invite-banner').classList.remove('hidden');
      }
    } catch (_) {}
  }

  // --- 📅 首页「我的今日星运」常驻小卡片 ---
  async function initHomeDailyBar() {
    try {
      const list = loadHistory();
      if (!list || !list.length || !list[0].req) return;
      const req = list[0].req;
      const resp = await fetch('/api/bazi/daily', {
        method: 'POST',
        headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
        body: JSON.stringify(req),
      });
      if (!resp.ok) return;
      const data = await resp.json();
      if (!data.chart || !data.daily) return;
      state.homeDailyChart = data.chart;
      state.homeDailyData = data.daily;
      const suit = (data.daily.suitable || []).slice(0, 2).join(' / ');
      $('hd-title').textContent = `${data.chart.name} · 今日星运 ${data.daily.score} 分（${data.daily.today_ganzhi}日）`;
      $('hd-sub').textContent = `宜：${suit || '顺势而为'} · 开运穿搭：${data.daily.lucky_color || '鎏金暖杏'}`;
      $('home-daily-bar').classList.remove('hidden');
    } catch (_) {}
  }

  // --- 📱 手机物理摇一摇抽签 / 拆盲盒 ---
  function initShakeToDraw() {
    if (typeof window.DeviceMotionEvent === 'undefined') return;
    let lastShake = 0;
    window.addEventListener('devicemotion', (e) => {
      if (state.streaming) return;
      if (state.mode !== 'lot' && state.mode !== 'blindbox') return;
      const acc = e.accelerationIncludingGravity;
      if (!acc) return;
      const mag = Math.abs(acc.x || 0) + Math.abs(acc.y || 0) + Math.abs(acc.z || 0);
      const now = Date.now();
      if (mag > 32 && now - lastShake > 2600) {
        lastShake = now;
        if (state.mode === 'lot') runLotDraw();
        else if (state.mode === 'blindbox') runBlindBox();
      }
    });
  }

  // --- 结合喜用神的姓名 / 艺名建议 ---
  async function runNamingReading() {
    if (state.streaming || !state.lastPersonalReq) return;
    state.streaming = true;
    state.namingText = '';
    $('btn-run-naming').disabled = true;
    $('btn-copy-naming').classList.add('hidden');
    $('btn-export-naming').classList.add('hidden');

    const out = $('naming-output');
    out.classList.remove('hidden');
    out.innerHTML = '<p style="color:#a89f8d">大师正在结合八字喜用神推敲佳名，请稍候...</p>';

    try {
      await fetchSSE('/api/bazi/naming', {
        chart: state.lastPersonalReq,
        mode: getPillValue('naming-mode-group'),
        surname: $('naming-surname').value.trim(),
        style: $('naming-style').value,
        char_count: $('naming-char-count') ? $('naming-char-count').value : '',
        avoid_chars: $('naming-avoid') ? $('naming-avoid').value.trim() : '',
      }, {
        status: (s) => {
          if (!state.namingText) {
            out.innerHTML = `<p style="color:#a89f8d">${s.message || '大师正在推敲佳名...'}</p>`;
          }
        },
        delta: (d) => {
          state.namingText += d.text || '';
          out.innerHTML = renderMarkdown(state.namingText);
          $('btn-copy-naming').classList.remove('hidden');
          $('btn-export-naming').classList.remove('hidden');
        },
        error: (err) => {
          out.innerHTML = `<p style="color:#f06a5a">${err.message || '生成失败，请检查大模型配置'}</p>`;
        },
        done: () => {},
      });
    } catch (err) {
      out.innerHTML = `<p style="color:#f06a5a">${err.message}</p>`;
    } finally {
      state.streaming = false;
      $('btn-run-naming').disabled = false;
    }
  }

  async function sendFollowup(question) {
    if (!state.currentContext) return;
    state.streaming = true;
    $('btn-chat-send').disabled = true;

    const container = $('chat-messages');
    const userBubble = document.createElement('div');
    userBubble.className = 'chat-bubble user';
    userBubble.textContent = question;
    container.appendChild(userBubble);

    const botBubble = document.createElement('div');
    botBubble.className = 'chat-bubble assistant markdown-body';
    const bodyWrap = document.createElement('div');
    bodyWrap.innerHTML = '<p style="color:#a89f8d">正在连接观星大模型推演中，请稍候...</p>';
    botBubble.appendChild(bodyWrap);
    container.appendChild(botBubble);
    botBubble.scrollIntoView({ behavior: 'smooth', block: 'end' });

    let reply = '';
    const startMs = Date.now();
    const qaTimer = setInterval(() => {
      if (!reply) {
        const sec = Math.floor((Date.now() - startMs) / 1000);
        bodyWrap.innerHTML = `<p style="color:#a89f8d">大师正在观象思索中（已等待 ${sec} 秒）...</p>`;
      }
    }, 1000);

    let chatProfile = {};
    if (state.currentChart) {
      chatProfile = {
        user_name: state.currentChart.name,
        user_gender: state.currentChart.gender,
        birth_solar: state.currentChart.solar_date,
        birth_lunar: state.currentChart.lunar_date,
        zodiac: state.currentChart.zodiac,
      };
    } else if (state.currentHepan) {
      const a = state.currentHepan.person_a;
      const b = state.currentHepan.person_b;
      chatProfile = {
        user_name: `${a.name} × ${b.name}`,
        user_gender: `${a.gender} × ${b.gender}`,
        birth_solar: `${a.solar_date} | ${b.solar_date}`,
        birth_lunar: `${a.lunar_date} | ${b.lunar_date}`,
        zodiac: `${a.zodiac} × ${b.zodiac}`,
      };
    } else if (state.currentConstellation) {
      const r = state.currentConstellation;
      if (r.mode === 'match' && r.sign_b) {
        chatProfile = {
          user_name: `${r.name} × ${r.name_b}`,
          user_gender: `${r.gender} × ${r.gender_b}`,
          birth_solar: [r.birth_solar, r.birth_solar_b].filter(Boolean).join(' | '),
          birth_lunar: [r.birth_lunar, r.birth_lunar_b].filter(Boolean).join(' | '),
          zodiac: [r.zodiac, r.zodiac_b].filter(Boolean).join(' × '),
        };
      } else {
        chatProfile = {
          user_name: r.name,
          user_gender: r.gender,
          birth_solar: r.birth_solar || `${r.sign.name} (${r.sign.date_range})`,
          birth_lunar: r.birth_lunar || '',
          zodiac: r.zodiac || '',
        };
      }
    } else if (state.currentTarot) {
      chatProfile = {
        user_name: state.currentTarot.name || '',
      };
    } else if (state.currentDream) {
      chatProfile = {
        user_name: state.currentDream.name || '',
      };
    }

    try {
      await fetchSSE('/api/chat', {
        context: state.currentContext,
        history: state.chatHistory,
        question,
        profile: chatProfile,
      }, {
        status: (s) => {
          if (!reply) {
            bodyWrap.innerHTML = `<p style="color:#a89f8d">${s.message || '大师正在推演...'}</p>`;
          }
        },
        delta: (d) => {
          reply += d.text || '';
          bodyWrap.innerHTML = renderMarkdown(reply);
        },
        error: (err) => {
          bodyWrap.innerHTML = `<p style="color:#f06a5a">${err.message || '大模型暂不可用，请检查 API Key 配置'}</p>`;
        },
        done: (d) => {
          if (d && d.ok && reply) {
            state.chatHistory.push({ role: 'user', content: question });
            state.chatHistory.push({ role: 'assistant', content: reply });
            const qaIdx = state.qaPairs.push({ question, answer: reply }) - 1;
            $('btn-export-chat-all').classList.remove('hidden');

            const foot = document.createElement('div');
            foot.className = 'chat-bubble-footer';
            foot.style.gap = '8px';

            const copyBtn = document.createElement('button');
            copyBtn.type = 'button';
            copyBtn.className = 'btn-mini-export';
            copyBtn.textContent = '复制文本';
            copyBtn.addEventListener('click', () => copyPlainText(`【问】${question}\n\n【答】\n${reply}`, copyBtn));

            const expBtn = document.createElement('button');
            expBtn.type = 'button';
            expBtn.className = 'btn-mini-export';
            expBtn.textContent = '✦ 导出此条问答长图';
            expBtn.addEventListener('click', () => openShareModal('chat_single', qaIdx));

            foot.appendChild(copyBtn);
            foot.appendChild(expBtn);
            botBubble.appendChild(foot);
          }
        },
      });
    } catch (err) {
      bodyWrap.innerHTML = `<p style="color:#f06a5a">${err.message}</p>`;
    } finally {
      clearInterval(qaTimer);
      state.streaming = false;
      $('btn-chat-send').disabled = false;
    }
  }

  function formatElapsed(ms) {
    const totalSec = Math.max(0, Math.floor(ms / 1000));
    const m = String(Math.floor(totalSec / 60)).padStart(2, '0');
    const s = String(totalSec % 60).padStart(2, '0');
    return `${m}:${s}`;
  }

  function appendReasoning(text) {
    if (!text) return;
    state.reasoningText += text;
    const box = $('ai-thinking-box');
    const content = $('ai-thinking-content');
    box.classList.remove('hidden');
    content.textContent = state.reasoningText;
    content.scrollTop = content.scrollHeight;
    $('ai-thinking-summary').textContent = `☯ 大师推演心法（实时思考中 · 已推演 ${state.reasoningText.length} 字）`;
    if (!state.aiText) {
      $('ai-char-count').textContent = `已推演 ${state.reasoningText.length} 字`;
    }
  }

  function onWritingStarted() {
    if (!state.aiText && state.reasoningText) {
      const box = $('ai-thinking-box');
      box.removeAttribute('open');
      $('ai-thinking-summary').textContent = `✦ 已完成深度推演（共 ${state.reasoningText.length} 字，点击查看思考过程）`;
    }
  }

  function startStatusTimer() {
    stopStatusTimer();
    state.startedAt = Date.now();
    $('ai-elapsed').textContent = '耗时 00:00';
    const waitingStages = [
      '正在连接观星大模型，等待大师起卦...',
      '正在校准四柱干支与月令旺衰...',
      '正在推演地支藏干与十神格局...',
      '正在测算喜用神与近两年流年走势...',
      '大师正在凝神构思判词，即将落笔...',
    ];
    state.timerId = setInterval(() => {
      const elapsed = Date.now() - state.startedAt;
      $('ai-elapsed').textContent = `耗时 ${formatElapsed(elapsed)}`;
      if (!state.aiText && !state.reasoningText) {
        const idx = Math.floor(elapsed / 4000) % waitingStages.length;
        $('ai-stage-text').textContent = waitingStages[idx];
      }
    }, 1000);
  }

  function stopStatusTimer() {
    if (state.timerId) {
      clearInterval(state.timerId);
      state.timerId = null;
    }
  }

  function updateAIStatusBar(kind, text) {
    const bar = $('ai-status-bar');
    const spinner = $('ai-spinner');
    bar.classList.remove('hidden', 'is-done', 'is-error');
    spinner.classList.remove('done', 'error');
    if (kind === 'done') {
      bar.classList.add('is-done');
      spinner.classList.add('done');
      stopStatusTimer();
    } else if (kind === 'error') {
      bar.classList.add('is-error');
      spinner.classList.add('error');
      stopStatusTimer();
    }
    $('ai-stage-text').textContent = text;
  }

  function prepareReadingUI(btnId) {
    state.streaming = true;
    state.aiText = '';
    state.reasoningText = '';
    state.namingText = '';
    state.chatHistory = [];
    state.qaPairs = [];
    $(btnId).disabled = true;
    $('result-area').classList.remove('hidden');
    $('ai-thinking-box').classList.add('hidden');
    $('ai-thinking-box').setAttribute('open', '');
    $('ai-thinking-content').textContent = '';
    $('ai-output').innerHTML = '<p style="color:#a89f8d">大师正在观象起盘，连接大模型推演中，请稍候...</p>';
    $('ai-status').textContent = '推演中...';
    $('ai-char-count').textContent = '推演准备中';
    $('btn-export-reading').classList.add('hidden');
    $('btn-copy-reading').classList.add('hidden');
    $('btn-export-chat-all').classList.add('hidden');
    $('naming-output').classList.add('hidden');
    $('naming-output').innerHTML = '';
    $('btn-copy-naming').classList.add('hidden');
    $('btn-export-naming').classList.add('hidden');
    $('llm-config-guide').classList.add('hidden');
    if ($('feedback-bar')) $('feedback-bar').classList.add('hidden');
    $('chat-messages').innerHTML = '';
    startStatusTimer();
    updateAIStatusBar('running', '正在连接观星大模型，等待大师落笔...');
  }

  function showFeedbackBar(recId) {
    if (!recId || !$('feedback-bar')) return;
    state.lastRecID = recId;
    $('feedback-bar').classList.remove('hidden');
    $('fb-note-wrap').classList.add('hidden');
    $('fb-note-input').value = '';
    $('fb-done-tip').classList.add('hidden');
    document.querySelectorAll('#feedback-bar .fb-btn').forEach((b) => {
      b.classList.remove('active');
      b.disabled = false;
    });
    document.querySelector('#feedback-bar .fb-row').classList.remove('hidden');
  }

  async function submitFeedback(score, note) {
    if (!state.lastRecID) return;
    document.querySelectorAll('#feedback-bar .fb-btn').forEach((b) => { b.disabled = true; });
    try {
      await fetch('/api/feedback', {
        method: 'POST',
        headers: Object.assign({ 'Content-Type': 'application/json' }, getClientMetaHeaders()),
        body: JSON.stringify({ rec_id: state.lastRecID, score, note }),
      });
    } catch (_) {}
    document.querySelector('#feedback-bar .fb-row').classList.add('hidden');
    $('fb-note-wrap').classList.add('hidden');
    $('fb-done-tip').classList.remove('hidden');
  }

  function finishReadingUI(btnId) {
    state.streaming = false;
    $(btnId).disabled = false;
    stopStatusTimer();
  }

  function retryCurrentReading() {
    if (state.streaming) return;
    switch (state.mode) {
      case 'hepan': runHepanReading(); break;
      case 'constellation':
      case 'constellation_match': runConstellationAnalyze(); break;
      case 'tarot': runTarotDraw(); break;
      case 'divination': runDivinationCast(); break;
      case 'lot': runLotDraw(); break;
      case 'answer': runAnswerBookAI(); break;
      case 'dream': runDreamAnalyze(); break;
      case 'number': runExtraFunDeep('number', 'btn-number-ai'); break;
      case 'name_score': runExtraFunDeep('name_score', 'btn-ns-ai'); break;
      case 'name_match': runExtraFunDeep('name_match', 'btn-nm-ai'); break;
      case 'star_xiu': runExtraFunDeep('star_xiu', 'btn-xiu-ai'); break;
      default: runPersonalReading(); break;
    }
  }

  function renderRetryBox(friendlyMsg) {
    const out = $('ai-output');
    const safeMsg = escHtml(friendlyMsg || '当前观星问卜人数较多，服务暂时繁忙，请稍候片刻后点击重新推演');
    const boxHtml = `
      <div class="ai-retry-box">
        <div class="ai-retry-msg">✦ ${safeMsg}</div>
        <button type="button" class="btn-retry" id="btn-retry-reading">↻ 重新推演</button>
      </div>
    `;
    if (!state.aiText) {
      out.innerHTML = boxHtml;
    } else {
      out.innerHTML += boxHtml;
    }
    const retryBtn = $('btn-retry-reading');
    if (retryBtn) {
      retryBtn.addEventListener('click', retryCurrentReading);
    }
  }

  function handleStreamError(err) {
    if (err && err.code === 'LLM_NOT_CONFIGURED') {
      $('ai-status').textContent = '待配置 API Key';
      updateAIStatusBar('error', '未配置大模型 API Key，排盘与签图仍可正常使用');
      $('ai-output').innerHTML = '';
      $('llm-config-guide').classList.remove('hidden');
    } else {
      const msg = (err && err.message && err.message.length <= 80 && !/[{}]/.test(err.message))
        ? err.message
        : '当前观星问卜人数较多，服务暂时繁忙，请稍候片刻后点击重新推演';
      $('ai-status').textContent = '解读中断';
      updateAIStatusBar('error', msg);
      renderRetryBox(msg);
    }
  }

  function sanitizeFilePart(str) {
    return String(str || '').replace(/[\\/:*?"<>|\s]+/g, '').trim() || '未知';
  }

  function extractBirthTag(solarDate) {
    const m = String(solarDate || '').match(/(\d{4})年(\d{2})月(\d{2})日/);
    return m ? `${m[1]}${m[2]}${m[3]}` : '未知生日';
  }

  function formatTimestampNow() {
    const d = new Date();
    const pad = (n) => String(n).padStart(2, '0');
    return `${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}_${pad(d.getHours())}${pad(d.getMinutes())}${pad(d.getSeconds())}`;
  }

  // 所有导出图片统一命名：名字_性别_生日_导出类型_时间戳.png
  function buildExportFilename(type) {
    const typeMap = {
      personal: '命理签',
      hepan: '合盘签',
      daily: '今日开运日签',
      constellation: '十二星座签',
      tarot: '韦特塔罗签',
      divination: '梅花易数卦象签',
      lot: '观星灵签',
      answer: '答案之书神谕签',
      blindbox: '今日好运盲盒签',
      dream: '周公解梦手账签',
      number: '号码吉凶签',
      name_score: '姓名评分签',
      name_match: '姓名缘分签',
      star_xiu: '本命星宿签',
      reading: state.currentHepan ? '合盘深度解读' : (state.currentConstellation ? '星座深度解读' : (state.currentTarot ? '韦特塔罗解牌' : (state.currentDivination ? '周易断卦解读' : (state.currentLot ? '灵签深度解签' : (state.currentDream ? '周公解梦破译' : (state.currentAnswer ? '答案之书深解' : '八字深度解读')))))),
      naming: '五行姓名建议',
      chat_single: '大师追问',
      chat_all: '大师追问合集',
    };
    const typeLabel = typeMap[type] || '命理长图';
    const ts = formatTimestampNow();

    if (state.currentHepan) {
      const a = state.currentHepan.person_a;
      const b = state.currentHepan.person_b;
      const partA = `${sanitizeFilePart(a.name)}_${sanitizeFilePart(a.gender)}_${extractBirthTag(a.solar_date)}`;
      const partB = `${sanitizeFilePart(b.name)}_${sanitizeFilePart(b.gender)}_${extractBirthTag(b.solar_date)}`;
      return `${partA}_合_${partB}_${typeLabel}_${ts}.png`;
    }
    if (state.currentChart) {
      const c = state.currentChart;
      return `${sanitizeFilePart(c.name)}_${sanitizeFilePart(c.gender)}_${extractBirthTag(c.solar_date)}_${typeLabel}_${ts}.png`;
    }
    if (state.currentConstellation) {
      const r = state.currentConstellation;
      const tag = r.mode === 'match' && r.sign_b ? `${r.sign.name}合${r.sign_b.name}` : `${sanitizeFilePart(r.name)}_${r.sign.name}`;
      return `${tag}_${typeLabel}_${ts}.png`;
    }
    if (state.currentTarot) {
      return `韦特塔罗_${sanitizeFilePart(state.currentTarot.name)}_${typeLabel}_${ts}.png`;
    }
    if (state.currentDivination) {
      return `周易起卦_${sanitizeFilePart(state.currentDivination.main_hex.name)}_${typeLabel}_${ts}.png`;
    }
    if (type === 'answer' && state.currentAnswer) {
      return `答案之书_第${state.currentAnswer.no}页_${ts}.png`;
    }
    if (type === 'number' && state.currentNumber) {
      return `号码吉凶_${sanitizeFilePart(state.currentNumber.value)}_${ts}.png`;
    }
    if (type === 'name_score' && state.currentNameScore) {
      return `姓名测分_${sanitizeFilePart(state.currentNameScore.name)}_${ts}.png`;
    }
    if (type === 'name_match' && state.currentNameMatch) {
      return `姓名速配_${sanitizeFilePart(state.currentNameMatch.name_a)}合${sanitizeFilePart(state.currentNameMatch.name_b)}_${ts}.png`;
    }
    if (type === 'star_xiu' && state.currentStarXiu) {
      return `本命星宿_${sanitizeFilePart(state.currentStarXiu.name)}_${sanitizeFilePart(state.currentStarXiu.xiu.name)}_${ts}.png`;
    }
    if (type === 'blindbox' && state.currentBlindBox) {
      return `今日好运盲盒_${sanitizeFilePart(state.currentBlindBox.keyword)}_${ts}.png`;
    }
    if (state.currentDream) {
      return `周公解梦_${sanitizeFilePart(state.currentDream.name || '有缘人')}_${typeLabel}_${ts}.png`;
    }
    if (state.currentLot) {
      return `观星灵签_${sanitizeFilePart(state.currentLot.title)}_${typeLabel}_${ts}.png`;
    }
    if (state.currentAnswer) {
      return `答案之书_第${state.currentAnswer.no}页_${typeLabel}_${ts}.png`;
    }
    return `观星阁_${typeLabel}_${ts}.png`;
  }

  let currentShareType = 'personal';
  let currentShareQaIdx = -1;
  function openShareModal(type, qaIdx = -1) {
    currentShareType = type;
    currentShareQaIdx = qaIdx;
    const modalTitle = document.querySelector('#share-modal .modal-head h3');
    const wrap = document.querySelector('#share-modal .canvas-wrap');
    const dlBtn = document.querySelector('#btn-download-card span');
    const isLong = type === 'reading' || type === 'naming' || type === 'chat_single' || type === 'chat_all';
    const titleMap = {
      personal: '古风命理签 · 一键保存分享',
      hepan: '双人缘分合盘签 · 一键保存分享',
      daily: '每日开运日签 · 一键保存分享',
      constellation: '古风星座签 · 一键保存分享',
      tarot: '韦特塔罗牌阵签 · 一键保存分享',
      divination: '梅花易数卦象签 · 一键保存分享',
      lot: '观星灵签图 · 一键保存分享',
      answer: '答案之书神谕签 · 一键保存分享',
      blindbox: '今日好运盲盒签 · 一键保存分享',
      dream: '周公解梦手账签 · 一键保存分享',
      number: '号码吉凶签 · 一键保存分享',
      name_score: '姓名五格评分签 · 一键保存分享',
      name_match: '姓名缘分速配签 · 一键保存分享',
      star_xiu: '二十八星宿签 · 一键保存分享',
      reading: '大师深度解读长图 · 一键保存发送',
      naming: '五行姓名建议长图 · 一键保存发送',
      chat_single: '大师追问解答长图 · 一键保存发送',
      chat_all: '大师追问合集长图 · 一键保存发送',
    };
    modalTitle.textContent = titleMap[type] || '古风命理长图';
    dlBtn.textContent = isLong ? '下载高清长图 PNG' : '下载高清签图 PNG';
    wrap.classList.toggle('is-long', isLong);
    $('share-modal').classList.remove('hidden');
    renderCurrentShareCard();
  }

  function closeShareModal() {
    $('share-modal').classList.add('hidden');
  }

  function buildPosterMeta(kind) {
    let stampTop = '精', stampBot = '批', banner = '观 星 阁 · 大 师 深 度 精 批 长 卷', suffix = '八字深度精批';
    if (kind === 'chat') {
      stampTop = '问'; stampBot = '卦'; banner = '观 星 阁 · 大 师 追 问 解 答 长 卷'; suffix = '大师追问解答';
    } else if (kind === 'naming') {
      stampTop = '赐'; stampBot = '名'; banner = '观 星 阁 · 五 行 姓 名 建 议 长 卷'; suffix = '五行姓名建议';
    }

    if (state.currentHepan) {
      const hp = state.currentHepan;
      return {
        banner,
        stampTop,
        stampBot,
        title: `${hp.person_a.name} × ${hp.person_b.name} · ${kind === 'chat' ? '合盘追问解答' : '缘分合盘精批'}`,
        line1: `${hp.match_type}  |  综合契合指数 ${hp.score}/100`,
        line2: `${hp.person_a.day_master}(${hp.person_a.day_nayin}) × ${hp.person_b.day_master}(${hp.person_b.day_nayin})`,
      };
    }
    if (state.currentConstellation) {
      const r = state.currentConstellation;
      if (r.mode === 'match' && r.sign_b) {
        return {
          banner: '观 星 阁 · 十 二 星 座 配 对 长 卷',
          stampTop: '星',
          stampBot: '缘',
          title: `${r.sign.name} × ${r.sign_b.name} · 星座配对精析`,
          line1: `${r.match_type}  |  契合度 ${r.match_score}/100  |  ${r.relation}`,
          line2: `${r.sign.element}·${r.sign.modality} × ${r.sign_b.element}·${r.sign_b.modality}`,
        };
      }
      return {
        banner: '观 星 阁 · 十 二 星 座 精 析 长 卷',
        stampTop: '星',
        stampBot: '语',
        title: `${r.name} · ${r.sign.symbol} ${r.sign.name}深度精析`,
        line1: `${r.sign.element} · ${r.sign.modality} · 守护星 ${r.sign.ruler} · 今日星能 ${r.today_score}/100`,
        line2: r.bazi_chart ? `东西方融合：八字日主 ${r.bazi_chart.day_master}（${r.bazi_chart.strength}）` : r.sign.keywords,
      };
    }
    if (state.currentTarot) {
      const t = state.currentTarot;
      return {
        banner: '观 星 阁 · 韦 特 塔 罗 解 牌 长 卷',
        stampTop: '塔',
        stampBot: '罗',
        title: `${t.name} · 韦特塔罗三张牌阵`,
        line1: `所问：${(t.question || '').slice(0, 26)}`,
        line2: (t.cards || []).map((c) => `${c.name}(${c.orient_text})`).join(' · '),
      };
    }
    if (state.currentDivination) {
      const d = state.currentDivination;
      return {
        banner: '观 星 阁 · 梅 花 易 数 断 卦 长 卷',
        stampTop: '易',
        stampBot: '断',
        title: `${d.main_hex.name} 之 ${d.changed_hex.name}`,
        line1: `所问：${d.question.slice(0, 26)}`,
        line2: `${d.moving_line_str}  ·  体${d.ti_gua} × 用${d.yong_gua}  ·  ${d.tendency}`,
      };
    }
    if (state.currentDream) {
      const dr = state.currentDream;
      return {
        banner: '观 星 阁 · 周 公 解 梦 破 译 长 卷',
        stampTop: '解',
        stampBot: '梦',
        title: `${dr.name || '有缘人'} · 梦境破译报告`,
        line1: `醒来情绪：${dr.mood || '奇幻难忘'}`,
        line2: `梦境：${(dr.content || '').slice(0, 26)}`,
      };
    }
    if (state.currentAnswer && state.mode === 'answer') {
      const a = state.currentAnswer;
      return {
        banner: '观 星 阁 · 答 案 之 书 深 解 长 卷',
        stampTop: '神',
        stampBot: '谕',
        title: `第 ${a.no} 页 · ${a.tone || '神谕'}`,
        line1: `神谕：${(a.answer || '').slice(0, 26)}`,
        line2: `所问：${(a.question || '').slice(0, 26)}`,
      };
    }
    if (state.currentLot) {
      const l = state.currentLot;
      return {
        banner: '观 星 阁 · 观 星 灵 签 详 解 长 卷',
        stampTop: '灵',
        stampBot: '签',
        title: `${l.title}（${l.level}）`,
        line1: `典故：${l.allusion}`,
        line2: state.currentLotQuestion ? `所问：${state.currentLotQuestion.slice(0, 26)}` : l.classic.slice(0, 28),
      };
    }
    if (state.currentChart) {
      const c = state.currentChart;
      const gz = c.pillars.map((p) => (c.unknown_hour && p.label === '时柱' ? '时辰不详' : p.gan_zhi)).join('  ');
      return {
        banner,
        stampTop,
        stampBot,
        title: `${c.name} 的${suffix}`,
        line1: `命盘：${gz}  |  ${c.day_master}日主`,
        line2: `${c.strength}  ·  喜用五行：${c.favorable.join('、')}  ·  属${c.zodiac}`,
      };
    }
    return { banner, stampTop, stampBot, title: '五行命理长卷', line1: '', line2: '' };
  }

  function ensureShareQRImage(onReady) {
    if (state.shareQRImg && state.shareQRImg.complete && state.shareQRImg.naturalWidth) {
      onReady(state.shareQRImg);
      return;
    }
    const img = new Image();
    img.crossOrigin = 'anonymous';
    img.onload = () => {
      state.shareQRImg = img;
      onReady(img);
    };
    const shareUrl = `${window.location.origin}/?from=share`;
    img.src = `/api/qrcode?text=${encodeURIComponent(shareUrl)}&v=2`;
  }

  function buildShareCaption(type) {
    if (type === 'number' && state.currentNumber) {
      return `测了一下我的${state.currentNumber.cat_label}，拿了 ${state.currentNumber.score} 分（${state.currentNumber.level} · ${state.currentNumber.shuli_title}）✦`;
    }
    if (type === 'name_score' && state.currentNameScore) {
      return `给「${state.currentNameScore.name}」测了个五格三才分：${state.currentNameScore.score}/100（${state.currentNameScore.level}）✦`;
    }
    if (type === 'name_match' && state.currentNameMatch) {
      return `测了下「${state.currentNameMatch.name_a} × ${state.currentNameMatch.name_b}」的姓名缘分：${state.currentNameMatch.score}/100（${state.currentNameMatch.match_type}）✦`;
    }
    if (type === 'star_xiu' && state.currentStarXiu) {
      return `我的东方二十八本命星宿是「${state.currentStarXiu.xiu.name}」（${state.currentStarXiu.xiu.palace}）✦ 快来测测你的是哪一宿！`;
    }
    if (type === 'blindbox' && state.currentBlindBox) {
      return `今日好运盲盒开出「${state.currentBlindBox.keyword}」（好运值 ${state.currentBlindBox.lucky_score} 分）✨ 宜：${state.currentBlindBox.suitable}，把这份好运也分你一半！`;
    }
    if (type === 'answer' && state.currentAnswer) {
      return `刚刚翻开答案之书，抽到第 ${state.currentAnswer.no} 页：「${state.currentAnswer.answer}」✨ 感觉被精准戳中了！`;
    }
    if (type === 'lot' && state.currentLot) {
      return `今日在观星阁摇到一支「${state.currentLot.title} · ${state.currentLot.level}」🎋 接住这份好兆头，顺风顺水！`;
    }
    if (type === 'tarot' && state.currentTarot) {
      const cards = (state.currentTarot.cards || []).map((c) => `${c.name}(${c.orient_text})`).join(' → ');
      return `亲手抽了一组韦特塔罗三张牌阵：${cards} 🌙 准得有点不可思议！`;
    }
    if (type === 'hepan' && state.currentHepan) {
      return `测了一下双人缘分合盘，综合契合度 ${state.currentHepan.score}/100（${state.currentHepan.match_type}）💞 你也快来测测看！`;
    }
    if (type === 'dream' && state.currentDream) {
      return `把昨晚的梦放进周公解梦破译了一下，原来潜意识在给我发信号 🌙`;
    }
    if (type === 'daily' && state.currentDaily) {
      return `今日星运 ${state.currentDaily.score}/100 ✨ ${state.currentDaily.quote || '顺势而为，万事皆宜！'}`;
    }
    return `在观星阁测了专属古风命理签，画面和解读都好绝 ✨ 扫码也能免费测同款！`;
  }

  function renderCurrentShareCard() {
    const canvas = $('share-canvas');
    const sig = $('share-signature').value.trim();
    if ($('share-caption-text')) {
      $('share-caption-text').textContent = buildShareCaption(currentShareType);
    }
    if (currentShareType === 'reading') {
      window.ShareCard.renderReadingPoster(canvas, buildPosterMeta('reading'), state.aiText, sig);
    } else if (currentShareType === 'naming') {
      window.ShareCard.renderReadingPoster(canvas, buildPosterMeta('naming'), state.namingText, sig);
    } else if (currentShareType === 'chat_single') {
      const pair = state.qaPairs[currentShareQaIdx];
      if (!pair) return;
      const md = `### ❓ 缘主追问\n> ${pair.question}\n\n### 🏮 大师解答\n${pair.answer}`;
      window.ShareCard.renderReadingPoster(canvas, buildPosterMeta('chat'), md, sig);
    } else if (currentShareType === 'chat_all') {
      const md = state.qaPairs
        .map((p, idx) => `### ❓ 追问 ${idx + 1}：${p.question}\n${p.answer}`)
        .join('\n\n---\n\n');
      window.ShareCard.renderReadingPoster(canvas, buildPosterMeta('chat'), md, sig);
    } else if (currentShareType === 'daily' && state.currentChart && state.currentDaily) {
      window.ShareCard.renderDailyCard(canvas, state.currentChart, state.currentDaily, sig);
    } else if (currentShareType === 'constellation' && state.currentConstellation) {
      window.ShareCard.renderConstellationCard(canvas, state.currentConstellation, state.aiText, sig);
    } else if (currentShareType === 'tarot' && state.currentTarot) {
      window.ShareCard.renderTarotCard(canvas, state.currentTarot, state.aiText, sig);
    } else if (currentShareType === 'divination' && state.currentDivination) {
      window.ShareCard.renderDivinationCard(canvas, state.currentDivination, state.aiText, sig);
    } else if (currentShareType === 'lot' && state.currentLot) {
      window.ShareCard.renderLotCard(canvas, state.currentLot, state.currentLotQuestion, state.aiText, sig);
    } else if (currentShareType === 'answer' && state.currentAnswer) {
      window.ShareCard.renderAnswerBookCard(canvas, state.currentAnswer, sig);
    } else if (currentShareType === 'blindbox' && state.currentBlindBox) {
      window.ShareCard.renderBlindBoxCard(canvas, state.currentBlindBox, sig, state.blindBoxStreak || 0);
    } else if (currentShareType === 'dream' && state.currentDream) {
      window.ShareCard.renderDreamCard(canvas, state.currentDream, state.aiText, sig);
    } else if (currentShareType === 'number' && state.currentNumber) {
      const r = state.currentNumber;
      const isCmp = state.currentNumberKind === 'number_compare' && state.currentNumberCompare;
      window.ShareCard.renderFunPosterCard(canvas, {
        banner: isCmp ? '观 星 阁 · 多 号 选 优 首 选 签' : '观 星 阁 · 号 码 吉 凶 签',
        badge: isCmp ? `首选 ${r.score}分 · ${r.level}` : `${r.score}分 · ${r.level}`,
        title: r.value,
        sub: `${r.cat_label}  ·  第 ${r.shuli_num} 数「${r.shuli_title}」  ·  属${r.element}`,
        rows: [
          ['81 数理释义', r.shuli_desc],
          ['数字能量磁场', (r.energies || []).slice(0, 2).join(' ｜ ')],
          [r.wish_match ? '喜用五行契合' : '五行气场', r.wish_match || `河图属${r.element} · ${r.element_desc}`],
        ],
        quote: isCmp ? state.currentNumberCompare.summary : r.advice,
      }, sig);
    } else if (currentShareType === 'name_score' && state.currentNameScore) {
      const r = state.currentNameScore;
      window.ShareCard.renderFunPosterCard(canvas, {
        banner: '观 星 阁 · 姓 名 五 格 签',
        badge: `${r.score}分 · ${r.level}`,
        title: r.name,
        sub: `三才五行：${r.sancai}  ·  事业 ${r.career_score} / 感情 ${r.love_score} / 人缘 ${r.social_score}`,
        rows: [
          ['三才评语', r.sancai_desc],
          ['人格主运', `第 ${r.grids[1].num} 数「${r.grids[1].title}」（${r.grids[1].element} · ${r.grids[1].level}）`],
          ['总格后运', `第 ${r.grids[4].num} 数「${r.grids[4].title}」（${r.grids[4].element} · ${r.grids[4].level}）`],
        ],
        quote: r.summary,
      }, sig);
    } else if (currentShareType === 'name_match' && state.currentNameMatch) {
      const r = state.currentNameMatch;
      window.ShareCard.renderFunPosterCard(canvas, {
        banner: '观 星 阁 · 姓 名 缘 分 签',
        badge: `契合度 ${r.score}/100`,
        title: `${r.name_a} × ${r.name_b}`,
        sub: `${r.relation}  ·  ${r.match_type}`,
        rows: [
          ['数理五行', r.elem_pair],
          ['趣味互动', `甜蜜度 ${r.sweet_score || 88}% · 吵架指数 ${r.quarrel_score || 22}% · ${r.spoil_text || '双向偏宠'}`],
          ['默契亮点', r.highlight],
        ],
        quote: r.advice,
      }, sig);
    } else if (currentShareType === 'star_xiu' && state.currentXiuRelation) {
      const r = state.currentXiuRelation;
      window.ShareCard.renderFunPosterCard(canvas, {
        banner: '观 星 阁 · 二 十 七 宿 曜 缘 分 签',
        badge: `${r.distance}${r.relation_type} · ${r.score}分`,
        title: `${r.person_a.xiu.name} × ${r.person_b.xiu.name}`,
        sub: `${r.person_a.name} × ${r.person_b.name}  ·  ${r.headline}`,
        rows: [
          ['宿曜角色', r.role_detail],
          ['相处化学反应', r.desc],
        ],
        quote: r.advice,
      }, sig);
    } else if (currentShareType === 'star_xiu' && state.currentStarXiu) {
      const r = state.currentStarXiu;
      window.ShareCard.renderFunPosterCard(canvas, {
        banner: '观 星 阁 · 二 十 八 本 命 星 宿',
        badge: `${r.xiu.palace} · ${r.xiu.beast}`,
        title: r.xiu.name,
        sub: `${r.name}  ·  ${r.solar_date}  ·  五行属${r.xiu.element}`,
        rows: [
          ['星宿关键词', r.xiu.keywords],
          ['灵魂底色', r.xiu.soul_desc],
        ],
        quote: r.xiu.lucky_tip,
      }, sig);
    } else if (currentShareType === 'hepan' && state.currentHepan) {
      canvas.width = 750;
      canvas.height = 1280;
      window.ShareCard.renderHepan(canvas, state.currentHepan, state.aiText, sig);
    } else if (state.currentChart) {
      canvas.width = 750;
      canvas.height = 1280;
      window.ShareCard.renderPersonal(canvas, state.currentChart, state.aiText, sig);
    }

    const withQR = $('share-with-qr') && $('share-with-qr').checked;
    if (withQR) {
      if (state.shareQRImg && state.shareQRImg.complete && state.shareQRImg.naturalWidth) {
        window.ShareCard.drawQRWatermark(canvas, state.shareQRImg);
      } else {
        ensureShareQRImage((img) => {
          if ($('share-with-qr') && $('share-with-qr').checked && !$('share-modal').classList.contains('hidden')) {
            window.ShareCard.drawQRWatermark(canvas, img);
            $('share-preview-img').src = canvas.toDataURL('image/png');
          }
        });
      }
    }
    $('share-preview-img').src = canvas.toDataURL('image/png');
  }

  // --- 动态流金星河粒子背景（轻量 60fps，支持减弱动画偏好）---
  function initStarfield() {
    const canvas = $('starfield');
    if (!canvas) return;
    if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const ctx = canvas.getContext('2d');
    let w = 0, h = 0;
    let stars = [];

    function resize() {
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      w = window.innerWidth;
      h = window.innerHeight;
      canvas.width = w * dpr;
      canvas.height = h * dpr;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

      const count = w < 720 ? 36 : 78;
      stars = Array.from({ length: count }, () => ({
        x: Math.random() * w,
        y: Math.random() * h,
        r: Math.random() * 1.6 + 0.4,
        vy: -(Math.random() * 0.18 + 0.04),
        vx: (Math.random() - 0.5) * 0.08,
        alpha: Math.random() * 0.65 + 0.15,
        phase: Math.random() * Math.PI * 2,
        speed: Math.random() * 0.02 + 0.008,
        gold: Math.random() > 0.28,
      }));
    }

    function drawOnce() {
      ctx.clearRect(0, 0, w, h);
      for (const s of stars) {
        const a = Math.max(0.12, s.alpha * (0.65 + 0.35 * Math.sin(s.phase)));
        ctx.beginPath();
        ctx.arc(s.x, s.y, s.r, 0, Math.PI * 2);
        ctx.fillStyle = s.gold
          ? `rgba(245, 222, 152, ${a.toFixed(3)})`
          : `rgba(170, 205, 255, ${(a * 0.8).toFixed(3)})`;
        ctx.fill();
      }
    }

    function tick() {
      if (w <= 720) {
        drawOnce();
        return; // 手机端静态星空，彻底消除 GPU 持续重绘闪烁
      }
      ctx.clearRect(0, 0, w, h);
      for (const s of stars) {
        s.x += s.vx;
        s.y += s.vy;
        s.phase += s.speed;
        if (s.y < -4) { s.y = h + 4; s.x = Math.random() * w; }
        if (s.x < -4) s.x = w + 4;
        if (s.x > w + 4) s.x = -4;

        const a = Math.max(0.08, s.alpha * (0.55 + 0.45 * Math.sin(s.phase)));
        ctx.beginPath();
        ctx.arc(s.x, s.y, s.r, 0, Math.PI * 2);
        ctx.fillStyle = s.gold
          ? `rgba(245, 222, 152, ${a.toFixed(3)})`
          : `rgba(170, 205, 255, ${(a * 0.8).toFixed(3)})`;
        ctx.fill();
      }
      requestAnimationFrame(tick);
    }

    resize();
    window.addEventListener('resize', () => {
      resize();
      if (w <= 720) drawOnce();
    });
    if (w <= 720) {
      drawOnce();
    } else {
      requestAnimationFrame(tick);
    }
  }

  // --- 自定义暗黑鎏金下拉选择器（Portal 到 body，绝不触发主页面滚动或受 backdrop-filter 干扰）---
  const customSelectInstances = [];

  function closeAllCustomSelects(exceptWrap) {
    customSelectInstances.forEach((inst) => {
      if (inst.wrap !== exceptWrap) inst.close();
    });
  }

  function syncCustomSelects() {
    customSelectInstances.forEach((inst) => inst.sync());
  }

  function enhanceAllSelects() {
    document.querySelectorAll('select').forEach((sel) => {
      if (sel.dataset.enhanced === '1') return;
      sel.dataset.enhanced = '1';

      const wrap = document.createElement('div');
      wrap.className = 'g-select';
      sel.parentNode.insertBefore(wrap, sel);
      wrap.appendChild(sel);
      sel.classList.add('native-select-hidden');

      const trigger = document.createElement('button');
      trigger.type = 'button';
      trigger.className = 'g-select-trigger';
      trigger.innerHTML = `<span class="g-select-label"></span><svg class="g-select-arrow" viewBox="0 0 12 12" fill="none"><path d="M2.5 4.25L6 7.75L9.5 4.25" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`;

      const backdrop = document.createElement('div');
      backdrop.className = 'g-select-backdrop';

      const menu = document.createElement('div');
      menu.className = 'g-select-menu';

      const fieldLabel = sel.closest('.field')?.querySelector('label')?.textContent || '请选择';
      const sheetHead = document.createElement('div');
      sheetHead.className = 'g-select-sheet-head';
      sheetHead.innerHTML = `<span>${fieldLabel}</span><button type="button" class="g-select-sheet-close">完成</button>`;
      sheetHead.querySelector('.g-select-sheet-close').addEventListener('click', (e) => {
        e.stopPropagation();
        close();
      });
      menu.appendChild(sheetHead);

      const listBox = document.createElement('div');
      listBox.className = 'g-select-list';
      menu.appendChild(listBox);

      const labelSpan = trigger.querySelector('.g-select-label');

      function close() {
        wrap.classList.remove('is-open');
        backdrop.classList.remove('is-open');
        menu.classList.remove('is-open');
      }

      function calcDesktopMenuPos() {
        if (window.innerWidth <= 720) return null;
        const rect = trigger.getBoundingClientRect();
        const menuW = Math.max(rect.width, 130);
        const spaceBelow = window.innerHeight - rect.bottom - 12;
        const spaceAbove = rect.top - 12;
        const openUp = spaceBelow < 180 && spaceAbove > spaceBelow;
        let left = rect.left;
        if (left + menuW > window.innerWidth - 10) {
          left = Math.max(10, window.innerWidth - menuW - 10);
        }
        if (openUp) {
          return {
            left,
            top: 'auto',
            bottom: `${Math.round(window.innerHeight - rect.top + 6)}px`,
            width: menuW,
            maxH: Math.min(268, Math.max(120, Math.floor(spaceAbove))),
          };
        }
        return {
          left,
          top: `${Math.round(rect.bottom + 6)}px`,
          bottom: 'auto',
          width: menuW,
          maxH: Math.min(268, Math.max(120, Math.floor(spaceBelow))),
        };
      }

      function applyDesktopMenuPos(pos) {
        if (!pos) return;
        menu.style.left = `${pos.left}px`;
        menu.style.top = pos.top;
        menu.style.bottom = pos.bottom;
        menu.style.width = `${pos.width}px`;
        menu.style.maxHeight = `${pos.maxH}px`;
      }

      function rebuildOptions() {
        listBox.innerHTML = '';
        Array.from(sel.options).forEach((opt) => {
          const btn = document.createElement('button');
          btn.type = 'button';
          btn.className = 'g-select-option' + (opt.value === sel.value ? ' is-selected' : '');
          btn.textContent = opt.textContent;
          btn.dataset.value = opt.value;
          btn.addEventListener('click', (e) => {
            e.stopPropagation();
            sel.value = opt.value;
            sel.dispatchEvent(new Event('change', { bubbles: true }));
            sync();
            close();
          });
          listBox.appendChild(btn);
        });
      }

      function sync() {
        const activeOpt = sel.options[sel.selectedIndex];
        labelSpan.textContent = activeOpt ? activeOpt.textContent : '';
        listBox.querySelectorAll('.g-select-option').forEach((b) => {
          b.classList.toggle('is-selected', b.dataset.value === sel.value);
        });
      }

      trigger.addEventListener('click', (e) => {
        e.stopPropagation();
        const willOpen = !wrap.classList.contains('is-open');
        const pos = willOpen ? calcDesktopMenuPos() : null;
        closeAllCustomSelects(wrap);
        if (willOpen) {
          applyDesktopMenuPos(pos);
          wrap.classList.add('is-open');
          backdrop.classList.add('is-open');
          menu.classList.add('is-open');
          const cur = listBox.querySelector('.g-select-option.is-selected');
          if (cur) {
            requestAnimationFrame(() => {
              listBox.scrollTop = Math.max(0, cur.offsetTop - listBox.clientHeight / 2 + cur.offsetHeight / 2);
            });
          }
        } else {
          close();
        }
      });

      backdrop.addEventListener('click', (e) => {
        e.stopPropagation();
        close();
      });

      wrap.appendChild(trigger);
      document.body.appendChild(backdrop);
      document.body.appendChild(menu);

      rebuildOptions();
      sync();
      customSelectInstances.push({ wrap, sel, sync, rebuild: rebuildOptions, close });
    });

    document.addEventListener('click', () => closeAllCustomSelects(null));
    window.addEventListener('scroll', () => {
      if (window.innerWidth > 720) closeAllCustomSelects(null);
    }, { passive: true });
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') closeAllCustomSelects(null);
    });
  }

  // 动态更新年月日天数（防误选公历 2 月 30 日等无效日期）
  function bindDayAutoAdjust(prefix) {
    const ySel = $(`${prefix}-year`);
    const mSel = $(`${prefix}-month`);
    const dSel = $(`${prefix}-day`);
    const adjust = () => {
      const cal = getGroupValue(`${prefix}-cal`);
      const y = parseInt(ySel.value, 10) || 2000;
      const m = parseInt(mSel.value, 10) || 1;
      if (prefix === 'p' && $('p-leap-label')) {
        $('p-leap-label').textContent = `出生在闰 ${m} 月`;
      }
      const maxDay = cal === 'lunar' ? 30 : new Date(y, m, 0).getDate();
      const curDay = Math.min(parseInt(dSel.value, 10) || 1, maxDay);
      if (dSel.options.length !== maxDay) {
        dSel.innerHTML = '';
        for (let d = 1; d <= maxDay; d++) {
          const opt = document.createElement('option');
          opt.value = d;
          opt.textContent = `${d}日`;
          if (d === curDay) opt.selected = true;
          dSel.appendChild(opt);
        }
        const inst = customSelectInstances.find((x) => x.sel === dSel);
        if (inst) { inst.rebuild(); inst.sync(); }
      }
    };
    ySel.addEventListener('change', adjust);
    mSel.addEventListener('change', adjust);
    document.querySelectorAll(`.segmented[data-group="${prefix}-cal"] .seg-btn`).forEach((b) => {
      b.addEventListener('click', () => setTimeout(adjust, 0));
    });
    adjust();
  }

  // 回到顶部悬浮钮（全类别统一 140px 即显示，切 Tab / 窗口变化实时同步）
  function syncBackToTop() {
    const btn = $('btn-back-top');
    if (!btn) return;
    const top = window.scrollY || document.documentElement.scrollTop || 0;
    btn.classList.toggle('hidden', top < 140);
  }

  function initBackToTop() {
    const btn = $('btn-back-top');
    if (!btn) return;
    window.addEventListener('scroll', syncBackToTop, { passive: true });
    window.addEventListener('resize', syncBackToTop, { passive: true });
    btn.addEventListener('click', () => window.scrollTo({ top: 0, behavior: 'smooth' }));
    syncBackToTop();
  }

  // 鼠标滚轮支持横向滚动（最近存档 & 大运走势）
  function enableWheelHorizontalScroll(el) {
    if (!el) return;
    el.addEventListener('wheel', (e) => {
      if (el.scrollWidth > el.clientWidth && Math.abs(e.deltaY) > Math.abs(e.deltaX)) {
        e.preventDefault();
        el.scrollLeft += e.deltaY;
      }
    }, { passive: false });
  }

  // --- 「我的档案」跨模块一键自动填表（本地保存 1~3 个常用人）---
  const VAULT_KEY = 'guanxingge_profile_vault_v1';
  const STREAK_KEY = 'guanxingge_bb_streak_v1';

  function loadProfileVault() {
    try {
      const raw = localStorage.getItem(VAULT_KEY);
      const arr = raw ? JSON.parse(raw) : [];
      return Array.isArray(arr) ? arr.slice(0, 3) : [];
    } catch (_) {
      return [];
    }
  }

  function saveProfileVault(list) {
    try { localStorage.setItem(VAULT_KEY, JSON.stringify(list.slice(0, 3))); } catch (_) {}
  }

  function openProfileModal() {
    const modal = $('pv-modal');
    if (!modal) return;
    if ($('p-name') && $('p-name').value.trim()) $('pv-name').value = $('p-name').value.trim();
    if ($('p-city') && $('p-city').value) $('pv-city').value = $('p-city').value;
    if ($('num-value') && /^1\d{10}$/.test($('num-value').value.trim())) $('pv-phone').value = $('num-value').value.trim();
    modal.classList.remove('hidden');
  }

  function closeProfileModal() {
    const modal = $('pv-modal');
    if (modal) modal.classList.add('hidden');
  }

  function saveProfileFromModal() {
    const name = $('pv-name').value.trim();
    if (!name) {
      warnInput('pv-name', '请填写档案称呼');
      return;
    }
    const item = {
      name,
      gender: getGroupValue('pv-gender') || 'female',
      year: parseInt($('pv-year').value, 10) || 1998,
      month: parseInt($('pv-month').value, 10) || 8,
      day: parseInt($('pv-day').value, 10) || 16,
      hour: parseInt($('pv-hour').value, 10),
      city: $('pv-city').value.trim(),
      phone: $('pv-phone').value.trim(),
    };
    const list = loadProfileVault().filter((x) => x.name !== item.name);
    list.unshift(item);
    saveProfileVault(list.slice(0, 3));
    renderProfileVault();
    closeProfileModal();
    showAppToast(`已保存档案「${item.name}」，点击标签即可一键填表`, false);
  }

  function applyProfileToCurrentPanel(p) {
    const setSel = (id, v) => {
      const el = $(id);
      if (!el || v === undefined || v === null) return;
      el.value = String(v);
      el.dispatchEvent(new Event('change'));
    };
    // 同步填充当前最常用的面板字段
    if ($('p-name')) $('p-name').value = p.name;
    setGroupValue('p-gender', p.gender || 'female');
    setSel('p-year', p.year);
    setSel('p-month', p.month);
    setSel('p-day', p.day);
    if (!isNaN(p.hour)) setSel('p-hour', p.hour);
    if (p.city && $('p-city')) setSel('p-city', p.city);

    if ($('a-name')) $('a-name').value = p.name;
    setGroupValue('a-gender', p.gender || 'female');
    setSel('a-year', p.year);
    setSel('a-month', p.month);
    setSel('a-day', p.day);
    if (!isNaN(p.hour)) setSel('a-hour', p.hour);

    if ($('c-name')) $('c-name').value = p.name;
    setGroupValue('c-gender', p.gender || 'female');
    setSel('c-year', p.year);
    setSel('c-month', p.month);
    setSel('c-day', p.day);

    if ($('cm-a-name')) $('cm-a-name').value = p.name;
    setGroupValue('cm-a-gender', p.gender || 'female');
    setSel('cm-a-year', p.year);
    setSel('cm-a-month', p.month);
    setSel('cm-a-day', p.day);

    if ($('xiu-name')) $('xiu-name').value = p.name;
    setSel('xiu-year', p.year);
    setSel('xiu-month', p.month);
    setSel('xiu-day', p.day);

    if ($('ns-name')) $('ns-name').value = p.name;
    setGroupValue('ns-gender', p.gender || 'female');
    if ($('nm-a')) $('nm-a').value = p.name;
    if ($('t-name')) $('t-name').value = p.name;
    if ($('dr-name')) $('dr-name').value = p.name;
    if (p.phone && $('num-value')) $('num-value').value = p.phone;

    showAppToast(`已用「${p.name}」自动填表`, false);
  }

  function renderProfileVault() {
    const box = $('pv-chips');
    if (!box) return;
    const list = loadProfileVault();
    if (!list.length) {
      box.innerHTML = '<span class="pv-empty">存 1~3 个常用人（自己/伴侣），全站一键填表</span>';
      return;
    }
    box.innerHTML = list.map((p, i) => `
      <span class="pv-chip" data-idx="${i}">
        <button type="button" class="pv-chip-fill" data-idx="${i}">${escHtml(p.name)} · ${p.month}/${p.day}</button>
        <button type="button" class="pv-chip-del" data-idx="${i}" title="移除">×</button>
      </span>
    `).join('');
    box.querySelectorAll('.pv-chip-fill').forEach((btn) => {
      btn.addEventListener('click', () => {
        const idx = parseInt(btn.dataset.idx, 10);
        const cur = loadProfileVault()[idx];
        if (cur) applyProfileToCurrentPanel(cur);
      });
    });
    box.querySelectorAll('.pv-chip-del').forEach((btn) => {
      btn.addEventListener('click', () => {
        const idx = parseInt(btn.dataset.idx, 10);
        const cur = loadProfileVault();
        cur.splice(idx, 1);
        saveProfileVault(cur);
        renderProfileVault();
      });
    });
  }

  // --- 今日好运盲盒 · 本地连续打卡 ---
  function todayKeyStr() {
    const d = new Date();
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
  }

  function loadBlindBoxStreak() {
    try {
      const raw = localStorage.getItem(STREAK_KEY);
      if (!raw) return { lastDate: '', count: 0 };
      const obj = JSON.parse(raw);
      return { lastDate: obj.lastDate || '', count: parseInt(obj.count, 10) || 0 };
    } catch (_) {
      return { lastDate: '', count: 0 };
    }
  }

  function recordBlindBoxStreak() {
    const cur = loadBlindBoxStreak();
    const today = todayKeyStr();
    if (cur.lastDate === today) return cur.count || 1;
    const yest = new Date(Date.now() - 86400000);
    const yKey = `${yest.getFullYear()}-${String(yest.getMonth() + 1).padStart(2, '0')}-${String(yest.getDate()).padStart(2, '0')}`;
    const nextCount = cur.lastDate === yKey ? cur.count + 1 : 1;
    try { localStorage.setItem(STREAK_KEY, JSON.stringify({ lastDate: today, count: nextCount })); } catch (_) {}
    return nextCount;
  }

  function renderBlindBoxStreak() {
    const el = $('bb-streak-badge');
    if (!el) return;
    const cur = loadBlindBoxStreak();
    state.blindBoxStreak = cur.count;
    if (cur.count >= 7) {
      el.textContent = `★ 已连续接好运 ${cur.count} 天 · 已解锁「鎏金大吉」限定签图边框`;
      el.classList.add('unlocked');
    } else if (cur.count > 0) {
      el.textContent = `✦ 已连续接好运 ${cur.count} 天 · 再打卡 ${7 - cur.count} 天解锁「鎏金大吉」限定签框`;
      el.classList.remove('unlocked');
    } else {
      el.textContent = '✦ 今日打卡接好运 · 连续 7 天解锁「鎏金大吉」限定签框';
      el.classList.remove('unlocked');
    }
  }

  // 初始化
  initStarfield();
  initDateSelectors('p', 1998, 8, 16, 10);
  initDateSelectors('a', 1998, 5, 18, 10);
  initDateSelectors('b', 1999, 10, 6, 20);
  initDateSelectors('xiu', 1998, 8, 16, null);
  initDateSelectors('xiu-b', 1999, 10, 6, null);
  initDateSelectors('pv', 1998, 8, 16, 10);
  initConstellationUI();
  enhanceAllSelects();
  bindDayAutoAdjust('p');
  bindDayAutoAdjust('a');
  bindDayAutoAdjust('b');
  bindDayAutoAdjust('c');
  bindDayAutoAdjust('cm-a');
  bindDayAutoAdjust('cm-b');
  bindDayAutoAdjust('xiu');
  bindDayAutoAdjust('xiu-b');
  bindDayAutoAdjust('pv');
  initBackToTop();
  enableWheelHorizontalScroll($('history-list'));
  enableWheelHorizontalScroll($('dayun-track'));
  renderHistoryBar();
  renderProfileVault();
  renderBlindBoxStreak();
  bindControls();
  applyInviteFromURL();
  initHomeDailyBar();
  initShakeToDraw();
  trackEvent('pageview', document.title);
  setTimeout(() => ensureShareQRImage(() => {}), 1200);
})();
