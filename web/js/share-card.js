// 古风鎏金朱砂命理签 / 合盘签 Canvas 2D 高清生成器（750 x 1280）
window.ShareCard = (function () {
  const W = 750;
  const H = 1280;

  const WX_COLORS = {
    木: '#52D1A0',
    火: '#F06A5A',
    土: '#E2B45E',
    金: '#E5E8F2',
    水: '#5AA9F8',
  };

  function drawBackground(ctx) {
    const bg = ctx.createLinearGradient(0, 0, 0, H);
    bg.addColorStop(0, '#12141E');
    bg.addColorStop(0.5, '#0A0B10');
    bg.addColorStop(1, '#141118');
    ctx.fillStyle = bg;
    ctx.fillRect(0, 0, W, H);

    // 顶部星轨圆环装饰
    ctx.save();
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.16)';
    ctx.lineWidth = 1.2;
    ctx.beginPath();
    ctx.arc(W / 2, 230, 200, 0, Math.PI * 2);
    ctx.stroke();
    ctx.setLineDash([5, 10]);
    ctx.beginPath();
    ctx.arc(W / 2, 230, 240, 0, Math.PI * 2);
    ctx.stroke();
    ctx.restore();

    // 外层双金框
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.55)';
    ctx.lineWidth = 2;
    ctx.strokeRect(28, 28, W - 56, H - 56);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.22)';
    ctx.lineWidth = 1;
    ctx.strokeRect(40, 40, W - 80, H - 80);

    // 右上角朱砂印章
    ctx.save();
    ctx.fillStyle = '#B83226';
    ctx.fillRect(W - 118, 66, 50, 86);
    ctx.strokeStyle = '#F5E1A4';
    ctx.lineWidth = 1.5;
    ctx.strokeRect(W - 114, 70, 42, 78);
    ctx.fillStyle = '#FCEBD1';
    ctx.font = 'bold 24px "Noto Serif SC", "Songti SC", serif';
    ctx.textAlign = 'center';
    ctx.fillText('观', W - 93, 102);
    ctx.fillText('星', W - 93, 134);
    ctx.restore();
  }

  function wrapText(ctx, text, x, y, maxWidth, lineHeight, maxLines) {
    const chars = Array.from(text || '');
    let line = '';
    let count = 0;
    for (let i = 0; i < chars.length; i++) {
      const test = line + chars[i];
      if (ctx.measureText(test).width > maxWidth && line !== '') {
        count++;
        if (maxLines && count >= maxLines) {
          ctx.fillText(line.slice(0, -1) + '…', x, y);
          return y + lineHeight;
        }
        ctx.fillText(line, x, y);
        line = chars[i];
        y += lineHeight;
      } else {
        line = test;
      }
    }
    if (line) {
      ctx.fillText(line, x, y);
      y += lineHeight;
    }
    return y;
  }

  function extractQuote(aiText, fallback) {
    if (!aiText) return fallback;
    const m = aiText.match(/>\s*[「“]?([^」”\n]{8,60})[」”]?/);
    if (m && m[1]) return m[1].trim();
    return fallback;
  }

  function renderPersonal(canvas, chart, aiText, signature) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    // 抬头
    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", "Songti SC", serif';
    ctx.textAlign = 'center';
    ctx.fillText('观 星 阁 · 五 行 命 理 签', W / 2, 104);

    // 昵称与日主
    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'bold 52px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText(`${chart.day_master}命 · ${chart.day_nayin}`, W / 2, 198);

    ctx.fillStyle = '#C9BFA8';
    ctx.font = '24px "PingFang SC", "Microsoft YaHei", sans-serif';
    ctx.fillText(`${chart.name}  |  ${chart.gender}命 · 属${chart.zodiac}  |  ${chart.strength}`, W / 2, 248);

    // 判词卡片
    const quote = extractQuote(aiText, chart.day_master_desc);
    ctx.fillStyle = 'rgba(212, 175, 55, 0.09)';
    ctx.fillRect(68, 286, W - 136, 126);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.35)';
    ctx.strokeRect(68, 286, W - 136, 126);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'italic 26px "Noto Serif SC", "Songti SC", serif';
    ctx.textAlign = 'center';
    wrapText(ctx, `「 ${quote} 」`, W / 2, 342, W - 180, 40, 2);

    // 四柱八字宫格
    const boxW = 142;
    const gap = 16;
    const startX = (W - (boxW * 4 + gap * 3)) / 2;
    const topY = 450;

    chart.pillars.forEach((p, idx) => {
      const x = startX + idx * (boxW + gap);
      ctx.fillStyle = idx === 2 ? 'rgba(212, 175, 55, 0.14)' : 'rgba(255, 255, 255, 0.03)';
      ctx.fillRect(x, topY, boxW, 246);
      ctx.strokeStyle = idx === 2 ? '#D4AF37' : 'rgba(212, 175, 55, 0.25)';
      ctx.lineWidth = idx === 2 ? 2 : 1;
      ctx.strokeRect(x, topY, boxW, 246);

      ctx.textAlign = 'center';
      ctx.fillStyle = '#8F8776';
      ctx.font = '20px sans-serif';
      ctx.fillText(p.label, x + boxW / 2, topY + 34);

      ctx.fillStyle = '#D4AF37';
      ctx.font = 'bold 20px sans-serif';
      ctx.fillText(p.shishen, x + boxW / 2, topY + 66);

      ctx.fillStyle = WX_COLORS[p.gan_wuxing] || '#F5E1A4';
      ctx.font = 'bold 54px "Noto Serif SC", "Songti SC", serif';
      ctx.fillText(p.gan, x + boxW / 2, topY + 132);

      ctx.fillStyle = WX_COLORS[p.zhi_wuxing] || '#F5E1A4';
      ctx.fillText(p.zhi, x + boxW / 2, topY + 194);

      ctx.fillStyle = '#B8AE98';
      ctx.font = '18px sans-serif';
      ctx.fillText(p.nayin, x + boxW / 2, topY + 230);
    });

    // 五行能量条
    ctx.textAlign = 'left';
    ctx.fillStyle = '#D4AF37';
    ctx.font = 'bold 24px "Noto Serif SC", serif';
    ctx.fillText('五行能量分布', 72, 754);

    let barY = 796;
    chart.wuxing_stats.forEach((wx) => {
      ctx.fillStyle = WX_COLORS[wx.element] || '#F5E1A4';
      ctx.font = 'bold 24px "Noto Serif SC", serif';
      ctx.fillText(wx.element, 72, barY);

      ctx.fillStyle = 'rgba(255,255,255,0.08)';
      ctx.fillRect(118, barY - 18, 430, 18);

      ctx.fillStyle = WX_COLORS[wx.element] || '#D4AF37';
      ctx.fillRect(118, barY - 18, Math.max(12, (430 * wx.percent) / 100), 18);

      ctx.fillStyle = '#EDE6D6';
      ctx.font = '21px sans-serif';
      ctx.textAlign = 'right';
      ctx.fillText(`${wx.percent}%  ${wx.level}`, W - 72, barY);
      ctx.textAlign = 'left';
      barY += 44;
    });

    // 喜用神与开运元素
    const infoY = 1024;
    ctx.fillStyle = 'rgba(212, 175, 55, 0.08)';
    ctx.fillRect(68, infoY, W - 136, 142);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.25)';
    ctx.strokeRect(68, infoY, W - 136, 142);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = '21px "PingFang SC", sans-serif';
    const shortColors = (chart.lucky_colors || []).map((c) => c.split('/')[0]).join('、');
    const favLine = `喜用五行：${chart.favorable.join('、')}   |   幸运色：${shortColors}   |   吉方：${(chart.lucky_dirs || []).slice(0, 2).join('、')}`;
    wrapText(ctx, favLine, 92, infoY + 44, W - 184, 32, 2);
    const shenShaNames = (chart.shensha || []).slice(0, 4).map((s) => s.name).join(' · ') || '平和清贵';
    ctx.fillStyle = '#C9BFA8';
    wrapText(ctx, `命带亮点：${shenShaNames}`, 92, infoY + 106, W - 184, 32, 1);

    // 底部署名
    ctx.textAlign = 'center';
    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 五行算命大师 · 免费精准排盘', W / 2, H - 64);
  }

  function renderHepan(canvas, hepan, aiText, signature) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", "Songti SC", serif';
    ctx.textAlign = 'center';
    ctx.fillText('观 星 阁 · 双 人 灵 魂 合 盘 签', W / 2, 104);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'bold 46px "Noto Serif SC", serif';
    ctx.fillText(`${hepan.person_a.name}  ×  ${hepan.person_b.name}`, W / 2, 194);

    ctx.fillStyle = '#E06C5A';
    ctx.font = 'bold 96px "Noto Serif SC", serif';
    ctx.fillText(`${hepan.score}`, W / 2 - 20, 322);
    ctx.fillStyle = '#C9BFA8';
    ctx.font = '28px sans-serif';
    ctx.fillText('/ 100', W / 2 + 72, 316);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = '28px "Noto Serif SC", serif';
    ctx.fillText(hepan.match_type, W / 2, 378);

    // 缘分判词
    const quote = extractQuote(aiText, hepan.complement);
    ctx.fillStyle = 'rgba(212, 175, 55, 0.09)';
    ctx.fillRect(68, 422, W - 136, 146);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.35)';
    ctx.strokeRect(68, 422, W - 136, 146);
    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'italic 26px "Noto Serif SC", serif';
    wrapText(ctx, `「 ${quote} 」`, W / 2, 480, W - 180, 42, 3);

    // 双方日主对比
    const items = [
      { k: '双方日主', v: `${hepan.person_a.name}（${hepan.person_a.day_master} · ${hepan.person_a.day_nayin}） × ${hepan.person_b.name}（${hepan.person_b.day_master} · ${hepan.person_b.day_nayin}）` },
      { k: '灵魂磁场', v: hepan.day_gan_rel },
      { k: '相处默契', v: hepan.day_zhi_rel },
      { k: '五行互补', v: hepan.complement },
      { k: '生肖参考', v: hepan.zodiac_rel },
    ];

    let y = 626;
    ctx.textAlign = 'left';
    items.forEach((it) => {
      ctx.fillStyle = '#D4AF37';
      ctx.font = 'bold 23px "Noto Serif SC", serif';
      ctx.fillText(`✦ ${it.k}`, 72, y);
      y += 36;
      ctx.fillStyle = '#EDE6D6';
      ctx.font = '22px "PingFang SC", sans-serif';
      y = wrapText(ctx, it.v, 72, y, W - 144, 34, 2) + 20;
    });

    ctx.textAlign = 'center';
    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 五行算命大师 · 双人缘分合盘', W / 2, H - 64);
  }

  // 生成每日开运日签（750 x 1280）
  function renderDailyCard(canvas, chart, daily, signature) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText('观 星 阁 · 每 日 开 运 日 签', W / 2, 102);

    ctx.fillStyle = '#EDE6D6';
    ctx.font = '24px "PingFang SC", sans-serif';
    ctx.fillText(`${daily.date_solar}  ·  农历 ${daily.date_lunar}`, W / 2, 154);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'bold 46px "Noto Serif SC", serif';
    ctx.fillText(`${daily.day_gan_zhi}日  ·  ${daily.level}`, W / 2, 232);

    ctx.fillStyle = '#52D1A0';
    ctx.font = 'bold 92px "Noto Serif SC", serif';
    ctx.fillText(`${daily.score}`, W / 2 - 22, 348);
    ctx.fillStyle = '#C9BFA8';
    ctx.font = '26px sans-serif';
    ctx.fillText('/ 100 今日运势', W / 2 + 100, 342);

    ctx.fillStyle = '#C9BFA8';
    ctx.font = '22px "PingFang SC", sans-serif';
    ctx.fillText(`${chart.name}（${chart.day_master}日主）  |  今日主星：${daily.day_shishen}`, W / 2, 404);

    // 今日签语框
    ctx.fillStyle = 'rgba(212, 175, 55, 0.1)';
    ctx.fillRect(68, 444, W - 136, 134);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.35)';
    ctx.strokeRect(68, 444, W - 136, 134);
    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'italic 26px "Noto Serif SC", serif';
    wrapText(ctx, `「 ${daily.quote} 」`, W / 2, 502, W - 180, 42, 2);

    // 详情条目
    const items = [
      { k: '今日总评', v: daily.summary },
      { k: '地支感应', v: daily.zhi_relation },
      { k: '今日宜', v: (daily.suitable || []).join('  ·  ') },
      { k: '今日忌', v: (daily.avoid || []).join('  ·  ') },
      { k: '今日吉时', v: daily.lucky_hour },
      { k: '开运穿搭色', v: daily.lucky_color },
    ];
    let y = 636;
    ctx.textAlign = 'left';
    items.forEach((it) => {
      ctx.fillStyle = '#D4AF37';
      ctx.font = 'bold 22px "Noto Serif SC", serif';
      ctx.fillText(`✦ ${it.k}`, 74, y);
      y += 34;
      ctx.fillStyle = '#EDE6D6';
      ctx.font = '22px "PingFang SC", sans-serif';
      y = wrapText(ctx, it.v, 74, y, W - 148, 33, 2) + 18;
    });

    ctx.textAlign = 'center';
    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 五行算命大师 · 每日开运日签', W / 2, H - 64);
  }

  // 生成周易六十四卦古风卦象签（750 x 1280）
  function renderDivinationCard(canvas, d, aiText, signature) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", serif';
    ctx.fillText('观 星 阁 · 梅 花 易 数 卦 象 签', W / 2, 102);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'bold 46px "Noto Serif SC", serif';
    ctx.fillText(`${d.main_hex.name}  之  ${d.changed_hex.name}`, W / 2, 188);

    ctx.fillStyle = '#C9BFA8';
    ctx.font = '22px "PingFang SC", sans-serif';
    ctx.fillText(`${d.tendency}  |  ${d.moving_line_str}  |  ${d.divined_at}`, W / 2, 238);

    // 所问之事
    ctx.fillStyle = 'rgba(212, 175, 55, 0.08)';
    ctx.fillRect(68, 274, W - 136, 98);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.3)';
    ctx.strokeRect(68, 274, W - 136, 98);
    ctx.fillStyle = '#F5E1A4';
    ctx.font = '23px "PingFang SC", sans-serif';
    wrapText(ctx, `所问：${d.question}`, W / 2, 326, W - 176, 36, 2);

    // 绘制本卦 / 互卦 / 变卦三组六爻
    const hexes = [
      { role: '本卦 · 现状', h: d.main_hex, showMove: true },
      { role: '互卦 · 过程', h: d.mutual_hex, showMove: false },
      { role: '变卦 · 结局', h: d.changed_hex, showMove: false },
    ];
    const boxW = 190;
    const gap = 22;
    const sx = (W - (boxW * 3 + gap * 2)) / 2;
    const topY = 412;

    hexes.forEach((item, idx) => {
      const x = sx + idx * (boxW + gap);
      ctx.fillStyle = idx === 0 ? 'rgba(212, 175, 55, 0.13)' : 'rgba(255,255,255,0.03)';
      ctx.fillRect(x, topY, boxW, 290);
      ctx.strokeStyle = idx === 0 ? '#D4AF37' : 'rgba(212, 175, 55, 0.25)';
      ctx.strokeRect(x, topY, boxW, 290);

      ctx.textAlign = 'center';
      ctx.fillStyle = '#9E947E';
      ctx.font = '19px sans-serif';
      ctx.fillText(item.role, x + boxW / 2, topY + 34);

      ctx.fillStyle = '#F5E1A4';
      ctx.font = 'bold 28px "Noto Serif SC", serif';
      ctx.fillText(item.h.name, x + boxW / 2, topY + 76);

      // 自上而下绘制 6 爻（索引 5 到 0）
      for (let li = 5; li >= 0; li--) {
        const y = topY + 104 + (5 - li) * 24;
        const isYang = item.h.lines[li] === 1;
        const isMove = item.showMove && d.moving_line === li + 1;
        ctx.fillStyle = isMove ? '#F06A5A' : '#E5C675';
        const lw = 126;
        const lx = x + (boxW - lw) / 2;
        if (isYang) {
          ctx.fillRect(lx, y, lw, 11);
        } else {
          ctx.fillRect(lx, y, 54, 11);
          ctx.fillRect(lx + 72, y, 54, 11);
        }
      }

      ctx.fillStyle = '#C9BFA8';
      ctx.font = '18px sans-serif';
      ctx.fillText(`上${item.h.upper.name}${item.h.upper.elem} 下${item.h.lower.name}${item.h.lower.elem}`, x + boxW / 2, topY + 272);
    });

    // 体用与断语
    const quote = extractQuote(aiText, d.ti_yong_rel);
    ctx.textAlign = 'left';
    ctx.fillStyle = '#D4AF37';
    ctx.font = 'bold 23px "Noto Serif SC", serif';
    ctx.fillText(`✦ 体用生克：体${d.ti_gua} × 用${d.yong_gua}`, 72, 766);

    ctx.fillStyle = '#EDE6D6';
    ctx.font = '22px "PingFang SC", sans-serif';
    wrapText(ctx, d.ti_yong_rel, 72, 808, W - 144, 34, 2);

    ctx.fillStyle = 'rgba(212, 175, 55, 0.09)';
    ctx.fillRect(68, 888, W - 136, 224);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.35)';
    ctx.strokeRect(68, 888, W - 136, 224);
    ctx.textAlign = 'center';
    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'italic 26px "Noto Serif SC", serif';
    wrapText(ctx, `「 ${quote} 」`, W / 2, 976, W - 180, 44, 3);

    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 五行算命大师 · 梅花易数', W / 2, H - 64);
  }

  // 生成观星灵签图（750 x 1280）
  function renderLotCard(canvas, lot, question, aiText, signature) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", serif';
    ctx.fillText('观 星 阁 · 祈 福 灵 签', W / 2, 102);

    // 上上签朱砂牌
    ctx.fillStyle = '#B83226';
    ctx.fillRect(W / 2 - 76, 134, 152, 48);
    ctx.fillStyle = '#FCEBD1';
    ctx.font = 'bold 26px "Noto Serif SC", serif';
    ctx.fillText(lot.level, W / 2, 168);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'bold 46px "Noto Serif SC", serif';
    ctx.fillText(lot.title, W / 2, 250);

    ctx.fillStyle = '#C9BFA8';
    ctx.font = '22px "PingFang SC", sans-serif';
    ctx.fillText(`典故：${lot.allusion}`, W / 2, 298);

    // 四句签诗框
    ctx.fillStyle = 'rgba(212, 175, 55, 0.1)';
    ctx.fillRect(68, 344, W - 136, 286);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.4)';
    ctx.strokeRect(68, 344, W - 136, 286);

    const poemLines = (lot.poem || '').split('\n');
    ctx.fillStyle = '#FFF0BF';
    ctx.font = 'bold 31px "Noto Serif SC", "Songti SC", serif';
    let py = 430;
    poemLines.forEach((ln) => {
      ctx.fillText(ln, W / 2, py);
      py += 64;
    });

    // 传统解曰与所问
    ctx.textAlign = 'left';
    ctx.fillStyle = '#D4AF37';
    ctx.font = 'bold 23px "Noto Serif SC", serif';
    ctx.fillText('✦ 传统解曰', 74, 696);
    ctx.fillStyle = '#EDE6D6';
    ctx.font = '23px "PingFang SC", sans-serif';
    wrapText(ctx, lot.classic, 74, 738, W - 148, 36, 2);

    if (question) {
      ctx.fillStyle = '#D4AF37';
      ctx.font = 'bold 23px "Noto Serif SC", serif';
      ctx.fillText('✦ 缘主所问', 74, 838);
      ctx.fillStyle = '#C9BFA8';
      ctx.font = '22px "PingFang SC", sans-serif';
      wrapText(ctx, question, 74, 880, W - 148, 34, 2);
    }

    const quote = extractQuote(aiText, lot.classic);
    ctx.fillStyle = 'rgba(212, 175, 55, 0.08)';
    ctx.fillRect(68, 964, W - 136, 160);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.28)';
    ctx.strokeRect(68, 964, W - 136, 160);
    ctx.textAlign = 'center';
    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'italic 24px "Noto Serif SC", serif';
    wrapText(ctx, `「 ${quote} 」`, W / 2, 1030, W - 176, 38, 3);

    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 五行算命大师 · 观星灵签', W / 2, H - 64);
  }

  // 生成古风星座签 / 双人星座配对签（750 x 1280）
  function renderConstellationCard(canvas, res, aiText, signature) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", serif';
    ctx.fillText(res.mode === 'match' ? '观 星 阁 · 十 二 星 座 配 对 签' : '观 星 阁 · 十 二 星 座 命 理 签', W / 2, 102);

    if (res.mode === 'match' && res.sign_b) {
      ctx.fillStyle = '#F5E1A4';
      ctx.font = 'bold 48px "Noto Serif SC", serif';
      ctx.fillText(`${res.sign.symbol} ${res.sign.name}  ×  ${res.sign_b.name} ${res.sign_b.symbol}`, W / 2, 198);

      ctx.fillStyle = '#E06C5A';
      ctx.font = 'bold 94px "Noto Serif SC", serif';
      ctx.fillText(`${res.match_score}`, W / 2 - 22, 326);
      ctx.fillStyle = '#C9BFA8';
      ctx.font = '26px sans-serif';
      ctx.fillText('/ 100 契合度', W / 2 + 88, 320);

      ctx.fillStyle = '#F5E1A4';
      ctx.font = '28px "Noto Serif SC", serif';
      ctx.fillText(`${res.match_type}  ·  ${res.relation}`, W / 2, 384);

      const quote = extractQuote(aiText, res.element_rel);
      ctx.fillStyle = 'rgba(212, 175, 55, 0.09)';
      ctx.fillRect(68, 430, W - 136, 150);
      ctx.strokeStyle = 'rgba(212, 175, 55, 0.35)';
      ctx.strokeRect(68, 430, W - 136, 150);
      ctx.fillStyle = '#F5E1A4';
      ctx.font = 'italic 26px "Noto Serif SC", serif';
      wrapText(ctx, `「 ${quote} 」`, W / 2, 492, W - 180, 42, 3);

      const rows = [
        { k: '四象化学反应', v: res.element_rel },
        { k: `${res.sign.name}（${res.sign.element}·${res.sign.modality}）`, v: res.sign.outer_inner },
        { k: `${res.sign_b.name}（${res.sign_b.element}·${res.sign_b.modality}）`, v: res.sign_b.outer_inner },
      ];
      let y = 640;
      ctx.textAlign = 'left';
      rows.forEach((it) => {
        ctx.fillStyle = '#D4AF37';
        ctx.font = 'bold 23px "Noto Serif SC", serif';
        ctx.fillText(`✦ ${it.k}`, 74, y);
        y += 38;
        ctx.fillStyle = '#EDE6D6';
        ctx.font = '22px "PingFang SC", sans-serif';
        y = wrapText(ctx, it.v, 74, y, W - 148, 35, 3) + 28;
      });
    } else {
      ctx.fillStyle = '#F5E1A4';
      ctx.font = 'bold 74px "Noto Serif SC", serif';
      ctx.fillText(res.sign.symbol, W / 2, 204);

      ctx.font = 'bold 46px "Noto Serif SC", serif';
      ctx.fillText(`${res.sign.name} · ${res.sign.en_name}`, W / 2, 272);

      ctx.fillStyle = '#C9BFA8';
      ctx.font = '22px "PingFang SC", sans-serif';
      const subLine = res.bazi_chart
        ? `${res.name}  |  ${res.sign.element}·${res.sign.modality}  |  日主 ${res.bazi_chart.day_master}`
        : `${res.name}  |  ${res.sign.element}·${res.sign.modality}  |  守护星：${res.sign.ruler}`;
      ctx.fillText(subLine, W / 2, 322);

      const quote = extractQuote(aiText, res.sign.outer_inner);
      ctx.fillStyle = 'rgba(212, 175, 55, 0.09)';
      ctx.fillRect(68, 366, W - 136, 146);
      ctx.strokeStyle = 'rgba(212, 175, 55, 0.35)';
      ctx.strokeRect(68, 366, W - 136, 146);
      ctx.fillStyle = '#F5E1A4';
      ctx.font = 'italic 26px "Noto Serif SC", serif';
      wrapText(ctx, `「 ${quote} 」`, W / 2, 424, W - 180, 42, 3);

      const rows = [
        { k: '核心星象关键词', v: `${res.sign.keywords}（今日能量 ${res.today_score}/100）` },
        { k: '外在人设 × 内在真实', v: res.sign.outer_inner },
        { k: '感情恋爱密码', v: res.sign.love_style },
        { k: '事业搞钱优势', v: res.sign.career_style },
        { k: '开运幸运元素', v: `幸运色：${res.sign.lucky_color}  |  数字：${res.sign.lucky_num}  |  晶石：${res.sign.lucky_stone}` },
      ];
      let y = 574;
      ctx.textAlign = 'left';
      rows.forEach((it) => {
        ctx.fillStyle = '#D4AF37';
        ctx.font = 'bold 22px "Noto Serif SC", serif';
        ctx.fillText(`✦ ${it.k}`, 74, y);
        y += 34;
        ctx.fillStyle = '#EDE6D6';
        ctx.font = '21px "PingFang SC", sans-serif';
        y = wrapText(ctx, it.v, 74, y, W - 148, 33, 2) + 22;
      });
    }

    ctx.textAlign = 'center';
    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 五行算命大师 · 十二星座', W / 2, H - 64);
  }

  function isTableRowLine(line) {
    return /^\|.*\|$/.test(line) && line.split('|').length >= 3;
  }

  function isTableSepLine(line) {
    return /^\|[\s:-]+(\|[\s:-]+)+\|?$/.test(line);
  }

  function parseTableCells(line) {
    return line
      .replace(/^\|/, '')
      .replace(/\|$/, '')
      .split('|')
      .map((c) => c.trim().replace(/\*\*(.+?)\*\*/g, '$1').replace(/`([^`]+)`/g, '$1'));
  }

  // 解析 Markdown 为可排版块（完整支持表格、行间空行容错表格、分割线、多级标题、引用、有序/无序列表）
  function parseMdBlocks(md) {
    const blocks = [];
    const rawLines = (md || '').replace(/\r/g, '').split('\n');
    let i = 0;

    while (i < rawLines.length) {
      const line = rawLines[i].trim();
      if (!line) {
        i++;
        continue;
      }

      // 表格识别（容错：允许表格行之间夹杂空行）
      if (isTableRowLine(line)) {
        const tableLines = [];
        let j = i;
        while (j < rawLines.length) {
          const cur = rawLines[j].trim();
          if (cur === '') {
            // 向前看下一个非空行，如果仍是表格行则跳过空行继续合并
            let k = j + 1;
            while (k < rawLines.length && rawLines[k].trim() === '') k++;
            if (k < rawLines.length && isTableRowLine(rawLines[k].trim())) {
              j = k;
              continue;
            }
            break;
          }
          if (isTableRowLine(cur)) {
            tableLines.push(cur);
            j++;
          } else {
            break;
          }
        }

        if (tableLines.length >= 2) {
          const headers = parseTableCells(tableLines[0]);
          const rows = [];
          for (let r = 1; r < tableLines.length; r++) {
            if (isTableSepLine(tableLines[r])) continue;
            rows.push(parseTableCells(tableLines[r]));
          }
          blocks.push({ type: 'table', headers, rows });
          i = j;
          continue;
        }
      }

      const clean = line
        .replace(/\*\*(.+?)\*\*/g, '$1')
        .replace(/\*(.+?)\*/g, '$1')
        .replace(/`([^`]+)`/g, '$1');

      if (/^[-*_]{3,}$/.test(clean)) {
        blocks.push({ type: 'hr' });
      } else if (clean.startsWith('#### ')) {
        blocks.push({ type: 'h4', text: clean.slice(5).trim() });
      } else if (clean.startsWith('### ')) {
        blocks.push({ type: 'h3', text: clean.slice(4).trim() });
      } else if (clean.startsWith('## ')) {
        blocks.push({ type: 'h3', text: clean.slice(3).trim() });
      } else if (clean.startsWith('# ')) {
        blocks.push({ type: 'h3', text: clean.slice(2).trim() });
      } else if (clean.startsWith('> ')) {
        blocks.push({ type: 'quote', text: clean.slice(2).trim() });
      } else if (clean.startsWith('- ') || clean.startsWith('* ') || clean.startsWith('• ')) {
        blocks.push({ type: 'li', text: '• ' + clean.slice(2).trim() });
      } else if (/^\d+\.\s+/.test(clean)) {
        blocks.push({ type: 'li', text: clean });
      } else {
        blocks.push({ type: 'p', text: clean });
      }
      i++;
    }
    return blocks;
  }

  function splitLines(ctx, text, maxWidth) {
    const chars = Array.from(text || '');
    const res = [];
    let line = '';
    for (let i = 0; i < chars.length; i++) {
      const test = line + chars[i];
      if (ctx.measureText(test).width > maxWidth && line !== '') {
        res.push(line);
        line = chars[i];
      } else {
        line = test;
      }
    }
    if (line) res.push(line);
    return res.length ? res : [''];
  }

  // 智能计算表格列宽（短列如“大运/年龄”占小宽，长描述列占大宽）
  function computeColWidths(headers, rows, totalW) {
    const colCount = headers.length;
    if (colCount <= 0) return [];
    const weights = new Array(colCount).fill(1);
    for (let c = 0; c < colCount; c++) {
      let maxLen = Array.from(headers[c] || '').length;
      for (const row of rows) {
        const len = Array.from(row[c] || '').length;
        if (len > maxLen) maxLen = len;
      }
      weights[c] = Math.min(28, Math.max(4, maxLen));
    }
    const sum = weights.reduce((a, b) => a + b, 0);
    return weights.map((w) => Math.max(88, Math.floor((w / sum) * totalW)));
  }

  // 生成大师深度解读 / 追问问答自适应长图 PNG
  function renderReadingPoster(canvas, meta, aiText, signature) {
    canvas.width = W;
    const ctx = canvas.getContext('2d');
    const blocks = parseMdBlocks(aiText);

    // 第一遍：精确预排版测量总高度
    const contentX = 60;
    const contentW = W - 120;
    const headerH = 296;
    let cursorY = headerH + 20;
    const laidOut = [];

    for (const b of blocks) {
      if (b.type === 'hr') {
        cursorY += 10;
        laidOut.push({ type: 'hr', y: cursorY });
        cursorY += 20;
      } else if (b.type === 'h3') {
        cursorY += 18;
        ctx.font = 'bold 26px "Noto Serif SC", "Songti SC", serif';
        const lines = splitLines(ctx, b.text, contentW);
        laidOut.push({ type: 'h3', lines, y: cursorY });
        cursorY += lines.length * 38 + 16;
      } else if (b.type === 'h4') {
        cursorY += 12;
        ctx.font = 'bold 23px "Noto Serif SC", "Songti SC", serif';
        const lines = splitLines(ctx, b.text, contentW);
        laidOut.push({ type: 'h4', lines, y: cursorY });
        cursorY += lines.length * 34 + 10;
      } else if (b.type === 'quote') {
        cursorY += 6;
        ctx.font = 'italic 22px "Noto Serif SC", "Songti SC", serif';
        const lines = splitLines(ctx, b.text, contentW - 44);
        const boxH = lines.length * 35 + 24;
        laidOut.push({ type: 'quote', lines, y: cursorY, boxH });
        cursorY += boxH + 16;
      } else if (b.type === 'table') {
        cursorY += 8;
        const colWidths = computeColWidths(b.headers, b.rows, contentW);
        // 微调最后一列对齐总宽
        const usedW = colWidths.reduce((a, c) => a + c, 0);
        if (colWidths.length > 0) colWidths[colWidths.length - 1] += contentW - usedW;

        ctx.font = 'bold 19px "Noto Serif SC", sans-serif';
        const headerCells = b.headers.map((h, ci) => splitLines(ctx, h, colWidths[ci] - 18));
        const headerRowH = Math.max(...headerCells.map((ls) => ls.length)) * 28 + 20;

        ctx.font = '19px "PingFang SC", "Microsoft YaHei", sans-serif';
        const bodyRows = b.rows.map((row) => {
          const cells = b.headers.map((_, ci) => splitLines(ctx, row[ci] || '', colWidths[ci] - 18));
          const rowH = Math.max(...cells.map((ls) => ls.length)) * 28 + 18;
          return { cells, rowH };
        });

        const tableH = headerRowH + bodyRows.reduce((acc, r) => acc + r.rowH, 0);
        laidOut.push({ type: 'table', y: cursorY, colWidths, headerCells, headerRowH, bodyRows, tableH });
        cursorY += tableH + 18;
      } else if (b.type === 'li') {
        ctx.font = '21px "PingFang SC", "Microsoft YaHei", sans-serif';
        const lines = splitLines(ctx, b.text, contentW - 14);
        laidOut.push({ type: 'li', lines, y: cursorY });
        cursorY += lines.length * 34 + 10;
      } else {
        ctx.font = '21px "PingFang SC", "Microsoft YaHei", sans-serif';
        const lines = splitLines(ctx, b.text, contentW);
        laidOut.push({ type: 'p', lines, y: cursorY });
        cursorY += lines.length * 35 + 14;
      }
    }

    const totalH = Math.max(960, Math.min(12000, cursorY + 130));
    canvas.height = totalH;

    // 第二遍：绘制整幅新中式暗黑鎏金长卷
    const bg = ctx.createLinearGradient(0, 0, 0, totalH);
    bg.addColorStop(0, '#121520');
    bg.addColorStop(0.5, '#090A10');
    bg.addColorStop(1, '#141118');
    ctx.fillStyle = bg;
    ctx.fillRect(0, 0, W, totalH);

    // 外双金框
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.5)';
    ctx.lineWidth = 2;
    ctx.strokeRect(24, 24, W - 48, totalH - 48);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.2)';
    ctx.lineWidth = 1;
    ctx.strokeRect(36, 36, W - 72, totalH - 72);

    // 右上角朱砂印章
    const stampTop = meta.stampTop || '精';
    const stampBot = meta.stampBot || '批';
    ctx.save();
    ctx.fillStyle = '#B83226';
    ctx.fillRect(W - 112, 58, 48, 82);
    ctx.strokeStyle = '#F5E1A4';
    ctx.lineWidth = 1.5;
    ctx.strokeRect(W - 108, 62, 40, 74);
    ctx.fillStyle = '#FCEBD1';
    ctx.font = 'bold 23px "Noto Serif SC", "Songti SC", serif';
    ctx.textAlign = 'center';
    ctx.fillText(stampTop, W - 88, 92);
    ctx.fillText(stampBot, W - 88, 123);
    ctx.restore();

    // 抬头与命盘摘要卡
    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = '21px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText(meta.banner || '观 星 阁 · 大 师 深 度 精 批 长 卷', W / 2, 90);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'bold 34px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText(meta.title || '五行命理深度解读', W / 2, 150);

    ctx.fillStyle = 'rgba(212, 175, 55, 0.08)';
    ctx.fillRect(contentX, 180, contentW, 92);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.28)';
    ctx.strokeRect(contentX, 180, contentW, 92);

    ctx.fillStyle = '#EDE6D6';
    ctx.font = '20px "PingFang SC", "Microsoft YaHei", sans-serif';
    ctx.fillText(meta.line1 || '', W / 2, 216);
    ctx.fillStyle = '#D4AF37';
    ctx.font = '19px "PingFang SC", "Microsoft YaHei", sans-serif';
    ctx.fillText(meta.line2 || '', W / 2, 252);

    // 渲染正文块
    ctx.textAlign = 'left';
    for (const item of laidOut) {
      if (item.type === 'hr') {
        const grad = ctx.createLinearGradient(contentX, item.y, W - contentX, item.y);
        grad.addColorStop(0, 'transparent');
        grad.addColorStop(0.5, 'rgba(212, 175, 55, 0.45)');
        grad.addColorStop(1, 'transparent');
        ctx.strokeStyle = grad;
        ctx.lineWidth = 1.2;
        ctx.beginPath();
        ctx.moveTo(contentX, item.y + 8);
        ctx.lineTo(W - contentX, item.y + 8);
        ctx.stroke();
      } else if (item.type === 'h3') {
        ctx.fillStyle = '#F5E1A4';
        ctx.font = 'bold 26px "Noto Serif SC", "Songti SC", serif';
        let y = item.y + 24;
        for (const ln of item.lines) {
          ctx.fillText(ln, contentX, y);
          y += 38;
        }
        ctx.strokeStyle = 'rgba(212, 175, 55, 0.25)';
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.moveTo(contentX, y - 24);
        ctx.lineTo(W - contentX, y - 24);
        ctx.stroke();
      } else if (item.type === 'h4') {
        ctx.fillStyle = '#D4AF37';
        ctx.font = 'bold 23px "Noto Serif SC", "Songti SC", serif';
        let y = item.y + 22;
        for (const ln of item.lines) {
          ctx.fillText(ln, contentX, y);
          y += 34;
        }
      } else if (item.type === 'quote') {
        ctx.fillStyle = 'rgba(212, 175, 55, 0.09)';
        ctx.fillRect(contentX, item.y, contentW, item.boxH);
        ctx.fillStyle = '#D4AF37';
        ctx.fillRect(contentX, item.y, 5, item.boxH);
        ctx.fillStyle = '#F5E1A4';
        ctx.font = 'italic 22px "Noto Serif SC", "Songti SC", serif';
        let y = item.y + 32;
        for (const ln of item.lines) {
          ctx.fillText(ln, contentX + 20, y);
          y += 35;
        }
      } else if (item.type === 'table') {
        let ty = item.y;
        // 外框
        ctx.fillStyle = 'rgba(10, 12, 18, 0.72)';
        ctx.fillRect(contentX, ty, contentW, item.tableH);
        ctx.strokeStyle = 'rgba(212, 175, 55, 0.32)';
        ctx.lineWidth = 1;
        ctx.strokeRect(contentX, ty, contentW, item.tableH);

        // 表头背景与文字
        ctx.fillStyle = 'rgba(212, 175, 55, 0.16)';
        ctx.fillRect(contentX, ty, contentW, item.headerRowH);
        ctx.fillStyle = '#F5E1A4';
        ctx.font = 'bold 19px "Noto Serif SC", sans-serif';
        let cx = contentX;
        item.headerCells.forEach((lines, ci) => {
          let ly = ty + 26;
          lines.forEach((ln) => {
            ctx.fillText(ln, cx + 9, ly);
            ly += 28;
          });
          cx += item.colWidths[ci];
        });
        ty += item.headerRowH;

        // 数据行
        item.bodyRows.forEach((row, ri) => {
          if (ri % 2 === 1) {
            ctx.fillStyle = 'rgba(255, 255, 255, 0.025)';
            ctx.fillRect(contentX, ty, contentW, row.rowH);
          }
          ctx.strokeStyle = 'rgba(212, 175, 55, 0.14)';
          ctx.beginPath();
          ctx.moveTo(contentX, ty);
          ctx.lineTo(contentX + contentW, ty);
          ctx.stroke();

          ctx.fillStyle = '#E5DEC9';
          ctx.font = '19px "PingFang SC", "Microsoft YaHei", sans-serif';
          let rx = contentX;
          row.cells.forEach((lines, ci) => {
            let ly = ty + 26;
            lines.forEach((ln) => {
              ctx.fillText(ln, rx + 9, ly);
              ly += 28;
            });
            rx += item.colWidths[ci];
          });
          ty += row.rowH;
        });

        // 竖向分隔线
        let vx = contentX;
        ctx.strokeStyle = 'rgba(212, 175, 55, 0.14)';
        for (let ci = 0; ci < item.colWidths.length - 1; ci++) {
          vx += item.colWidths[ci];
          ctx.beginPath();
          ctx.moveTo(vx, item.y);
          ctx.lineTo(vx, item.y + item.tableH);
          ctx.stroke();
        }
      } else if (item.type === 'li') {
        ctx.fillStyle = '#E5DEC9';
        ctx.font = '21px "PingFang SC", "Microsoft YaHei", sans-serif';
        let y = item.y + 23;
        for (const ln of item.lines) {
          ctx.fillText(ln, contentX + 10, y);
          y += 34;
        }
      } else {
        ctx.fillStyle = '#DED6C3';
        ctx.font = '21px "PingFang SC", "Microsoft YaHei", sans-serif';
        let y = item.y + 23;
        for (const ln of item.lines) {
          ctx.fillText(ln, contentX, y);
          y += 35;
        }
      }
    }

    // 底部署名
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.22)';
    ctx.beginPath();
    ctx.moveTo(contentX, totalH - 96);
    ctx.lineTo(W - contentX, totalH - 96);
    ctx.stroke();

    ctx.textAlign = 'center';
    ctx.fillStyle = '#B8AE98';
    ctx.font = '20px "PingFang SC", sans-serif';
    ctx.fillText(signature || '观星阁 · 五行算命大师 · 仅供传统文化交流参考', W / 2, totalH - 58);
  }

  // 生成韦特塔罗三张牌阵签图（750 x 1280）
  function renderTarotCard(canvas, tarot, aiText, signature) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText('观 星 阁 · 韦 特 塔 罗 牌 阵', W / 2, 102);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'bold 42px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText('时间之流 · 三张牌阵', W / 2, 184);

    ctx.fillStyle = '#C9BFA8';
    ctx.font = '22px "PingFang SC", sans-serif';
    ctx.fillText(`${tarot.name || '有缘人'}  |  ${tarot.category || '综合抉择'}  |  ${tarot.drawn_at || ''}`, W / 2, 232);

    // 所问问题卡片
    ctx.fillStyle = 'rgba(212, 175, 55, 0.08)';
    ctx.fillRect(68, 264, W - 136, 92);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.3)';
    ctx.strokeRect(68, 264, W - 136, 92);
    ctx.fillStyle = '#EDE6D6';
    ctx.font = '22px "PingFang SC", sans-serif';
    wrapText(ctx, `所问：${tarot.question || '近期运势与方向指引'}`, W / 2, 310, W - 180, 32, 2);

    // 三张大阿卡纳牌面
    const cards = tarot.cards || [];
    const cardW = 192;
    const cardH = 396;
    const gap = 20;
    const startX = (W - (cardW * 3 + gap * 2)) / 2;
    const cardY = 388;

    cards.forEach((c, idx) => {
      const x = startX + idx * (cardW + gap);
      const isRev = !!c.reversed;

      // 牌身底色与双金边
      ctx.fillStyle = isRev ? 'rgba(184, 50, 38, 0.14)' : 'rgba(212, 175, 55, 0.10)';
      ctx.fillRect(x, cardY, cardW, cardH);
      ctx.strokeStyle = isRev ? 'rgba(224, 96, 80, 0.65)' : 'rgba(212, 175, 55, 0.58)';
      ctx.lineWidth = 2;
      ctx.strokeRect(x, cardY, cardW, cardH);
      ctx.strokeStyle = 'rgba(212, 175, 55, 0.22)';
      ctx.lineWidth = 1;
      ctx.strokeRect(x + 8, cardY + 8, cardW - 16, cardH - 16);

      // 牌位标签（过去/现在/未来）
      ctx.textAlign = 'center';
      ctx.fillStyle = '#D4AF37';
      ctx.font = 'bold 18px "PingFang SC", sans-serif';
      ctx.fillText(c.position || '', x + cardW / 2, cardY + 38);

      // 罗马数字
      ctx.fillStyle = '#B8AE98';
      ctx.font = '18px Georgia, serif';
      ctx.fillText(c.roman || '', x + cardW / 2, cardY + 72);

      // 中心神秘符号（逆位旋转 180°）
      ctx.save();
      ctx.translate(x + cardW / 2, cardY + 150);
      if (isRev) ctx.rotate(Math.PI);
      ctx.fillStyle = isRev ? '#F0887A' : '#FFF0BF';
      ctx.font = '56px "Segoe UI Symbol", "Noto Serif SC", serif';
      ctx.textBaseline = 'middle';
      ctx.fillText(c.symbol || '✦', 0, 0);
      ctx.restore();
      ctx.textBaseline = 'alphabetic';

      // 正/逆位徽章
      ctx.fillStyle = isRev ? '#B83226' : 'rgba(212, 175, 55, 0.22)';
      ctx.fillRect(x + cardW / 2 - 36, cardY + 204, 72, 28);
      ctx.fillStyle = isRev ? '#FCEBD1' : '#F5E1A4';
      ctx.font = 'bold 16px "PingFang SC", sans-serif';
      ctx.fillText(c.orient_text || (isRev ? '逆位' : '正位'), x + cardW / 2, cardY + 224);

      // 中英文牌名
      ctx.fillStyle = '#F5E1A4';
      ctx.font = 'bold 26px "Noto Serif SC", serif';
      ctx.fillText(c.name || '', x + cardW / 2, cardY + 272);

      ctx.fillStyle = '#9E947E';
      ctx.font = '14px Georgia, sans-serif';
      ctx.fillText(c.en_name || '', x + cardW / 2, cardY + 298);

      // 关键词
      ctx.fillStyle = '#DED6C3';
      ctx.font = '16px "PingFang SC", sans-serif';
      wrapText(ctx, c.keyword || '', x + cardW / 2, cardY + 336, cardW - 24, 24, 2);
    });

    // 塔罗总谕
    const fallbackQuote = cards.map((c) => `${c.name}(${c.orient_text})`).join(' · ');
    const quote = extractQuote(aiText, fallbackQuote);
    ctx.fillStyle = 'rgba(212, 175, 55, 0.09)';
    ctx.fillRect(68, 824, W - 136, 232);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.35)';
    ctx.strokeRect(68, 824, W - 136, 232);

    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = 'bold 22px "Noto Serif SC", serif';
    ctx.fillText('✦ 牌阵总谕 ✦', W / 2, 868);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'italic 26px "Noto Serif SC", serif';
    wrapText(ctx, `「 ${quote} 」`, W / 2, 926, W - 180, 42, 3);

    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 五行算命大师 · 韦特塔罗', W / 2, H - 64);
  }

  // 在任意签图/长图右下角叠加「扫码测同款」二维码水印
  function drawQRWatermark(canvas, qrImg) {
    if (!canvas || !qrImg || !qrImg.complete || !qrImg.naturalWidth) return;
    const ctx = canvas.getContext('2d');
    const w = canvas.width;
    const h = canvas.height;
    const qrSize = 92;
    const pad = 10;
    const boxW = qrSize + pad * 2;
    const boxH = qrSize + pad * 2 + 24;
    const bx = w - boxW - 44;
    const by = h - boxH - 44;

    ctx.save();
    ctx.fillStyle = 'rgba(13, 15, 22, 0.94)';
    ctx.fillRect(bx, by, boxW, boxH);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.62)';
    ctx.lineWidth = 1.5;
    ctx.strokeRect(bx, by, boxW, boxH);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.22)';
    ctx.lineWidth = 1;
    ctx.strokeRect(bx + 4, by + 4, boxW - 8, boxH - 8);

    // 暗黑玄墨底 + 鎏金二维码，与古风签图浑然一体
    ctx.drawImage(qrImg, bx + pad, by + pad, qrSize, qrSize);

    ctx.textAlign = 'center';
    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'bold 14px "PingFang SC", "Microsoft YaHei", sans-serif';
    ctx.fillText('扫码测同款', bx + boxW / 2, by + pad + qrSize + 20);
    ctx.restore();
  }

  // 生成答案之书神谕签（750 x 1280）
  function renderAnswerBookCard(canvas, ans, signature) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText('观 星 阁 · 答 案 之 书', W / 2, 106);

    ctx.fillStyle = '#B83226';
    ctx.fillRect(W / 2 - 58, 146, 116, 44);
    ctx.fillStyle = '#FCEBD1';
    ctx.font = 'bold 24px "Noto Serif SC", serif';
    ctx.fillText(ans.tone || '神谕', W / 2, 177);

    ctx.fillStyle = '#C9BFA8';
    ctx.font = '21px "PingFang SC", sans-serif';
    ctx.fillText(`第 ${ans.no || 1} 页  ·  ${ans.drawn_at || ''}`, W / 2, 240);

    // 所问问题
    ctx.fillStyle = 'rgba(212, 175, 55, 0.08)';
    ctx.fillRect(68, 286, W - 136, 116);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.3)';
    ctx.strokeRect(68, 286, W - 136, 116);
    ctx.fillStyle = '#D4AF37';
    ctx.font = 'bold 20px "Noto Serif SC", serif';
    ctx.fillText('✦ 心中所问 ✦', W / 2, 326);
    ctx.fillStyle = '#EDE6D6';
    ctx.font = '22px "PingFang SC", sans-serif';
    wrapText(ctx, ans.question || '此刻最需要听见的一句神谕', W / 2, 368, W - 180, 32, 2);

    // 核心神谕大字框
    ctx.fillStyle = 'rgba(212, 175, 55, 0.11)';
    ctx.fillRect(68, 456, W - 136, 430);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.5)';
    ctx.lineWidth = 2;
    ctx.strokeRect(68, 456, W - 136, 430);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.2)';
    ctx.lineWidth = 1;
    ctx.strokeRect(80, 468, W - 160, 406);

    ctx.fillStyle = '#FFF0BF';
    ctx.font = 'bold 40px "Noto Serif SC", "Songti SC", serif';
    wrapText(ctx, `「 ${ans.answer || ''} 」`, W / 2, 628, W - 200, 62, 4);

    ctx.fillStyle = '#C9BFA8';
    ctx.font = '24px "PingFang SC", sans-serif';
    wrapText(ctx, ans.sub_text || '', W / 2, 816, W - 200, 36, 2);

    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 答案之书 · 此刻神谕', W / 2, H - 64);
  }

  // 生成今日好运盲盒日签（750 x 1280）
  function renderBlindBoxCard(canvas, box, signature, streak) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    if (streak && streak >= 7) {
      ctx.save();
      ctx.strokeStyle = '#F5E1A4';
      ctx.lineWidth = 4;
      ctx.strokeRect(20, 20, W - 40, H - 40);
      ctx.strokeStyle = 'rgba(212, 175, 55, 0.55)';
      ctx.lineWidth = 1.5;
      ctx.strokeRect(30, 30, W - 60, H - 60);
      ctx.fillStyle = '#B83226';
      ctx.fillRect(W / 2 - 145, 50, 290, 34);
      ctx.strokeStyle = '#F5E1A4';
      ctx.lineWidth = 1.5;
      ctx.strokeRect(W / 2 - 145, 50, 290, 34);
      ctx.textAlign = 'center';
      ctx.fillStyle = '#FFF0BF';
      ctx.font = 'bold 18px "Noto Serif SC", serif';
      ctx.fillText(`★ 七日连签 · 鎏金大吉限定（第${streak}天）`, W / 2, 73);
      ctx.restore();
    }

    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText('观 星 阁 · 今 日 好 运 盲 盒', W / 2, 118);

    ctx.fillStyle = '#C9BFA8';
    ctx.font = '22px "PingFang SC", sans-serif';
    ctx.fillText(`${box.date || ''}  ·  今日好运指数 ${box.lucky_score || 92}/100`, W / 2, 160);

    ctx.fillStyle = '#FFF0BF';
    ctx.font = 'bold 88px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText(box.keyword || '顺风', W / 2, 288);

    ctx.fillStyle = '#E5C675';
    ctx.font = 'bold 30px "Noto Serif SC", serif';
    ctx.fillText(`✦ ${box.title || '万事借东风'} ✦`, W / 2, 348);

    const rows = [
      ['今日宜', box.suitable],
      ['今日忌', box.avoid],
      ['开运穿搭色', box.lucky_color],
      ['今日宜吃', box.lucky_food],
      ['开运 BGM', box.lucky_music],
    ];
    let y = 416;
    rows.forEach(([k, v]) => {
      ctx.fillStyle = 'rgba(212, 175, 55, 0.08)';
      ctx.fillRect(68, y, W - 136, 84);
      ctx.strokeStyle = 'rgba(212, 175, 55, 0.24)';
      ctx.strokeRect(68, y, W - 136, 84);
      ctx.textAlign = 'left';
      ctx.fillStyle = '#D4AF37';
      ctx.font = 'bold 21px "Noto Serif SC", serif';
      ctx.fillText(`✦ ${k}`, 92, y + 36);
      ctx.fillStyle = '#EDE6D6';
      ctx.font = '22px "PingFang SC", sans-serif';
      ctx.fillText(v || '', 92, y + 68);
      y += 98;
    });

    ctx.textAlign = 'center';
    ctx.fillStyle = 'rgba(212, 175, 55, 0.1)';
    ctx.fillRect(68, 932, W - 136, 134);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.35)';
    ctx.strokeRect(68, 932, W - 136, 134);
    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'italic 25px "Noto Serif SC", serif';
    wrapText(ctx, `「 ${box.quote || ''} 」`, W / 2, 992, W - 180, 40, 2);

    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 每日好运盲盒', W / 2, H - 64);
  }

  // 生成周公解梦手账签（750 x 1280）
  function renderDreamCard(canvas, dream, aiText, signature) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText('观 星 阁 · 周 公 解 梦 手 账', W / 2, 106);

    ctx.fillStyle = '#FFF0BF';
    ctx.font = 'bold 64px "Segoe UI Symbol", "Noto Serif SC", serif';
    ctx.fillText('☾', W / 2, 206);

    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'bold 38px "Noto Serif SC", serif';
    ctx.fillText(`${dream.name || '有缘人'} 的梦境手账`, W / 2, 276);

    ctx.fillStyle = '#C9BFA8';
    ctx.font = '21px "PingFang SC", sans-serif';
    ctx.fillText(`醒来情绪：${dream.mood || '奇幻难忘'}  ·  ${dream.drawn_at || ''}`, W / 2, 326);

    // 梦境片段
    ctx.fillStyle = 'rgba(212, 175, 55, 0.08)';
    ctx.fillRect(68, 370, W - 136, 224);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.32)';
    ctx.strokeRect(68, 370, W - 136, 224);
    ctx.fillStyle = '#D4AF37';
    ctx.font = 'bold 21px "Noto Serif SC", serif';
    ctx.fillText('✦ 梦境片段 ✦', W / 2, 416);
    ctx.fillStyle = '#EDE6D6';
    ctx.font = '23px "PingFang SC", sans-serif';
    wrapText(ctx, dream.content || '', W / 2, 466, W - 180, 36, 3);

    // 梦境总谕
    const quote = extractQuote(aiText, '梦是潜意识寄来的一封温柔来信。');
    ctx.fillStyle = 'rgba(212, 175, 55, 0.11)';
    ctx.fillRect(68, 636, W - 136, 360);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.45)';
    ctx.lineWidth = 2;
    ctx.strokeRect(68, 636, W - 136, 360);
    ctx.fillStyle = '#D4AF37';
    ctx.font = 'bold 22px "Noto Serif SC", serif';
    ctx.fillText('✦ 梦境总谕 ✦', W / 2, 692);
    ctx.fillStyle = '#FFF0BF';
    ctx.font = 'italic 30px "Noto Serif SC", serif';
    wrapText(ctx, `「 ${quote} 」`, W / 2, 774, W - 184, 48, 4);

    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 周公解梦 × 潜意识破译', W / 2, H - 64);
  }

  // 通用古风趣味签图（号码吉凶 / 姓名测分 / 姓名速配 / 本命星宿，750 x 1280）
  function renderFunPosterCard(canvas, meta, signature) {
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    drawBackground(ctx);

    ctx.textAlign = 'center';
    ctx.fillStyle = '#D4AF37';
    ctx.font = '22px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText(meta.banner || '观 星 阁 · 专 属 灵 签', W / 2, 106);

    if (meta.badge) {
      ctx.fillStyle = '#B83226';
      ctx.fillRect(W / 2 - 76, 140, 152, 44);
      ctx.fillStyle = '#FCEBD1';
      ctx.font = 'bold 23px "Noto Serif SC", serif';
      ctx.fillText(meta.badge, W / 2, 171);
    }

    ctx.fillStyle = '#FFF0BF';
    ctx.font = 'bold 54px "Noto Serif SC", "Songti SC", serif';
    ctx.fillText(meta.title || '', W / 2, 268);

    ctx.fillStyle = '#C9BFA8';
    ctx.font = '22px "PingFang SC", sans-serif';
    ctx.fillText(meta.sub || '', W / 2, 322);

    const rows = meta.rows || [];
    let y = 378;
    rows.slice(0, 4).forEach(([k, v]) => {
      ctx.fillStyle = 'rgba(212, 175, 55, 0.08)';
      ctx.fillRect(68, y, W - 136, 98);
      ctx.strokeStyle = 'rgba(212, 175, 55, 0.28)';
      ctx.strokeRect(68, y, W - 136, 98);
      ctx.textAlign = 'left';
      ctx.fillStyle = '#D4AF37';
      ctx.font = 'bold 20px "Noto Serif SC", serif';
      ctx.fillText(`✦ ${k}`, 92, y + 36);
      ctx.fillStyle = '#EDE6D6';
      ctx.font = '21px "PingFang SC", sans-serif';
      wrapText(ctx, v || '', 92, y + 70, W - 184, 28, 1);
      y += 114;
    });

    ctx.textAlign = 'center';
    ctx.fillStyle = 'rgba(212, 175, 55, 0.11)';
    ctx.fillRect(68, 868, W - 136, 186);
    ctx.strokeStyle = 'rgba(212, 175, 55, 0.42)';
    ctx.lineWidth = 1.5;
    ctx.strokeRect(68, 868, W - 136, 186);
    ctx.fillStyle = '#F5E1A4';
    ctx.font = 'italic 25px "Noto Serif SC", serif';
    wrapText(ctx, `「 ${meta.quote || ''} 」`, W / 2, 944, W - 184, 40, 3);

    ctx.fillStyle = '#9E947E';
    ctx.font = '21px sans-serif';
    ctx.fillText(signature || '观星阁 · 五行算命大师', W / 2, H - 64);
  }

  return {
    renderPersonal,
    renderHepan,
    renderDailyCard,
    renderDivinationCard,
    renderLotCard,
    renderConstellationCard,
    renderTarotCard,
    renderAnswerBookCard,
    renderBlindBoxCard,
    renderDreamCard,
    renderFunPosterCard,
    renderReadingPoster,
    drawQRWatermark,
  };
})();
