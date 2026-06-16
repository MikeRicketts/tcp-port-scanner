"use strict";

const $ = (id) => document.getElementById(id);

const form = $("scanForm");
const scanButton = $("scanButton");
const cancelButton = $("cancelButton");
const results = $("results");
const summary = $("scanSummary");
const progressWrap = $("progressWrap");
const progressBar = $("progressBar");
const progressFill = $("progressFill");
const progressText = $("progressText");
const tableBody = $("portsTableBody");
const noPortsMessage = $("noPortsMessage");
const resultsJson = $("resultsJson");

let eventSource = null;
let finished = false;
let openPorts = [];

/* ---------- Port mode toggle ---------- */
function currentPortMode() {
  const checked = form.querySelector('input[name="portMode"]:checked');
  return checked ? checked.value : "range";
}

function updatePortFields() {
  const mode = currentPortMode();
  $("rangeFields").hidden = mode !== "range";
  $("listFields").hidden = mode !== "list";
  $("topFields").hidden = mode !== "top";
}

form.querySelectorAll('input[name="portMode"]').forEach((r) =>
  r.addEventListener("change", updatePortFields)
);
updatePortFields();

/* ---------- Accessible tabs ---------- */
const tabs = Array.from(document.querySelectorAll('[role="tab"]'));

function selectTab(tab) {
  tabs.forEach((t) => {
    const selected = t === tab;
    t.setAttribute("aria-selected", String(selected));
    t.tabIndex = selected ? 0 : -1;
    $(t.getAttribute("aria-controls")).hidden = !selected;
  });
}

tabs.forEach((tab, i) => {
  tab.addEventListener("click", () => selectTab(tab));
  tab.addEventListener("keydown", (e) => {
    if (e.key !== "ArrowRight" && e.key !== "ArrowLeft") return;
    e.preventDefault();
    const dir = e.key === "ArrowRight" ? 1 : -1;
    const next = tabs[(i + dir + tabs.length) % tabs.length];
    next.focus();
    selectTab(next);
  });
});

/* ---------- Scan ---------- */
function buildScanURL() {
  const params = new URLSearchParams();
  params.set("host", $("host").value.trim());

  const mode = currentPortMode();
  if (mode === "top") {
    params.set("top", "1");
  } else if (mode === "list") {
    params.set("ports", $("portsSpec").value.trim());
  } else {
    params.set("start", $("startPort").value);
    params.set("end", $("endPort").value);
  }

  params.set("concurrent", $("maxConcurrent").value);
  params.set("timeout", $("timeoutMs").value);
  if ($("banner").checked) params.set("banner", "1");

  return "/api/scan?" + params.toString();
}

function setScanning(active) {
  scanButton.disabled = active;
  cancelButton.hidden = !active;
}

function resetResults() {
  openPorts = [];
  finished = false;
  tableBody.innerHTML = "";
  resultsJson.textContent = "";
  noPortsMessage.hidden = true;
  summary.classList.remove("error");
  summary.textContent = "Scanning…";
  progressWrap.hidden = false;
  setProgress(0, 1);
}

function setProgress(done, total) {
  const pct = total > 0 ? Math.round((done / total) * 100) : 0;
  progressFill.style.width = pct + "%";
  progressText.textContent = pct + "%";
  progressBar.setAttribute("aria-valuenow", String(pct));
}

function addOpenRow(p) {
  openPorts.push(p);
  const row = tableBody.insertRow();
  row.insertCell(0).textContent = p.port;
  row.insertCell(1).textContent = p.service || "unknown";
  const stateCell = row.insertCell(2);
  stateCell.textContent = p.status;
  stateCell.className = "state-open";
  row.insertCell(3).textContent = p.banner || "";
}

function finishScan(doneSummary) {
  finished = true;
  setProgress(doneSummary.total_ports, doneSummary.total_ports);
  summary.textContent =
    `Scanned ${doneSummary.total_ports} ports on ${doneSummary.target} in ` +
    `${doneSummary.duration_seconds.toFixed(2)}s — ${doneSummary.open} open, ` +
    `${doneSummary.closed} closed, ${doneSummary.filtered} filtered.`;

  if (openPorts.length === 0) noPortsMessage.hidden = false;

  resultsJson.textContent = JSON.stringify(
    { ...doneSummary, open_ports: openPorts },
    null,
    2
  );
  closeStream();
}

function showError(message) {
  finished = true;
  summary.classList.add("error");
  summary.textContent = "Error: " + message;
  progressWrap.hidden = true;
  closeStream();
}

function closeStream() {
  if (eventSource) {
    eventSource.close();
    eventSource = null;
  }
  setScanning(false);
}

form.addEventListener("submit", (e) => {
  e.preventDefault();
  if (!$("host").value.trim()) {
    showError("host is required");
    results.hidden = false;
    return;
  }

  results.hidden = false;
  resetResults();
  setScanning(true);

  eventSource = new EventSource(buildScanURL());

  eventSource.addEventListener("open", (ev) => addOpenRow(JSON.parse(ev.data)));
  eventSource.addEventListener("progress", (ev) => {
    const d = JSON.parse(ev.data);
    setProgress(d.done, d.total);
  });
  eventSource.addEventListener("done", (ev) => finishScan(JSON.parse(ev.data)));
  eventSource.addEventListener("error", (ev) => {
    if (ev.data) {
      showError(JSON.parse(ev.data).message);
    } else if (!finished) {
      showError("connection to server lost");
    }
  });
});

cancelButton.addEventListener("click", () => {
  finished = true;
  closeStream();
  summary.textContent = "Scan canceled.";
  progressWrap.hidden = true;
});
