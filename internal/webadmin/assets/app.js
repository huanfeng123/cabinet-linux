'use strict';
const $=id=>document.getElementById(id);
let latest=null, populated=false, pending=false,dirty=false;
const stateNames={sleeping:'空闲休眠',ready:'运行正常',loading:'正在加载',error:'引擎异常',offline:'尚未启动'};
function notice(text,error=false){$('notice').hidden=false;$('notice').textContent=text;$('notice').className=error?'error':'';}
async function request(path,body){
 const controller=new AbortController(),timer=setTimeout(()=>controller.abort(),15000);
 try{const options={signal:controller.signal,credentials:'same-origin',cache:'no-store'};
 if(body!==undefined){options.method='POST';options.headers={'X-Cabinet-Request':'1'};
 if(body instanceof FormData)options.body=body;else{options.headers['Content-Type']='application/json';options.body=JSON.stringify(body);}}
 const r=await fetch(path,options);if(!r.ok)throw new Error((await r.text()).slice(0,500)||`请求失败 ${r.status}`);return await r.json();
 }finally{clearTimeout(timer);}
}
function item(title,detail){const node=document.createElement('div');node.className='item';const box=document.createElement('div');const name=document.createElement('div');name.className='event-message';name.textContent=title;box.append(name);if(detail){const small=document.createElement('small');small.textContent=detail;box.append(small);}node.append(box);return node;}
function showList(id,items,empty,render){const box=$(id);box.replaceChildren();box.className='list'+(items.length?'':' empty');if(!items.length){box.textContent=empty;return;}items.forEach(x=>box.append(render(x)));}
function choices(id,values,selected,suffix=''){const s=$(id);s.replaceChildren();values.forEach(v=>{const o=document.createElement('option');o.value=v;o.textContent=v+suffix;s.append(o);});s.value=selected;}
function populate(s){const e=s.Engine,b=s.Limits;choices('hash',[32,64,128,256,512,1024,2048,3072,4096,6144,8192,10240].filter(v=>v<=b.MaxHashMB),e.HashMB,' MB');choices('threads',Array.from({length:Math.min(b.MaxThreads,64)},(_,i)=>i+1),e.Threads);$('target-depth').value=e.TargetDepth;$('movetime').value=e.MoveTimeMS;$('multipv').value=e.MultiPV;populated=true;}
function render(s){latest=s;$('server-version').textContent=s.Version||'';const e=s.Engine,b=s.Limits,clients=(s.Clients||[]).filter(c=>c.Authed);
 $('engine-state').textContent=stateNames[e.State]||e.State;$('engine-detail').textContent=`${e.Threads} 线程 · Hash ${e.HashMB} MB`;
 $('client-count').textContent=clients.length;$('memory').textContent=s.MemoryUsedMB?`${s.MemoryUsedMB} MB`:'—';$('memory-limit').textContent=`运行预算 ${b.MemoryMB} MB`;
 $('depth').textContent=e.Depth||'—';$('speed').textContent=e.NPS?`${e.NPS.toLocaleString()} 节点/秒`:'等待新的局面';
 $('budget').textContent=`已识别内存预算 ${b.MemoryMB}MB、CPU 配额 ${b.MaxThreads} 线程。Hash 安全上限 ${b.MaxHashMB}MB，剩余内存保留给模型和服务。`;
 if(!populated||!dirty)populate(s);
 showList('clients',clients,'暂时没有手机连接',c=>item(c.Name||c.Client||'安卓设备',`版本 ${c.Ver} · 延迟 ${c.RTTMs>=0?c.RTTMs+'ms':'测量中'}`));
 showList('event-list',(s.Events||[]).slice(-15).reverse(),'暂无异常记录',e=>item(e.Message,`${new Date(e.Time).toLocaleString()} · ${e.Level}`));
 showList('books',s.Books||[],'尚未导入开局库',b=>{const row=item(b.Name,`${b.Enabled?'已启用':'已停用'} · ${b.Entries??0} 条记录`);const button=document.createElement('button');button.textContent=b.Enabled?'停用':'启用';button.onclick=()=>act(button,()=>request('/api/books/toggle',{name:b.Name,enabled:!b.Enabled}));row.append(button);return row;});
 if(s.Maintenance){const m=s.Maintenance;$('engine-version').textContent=m.CurrentVersion||'皮卡鱼';$('update-info').textContent=m.Message||'未检查更新';$('install-update').disabled=!m.AvailableVersion||m.Busy;$('check-update').disabled=m.Busy;$('rollback').disabled=!m.CanRollback||m.Busy;}
}
async function refresh(){if(pending||document.hidden)return;pending=true;try{render(await request('/api/status'));$('connection').textContent='服务已连接';$('connection').className='badge';}catch(e){$('connection').textContent='暂时无法连接';$('connection').className='badge error';}finally{pending=false;}}
async function act(button,action){button.disabled=true;try{await action();notice('操作已提交');await refresh();}catch(e){notice(e.message,true);}finally{button.disabled=false;}}
$('tune-form').addEventListener('input',()=>{dirty=true;});
$('tune-form').addEventListener('submit',async event=>{event.preventDefault();if(!latest)return;const values={hash:Number($('hash').value),threads:Number($('threads').value),depth:Number($('target-depth').value),movetime:Number($('movetime').value),multipv:Number($('multipv').value)};if(values.hash>latest.Limits.MaxHashMB||values.threads>latest.Limits.MaxThreads){notice('设置超出服务器安全预算，未提交。',true);return;}await act($('save'),async()=>{for(const [kind,value]of Object.entries(values))await request('/api/tune',{kind,value});dirty=false;});});
$('copy-link').onclick=async()=>{try{await navigator.clipboard.writeText($('pair-link').textContent);notice('配对链接已复制，可在安卓客户端导入');}catch(e){$('pair-link').hidden=false;notice('请长按下方配对链接手动复制');}};
$('check-update').onclick=()=>act($('check-update'),()=>request('/api/engine/check',{}));
$('install-update').onclick=()=>{if(confirm('将配套更新官方引擎和 NNUE，完成后服务会短暂重启。继续？'))act($('install-update'),()=>request('/api/engine/install',{}));};
$('rollback').onclick=()=>{if(confirm('回退至上一套引擎与 NNUE，并重启服务？'))act($('rollback'),()=>request('/api/engine/rollback',{}));};
$('book-form').onsubmit=event=>{event.preventDefault();const file=$('book-file').files[0];if(!file)return;if(file.size>64*1024*1024){notice('文件超过 64MB，请用 SSH 放入开局库目录。',true);return;}if((latest?.Books||[]).some(b=>b.Name===file.name.replace(/\.obk$/i,''))&&!confirm('同名开局库已存在，校验通过后将替换并保留备份。继续？'))return;const body=new FormData();body.append('book',file);act(event.submitter,()=>request('/api/books/import',body));};
async function poll(){await refresh();setTimeout(poll,document.hidden?30000:5000);}poll();document.addEventListener('visibilitychange',()=>{if(!document.hidden)refresh();});
