(function () {
  'use strict';
  const $ = (id) => document.getElementById(id);
  function getGroupValue(groupName) {
    const active = document.querySelector(`.segmented[data-group="${groupName}"] .seg-btn.active`);
    return active ? active.dataset.value : '';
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


  window.AppWidgets = {
    initStarfield,
    closeAllCustomSelects,
    syncCustomSelects,
    enhanceAllSelects,
    bindDayAutoAdjust,
    syncBackToTop,
    initBackToTop,
    enableWheelHorizontalScroll,
  };
})();