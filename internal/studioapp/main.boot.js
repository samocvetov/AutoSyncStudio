document.getElementById("pickMulticamOutputDirBtn")?.addEventListener("click", async () => {
  try {
    const path = await pickSavePath("multicam-output", await resolveMulticamRenderOutputPath());
    if (path) {
      document.getElementById("multicamRenderOutput").value = path;
    }
  } catch (error) {
    setOutput(multicamOutput, error.message, true);
  }
});

document.getElementById("checkBackendBtn")?.addEventListener("click", async () => {
  await checkBackendConnection(true);
});

document.getElementById("pickPyannotePythonBtn")?.addEventListener("click", async () => {
  await pickPyannotePythonPath();
});

document.getElementById("testPyannoteBtn")?.addEventListener("click", async () => {
  await testPyannote();
});

["executionMode", "remoteAddress", "remoteSecret", "pyannoteDevice", "pyannoteTestMode"].forEach((id) => {
  const node = document.getElementById(id);
  if (!node) {
    return;
  }

  const handleBackendInput = () => {
    resetBackendStatusCards();
    if (id !== "remoteSecret") {
      saveBackendPrefs();
    }
    if (id === "executionMode" && node.value === "remote") {
      loadRemoteToolsStatus(false, true);
    }
  };

  node.addEventListener("input", handleBackendInput);
  node.addEventListener("change", handleBackendInput);
});

langRuBtn.addEventListener("click", () => setLanguage("ru"));
langEnBtn.addEventListener("click", () => setLanguage("en"));
tabs.forEach((tab) => {
  document.getElementById(`tab${tab}Btn`)?.addEventListener("click", () => switchTab(tab));
});

wireDropTarget(document.getElementById("masterAudioPathGroup"));
wireDropTarget(document.getElementById("micAudioPathsGroup"), { multiple: true });
wireDropTarget(document.getElementById("multicamRenderOutputGroup"));

ensureRemoteToolsUI();
applyBackendPrefs();
resetBackendStatusCards();
setLanguage(currentLanguage);
updateMasterAudioModeUI();
renderMulticamTrackCards();
switchTab(currentTab);
loadStoredSecrets();
loadSystem();
loadRemoteToolsStatus(false, currentBackendPayload().executionMode === "remote");

document.getElementById("updateRemoteToolsBtn")?.addEventListener("click", async () => {
  await updateRemoteTools(true);
});
