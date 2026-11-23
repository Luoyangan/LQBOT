import{api as d}from"../core/http.js";import{toast as u}from"../components/toast.js";const h=[{value:"sqlite",label:"SQLite\uFF08\u5185\u7F6E\uFF0C\u63A8\u8350\u9996\u6B21\u4F7F\u7528\uFF09"},{value:"mysql",label:"MySQL"},{value:"postgres",label:"PostgreSQL"},{value:"sqlserver",label:"SQL Server"}];function p(e){return`<div class="steps">${[["db","\u6570\u636E\u5E93"],["pwd","\u7BA1\u7406\u5458\u5BC6\u7801"],["done","\u5B8C\u6210"]].map(([a,s])=>`<div class="${a===e?"step active":a==="done"?"step done":"step"}">${s}</div>`).join("")}</div>`}const w="lqbot.install_token";function v(){return`
      <div class="field">
        <label for="wiz-token">\u5B89\u88C5\u53E3\u4EE4\uFF08\u4EC5\u8FDC\u7A0B\u8BBF\u95EE\u9700\u8981\uFF09</label>
        <input class="input" id="wiz-token" autocomplete="off" placeholder="\u89C1\u670D\u52A1\u7AEF\u542F\u52A8\u65E5\u5FD7\u6216 lqbot.yaml \u540C\u76EE\u5F55 install.token">
        <p class="form-help">\u672C\u673A\u8BBF\u95EE\u53EF\u7559\u7A7A\uFF1B\u8FDC\u7A0B\u521D\u59CB\u5316\u5FC5\u987B\u586B\u5199\u3002</p>
      </div>`}function b(e){const t=localStorage.getItem(w),a=e.querySelector("#wiz-token");t&&a&&(a.value=t)}function f(e){const t=e.querySelector("#wiz-token")?.value.trim()||"";return t&&localStorage.setItem(w,t),t}function m(e,t=9e4){const a=Date.now(),s=setInterval(async()=>{if(Date.now()-a>t){clearInterval(s);return}try{const{state:l}=await d("/admin/api/setup/status");l&&l!==e&&(clearInterval(s),location.reload())}catch{}},1e3)}async function T(e){let t=document.body.dataset.state||"";try{({state:t}=await d("/admin/api/setup/status"))}catch{}if(t!=="need_db"&&t!=="need_admin_password"){e.innerHTML=`
      <section class="auth-wrap"><div class="card auth-card text-center">
        <h1>\u7CFB\u7EDF\u5DF2\u521D\u59CB\u5316</h1>
        <p class="form-help">\u5982\u9700\u91CD\u65B0\u521D\u59CB\u5316\u8BF7\u5220\u9664 lqbot.yaml \u540E\u91CD\u542F\u3002</p>
        <a class="btn primary" href="#/dashboard">\u8FDB\u5165\u7BA1\u7406\u540E\u53F0</a>
      </div></section>`;return}t==="need_db"?z(e):y(e)}function z(e){e.innerHTML=`
    <section class="auth-wrap"><div class="card auth-card">
      ${p("db")}
      <h1>\u521D\u59CB\u5316\u5411\u5BFC \xB7 \u6570\u636E\u5E93</h1>
      <div class="field">
        <label for="wiz-driver">\u6570\u636E\u5E93\u7C7B\u578B</label>
        <select class="select" id="wiz-driver">
          ${h.map(i=>`<option value="${i.value}">${i.label}</option>`).join("")}
        </select>
      </div>
      <div class="field" id="wiz-name-field">
        <label for="wiz-name">\u6570\u636E\u5E93\u6587\u4EF6\u8DEF\u5F84</label>
        <input class="input" id="wiz-name" value="lqbot.db" placeholder="\u76F8\u5BF9\u8DEF\u5F84\u6216\u7EDD\u5BF9\u8DEF\u5F84">
      </div>
      <div id="wiz-server-fields" hidden>
        <div class="field-row">
          <div class="field">
            <label for="wiz-host">\u4E3B\u673A</label>
            <input class="input" id="wiz-host" placeholder="127.0.0.1">
          </div>
          <div class="field narrow">
            <label for="wiz-port">\u7AEF\u53E3</label>
            <input class="input" id="wiz-port" type="number" min="1" max="65535">
          </div>
        </div>
        <div class="field-row">
          <div class="field">
            <label for="wiz-user">\u7528\u6237\u540D</label>
            <input class="input" id="wiz-user" autocomplete="off">
          </div>
          <div class="field">
            <label for="wiz-password">\u5BC6\u7801</label>
            <input class="input" id="wiz-password" type="password" autocomplete="new-password">
          </div>
        </div>
        <div class="field">
          <label for="wiz-dbname">\u6570\u636E\u5E93\u540D</label>
          <input class="input" id="wiz-dbname" placeholder="lqbot">
        </div>
      </div>
      <div class="field">
        <label for="wiz-dsn">DSN\uFF08\u53EF\u9009\uFF0C\u586B\u5199\u540E\u8986\u76D6\u4E0A\u65B9\u8FDE\u63A5\u53C2\u6570\uFF09</label>
        <input class="input" id="wiz-dsn" placeholder="\u5B8C\u6574\u6570\u636E\u6E90\u540D\u79F0">
        <p class="form-help">\u670D\u52A1\u5668\u6570\u636E\u5E93\u5EFA\u8BAE\u5148\u7528\u4E0B\u65B9"\u6D4B\u8BD5\u8FDE\u63A5"\u9A8C\u8BC1\u3002</p>
      </div>
      ${v()}
      <button class="btn primary" id="wiz-db-submit" type="button">\u6D4B\u8BD5\u5E76\u4FDD\u5B58</button>
      <p class="form-error" id="wiz-db-error" hidden></p>
    </div></section>`,b(e);const t=e.querySelector("#wiz-driver"),a=e.querySelector("#wiz-server-fields"),s=e.querySelector("#wiz-name-field"),l=e.querySelector("#wiz-port"),r={mysql:"3306",postgres:"5432",sqlserver:"1433"};t.addEventListener("change",()=>{const i=t.value!=="sqlite";a.hidden=!i,s.hidden=i,i&&r[t.value]&&(l.value=r[t.value])}),e.querySelector("#wiz-db-submit").addEventListener("click",async i=>{const o=i.currentTarget,n=e.querySelector("#wiz-db-error");n.hidden=!0,o.disabled=!0;try{const c={driver:t.value,dsn:e.querySelector("#wiz-dsn").value.trim(),host:e.querySelector("#wiz-host").value.trim(),port:Number(l.value)||0,user:e.querySelector("#wiz-user").value.trim(),password:e.querySelector("#wiz-password").value,name:t.value==="sqlite"?e.querySelector("#wiz-name").value.trim():e.querySelector("#wiz-dbname").value.trim(),install_token:f(e)};(await d("/admin/api/setup/db",{method:"POST",body:c}))?.restart_required&&(e.querySelector(".auth-card").innerHTML=`
          <h1>\u6570\u636E\u5E93\u914D\u7F6E\u5DF2\u4FDD\u5B58</h1>
          <p class="form-help">LQBOT \u6B63\u5728\u81EA\u52A8\u91CD\u542F\uFF0C\u91CD\u542F\u5B8C\u6210\u540E\u5C06\u8FDB\u5165\u4E0B\u4E00\u6B65\uFF08\u7BA1\u7406\u5458\u5BC6\u7801\uFF09\uFF0C\u8BF7\u52FF\u5173\u95ED\u9875\u9762\u3002</p>`,u("\u914D\u7F6E\u5DF2\u4FDD\u5B58\uFF0C\u6B63\u5728\u91CD\u542F\u670D\u52A1","success"),m("need_db"))}catch(c){n.textContent=c.message||"\u4FDD\u5B58\u5931\u8D25",n.hidden=!1}finally{o.disabled=!1}})}function y(e){e.innerHTML=`
    <section class="auth-wrap"><div class="card auth-card">
      ${p("pwd")}
      <h1>\u521D\u59CB\u5316\u5411\u5BFC \xB7 \u7BA1\u7406\u5458\u5BC6\u7801</h1>
      <div class="field">
        <label for="wiz-pwd1">\u8BBE\u7F6E\u7BA1\u7406\u5458\u5BC6\u7801\uFF08\u81F3\u5C11 8 \u4F4D\uFF09</label>
        <input class="input" id="wiz-pwd1" type="password" autocomplete="new-password">
      </div>
      <div class="field">
        <label for="wiz-pwd2">\u786E\u8BA4\u5BC6\u7801</label>
        <input class="input" id="wiz-pwd2" type="password" autocomplete="new-password">
      </div>
      ${v()}
      <button class="btn primary" id="wiz-pwd-submit" type="button">\u4FDD\u5B58\u5E76\u5B8C\u6210</button>
      <p class="form-error" id="wiz-pwd-error" hidden></p>
    </div></section>`,b(e),e.querySelector("#wiz-pwd-submit").addEventListener("click",async t=>{const a=t.currentTarget,s=e.querySelector("#wiz-pwd-error"),l=e.querySelector("#wiz-pwd1").value,r=e.querySelector("#wiz-pwd2").value;if(s.hidden=!0,l.length<8){s.textContent="\u7BA1\u7406\u5458\u5BC6\u7801\u81F3\u5C11 8 \u4F4D",s.hidden=!1;return}if(l!==r){s.textContent="\u4E24\u6B21\u8F93\u5165\u7684\u5BC6\u7801\u4E0D\u4E00\u81F4",s.hidden=!1;return}a.disabled=!0;try{(await d("/admin/api/setup/password",{method:"POST",body:{password:l,install_token:f(e)}}))?.restart_required&&(e.querySelector(".auth-card").innerHTML=`
          <h1>\u521D\u59CB\u5316\u5B8C\u6210</h1>
          <p class="form-help">LQBOT \u6B63\u5728\u81EA\u52A8\u91CD\u542F\uFF0C\u5B8C\u6210\u540E\u672C\u9875\u4F1A\u81EA\u52A8\u5237\u65B0\uFF0C\u53EF\u4F7F\u7528\u7BA1\u7406\u5458\u5BC6\u7801\u767B\u5F55\u3002</p>`,u("\u521D\u59CB\u5316\u5B8C\u6210\uFF0C\u6B63\u5728\u91CD\u542F\u670D\u52A1","success"),m("need_admin_password"))}catch(i){s.textContent=i.message||"\u4FDD\u5B58\u5931\u8D25",s.hidden=!1,a.disabled=!1}})}export{T as render};
