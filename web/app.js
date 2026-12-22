const byId = id => document.getElementById(id);
const states = {uploaded:"В очереди", recognizing:"Распознавание", cleaning:"Очистка", done:"Готово", failed:"Ошибка"};
let session = 0;
let version = 0;
let pdfUrl = "";
let timer;
function showTab(result) {
  byId("viewer").hidden = !result;
  byId("upload-panel").hidden = result;
  byId("upload-tab").setAttribute("aria-pressed", String(!result));
  byId("result-tab").setAttribute("aria-pressed", String(result));
}
byId("upload-tab").onclick = () => showTab(false);
byId("result-tab").onclick = () => showTab(true);

async function exportText(base, total, active) {
  const chunks = [];
  for (let first = 1; first <= total; first += 8) {
    const last = Math.min(first + 7, total);
    const {pages} = await request(base + "/text?first=" + first + "&last=" + last);
    if (active !== session) return false;
    if (!Array.isArray(pages) || pages.length !== last - first + 1 ||
        pages.some((page, i) => !page.cleaned || page.number !== first + i)) {
      throw Error("Не удалось получить очищенный текст всех страниц.");
    }
    for (const page of pages) chunks.push(page.cleanText || "");
  }
  const blob = new Blob([chunks.join("\n\n\f\n\n")], {type:"text/plain;charset=utf-8"});
  const link = document.createElement("a");
  const url = URL.createObjectURL(blob);
  link.href = url;
  link.download = "textbook-" + base.split("/").pop().slice(0, 12) + ".txt";
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
  return true;
}
async function request(path, options) {
  const response = await fetch(path, options);
  const data = await response.json();
  if (!response.ok) throw Error(data.message || response.statusText);
  return data;
}
function asData(file) {
  return new Promise((resolve,reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result.split(",")[1]);
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(file);
  });
}



function joinWrappedLines(pageText) {
  const lines = pageText.split(/\r?\n/);
  const out = [];
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i].trimEnd();
    const prev = i ? lines[i - 1].trim() : "";
    const next = line.trimStart();
    const continues = /^\p{Ll}/u.test(next)
      && !/^[а-яёa-z][.)]\s/iu.test(next);
    const canJoin = prev && continues
      && !/[.!?…:;–—-][»”’"')\]]*$/u.test(prev)
      && /\p{Ll}/u.test(prev);
    if (canJoin) out[out.length - 1] += " " + next;
    else out.push(line);
  }
  return out.join("\n");
}
async function openBook(id, localFile) {
  const active = ++session;
  clearTimeout(timer);
  const base = "/api/documents/"+encodeURIComponent(id);
  const meta = await request(base+"/status");
  const file = localFile || new Blob([Uint8Array.from(atob((await request(base+"/file")).pdf), c=>c.charCodeAt(0))],{type:"application/pdf"});
  if (active !== session) return;
  if (pdfUrl) URL.revokeObjectURL(pdfUrl);
  pdfUrl = URL.createObjectURL(file);
  const number = byId("number");
  number.max = meta.pagesTotal;
  number.value = 1;
  byId("counter").textContent = "из "+meta.pagesTotal;
  byId("result-tab").disabled = false;
  showTab(true); 
  let page = null;
  let cleanView = true;
  let ready = false;
  let exporting = false;
  const download = byId("export");
  const downloadPDF = byId("export-pdf");
  download.disabled = true;
  downloadPDF.disabled = true;
  byId("export-status").textContent = "";
  function render() {
    byId("raw").setAttribute("aria-pressed", String(!cleanView));
    byId("clean").setAttribute("aria-pressed", String(cleanView));
    byId("heading").textContent = cleanView ? "Текст после очистки" : "Текст до очистки";
    byId("source").textContent = page && page.source === "layer" ? "Источник: текстовый слой"
      : page && page.source === "ocr" ? "Источник: OCR" : "";
    const text = page && (cleanView ? (page.cleaned ? page.cleanText || "" : null) : page.rawText || "");
    byId("text").textContent = !page ? "Текст страницы пока не получен."
      : text === null ? "Очистка ещё не завершена." : joinWrappedLines(text) || "Текст не найден.";
    download.disabled = !ready || exporting;
    downloadPDF.disabled = !ready || exporting || Number(meta.pagesTotal) > 20;
    downloadPDF.title = Number(meta.pagesTotal) > 20 ? "До 20 страниц" : "";
  }
  byId("raw").onclick = () => { cleanView = false; render(); };
  byId("clean").onclick = () => { cleanView = true; render(); };
  download.onclick = async () => {
    if (!ready || exporting) return;
    exporting = true;
    byId("export-status").textContent = "Собираем страницы…";
    render();
    try {
      if (await exportText(base, Number(meta.pagesTotal), active)) {
        byId("export-status").textContent = "Файл подготовлен.";
      }
    } catch (error) {
      if (active === session) byId("export-status").textContent = error.message;
    } finally {
      if (active === session) { exporting = false; render(); }
    }
  };
  downloadPDF.onclick = async () => {
    if (!ready || exporting || Number(meta.pagesTotal) > 20) return;
    exporting = true;
    byId("export-status").textContent = "Готовим PDF…";
    render();
    try {
      const response = await fetch(base + "/searchable");
      if (!response.ok) {
        const data = await response.json().catch(() => ({}));
        throw Error(data.message || response.statusText);
      }
      const blob = await response.blob();
      if (active !== session) return;
      const link = document.createElement("a");
      const url = URL.createObjectURL(blob);
      link.href = url;
      link.download = "textbook-" + id.slice(0, 12) + "-searchable.pdf";
      link.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
      byId("export-status").textContent = "PDF подготовлен.";
    } catch (error) {
      if (active === session) byId("export-status").textContent = error.message;
    } finally {
      if (active === session) { exporting = false; render(); }
    }
  };
  render();
  function showPdf(){byId("pdf").src = pdfUrl+"#page="+number.value}
  async function refresh(){
    clearTimeout(timer);
    const current = ++version;
    let more = true;
    try {
      const n = Number(number.value);
      const [state,result] = await Promise.all([request(base+"/status"),request(base+"/text?first="+n+"&last="+n)]);
      if(active!==session || current!==version) return;
      byId("status").textContent = (states[state.status] || state.status)+" · "+(state.pagesReady || 0)+" из "+state.pagesTotal+(state.error?" · "+state.error:"");
      page = (result.pages || [])[0] || null;
      ready = state.status === "done";
      render();
      more = state.status!=="failed" && !(state.status==="done" && page && page.cleaned);
    } catch(error) {
      if(active===session && current===version) byId("status").textContent = error.message;
    } finally {
      if(active===session && current===version && more) timer=setTimeout(refresh,2000);
    }
  }
  number.onchange=()=>{number.value=Math.max(1,Math.min(Number(number.max),Math.trunc(Number(number.value)||1)));page=null;render();showPdf();refresh()};
  showPdf();await refresh();
}
byId("upload").onsubmit=async event=>{
  event.preventDefault();
  const file=byId("file").files[0];
  if(!file || file.size>32*1024*1024){byId("status").textContent="Выберите PDF до 32 МиБ.";return}
  const button=event.currentTarget.querySelector("button");
  button.disabled=true;
  try {
    byId("status").textContent="Загружаем PDF…";
    const {id}=await request("/api/documents",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({pdf:await asData(file),forceOcr:byId("force-ocr").value==="ocr"})});
    history.replaceState(null,"","#"+id);await openBook(id,file);
  } catch(error){byId("status").textContent=error.message} finally{button.disabled=false}
};
if(/^#[0-9a-f]{64}$/.test(location.hash))openBook(location.hash.slice(1)).catch(error=>{byId("status").textContent=error.message});
