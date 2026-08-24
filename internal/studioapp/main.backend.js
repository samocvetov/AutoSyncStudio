function applyBackendPrefs() {
  const prefs = loadBackendPrefs();
  const executionModeNode = document.getElementById("executionMode");
  const remoteAddressNode = document.getElementById("remoteAddress");

  if (executionModeNode && typeof prefs.executionMode === "string" && prefs.executionMode) {
    executionModeNode.value = prefs.executionMode;
  }
  if (remoteAddressNode) {
    if (typeof prefs.remoteAddress === "string" && prefs.remoteAddress) {
      remoteAddressNode.value = prefs.remoteAddress;
    } else if (!remoteAddressNode.value.trim()) {
      remoteAddressNode.value = "127.0.0.1:5050";
    }
  }
}

function saveBackendPrefs() {
  const payload = {
    executionMode: document.getElementById("executionMode")?.value || "cpu",
    remoteAddress: document.getElementById("remoteAddress")?.value.trim() || "",
  };
  localStorage.setItem(STORAGE_BACKEND_PREFS_KEY, JSON.stringify(payload));
}

async function loadStoredSecrets() {
  const assemblyAiKeyNode = document.getElementById("assemblyAiKey");
  const pyannotePythonPathNode = document.getElementById("pyannotePythonPath");
  const pyannoteHfTokenNode = document.getElementById("pyannoteHfToken");
  const pyannoteDeviceNode = document.getElementById("pyannoteDevice");
  try {
    const settings = await request("/api/settings");
    if (assemblyAiKeyNode) {
      assemblyAiKeyNode.value = settings.assemblyAiKey || "";
    }
    if (pyannotePythonPathNode) {
      pyannotePythonPathNode.value = settings.pyannotePythonPath || "";
    }
    if (pyannoteHfTokenNode) {
      pyannoteHfTokenNode.value = settings.pyannoteHfToken || "";
    }
    if (pyannoteDeviceNode && settings.pyannoteDevice) {
      pyannoteDeviceNode.value = settings.pyannoteDevice;
    }
  } catch (_) {
  }

  const persist = async () => {
    try {
      await request("/api/settings", {
        assemblyAiKey: assemblyAiKeyNode ? assemblyAiKeyNode.value : "",
        pyannotePythonPath: pyannotePythonPathNode ? pyannotePythonPathNode.value : "",
        pyannoteHfToken: pyannoteHfTokenNode ? pyannoteHfTokenNode.value : "",
        pyannoteDevice: pyannoteDeviceNode ? pyannoteDeviceNode.value : "auto",
      });
    } catch (_) {
    }
  };

  [assemblyAiKeyNode, pyannotePythonPathNode, pyannoteHfTokenNode, pyannoteDeviceNode].forEach((node) => {
    if (!node) {
      return;
    }
    node.addEventListener("change", persist);
    node.addEventListener("blur", persist);
  });
}

function setBackendStatusCard(id, text, tone = "") {
  const node = document.getElementById(id);
  if (!node) {
    return;
  }
  node.textContent = text;
  node.className = `backend-status-value${tone ? ` ${tone}` : ""}`;
}

function resetBackendStatusCards() {
  setBackendStatusCard("backendModeStatus", t("backend_status_not_checked"));
  setBackendStatusCard("backendClientStatus", t("backend_status_not_checked"));
  setBackendStatusCard("backendServerStatus", t("backend_status_not_checked"));
  const note = document.getElementById("backendStatusNote");
  if (note) {
    note.textContent = t("backend_status_idle");
  }
  lastBackendStatus = null;
}

function applyBackendStatus(status) {
  lastBackendStatus = status;
  const modeText =
    status.mode === "gpu"
      ? t("backend_status_mode_gpu")
      : status.mode === "remote"
        ? t("backend_status_mode_remote")
        : t("backend_status_mode_cpu");
  const overallTone = status.overallStatus === "ok" ? "ok" : status.overallStatus === "warn" ? "warn" : "error";

  setBackendStatusCard("backendModeStatus", modeText, overallTone);
  setBackendStatusCard("backendClientStatus", status.clientStatus || t("backend_status_not_checked"), status.clientFound ? "ok" : "error");
  setBackendStatusCard(
    "backendServerStatus",
    status.serverStatus || t("backend_status_not_checked"),
    status.serverReachable ? "ok" : status.mode === "remote" ? "warn" : "ok",
  );

  const note = document.getElementById("backendStatusNote");
  if (note) {
    note.textContent = status.message || t("backend_status_idle");
  }
}

function ensureRemoteToolsUI() {
  const clientPathGroup = document.getElementById("remoteClientPathGroup");
  if (clientPathGroup) {
    clientPathGroup.style.display = "none";
  }

  const actions = document.getElementById("backendConnectionActions");
  if (actions && !document.getElementById("updateRemoteToolsBtn")) {
    const button = document.createElement("button");
    button.id = "updateRemoteToolsBtn";
    button.type = "button";
    button.className = "run-btn secondary compact";
    button.dataset.i18n = "btn_update_remote_tools";
    button.textContent = t("btn_update_remote_tools");
    actions.appendChild(button);
  }

  if (actions && !document.getElementById("remoteToolsNote")) {
    const note = document.createElement("div");
    note.id = "remoteToolsNote";
    note.className = "mini-note";
    note.dataset.i18n = "remote_tools_idle";
    note.textContent = t("remote_tools_idle");
    actions.insertAdjacentElement("afterend", note);
  }
}

function describeRemoteToolsStatus(status) {
  if (!status) {
    return t("remote_tools_idle");
  }
  if (status.updateAvailable && status.availableVersion) {
    return t("remote_tools_update_available", {
      installed: status.installedVersion || "unknown",
      available: status.availableVersion,
    });
  }
  if (status.installedVersion) {
    return t("remote_tools_ready", { installed: status.installedVersion });
  }
  return t("remote_tools_idle");
}

function describeRemoteToolsSource(status) {
  if (!status?.source) {
    return "";
  }
  return status.source === "remote" ? "downloaded" : "bundled";
}

function applyRemoteToolsStatus(status, { showOutput = false, updated = false, isError = false } = {}) {
  lastRemoteToolsStatus = status || null;
  const note = document.getElementById("remoteToolsNote");
  const summary = isError
    ? (status?.lastError || t("remote_tools_error"))
    : (updated && status?.installedVersion
      ? t("remote_tools_updated", { installed: status.installedVersion })
      : describeRemoteToolsStatus(status));

  if (note) {
    const suffix = !isError && status?.lastError
      ? ` ${status.lastError}`
      : "";
    note.textContent = `${summary}${suffix}`.trim();
  }

  if (!showOutput) {
    return;
  }

  const lines = [summary];
  if (status?.source) {
    lines.push(`Source: ${describeRemoteToolsSource(status)}`);
  }
  if (status?.managedRoot) {
    lines.push(`Path: ${status.managedRoot}`);
  }
  if (status?.lastCheckedAt) {
    lines.push(`Checked: ${status.lastCheckedAt}`);
  }
  if (status?.lastError) {
    lines.push(`Note: ${status.lastError}`);
  }
  setOutput(backendOutput, lines.filter(Boolean).join("\n"), Boolean(isError));
}

async function maybeAutoUpdateRemoteTools(status, { showOutput = false } = {}) {
  if (!status?.updateAvailable || !status.availableVersion) {
    return;
  }
  if (remoteToolsAutoUpdateInFlight) {
    return;
  }
  if (remoteToolsAutoUpdateAttemptedVersion === status.availableVersion) {
    return;
  }

  remoteToolsAutoUpdateInFlight = true;
  remoteToolsAutoUpdateAttemptedVersion = status.availableVersion;
  const note = document.getElementById("remoteToolsNote");
  if (note) {
    note.textContent = t("remote_tools_updating");
  }

  try {
    const updated = await request("/api/update-ffmpeg-over-ip-tools", {});
    applyRemoteToolsStatus(updated, { showOutput, updated: true });
    await loadSystem(false);
  } catch (error) {
    applyRemoteToolsStatus(
      { ...status, lastError: error.message },
      { showOutput, isError: false },
    );
  } finally {
    remoteToolsAutoUpdateInFlight = false;
  }
}

async function loadRemoteToolsStatus(showOutput = false, autoManage = false) {
  ensureRemoteToolsUI();
  const note = document.getElementById("remoteToolsNote");
  if (note) {
    note.textContent = t("remote_tools_checking");
  }

  try {
    const status = await request("/api/ffmpeg-over-ip-tools");
    applyRemoteToolsStatus(status, { showOutput });
    if (autoManage) {
      await maybeAutoUpdateRemoteTools(status, { showOutput });
    }
  } catch (error) {
    applyRemoteToolsStatus({ lastError: error.message }, { showOutput, isError: false });
  }
}

async function updateRemoteTools(showOutput = true) {
  remoteToolsAutoUpdateAttemptedVersion = "";
  await loadRemoteToolsStatus(showOutput, true);
}

function currentBackendPayload() {
  return {
    executionMode: document.getElementById("executionMode")?.value || "cpu",
    remoteAddress: document.getElementById("remoteAddress")?.value.trim() || "",
    remoteSecret: document.getElementById("remoteSecret")?.value.trim() || "",
  };
}

async function checkBackendConnection(showOutput = true) {
  const note = document.getElementById("backendStatusNote");
  if (note) {
    note.textContent = t("backend_status_checking");
  }
  try {
    const status = await request("/api/backend-status", currentBackendPayload());
    applyBackendStatus(status);
    if (showOutput) {
      const lines = [
        status.message || "",
        `Mode: ${status.modeLabel || status.mode || "-"}`,
        `Client: ${status.clientStatus || "-"}`,
        `Server: ${status.serverStatus || "-"}`,
      ];
      if (status.resolvedAddress) {
        lines.push(`Address: ${status.resolvedAddress}`);
      }
      setOutput(backendOutput, lines.filter(Boolean).join("\n"), status.overallStatus === "error");
    }
  } catch (error) {
    resetBackendStatusCards();
    const noteNode = document.getElementById("backendStatusNote");
    if (noteNode) {
      noteNode.textContent = error.message;
    }
    if (showOutput) {
      setOutput(backendOutput, error.message, true);
    }
  }
}

function currentPyannotePayload() {
  const basePayload = currentMulticamPayload();
  return {
    masterAudioPath: basePayload.masterAudioPath,
    measuredCameras: reusableMulticamMeasuredCameras(basePayload),
    pythonPath: document.getElementById("pyannotePythonPath")?.value.trim() || "",
    hfToken: document.getElementById("pyannoteHfToken")?.value.trim() || "",
    device: document.getElementById("pyannoteDevice")?.value || "auto",
    windowMode: document.getElementById("pyannoteTestMode")?.value || "2m",
  };
}

function formatPyannoteCounts(counts) {
  return Object.entries(counts || {})
    .sort((a, b) => String(a[0]).localeCompare(String(b[0])))
    .map(([speaker, count]) => `${speaker}: ${count}`)
    .join(", ");
}

async function pickPyannotePythonPath() {
  const path = await pickFile("python");
  if (!path) {
    return;
  }
  const node = document.getElementById("pyannotePythonPath");
  if (node) {
    node.value = path;
    node.dispatchEvent(new Event("change", { bubbles: true }));
  }
}

async function testPyannote() {
  setOutput(backendOutput, "PyAnnote: preparing local diarization test...", false);
  try {
    const result = await request("/api/test-pyannote", currentPyannotePayload());
    const lines = [
      result.cacheUsed ? "PyAnnote: reused test cache" : "PyAnnote: local diarization test complete",
      `Model: ${result.model || "-"}`,
      `Device: ${result.device || "-"}`,
      `Window: ${fmtSeconds(result.windowStart)} -> ${fmtSeconds(result.windowEnd)}`,
      result.boundary ? `Boundary: ${fmtSeconds(result.boundary)}` : "",
      `Audio duration: ${fmtSeconds(result.audioDuration)}`,
      `Elapsed: ${fmtSeconds(result.elapsedSeconds)}`,
      `Realtime factor: ${Number(result.realtimeFactor || 0).toFixed(3)}x`,
      `Segments: ${(result.utterances || []).length}`,
      `Speakers: ${formatPyannoteCounts(result.counts) || "-"}`,
      `Cache: ${result.cachePath || "-"}`,
    ].filter(Boolean);
    setOutput(backendOutput, lines.join("\n"), false);
  } catch (error) {
    setOutput(backendOutput, error.message, true);
  }
}
