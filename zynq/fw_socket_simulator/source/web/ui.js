"use strict";
const el=id=>document.getElementById(id);
const token=document.querySelector('meta[name="key"]').content;
let state={sockets:[],events:[],results:[],history:[]}, editID=0, fileData=null, filename="", closed=false, toastTimer;
const roleName={server:"Server",client:"Client"}, dirName={tx:"송신",rx:"수신",both:"송수신"};
const states={idle:["준비",""],connecting:["연결 중","warn"],listening:["접속 대기","busy"],connected:["연결됨","ok"],disconnected:["상대 해제","warn"],stopped:["종료",""],error:["오류","bad"]};
const number=n=>Number(n||0).toFixed(2);
const esc=s=>String(s??"").replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
function toast(s){el("toast").textContent=s;clearTimeout(toastTimer);toastTimer=setTimeout(()=>el("toast").textContent="",5500)}
async function api(body){const options={headers:{"X-Simulator-Key":token}};
 if(body){options.method="POST";options.headers["Content-Type"]="application/json";options.body=JSON.stringify(body)}
 const r=await fetch("/api",options);if(!r.ok)throw Error((await r.text()).trim());return r.json()}
const button=(label,a,id)=>'<button data-a="'+a+'" data-id="'+id+'">'+label+'</button>';
function html(id,value){if(el(id)._last!==value){el(id).innerHTML=value;el(id)._last=value}}
function render(){
 const rows=state.sockets,scope=el("scope").value||"0";
 const opts='<option value="0">전체 소켓</option>'+rows.map(s=>'<option value="'+s.ID+'">'+esc(s.Name)+'</option>').join("");
 html("scope",opts);el("scope").value=rows.some(s=>String(s.ID)===scope)?scope:"0";
 draw();el("count").textContent=rows.length;el("peers").textContent='연결 '+rows.reduce((n,s)=>n+(s.Peers||[]).length,0)+'개';
 renderSockets(rows);
 html("events",(state.events||[]).slice().reverse().map(e=>'<div class="entry"><time>'+esc(e.Time.slice(-8))+'</time><div><b>'+esc(e.Name)+'</b><small>'+esc(e.Text)+'</small></div></div>').join("")||'<p class="empty">연결 이벤트가 없습니다.</p>');
 const results=state.results||[];el("csv").disabled=!results.length;
 html("results",results.slice(-80).reverse().map(r=>'<tr><td>'+esc(r.Name)+'<span class="sub">'+esc(r.Time)+'</span></td><td>'+esc(r.Direction)+'</td><td>'+r.Size+' B</td><td>'+r.Goal+'</td><td class="mono">'+number(r.Actual)+'</td><td>'+r.Count+' / '+r.Expected+'</td><td>'+[r.Missing,r.Sequence,r.Corrupt].join(" / ")+'</td><td><span class="pill '+(r.Status==="PASS"?"ok":r.Status==="송신 완료"?"busy":"bad")+'">'+esc(r.Status)+'</span></td></tr>').join("")||'<tr><td colspan="8" class="empty">시험을 마치면 단계별 결과가 표시됩니다.</td></tr>');
}
const selected=new Set();
let startingGroup=false;
function updateSelection(){
 const rows=state.sockets;
 const ready=rows.filter(s=>s.CanSend);
 const selectAll=el("pickAll");
 const allReadySelected=ready.length>0 && ready.every(s=>selected.has(s.ID));
 selectAll.checked=allReadySelected;
 selectAll.indeterminate=!allReadySelected && selected.size>0;
 selectAll.disabled=startingGroup || (ready.length===0 && selected.size===0);
 const start=el("sendSelected");
 const blocked=rows.some(s=>selected.has(s.ID) && !s.CanSend);
 start.disabled=startingGroup || selected.size===0 || blocked;
 start.textContent=selected.size?'선택 시험 시작 ('+selected.size+')':'선택 시험 시작';
 start.title=blocked?"선택한 소켓의 연결 및 시험 진행 상태를 확인하세요.":"";
 for(const box of el("sockets").querySelectorAll("input[data-id]")){
  box.checked=selected.has(Number(box.dataset.id));
  box.disabled=startingGroup || (!box.checked && box.dataset.ready!=="true");
 }
}
function renderSockets(rows){
 const body=el("sockets"), existing=new Map(Array.from(body.querySelectorAll("tr[data-id]"),tr=>[Number(tr.dataset.id),tr]));
 for(const id of selected){if(!rows.some(s=>s.ID===id))selected.delete(id)}
 if(!rows.length){
  if(!body.querySelector(".empty"))body.innerHTML='<tr><td colspan="7" class="empty">소켓 추가를 눌러 TCP 연결을 구성하세요.</td></tr>';
  updateSelection();return
 }
 body.querySelector(".empty")?.closest("tr").remove();
 for(const s of rows){
  let tr=existing.get(s.ID);
  if(!tr){
   tr=body.insertRow();tr.dataset.id=s.ID;
   tr.insertCell().className="pick";
   const box=document.createElement("input");box.type="checkbox";box.dataset.id=s.ID;tr.cells[0].append(box);
   for(let i=1;i<7;i++)tr.insertCell();
   tr.cells[2].className="mono";tr.cells[4].className="mono goal";tr.cells[5].className="mono";
  }
  existing.delete(s.ID);
  const box=tr.cells[0].firstChild;
  box.setAttribute("aria-label",s.Name+" 시험 선택");box.dataset.ready=String(s.CanSend);
  const peers=s.Peers||[], sending=peers.some(p=>p.Sending), [status,cl]=states[s.State];
  const name=s.Active?'<b>'+esc(s.Name)+'</b>':'<a class="socket-config" href="#dialog" data-a="edit" data-id="'+s.ID+'" title="소켓 설정 열기">'+esc(s.Name)+'</a>';
  const cells=[
   name+'<span class="sub">'+roleName[s.Role]+' · '+dirName[s.Direction]+' · '+(s.Endian==="little"?"LE":"BE")+'</span>',
   esc(s.Address)+peers.map(p=>'<span class="sub">↔ '+esc(p.Address)+'</span>').join(""),
   '<span class="pill '+(sending?"busy":cl)+'">'+(sending?"송신 중":status)+'</span>'+(s.Detail?'<span class="sub errdetail">'+esc(s.Detail)+'</span>':""),
   s.Direction==="rx"?"—":s.Rates.join(" → "),
   number(s.Tx)+' / '+number(s.Rx),
   s.Active?button("연결 종료","stop",s.ID):button("연결","start",s.ID)
  ];
  cells.forEach((content,i)=>{const cell=tr.cells[i+1];if(cell._last!==content){cell.innerHTML=content;cell._last=content}});
 }
 for(const stale of existing.values())stale.remove();
 updateSelection()
}
el("sockets").onchange=ev=>{
 const box=ev.target.closest('input[type="checkbox"][data-id]');if(!box)return;
 const id=Number(box.dataset.id);
 if(box.checked)selected.add(id);else selected.delete(id);
 updateSelection()
};
el("pickAll").onchange=ev=>{
 selected.clear();
 if(ev.target.checked){for(const s of state.sockets){if(s.CanSend)selected.add(s.ID)}}
 updateSelection()
};
el("sendSelected").onclick=async()=>{
 if(el("sendSelected").disabled)return;
 const ids=Array.from(selected);
 startingGroup=true;updateSelection();
 try{await api({Action:"send",IDs:ids});toast(ids.length+"개 소켓에서 시험을 시작했습니다.")}
 catch(e){toast(e.message)}
 finally{await poll();startingGroup=false;updateSelection()}
};
function draw(){const s=state.sockets.find(v=>String(v.ID)===el("scope").value),h=(s?s.History:state.history)||[],last=h[h.length-1]||{};
 el("tx").textContent=number(last.Tx);el("rx").textContent=number(last.Rx);
 const c=el("chart"),d=window.devicePixelRatio||1,w=c.clientWidth,height=c.clientHeight;if(!w||!height)return;
 if(c.width!==Math.round(w*d)||c.height!==Math.round(height*d)){c.width=Math.round(w*d);c.height=Math.round(height*d)}
 const g=c.getContext("2d");g.setTransform(d,0,0,d,0,0);g.clearRect(0,0,w,height);
 const top=Math.max(1,...h.map(p=>Math.max(p.Tx,p.Rx))),unit=Math.pow(10,Math.floor(Math.log10(top))),cap=Math.ceil(top/unit)*unit,l=42,r=w-6,y=v=>height-10-(v/cap)*(height-24);
 g.font='10px Segoe UI, sans-serif';g.textAlign="right";for(const val of [0,cap/2,cap]){g.strokeStyle="#e2eae4";g.beginPath();g.moveTo(l,y(val));g.lineTo(r,y(val));g.stroke();g.fillStyle="#577060";g.fillText(String(Number(val.toFixed(1))),l-6,y(val)+3)}
 for(const [k,color] of [["Tx","#217346"],["Rx","#445cbd"]]){g.beginPath();g.lineWidth=2;g.strokeStyle=color;g.setLineDash(k==="Rx"?[5,3]:[]);h.forEach((p,i)=>{const x=r-(h.length-1-i)*(r-l)/59;i?g.lineTo(x,y(p[k])):g.moveTo(x,y(p[k]))});g.stroke()}g.setLineDash([]);g.lineWidth=1
}
let pending=false,revision=0;
async function poll(){if(closed)return;const rev=++revision;try{const next=await api();if(rev!==revision||closed)return;state=next;el("online").textContent="로컬 모의기";render()}catch(e){if(!closed)el("online").textContent="모의기 연결 끊김"}}
function formHints(){el("addressLabel").textContent=el("role").value==="client"?"상대 IPv4 주소":"대기할 로컬 IPv4 주소";
 const rx=el("direction").value==="rx";el("sendFields").hidden=rx;el("sendFields").disabled=rx;
 el("wirehint").textContent=(el("framing").value==="fw"?"FW 공통 헤더의 Magic·길이는 Little Endian으로 고정됩니다.":"Magic·길이를 포함한 모든 정수 필드에 적용됩니다.")+(rx?" 수신 크기는 시작 프레임에서 읽습니다.":"");
 el("fileHint").textContent=filename||"텍스트의 UTF-8 바이트를 메시지 크기만큼 반복합니다.";el("clearFile").hidden=!filename
}
async function openForm(id=0){
 editID=id;const c=id?await api({Action:"config",ID:id}):{Name:"소켓 "+((state.sockets.at(-1)?.ID||0)+1),Role:"client",Direction:"tx",Address:"127.0.0.1",Port:19420,Endian:"little",Framing:"fw",Pattern:"TEST",Rates:[10],Seconds:30,Size:4096};
 for(const [k,v] of Object.entries({name:c.Name,role:c.Role,direction:c.Direction,address:c.Address,port:c.Port,framing:c.Framing,endian:c.Endian,size:c.Size,seconds:c.Seconds,rates:(c.Rates||[]).join(", "),pattern:c.Pattern}))el(k).value=v;
 el("file").value="";fileData=c.File||null;filename=c.Filename||"";formHints();el("formError").textContent="";el("removeSocket").hidden=!id;el("dialogTitle").textContent=id?"소켓 설정":"소켓 추가";el("dialog").showModal();el("name").focus()
}
el("role").onchange=()=>{const server=el("role").value==="server";if(!editID){el("direction").value=server?"rx":"tx";el("address").value=server?"0.0.0.0":"127.0.0.1";el("port").value=server?19421:19420}formHints()};
for(const k of ["direction","framing","endian"])el(k).onchange=formHints;
el("file").onchange=()=>{const f=el("file").files[0];if(!f)return;if(!f.size||f.size>65504){el("file").value="";el("formError").textContent="1–65504바이트 파일을 선택하세요.";return}el("size").value=f.size;filename=f.name;el("formError").textContent="";formHints()};
el("clearFile").onclick=()=>{el("file").value="";filename="";fileData=null;formHints()};
el("form").onsubmit=async ev=>{ev.preventDefault();if(pending)return;pending=true;
 try{const f=el("file").files[0];if(f){const arr=new Uint8Array(await f.arrayBuffer());fileData=btoa(Array.from(arr,n=>String.fromCharCode(n)).join(""))}
 const c={Name:el("name").value.trim(),Role:el("role").value,Direction:el("direction").value,Address:el("address").value.trim(),Port:+el("port").value,Size:+el("size").value,Seconds:+el("seconds").value,Rates:el("rates").value.split(",").map(n=>Number(n.trim())),Framing:el("framing").value,Endian:el("endian").value,Pattern:el("pattern").value,File:fileData,Filename:filename};
 await api({Action:"save",ID:editID,Config:c});el("dialog").close();await poll()
 }catch(e){el("formError").textContent=e.message}finally{pending=false}};
el("add").onclick=()=>openForm().catch(e=>toast(e.message));
el("cancel").onclick=el("dismiss").onclick=()=>el("dialog").close();
el("sockets").onclick=async ev=>{
 const control=ev.target.closest("[data-a]");if(!control)return;
 ev.preventDefault();const id=Number(control.dataset.id),action=control.dataset.a;
 try{
  if(action==="edit"){await openForm(id);return}
  control.disabled=true;await api({Action:action,ID:id});await poll()
 }catch(e){toast(e.message)}finally{control.disabled=false}
};
el("removeSocket").onclick=async()=>{
 if(!editID||!confirm("이 소켓을 삭제할까요?"))return;
 try{await api({Action:"delete",ID:editID});el("dialog").close();await poll()}
 catch(e){el("formError").textContent=e.message}
};
el("scope").onchange=draw;new ResizeObserver(draw).observe(el("chart"));
el("quit").onclick=async()=>{if(!confirm("모든 연결을 닫고 모의기를 종료할까요?"))return;try{await api({Action:"quit"});closed=true;document.querySelector("main").inert=true;el("online").textContent="종료됨";el("quit").disabled=true;toast("모의기가 종료되었습니다. 이 탭을 닫으세요.")}catch(e){toast(e.message)}};
el("csv").onclick=()=>{const rows=state.results||[];if(!rows.length)return;const keys=Object.keys(rows[0]);
 const cell=s=>{let v=String(s??"");if(/^[=+@-]/.test(v))v="'"+v;return '"'+v.replaceAll('"','""')+'"'};
 const data=[keys.join(","),...rows.map(r=>keys.map(k=>cell(r[k])).join(","))].join("\r\n");const url=URL.createObjectURL(new Blob(["\uFEFF",data],{type:"text/csv;charset=utf-8"})),a=document.createElement("a");a.href=url;a.download="fw-socket-results.csv";a.click();setTimeout(()=>URL.revokeObjectURL(url),1000)};
poll();setInterval(poll,1000);
