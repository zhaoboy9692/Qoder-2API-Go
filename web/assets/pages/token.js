/* ═══ 页面层：账号（PAGE(key, def) 注册本页专属状态与动作） ═══ */
PAGE('token', {
  realtime: true,

  /* ── 签到状态 ── */
  checkingInId: '',
  defaultCheckinTime: '10:15',

  /* ── 账号池 ── */
  async loadAccounts(){
    try{
      const r = await this.api('/admin/api/accounts'); this.accounts = r.accounts||[];
      // Older accounts (desktop or PAT) may lack Qoder's nick_name. Backfill
      // once per page load; the server caches the result in the account so
      // subsequent loads need no upstream call.
      this._profileTrying = this._profileTrying || new Set();
      for(const acc of this.accounts){
        if(acc.nick_name || this._profileTrying.has(acc.id)) continue;
        this._profileTrying.add(acc.id);
        this.api('/admin/api/accounts/profile',{method:'POST',body:JSON.stringify({id:acc.id})})
          .then(row=>{ if(row && row.id) Object.assign(acc, row); })
          .catch(()=>{});
      }
    } catch(e){ this.toast(e.message,'err'); }  // 与 loadStats/loadKeys 一致：加载失败必须有提示
  },

  /* ── Qoder 官方设备登录（支持多链接并行授权） ── */
  qoderPendingCount(){
    return (this.qoderLoginItems||[]).filter(it=>it.status==='pending').length;
  },
  qoderDoneCount(){
    return (this.qoderLoginItems||[]).filter(it=>it.status==='authorized').length;
  },
  qoderHasInactive(){
    return (this.qoderLoginItems||[]).some(it=>it.status!=='pending');
  },
  async startQoderLogin(){
    let count = parseInt(this.qoderLoginCount, 10);
    if(!Number.isFinite(count) || count < 1) count = 1;
    if(count > 10) count = 10;
    this.qoderLoginCount = count;
    const region = this.qoderLoginRegion || 'global';
    this.qoderLoginBusy = true;
    try{
      const tasks = Array.from({length: count}, ()=>
        this.api('/admin/api/accounts/login/start',{method:'POST',body:JSON.stringify({region})})
      );
      const settled = await Promise.allSettled(tasks);
      let added = 0;
      let firstErr = '';
      for(const res of settled){
        if(res.status === 'fulfilled' && res.value && res.value.id && res.value.auth_url){
          const r = res.value;
          this.qoderLoginItems.push({
            id: r.id,
            url: r.auth_url,
            region: r.region || region,
            status: 'pending',
            statusText: '等待浏览器中完成 Qoder 授权…',
            accountLabel: '',
          });
          added++;
        } else if(res.status === 'rejected' && !firstErr){
          firstErr = (res.reason && res.reason.message) || '无法开始登录';
        }
      }
      if(added > 0){
        this.toast(added > 1 ? `已生成 ${added} 条登录链接` : '登录链接已生成', 'ok');
        this._scheduleQoderPoll();
      }
      if(firstErr){
        this.toast(firstErr, 'err');
      }
    }finally{
      this.qoderLoginBusy = false;
    }
  },
  async _copyText(text){
    if(!text) return false;
    try{
      if(navigator.clipboard && window.isSecureContext){
        await navigator.clipboard.writeText(text);
        return true;
      }
      const el = document.createElement('textarea');
      el.value = text;
      el.setAttribute('readonly', '');
      el.style.position = 'fixed';
      el.style.opacity = '0';
      document.body.appendChild(el);
      el.select();
      const ok = document.execCommand('copy');
      document.body.removeChild(el);
      return ok;
    }catch(e){
      return false;
    }
  },
  async copyQoderLoginUrl(url){
    const ok = await this._copyText(url);
    this.toast(ok ? '登录链接已复制' : '复制失败，请手动选择链接复制', ok ? 'ok' : 'err');
  },
  async copyAllPendingQoderUrls(){
    const urls = (this.qoderLoginItems||[]).filter(it=>it.status==='pending' && it.url).map(it=>it.url);
    if(!urls.length){ this.toast('暂无待授权链接','err'); return; }
    const ok = await this._copyText(urls.join('\n'));
    this.toast(ok ? `已复制 ${urls.length} 条待授权链接` : '复制失败，请逐条复制', ok ? 'ok' : 'err');
  },
  async copyAccountToken(acc){
    try{
      const r = await this.api('/admin/api/accounts/token?id='+encodeURIComponent(acc.id));
      const ok = await this._copyText(r && r.token);
      this.toast(ok ? '令牌已复制' : '复制失败，请重试', ok ? 'ok' : 'err');
    }catch(e){
      this.toast(e.message || '复制令牌失败','err');
    }
  },
  openQoderLoginUrl(url){
    if(!url) return;
    window.open(url, '_blank', 'noopener,noreferrer');
  },
  cancelQoderLoginItem(item){
    if(!item) return;
    if(item.status === 'pending' && item.id){
      this.api('/admin/api/accounts/login/cancel',{method:'POST',body:JSON.stringify({id:item.id})}).catch(()=>{});
    }
    this.qoderLoginItems = (this.qoderLoginItems||[]).filter(it=>it.id !== item.id);
    if(this.qoderPendingCount() === 0){
      clearTimeout(this._qoderPollTimer);
    }
  },
  clearInactiveQoderLogins(){
    this.qoderLoginItems = (this.qoderLoginItems||[]).filter(it=>it.status==='pending');
  },
  _scheduleQoderPoll(){
    clearTimeout(this._qoderPollTimer);
    if(!this.qoderLoginModal || this.qoderPendingCount() === 0) return;
    this._qoderPollTimer = setTimeout(()=>this.pollQoderLogin(), 1500);
  },
  async pollQoderLogin(){
    if(!this.qoderLoginModal) return;
    const pending = (this.qoderLoginItems||[]).filter(it=>it.status==='pending' && it.id);
    if(!pending.length) return;
    let anyAuthorized = false;
    await Promise.all(pending.map(async (item)=>{
      try{
        const r = await this.api('/admin/api/accounts/login/poll?id='+encodeURIComponent(item.id));
        if(item.status !== 'pending') return;
        if(r.status === 'authorized'){
          item.status = 'authorized';
          const acc = r.account || {};
          item.accountLabel = acc.nick_name || acc.user_name || acc.email || acc.id || '';
          item.statusText = item.accountLabel ? `授权成功，已添加：${item.accountLabel}` : '授权成功，账号已添加';
          anyAuthorized = true;
          this.toast(item.accountLabel ? `Qoder 账号已添加：${item.accountLabel}` : 'Qoder 账号已添加','ok');
          return;
        }
        if(r.status === 'expired'){
          item.status = 'expired';
          item.statusText = '登录已过期，请重新生成链接';
          return;
        }
        item.statusText = '等待浏览器中完成 Qoder 授权…';
      }catch(e){
        if(item.status === 'pending'){
          item.statusText = '查询登录状态失败，稍后重试…';
        }
      }
    }));
    if(anyAuthorized){
      this.loadAccounts();
    }
    if(this.qoderLoginModal && this.qoderPendingCount() > 0){
      this._scheduleQoderPoll();
    }
  },
  closeQoderLogin(){
    clearTimeout(this._qoderPollTimer);
    const pending = (this.qoderLoginItems||[]).filter(it=>it.status==='pending' && it.id);
    for(const item of pending){
      this.api('/admin/api/accounts/login/cancel',{method:'POST',body:JSON.stringify({id:item.id})}).catch(()=>{});
    }
    this.qoderLoginItems = [];
    this.qoderLoginBusy = false;
    this.qoderLoginModal = false;
  },

  /* 添加：服务端对相同 PAT 幂等（视为切换），此处不做本地去重判断 */
  async createAccount(){
    const pat = (this.accountForm.pat||'').trim();
    if(!pat){ this.toast('令牌不能为空','err'); return; }
    this.busy(async()=>{
      await this.api('/admin/api/accounts',{method:'POST',body:JSON.stringify({
        pat, note:(this.accountForm.note||'').trim(), region:(this.accountForm.region||'auto') })});
      this.toast('账号已添加','ok');
      this.accountModal = false;
      this.accountForm = {pat:'',note:'',region:'auto'};
      this.loadAccounts();
    })();
  },
  deleteAccount(acc){
    this.askConfirm('删除账号','确定删除此账号？删除后不可恢复。', ()=>{
      this.busy(async()=>{
        await this.api('/admin/api/accounts?id='+encodeURIComponent(acc.id),{method:'DELETE'});
        this.toast('账号已删除','ok'); this.loadAccounts();
      })();
    });
  },
  editAccountNote(acc){
    this.noteForm = {id:acc.id, note:acc.note||''};
    this.noteModal = true;
  },
  async saveAccountNote(){
    this.busy(async()=>{
      await this.api('/admin/api/accounts/note',{method:'POST',body:JSON.stringify({
        id:this.noteForm.id, note:(this.noteForm.note||'').trim() })});
      this.toast('备注已更新','ok');
      this.noteModal = false;
      this.loadAccounts();
    })();
  },
  /* 权重：表格内联编辑，失焦/回车即保存（1..100）；失败时回滚到原值 */
  async setAccountWeight(acc, ev){
    const el = ev.target;
    const w = Number(el.value);
    const prev = acc.weight || 1;
    if(!Number.isFinite(w) || w < 1 || w > 100){
      this.toast('权重需在 1..100 之间','err');
      el.value = prev;
      return;
    }
    if(w === prev) return;
    try{
      await this.api('/admin/api/accounts/weight',{method:'POST',body:JSON.stringify({id:acc.id, weight:w})});
      acc.weight = w;
      this.toast('权重已更新','ok');
    }catch(e){
      el.value = prev;
      this.toast(e.message,'err');
    }
  },
  /* 检测：经临时会话查询一次真实额度并落快照；每次检测都是一次完整会话引导，勿高频点击 */
  /* 启用/停用：停用者不参与路由与自动切换、跳过定时签到 */
  toggleAccountEnabled(acc){
    const disabling = !acc.disabled;
    const doIt = ()=>this.busy(async()=>{
      await this.api('/admin/api/accounts/enabled',{method:'POST',body:JSON.stringify({
        id: acc.id, disabled: disabling })});
      this.toast(disabling ? '账号已停用' : '账号已启用','ok');
      this.loadAccounts();
    })();
    if(disabling && acc.active){
      this.askConfirm('停用主账号','该账号当前被标记为主账号。停用后路由会跳过它（负载均衡开启时立即生效）。', doIt, {okText:'仍要停用', danger:false});
    } else doIt();
  },

  /* 批量检测：串行逐个检测全部账号，避免同时引导多个会话触发上游风控 */
  async checkAllAccounts(){
    if(this.bulkChecking) return;
    this.bulkChecking = true;
    let ok = 0, fail = 0;
    try{
      for(const acc of (this.accounts||[])){
        try{
          await this.api('/admin/api/accounts/check',{method:'POST',body:JSON.stringify({id:acc.id})});
          ok++;
        }catch(e){ fail++; }
        this.loadAccounts();
      }
      this.toast(`全部检测完成：成功 ${ok}，失败 ${fail}`, fail ? 'err' : 'ok');
    } finally { this.bulkChecking = false; this.loadAccounts(); }
  },

  /* 切换主账号：立即生效——清空粘性绑定，新会话优先路由到该账号 */
  switchAccount(acc){
    this.askConfirm('切换主账号', '将主账号切换为「'+(acc.note||acc.pat_masked)+'」。切换立即生效：新的对话会话将优先路由到该账号（原会话走完当前粘性周期）。', ()=>{
      this.busy(async()=>{
        await this.api('/admin/api/accounts/switch',{method:'POST',body:JSON.stringify({id:acc.id})});
        this.toast('已切换主账号为 '+(acc.note||acc.pat_masked),'ok');
        this.loadAccounts();
      })();
    }, {okText:'切换', danger:false});
  },

  /* 区域切换三态循环：国际(global) → 默认(auto，自动检测) → 国内(cn) → 国际…
   * 默认=首次使用时按 PAT 自动探测实际区域；两区 PAT 不通用，显式选错会 401。 */
  toggleAccountRegion(acc){
    const cur = acc.region === 'global' ? 'global' : (acc.region === 'auto' ? 'auto' : 'cn');
    const next = cur === 'global' ? 'auto' : (cur === 'auto' ? 'cn' : 'global');
    const label = { global:'国际版（qoder.sh）', auto:'默认（自动检测）', cn:'国内版（qoder.com.cn）' }[next];
    this.askConfirm('切换账号区域', '将「'+(acc.note||acc.pat_masked)+'」的区域切换为 '+label+'。'
      + (next==='auto' ? '默认=首次使用时自动探测该 PAT 所在区域。' : '两区 PAT 不通用，显式选错区域会导致请求 401。'), ()=>{
      this.busy(async()=>{
        await this.api('/admin/api/accounts/region',{method:'POST',body:JSON.stringify({
          id: acc.id, region: next })});
        this.toast('区域已切换为 '+label,'ok');
        this.loadAccounts();
      })();
    }, {okText:'切换区域', danger:false});
  },


  async checkAccount(acc){
    this.checkingId = acc.id;
    try{
      await this.api('/admin/api/accounts/check',{method:'POST',body:JSON.stringify({id:acc.id})});
      this.toast('检测完成','ok');
      this.loadAccounts();
    }catch(e){ this.toast(e.message,'err'); this.loadAccounts(); }
    finally{ this.checkingId = ''; }
  },

  /* ── 每日签到 ── */
  /* 手动签到：调用后端领取今日积分，完成后刷新账号池展示最近结果 */
  async checkinAccount(acc){
    this.checkingInId = acc.id;
    try{
      const r = await this.api('/admin/api/accounts/checkin',{method:'POST',body:JSON.stringify({id:acc.id})});
      this.toast(r.message || '签到完成', r.status==='success' ? 'ok' : '');
      this.loadAccounts();
    }catch(e){ this.toast(e.message,'err'); this.loadAccounts(); }
    finally{ this.checkingInId = ''; }
  },
  /* 自动签到开关：即时保存 */
  async toggleAutoCheckin(acc){
    const next = !acc.auto_checkin;
    try{
      await this.api('/admin/api/accounts/checkin-setting',{method:'POST',body:JSON.stringify({
        id: acc.id, auto_checkin: next, checkin_time: acc.checkin_time || '' })});
      acc.auto_checkin = next;
      this.toast(next ? '已开启自动签到' : '已关闭自动签到','ok');
    }catch(e){ this.toast(e.message,'err'); this.loadAccounts(); }
  },
  /* 每账号签到时间：留空 = 使用全局默认；失焦/回车即保存 */
  async setCheckinTime(acc, ev){
    const v = String(ev.target.value || '').trim();
    try{
      await this.api('/admin/api/accounts/checkin-setting',{method:'POST',body:JSON.stringify({
        id: acc.id, auto_checkin: !!acc.auto_checkin, checkin_time: v })});
      acc.checkin_time = v;
      this.toast('签到时间已更新','ok');
    }catch(e){ this.toast(e.message,'err'); this.loadAccounts(); }
  },
  checkinStatus(acc){
    switch(acc.last_checkin_status){
      case 'success': return '签到成功';
      case 'already': return '今日已签';
      case 'skipped': return '暂无可签到活动';
      case 'error':   return '签到失败';
      default:        return '未签到';
    }
  },
  checkinStatusClass(acc){
    switch(acc.last_checkin_status){
      case 'success': return 'badge-ok';
      case 'already': return 'badge-muted';
      case 'skipped': return 'badge-muted';
      case 'error':   return 'badge-err';
      default:        return 'badge-muted';
    }
  },

  /* ── 表格展示 ── */
  accountQuota(acc){
    const s = acc.snapshot;
    if(!s || !s.checked_at || s.last_error) return '—';
    return this.fmtCredits(s.remaining) + ' / ' + this.fmtCredits(s.total);
  },
  /* 区域标签：账号所属的 Qoder 部署（国内 / 国际） */
  /* 状态：按实时在途判断账号是否正在服务请求（而非“默认账号”标记）。
   * 多个对话并发时，会有多个账号同时显示「使用中」。 */
  accountStatus(acc){
    if(acc.disabled) return '已停用';
    const s = acc.snapshot;
    if(!s || !s.checked_at) return '未检测';
    if(s.last_error) return '检测失败';
    if(s.is_exceeded) return '已耗尽';
    if((acc.in_flight||0) > 0) return '使用中';
    return '空闲';
  },
  accountStatusClass(acc){
    const s = acc.snapshot;
    if(!s || !s.checked_at) return 'badge-muted';
    if(s.last_error) return 'badge-err';
    if(s.is_exceeded) return 'badge-warn';
    if((acc.in_flight||0) > 0) return 'badge-ok';
    return 'badge-muted';
  },

  /* ── 自动切换设置 ── */
  async loadAutoSwitch(){
    try{
      const r = await this.api('/admin/api/accounts/auto');
      this.autoSwitch = {
        enabled: !!r.enabled,
        threshold: r.threshold || 20,
        strategy: r.strategy || 'sticky',
        sticky_limit: r.sticky_limit || 30,
        max_retry_accounts: r.max_retry_accounts || 3,
        max_concurrency: r.max_concurrency || 1,
      };
    }catch(e){ this.toast(e.message,'err'); }
  },
  async saveAutoSwitch(){
    const as = this.autoSwitch;
    const t = Number(as.threshold);
    if(!Number.isFinite(t) || t < 1){ this.toast('阈值需不小于 1 积分','err'); return; }
    const sticky = Number(as.sticky_limit);
    if(!Number.isFinite(sticky) || sticky < 1){ this.toast('粘性次数需不小于 1','err'); return; }
    const retry = Number(as.max_retry_accounts);
    if(!Number.isFinite(retry) || retry < 1 || retry > 16){ this.toast('最大重试账号数需在 1..16 之间','err'); return; }
    const conc = Number(as.max_concurrency);
    if(!Number.isFinite(conc) || conc < 1 || conc > 32){ this.toast('单账号并发上限需在 1..32 之间','err'); return; }
    this.busy(async()=>{
      await this.api('/admin/api/accounts/auto',{method:'POST',body:JSON.stringify({
        enabled: !!as.enabled, threshold: t, strategy: as.strategy,
        sticky_limit: sticky, max_retry_accounts: retry,
        max_concurrency: conc })});
      this.toast('负载均衡设置已保存','ok');
    })();
  },

  /* 默认签到时间：用于「留空 = 使用默认」的提示占位 */
  async loadCheckinDefaults(){
    try{
      const r = await this.api('/admin/api/config');
      if(r.checkin_time) this.defaultCheckinTime = r.checkin_time;
    }catch(e){ /* 非关键：保留内置默认 */ }
  },

  /* ── 进场：本页所需数据（账号等级徽标取自 stats 快照，故一并拉统计；本页不驻留，
   * 不参与统计页的定时刷新） ── */
  load(){ this.loadAccounts(); this.loadAutoSwitch(); this.loadStats(); this.loadCheckinDefaults(); },
});
