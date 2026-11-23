import{setCSRF as v}from"../core/http.js";import{pullAppearance as m}from"../core/theme.js";const i=8;function y(e){return String(e).replace(/[&<>"']/g,o=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"})[o])}async function w(e,o){const s=await fetch(e,{method:"POST",headers:{"Content-Type":"application/json",Accept:"application/json"},body:JSON.stringify(o)}),a=await s.json().catch(()=>null);if(!s.ok||!a?.ok)throw new Error(a?.error?.message||`\u8BF7\u6C42\u5931\u8D25\uFF08${s.status}\uFF09`);return a.data}async function E(e,{query:o}){const s=await m();document.title=`${s.brand} \u7BA1\u7406\u540E\u53F0`,e.innerHTML=`
    <section class="auth-wrap">
      <form class="card auth-card" id="login-form">
        <h1>${y(s.brand)} \u7BA1\u7406\u540E\u53F0</h1>
        <p class="form-help auth-hint">${y(s.welcome)}</p>
        <div class="field">
          <label for="login-password">\u7BA1\u7406\u5458\u5BC6\u7801</label>
          <input class="input" type="password" id="login-password" name="password"
                 autocomplete="current-password" required autofocus>
        </div>
        <button class="btn primary" type="submit" id="login-submit">\u767B\u5F55</button>
        <p class="form-error" id="login-error" hidden></p>
        <button class="btn" type="button" id="help-toggle">\u5FD8\u8BB0\u5BC6\u7801\uFF1F</button>
      </form>
      <section class="card auth-card" id="help-panel" hidden>
        <h1>\u5FD8\u8BB0\u7BA1\u7406\u5458\u5BC6\u7801</h1>
        <p class="form-help auth-hint">
          \u5BC6\u7801\u4EE5 bcrypt \u54C8\u5E0C\u5B58\u50A8\uFF0C\u670D\u52A1\u7AEF\u65E0\u6CD5\u56DE\u8BFB\uFF1B\u5FD8\u8BB0\u540E\u53EA\u80FD\u91CD\u7F6E\uFF0C\u91CD\u7F6E\u65E0\u9700\u539F\u5BC6\u7801\u3002
        </p>
        <div class="auth-help">
          <p>\u8BF7\u5728\u8FD0\u884C lqbot \u7684\u8FD9\u4E00\u53F0\u673A\u5668\u4E0A\u64CD\u4F5C\uFF1A</p>
          <ol>
            <li>\u7528\u6D4F\u89C8\u5668\u6253\u5F00 <code>http://127.0.0.1:4789</code>\uFF08\u7AEF\u53E3\u4EE5\u542F\u52A8\u65E5\u5FD7\u300C\u7BA1\u7406\u540E\u53F0\u5DF2\u542F\u52A8\u300D\u4E3A\u51C6\uFF0C\u9ED8\u8BA4 4789\uFF09\u3002</li>
            <li>\u70B9\u4E0B\u65B9\u300C\u7ACB\u5373\u91CD\u7F6E\u5BC6\u7801\u300D\uFF0C\u8F93\u5165\u4E24\u6B21\u65B0\u5BC6\u7801\uFF08\u81F3\u5C11 ${i} \u4F4D\uFF09\u3002</li>
            <li>\u63D0\u4EA4\u540E\u7528\u65B0\u5BC6\u7801\u767B\u5F55\uFF1B\u91CD\u7F6E\u4F1A\u4F7F\u6240\u6709\u5DF2\u767B\u5F55\u4F1A\u8BDD\u7ACB\u5373\u5931\u6548\u3002</li>
          </ol>
          <p>
            \u82E5\u4F60\u662F\u901A\u8FC7\u5C40\u57DF\u7F51\u6216\u516C\u7F51\u5730\u5740\u8BBF\u95EE\u672C\u9875\uFF0C\u5219\u65E0\u6CD5\u91CD\u7F6E\uFF08\u670D\u52A1\u7AEF\u8FD4\u56DE 403 local_only\uFF09\uFF0C
            \u5FC5\u987B\u56DE\u5230\u670D\u52A1\u5668\u672C\u673A\u3001\u4EE5\u4E0A\u9762\u7684\u56DE\u73AF\u5730\u5740\u91CD\u65B0\u6253\u5F00\u672C\u9875\u3002
          </p>
        </div>
        <button class="btn primary" type="button" id="help-reset">\u7ACB\u5373\u91CD\u7F6E\u5BC6\u7801</button>
        <button class="btn" type="button" id="help-back">\u8FD4\u56DE\u767B\u5F55</button>
      </section>
      <form class="card auth-card" id="reset-form" hidden>
        <h1>\u91CD\u7F6E\u7BA1\u7406\u5458\u5BC6\u7801</h1>
        <p class="form-help auth-hint">
          \u51FA\u4E8E\u5B89\u5168\u8003\u8651\uFF0C\u91CD\u7F6E\u4EC5\u5141\u8BB8\u8FD0\u884C lqbot \u7684\u672C\u673A\u64CD\u4F5C\uFF0C\u4E14\u65E0\u9700\u539F\u5BC6\u7801\uFF1B
          \u91CD\u7F6E\u6210\u529F\u540E\u5168\u90E8\u767B\u5F55\u4F1A\u8BDD\u5931\u6548\u3002
        </p>
        <div class="field">
          <label for="reset-new">\u65B0\u5BC6\u7801</label>
          <input class="input" type="password" id="reset-new" name="new_password"
                 autocomplete="new-password" required minlength="${i}">
          <p class="form-help">\u81F3\u5C11 ${i} \u4F4D\u3002</p>
        </div>
        <div class="field">
          <label for="reset-confirm">\u786E\u8BA4\u65B0\u5BC6\u7801</label>
          <input class="input" type="password" id="reset-confirm" name="confirm_password"
                 autocomplete="new-password" required minlength="${i}">
        </div>
        <button class="btn primary" type="submit" id="reset-submit">\u91CD\u7F6E\u5BC6\u7801</button>
        <p class="form-error" id="reset-error" hidden></p>
        <button class="btn" type="button" id="reset-back">\u8FD4\u56DE\u767B\u5F55</button>
      </form>
    </section>`;const a=e.querySelector("#login-form"),g=e.querySelector("#help-panel"),p=e.querySelector("#reset-form"),h=e.querySelector("#login-submit"),l=e.querySelector("#login-error");a.addEventListener("submit",async r=>{r.preventDefault(),l.hidden=!0,h.disabled=!0;try{const n=await w("/admin/api/login",{password:e.querySelector("#login-password").value});v(n.csrf_token),await m();const d=o.get("next");location.hash=d&&d.startsWith("#/")?d:"#/dashboard"}catch(n){l.textContent=n.message||"\u767B\u5F55\u5931\u8D25",l.hidden=!1}finally{h.disabled=!1}});const f=e.querySelector("#reset-submit"),t=e.querySelector("#reset-error"),u=e.querySelector("#reset-new"),b=e.querySelector("#reset-confirm"),S={login:a,help:g,reset:p};function c(r){for(const[n,d]of Object.entries(S))d.hidden=n!==r;l.hidden=!0,t.hidden=!0,r==="reset"?u.focus():r==="login"&&e.querySelector("#login-password").focus()}e.querySelector("#help-toggle").addEventListener("click",()=>c("help")),e.querySelector("#help-reset").addEventListener("click",()=>c("reset")),e.querySelector("#help-back").addEventListener("click",()=>c("login")),e.querySelector("#reset-back").addEventListener("click",()=>{p.reset(),c("login")}),p.addEventListener("submit",async r=>{if(r.preventDefault(),t.hidden=!0,u.value.length<i){t.textContent=`\u65B0\u5BC6\u7801\u81F3\u5C11 ${i} \u4F4D`,t.hidden=!1;return}if(u.value!==b.value){t.textContent="\u4E24\u6B21\u8F93\u5165\u7684\u65B0\u5BC6\u7801\u4E0D\u4E00\u81F4",t.hidden=!1;return}f.disabled=!0;try{await w("/admin/api/password/reset",{new_password:u.value,confirm_password:b.value}),p.reset(),c("login"),l.textContent="\u5BC6\u7801\u5DF2\u91CD\u7F6E\uFF0C\u8BF7\u4F7F\u7528\u65B0\u5BC6\u7801\u767B\u5F55",l.hidden=!1}catch(n){t.textContent=n.message||"\u91CD\u7F6E\u5931\u8D25",t.hidden=!1}finally{f.disabled=!1}})}export{E as render};
