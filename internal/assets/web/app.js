const $ = (sel) => document.querySelector(sel);

const state = {
  tab: "files",
  path: "/",
  entries: [],
  notes: [],
  filesSig: "",
  notesSig: "",
  expanded: new Set(),
  editingNote: null,
};

const FILE_ICONS = {
  dir: '<path d="M3.5 7.5A2 2 0 0 1 5.5 5.5h4l1.8 2h7.2a2 2 0 0 1 2 2v7.5a2 2 0 0 1-2 2H5.5a2 2 0 0 1-2-2z"/>',
  image: '<rect x="3.5" y="4.5" width="17" height="15" rx="2"/><circle cx="8.5" cy="9.5" r="1.6"/><path d="M4 17l4.5-4.5 3 3 3-2.5 5.5 4"/>',
  video: '<rect x="3" y="5.5" width="13" height="13" rx="2"/><path d="M16 10.5l5-3v9l-5-3z"/>',
  audio: '<path d="M9 17V6l9-2v11"/><circle cx="6.5" cy="17.5" r="2.5"/><circle cx="15.5" cy="15.5" r="2.5"/>',
  zip: '<path d="M4 5.5h16v13H4z"/><path d="M11 5.5v4M13 9.5v4M11 13.5v3"/>',
  code: '<path d="M9 8l-4 4 4 4M15 8l4 4-4 4"/>',
  doc: '<path d="M6 3.5h7l5 5v12H6z"/><path d="M13 3.5v5h5"/>',
  file: '<path d="M6 3.5h7l5 5v12H6z"/><path d="M13 3.5v5h5"/>',
};

const ACT_ICONS = {
  download: '<path d="M12 4v11"/><path d="M7.5 10.5 12 15l4.5-4.5"/><path d="M5 19h14"/>',
  rename: '<path d="M4 20h4l9.5-9.5a2.1 2.1 0 0 0-3-3L5 17z"/><path d="M14.5 5.5 18 9"/>',
  del: '<path d="M4 7h16"/><path d="M9 7V5h6v2"/><path d="M6 7l1 12.5h10L18 7"/><path d="M10.5 11v5M13.5 11v5"/>',
  copy: '<rect x="8.5" y="8.5" width="11" height="11" rx="2"/><path d="M15.5 8.5v-2a2 2 0 0 0-2-2h-7a2 2 0 0 0-2 2v7a2 2 0 0 0 2 2h2"/>',
  edit: '<path d="M4 20h4l9.5-9.5a2.1 2.1 0 0 0-3-3L5 17z"/><path d="M14.5 5.5 18 9"/>',
};

const EXT_MAP = {
  image: ["png", "jpg", "jpeg", "gif", "webp", "heic", "heif", "svg", "bmp", "tiff", "avif"],
  video: ["mp4", "mov", "m4v", "avi", "mkv", "webm", "flv", "wmv"],
  audio: ["mp3", "wav", "flac", "aac", "m4a", "ogg", "aiff"],
  zip: ["zip", "rar", "7z", "tar", "gz", "bz2", "xz", "dmg", "iso"],
  code: ["js", "ts", "go", "py", "java", "kt", "rs", "c", "cpp", "h", "json", "html", "css", "sh", "yml", "yaml", "toml", "xml", "sql"],
  doc: ["pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "txt", "md", "csv", "rtf", "pages", "numbers", "key"],
};

function svg(path, size = 18) {
  return `<svg viewBox="0 0 24 24" width="${size}" height="${size}" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">${path}</svg>`;
}

function fileIcon(name, isDir) {
  if (isDir) return FILE_ICONS.dir;
  const ext = (name.split(".").pop() || "").toLowerCase();
  for (const [kind, exts] of Object.entries(EXT_MAP)) {
    if (exts.includes(ext)) return FILE_ICONS[kind];
  }
  return FILE_ICONS.file;
}

function isImage(name) {
  const ext = (name.split(".").pop() || "").toLowerCase();
  return EXT_MAP.image.includes(ext);
}

function humanSize(bytes) {
  if (bytes < 1024) return bytes + " B";
  const units = ["KB", "MB", "GB", "TB"];
  let v = bytes / 1024;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return (v >= 100 ? v.toFixed(0) : v.toFixed(1)) + " " + units[i];
}

function fmtTime(ms) {
  const d = new Date(ms);
  const pad = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function shortTime(ms) {
  const d = new Date(ms);
  const pad = (n) => String(n).padStart(2, "0");
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function esc(s) {
  return String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}

function toast(msg, ms = 2200) {
  const el = $("#toast");
  el.textContent = msg;
  el.hidden = false;
  clearTimeout(toast._t);
  toast._t = setTimeout(() => (el.hidden = true), ms);
}

async function api(url, opts = {}) {
  const res = await fetch(url, opts);
  if (res.status === 401) {
    location.reload();
    throw new Error("需要口令");
  }
  const isJson = (res.headers.get("content-type") || "").includes("json");
  const data = isJson ? await res.json() : null;
  if (!res.ok) throw new Error((data && data.error) || `请求失败 (${res.status})`);
  return data;
}

function postJSON(url, body) {
  return api(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

function syncURL(path) {
  const hash = path === "/" ? "" : "#" + path;
  history.replaceState(null, "", location.pathname + location.search + hash);
}

function joinPath(dir, name) {
  return dir === "/" ? "/" + name : dir + "/" + name;
}

function deviceName() {
  const ua = navigator.userAgent;
  if (/iPhone/i.test(ua)) return "iPhone";
  if (/iPad/i.test(ua)) return "iPad";
  if (/Android/i.test(ua)) return "Android";
  if (/Macintosh/i.test(ua)) return "Mac";
  if (/Windows/i.test(ua)) return "Windows";
  return "浏览器";
}

/* ---------- 模态框 ---------- */

function openSheet(id) {
  closeSheets();
  const el = $(id);
  el.hidden = false;
  const focusable = el.querySelector("input, textarea");
  if (focusable) {
    setTimeout(() => {
      focusable.focus();
      if (focusable.select) focusable.select();
    }, 40);
  }
}

function closeSheets() {
  document.querySelectorAll(".modal").forEach((m) => (m.hidden = true));
}

/* ---------- 标签切换 ---------- */

function switchTab(name) {
  state.tab = name;
  try {
    localStorage.setItem("fs_tab", name);
  } catch (_) {}
  document.querySelectorAll(".tab").forEach((t) => {
    const on = t.dataset.tab === name;
    t.classList.toggle("is-active", on);
    t.setAttribute("aria-selected", on ? "true" : "false");
  });
  $("#paneFiles").hidden = name !== "files";
  $("#paneNotes").hidden = name !== "notes";
  if (name === "notes") loadNotes(true);
  if (name === "files") loadFiles(state.path, true);
}

/* ---------- 文件 ---------- */

async function loadFiles(path, force) {
  try {
    const data = await api("/api/list?path=" + encodeURIComponent(path));
    const sig = data.path + "|" + JSON.stringify(data.entries);
    if (!force && sig === state.filesSig) return;
    state.filesSig = sig;
    state.path = data.path;
    state.entries = data.entries;
    syncURL(data.path);
    renderCrumbs();
    renderFiles();
  } catch (err) {
    toast(err.message);
  }
}

function renderCrumbs() {
  const nav = $("#crumbs");
  nav.innerHTML = "";
  const parts = state.path.split("/").filter(Boolean);

  const rootBtn = document.createElement("button");
  rootBtn.textContent = "根目录";
  if (!parts.length) rootBtn.className = "current";
  rootBtn.onclick = () => loadFiles("/");
  nav.appendChild(rootBtn);

  let acc = "";
  parts.forEach((part, i) => {
    const sep = document.createElement("span");
    sep.className = "sep";
    sep.textContent = "/";
    nav.appendChild(sep);

    acc += "/" + part;
    const btn = document.createElement("button");
    btn.textContent = part;
    if (i === parts.length - 1) btn.className = "current";
    const target = acc;
    btn.onclick = () => loadFiles(target);
    nav.appendChild(btn);
  });
  nav.scrollLeft = nav.scrollWidth;
}

function renderFiles() {
  const list = $("#list");
  list.replaceChildren();

  if (state.path !== "/") {
    const up = document.createElement("div");
    up.className = "row up";
    up.innerHTML = `<div class="ico">${svg('<path d="M15 6l-6 6 6 6"/>')}</div><div class="meta"><div class="name">返回上一级</div></div>`;
    up.onclick = () => loadFiles(state.path.replace(/\/[^/]+$/, "") || "/");
    list.appendChild(up);
  }

  $("#empty").hidden = state.entries.length > 0;

  for (const item of state.entries) {
    const full = joinPath(state.path, item.name);
    const row = document.createElement("div");
    row.className = "row" + (item.isDir ? " dir" : "");
    row.innerHTML = `
      <div class="ico">${svg(fileIcon(item.name, item.isDir))}</div>
      <div class="meta">
        <div class="name" title="${esc(item.name)}">${esc(item.name)}</div>
        <div class="sub">${item.isDir ? "文件夹" : `${humanSize(item.size)} · ${shortTime(item.modTime)}`}</div>
      </div>
      <div class="ops">
        <button class="op op-count${item.isDir ? " ghost" : ""}" data-act="download" title="下载 ${item.downloads || 0} 次" aria-label="下载">${svg(ACT_ICONS.download, 17)}<span class="count">${item.downloads || 0}</span></button>
        <button class="op" data-act="rename" title="重命名" aria-label="重命名">${svg(ACT_ICONS.rename, 17)}</button>
        <button class="op danger" data-act="delete" title="删除" aria-label="删除">${svg(ACT_ICONS.del, 17)}</button>
      </div>`;

    row.querySelector(".meta").onclick = () => {
      if (item.isDir) loadFiles(full);
      else if (isImage(item.name)) previewImage(full, item.name);
      else download(full);
    };
    row.querySelectorAll(".op").forEach((btn) => {
      const act = btn.dataset.act;
      btn.onclick = (e) => {
        e.stopPropagation();
        if (act === "download" && !item.isDir) download(full);
        if (act === "rename") renameSheet(item, full);
        if (act === "delete") deleteEntry(item, full);
      };
    });
    list.appendChild(row);
  }
}

function previewImage(path, name) {
  const box = document.createElement("div");
  box.className = "preview";
  box.innerHTML = `
    <div class="preview-bar">
      <span class="preview-name">${esc(name)}</span>
      <div class="preview-acts">
        <button class="btn" data-act="dl">下载</button>
        <button class="close" data-act="close">关闭</button>
      </div>
    </div>
    <img class="preview-img" src="/api/download?inline=1&path=${encodeURIComponent(path)}" alt="${esc(name)}">`;
  const close = () => {
    box.remove();
    document.body.classList.remove("preview-lock");
    document.removeEventListener("keydown", onKey);
  };
  const onKey = (e) => {
    if (e.key === "Escape") close();
  };
  box.querySelector('[data-act="close"]').onclick = close;
  box.querySelector('[data-act="dl"]').onclick = () => download(path);
  box.addEventListener("click", (e) => {
    if (e.target === box) close();
  });
  document.addEventListener("keydown", onKey);
  document.body.classList.add("preview-lock");
  document.body.appendChild(box);
}

function download(path) {
  const a = document.createElement("a");
  a.href = "/api/download?path=" + encodeURIComponent(path);
  a.download = path.split("/").pop();
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => loadFiles(state.path), 900);
}

function renameSheet(item, full) {
  const box = document.createElement("div");
  box.className = "modal";
  box.innerHTML = `
    <div class="sheet">
      <div class="sheet-head"><h2>重命名</h2><button class="close" data-close>关闭</button></div>
      <input class="text-input" id="renameInput" value="${esc(item.name)}">
      <div class="sheet-row">
        <button class="btn" data-close>取消</button>
        <button class="btn primary" id="renameOk">保存</button>
      </div>
    </div>`;
  const input = box.querySelector("#renameInput");
  const close = () => box.remove();
  const submit = () => {
    const next = input.value.trim();
    if (!next || next === item.name) return close();
    postJSON("/api/rename", { path: full, name: next })
      .then(() => {
        close();
        toast("已重命名");
        loadFiles(state.path);
      })
      .catch((e) => toast(e.message));
  };
  box.querySelector("#renameOk").onclick = submit;
  input.onkeydown = (e) => {
    if (e.key === "Enter") submit();
    if (e.key === "Escape") close();
  };
  box.querySelectorAll("[data-close]").forEach((b) => (b.onclick = close));
  box.addEventListener("click", (e) => {
    if (e.target === box) close();
  });
  document.body.appendChild(box);
  setTimeout(() => {
    input.focus();
    input.select();
  }, 30);
}

function deleteEntry(item, full) {
  if (!confirm(`确定删除「${item.name}」？此操作不可撤销。`)) return;
  postJSON("/api/delete", { path: full })
    .then(() => {
      toast("已删除");
      loadFiles(state.path);
    })
    .catch((e) => toast(e.message));
}

/* ---------- 文本 ---------- */

async function loadNotes(force) {
  try {
    const data = await api("/api/notes");
    const items = data.items || [];
    const sig = JSON.stringify(items);
    if (!force && sig === state.notesSig) return;
    state.notesSig = sig;
    state.notes = items;
    renderNotes();
  } catch (e) {
    toast(e.message);
  }
}

function renderNotes() {
  const list = $("#noteList");
  list.replaceChildren();

  const items = state.notes;
  $("#noteEmpty").hidden = items.length > 0;
  $("#noteCount").textContent = items.length ? `${items.length} 条` : "";

  for (const note of items) {
    const row = document.createElement("div");
    row.className = "row note";
    row.innerHTML = `
      <div class="meta">
        <div class="note-wrap" data-id="${note.id}"><span class="note-text" data-full="${esc(note.text)}">${esc(note.text)}</span><button class="more-link" type="button">更多</button></div>
        <div class="sub">${esc(note.device)} · ${fmtTime(note.updated)}</div>
      </div>
      <div class="ops">
        <button class="op" data-act="edit" title="编辑" aria-label="编辑">${svg(ACT_ICONS.edit, 17)}</button>
        <button class="op" data-act="copy" title="复制" aria-label="复制">${svg(ACT_ICONS.copy, 17)}</button>
        <button class="op danger" data-act="del" title="删除" aria-label="删除">${svg(ACT_ICONS.del, 17)}</button>
      </div>`;

    const wrap = row.querySelector(".note-wrap");
    const moreEl = row.querySelector(".more-link");

    moreEl.onclick = (e) => {
      e.stopPropagation();
      const open = !state.expanded.has(note.id);
      if (open) state.expanded.add(note.id);
      else state.expanded.delete(note.id);
      applyNoteState(wrap);
    };

    row.querySelector('[data-act="edit"]').onclick = (e) => {
      e.stopPropagation();
      openNoteEditor(note);
    };
    row.querySelector('[data-act="copy"]').onclick = (e) => {
      e.stopPropagation();
      const ok = copyText(note.text);
      toast(ok ? "已复制到剪贴板" : "复制失败，请长按选中文本");
    };
    row.querySelector('[data-act="del"]').onclick = (e) => {
      e.stopPropagation();
      if (!confirm("删除这条文本？")) return;
      postJSON("/api/notes/delete", { id: note.id })
        .then(() => {
          toast("已删除");
          loadNotes();
        })
        .catch((err) => toast(err.message));
    };

    list.appendChild(row);
  }

  // 渲染后测量是否超过三行，超出才把“更多”贴到最后一行末尾
  requestAnimationFrame(() => {
    list.querySelectorAll(".note-wrap").forEach(applyNoteState);
  });
}

function applyNoteState(wrap) {
  const id = wrap.dataset.id;
  const textEl = wrap.querySelector(".note-text");
  const btn = wrap.querySelector(".more-link");
  const full = textEl.dataset.full || textEl.textContent;
  const expanded = state.expanded.has(id);

  wrap.classList.toggle("expanded", expanded);
  wrap.classList.add("more");
  textEl.textContent = full;

  if (expanded) {
    btn.textContent = "收起";
    return;
  }

  // 三行放得下就整段显示；放不下就二分找出能容纳的最长前缀，
  // 截断后补“…”让“更多”紧跟最后一行文字，而不是浮在最右边
  const limit = wrap.clientHeight + 1;
  if (wrap.scrollHeight <= limit) {
    wrap.classList.remove("more");
    return;
  }

  let lo = 0;
  let hi = full.length;
  while (lo < hi) {
    const mid = Math.ceil((lo + hi) / 2);
    textEl.textContent = full.slice(0, mid) + "…";
    if (wrap.scrollHeight <= limit) lo = mid;
    else hi = mid - 1;
  }
  textEl.textContent = full.slice(0, lo).replace(/\s+$/, "") + "…";
  btn.textContent = "更多";
}

function openNoteEditor(note) {
  state.editingNote = note ? note.id : null;
  $("#noteTitle").textContent = note ? "编辑文本" : "添加文本";
  $("#noteInput").value = note ? note.text : "";
  openSheet("#modalNote");
}

async function saveNote() {
  const text = $("#noteInput").value.trim();
  if (!text) return toast("先输入内容");
  try {
    if (state.editingNote) {
      await postJSON("/api/notes/update", { id: state.editingNote, text });
      toast("已保存");
    } else {
      await postJSON("/api/notes", { text, device: deviceName() });
      toast("已添加");
    }
    closeSheets();
    loadNotes();
  } catch (e) {
    toast(e.message);
  }
}

// 局域网是 http，非安全上下文里 navigator.clipboard 会被禁用。
// 兜底必须在点击的同步调用栈里执行 execCommand，否则 Safari 判定没有用户手势而拒绝。
function copyText(text) {
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(text).catch(() => {});
    return true;
  }
  const ta = document.createElement("textarea");
  ta.value = text;
  ta.setAttribute("readonly", "");
  ta.style.position = "fixed";
  ta.style.top = "-1000px";
  ta.style.opacity = "0";
  document.body.appendChild(ta);
  ta.select();
  ta.setSelectionRange(0, text.length);
  let ok = false;
  try {
    ok = document.execCommand("copy");
  } catch (_) {}
  ta.remove();
  return ok;
}

/* ---------- 上传 ---------- */

function upload(files) {
  const list = Array.from(files || []);
  if (!list.length) return;

  const box = $("#transfers");
  box.hidden = false;

  const card = document.createElement("div");
  card.className = "transfer";
  const label = list.length === 1 ? list[0].name : `${list.length} 个文件`;
  card.innerHTML = `<div class="t-head"><span>${esc(label)}</span><span>0%</span></div>
    <div class="bar"><i></i></div>`;
  box.appendChild(card);

  const bar = card.querySelector(".bar > i");
  const pct = card.querySelector(".t-head span:last-child");

  const fd = new FormData();
  for (const f of list) fd.append("file", f, f.name);

  const xhr = new XMLHttpRequest();
  xhr.open("POST", "/api/upload?path=" + encodeURIComponent(state.path));
  const started = Date.now();

  xhr.upload.onprogress = (e) => {
    if (!e.lengthComputable) return;
    const p = Math.round((e.loaded / e.total) * 100);
    bar.style.width = p + "%";
    const secs = (Date.now() - started) / 1000;
    const speed = secs > 0.4 ? `${humanSize(e.loaded / secs)}/s` : "";
    pct.textContent = p < 100 ? `${p}%${speed ? " · " + speed : ""}` : "处理中";
  };

  const finish = (ok, msg) => {
    setTimeout(() => {
      card.remove();
      if (!box.children.length) box.hidden = true;
    }, ok ? 900 : 4000);
    if (ok) {
      bar.style.width = "100%";
      pct.textContent = "完成";
      toast(`${label} 已上传`);
      loadFiles(state.path, true);
    } else {
      toast(msg || "上传失败");
    }
  };

  xhr.onload = () => {
    if (xhr.status >= 200 && xhr.status < 300) return finish(true);
    if (xhr.status === 401) return location.reload();
    let msg = `上传失败 (${xhr.status})`;
    try {
      msg = JSON.parse(xhr.responseText).error || msg;
    } catch (_) {}
    finish(false, msg);
  };
  xhr.onerror = () => finish(false, "网络中断，检查是否还在同一 Wi-Fi");
  xhr.send(fd);
}

function createFolder() {
  const name = $("#mkdirInput").value.trim();
  if (!name) return toast("请输入文件夹名称");
  postJSON("/api/mkdir", { path: state.path, name })
    .then(() => {
      closeSheets();
      $("#mkdirInput").value = "";
      toast("已创建");
      loadFiles(state.path, true);
    })
    .catch((e) => toast(e.message));
}

/* ---------- 二维码 / 设置 ---------- */

// 设置入口默认隐藏（HTML 上就带 hidden），仅在本机访问时放出。
// 放这里而不是二维码弹窗里，页面一打开就要生效。
async function initInfo() {
  try {
    const info = await api("/api/info");
    const btn = $("#btnSettings");
    if (btn) btn.hidden = !info.local;
  } catch (_) {
    // 拿不到就不显示，宁可少一个入口
  }
}

async function openQr() {
  openSheet("#modalQr");
  $("#qrImg").src = "/api/qr?ts=" + Date.now();
  try {
    const info = await api("/api/info");
    const url = info.url ? info.url.replace(/\/$/, "") + "/" : location.origin + "/";
    $("#qrUrl").textContent = url;
    $("#btnCopyUrl").onclick = () => {
      const ok = copyText(url);
      toast(ok ? "地址已复制" : `请手动输入 ${url}`);
    };
  } catch (_) {
    $("#qrUrl").textContent = location.origin + "/";
  }
}

async function openSettings() {
  openSheet("#modalSettings");
  try {
    const data = await api("/api/settings");
    $("#rootInput").value = data.root;
    $("#pinInput").value = data.pin || "";
  } catch (_) {}
}

async function saveSettings() {
  const root = $("#rootInput").value.trim();
  if (!root) return toast("请输入目录");
  try {
    const data = await postJSON("/api/settings", { root, pin: $("#pinInput").value.trim() });
    closeSheets();
    toast(data.pin ? "已保存，口令：" + data.pin : "已保存，当前免口令");
    state.filesSig = "";
    await loadFiles("/", true);
  } catch (e) {
    toast(e.message);
  }
}

/* ---------- 实时同步 ---------- */

function connectEvents() {
  if (!window.EventSource) return;
  const es = new EventSource("/api/events");
  let timer = null;
  // 断线重连（锁屏/切后台后常见）会丢事件，连上时主动补拉一次，签名不同才重绘
  es.onopen = () => {
    if (state.tab === "notes") loadNotes();
    else loadFiles(state.path);
  };
  es.addEventListener("change", (e) => {
    clearTimeout(timer);
    timer = setTimeout(() => {
      if (e.data === "notes" && state.tab === "notes") loadNotes();
      if (e.data === "files" && state.tab === "files") loadFiles(state.path);
    }, 250);
  });
  es.onerror = () => {
    // EventSource 会自动重连，这里只做提示
  };
}

/* ---------- 事件绑定 ---------- */

function bind() {
  document.querySelectorAll(".tab").forEach((t) => (t.onclick = () => switchTab(t.dataset.tab)));

  $("#btnUpload").onclick = () => $("#fileInput").click();
  $("#btnCamera").onclick = () => $("#cameraInput").click();
  $("#btnMkdir").onclick = () => {
    $("#mkdirInput").value = "";
    openSheet("#modalMkdir");
  };
  $("#btnRefresh").onclick = () => {
    if (state.tab === "notes") loadNotes(true);
    else loadFiles(state.path, true);
    toast("已刷新", 1000);
  };
  $("#btnQr").onclick = openQr;
  $("#btnSettings").onclick = openSettings;

  $("#btnSaveRoot").onclick = saveSettings;
  $("#btnMkdirOk").onclick = createFolder;
  $("#btnNoteSave").onclick = saveNote;
  $("#btnNoteAdd").onclick = () => openNoteEditor(null);

  $("#rootInput").onkeydown = (e) => {
    if (e.key === "Enter") saveSettings();
  };
  $("#pinInput").onkeydown = (e) => {
    if (e.key === "Enter") saveSettings();
  };
  $("#mkdirInput").onkeydown = (e) => {
    if (e.key === "Enter") createFolder();
  };
  $("#noteInput").onkeydown = (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key === "Enter") saveNote();
  };

  document.querySelectorAll("[data-close]").forEach((b) => (b.onclick = closeSheets));
  document.querySelectorAll(".modal").forEach((m) => {
    m.addEventListener("click", (e) => {
      if (e.target === m) closeSheets();
    });
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") closeSheets();
  });

  $("#fileInput").onchange = (e) => {
    upload(e.target.files);
    e.target.value = "";
  };
  $("#cameraInput").onchange = (e) => {
    upload(e.target.files);
    e.target.value = "";
  };

  let dragDepth = 0;
  window.addEventListener("dragenter", (e) => {
    if (!e.dataTransfer || !Array.from(e.dataTransfer.types).includes("Files")) return;
    dragDepth++;
    document.body.classList.add("dragging");
  });
  window.addEventListener("dragover", (e) => e.preventDefault());
  window.addEventListener("dragleave", () => {
    dragDepth = Math.max(0, dragDepth - 1);
    if (!dragDepth) document.body.classList.remove("dragging");
  });
  window.addEventListener("drop", (e) => {
    e.preventDefault();
    dragDepth = 0;
    document.body.classList.remove("dragging");
    if (!e.dataTransfer) return;
    if (state.tab !== "files") switchTab("files");
    if (e.dataTransfer.files.length) upload(e.dataTransfer.files);
  });

  window.addEventListener("hashchange", () => {
    const p = decodeURIComponent(location.hash.slice(1)) || "/";
    if (p !== state.path) loadFiles(p, true);
  });
}

bind();
connectEvents();
initInfo();
const urlTab = new URLSearchParams(location.search).get("tab");
let savedTab = null;
try {
  savedTab = localStorage.getItem("fs_tab");
} catch (_) {}
if ((urlTab || savedTab) === "notes") switchTab("notes");
loadFiles(decodeURIComponent(location.hash.slice(1)) || "/", true);
loadNotes(true);
