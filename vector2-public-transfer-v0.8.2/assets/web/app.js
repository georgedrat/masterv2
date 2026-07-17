(function () {
  "use strict";

  var workspace = null;
  var selectedCardId = "card-open-status";
  var selectedDisplayId = "display.alpha";
  var displayPhase = "after";
  var inspectorTab = "raw";
  var translationLens = "local";
  var selectedTranslationOperationId = "";
  var selectedGeneratedId = "";
  var selectedTargetField = "";
  var toastTimer = null;
  var pendingPatchPreview = null;
  var pendingPatchSet = null;
  var selectedPackageId = "demojet";
  var packageSource = null;
  var configCandidate = null;
  var configCandidateText = null;
  var configDraftText = null;
  var selectedRunProfileId = "";
  var selectedDiscoveryProfileId = "";
  var selectedExtractionCards = {};
  var migrationCandidateDraft = null;

  document.getElementById("runButton").addEventListener("click", function () {
    postJSON("/api/run", {profile_id: selectedRunProfileId}).then(function(next){ useWorkspace(next); inspectorTab="results"; renderInspectorTabs(); renderInspector(); showToast("Run profile completed and immutable result evidence was stored."); }).catch(handleError);
  });
  document.getElementById("scanResultsButton").addEventListener("click", function () {
    postJSON("/api/results/scan", {profile_id: selectedDiscoveryProfileId}).then(function(next){ useWorkspace(next); showToast("TRF discovery scan completed. Reports remain physical-only unless a trustworthy trace exists."); }).catch(handleError);
  });
  document.getElementById("runProfileSelect").addEventListener("change", function(){ selectedRunProfileId=this.value; renderRunCenter(); });
  document.getElementById("discoveryProfileSelect").addEventListener("change", function(){ selectedDiscoveryProfileId=this.value; renderRunCenter(); });
  document.getElementById("cancelPatch").addEventListener("click", closePatchPreview);
  document.getElementById("applyPatchPreview").addEventListener("click", applyPendingPatchPreview);
  document.getElementById("configButton").addEventListener("click", function () {
    document.getElementById("configurationRegistry").hidden = false;
    renderConfigurationRegistry();
    if (!packageSource) loadPackageSource(selectedPackageId);
  });
  document.getElementById("migrationButton").addEventListener("click", function () {
    selectedExtractionCards = {};
    document.getElementById("migrationWorkspace").hidden = false;
    renderTimeline();
    renderMigrationWorkspace();
    renderMigrationTaskBar();
    scrollToElement("migrationWorkspace");
  });
  document.getElementById("closeMigration").addEventListener("click", function () {
    selectedExtractionCards = {};
    document.getElementById("migrationWorkspace").hidden = true;
    renderTimeline();
    renderMigrationTaskBar();
  });
  document.getElementById("importLegacyButton").addEventListener("click", function () {
    postJSON("/api/migration/import", {adapter_id:document.getElementById("legacyAdapter").value, filename:document.getElementById("legacyFilename").value}).then(function(next){
      selectedExtractionCards={}; migrationCandidateDraft=null; useWorkspace(next);
      var imported=(workspace.test.cards||[]).filter(function(card){return card.type==="imported_atomic"||card.type==="imported_composite";})[0];
      if(imported){selectedCardId=imported.id;}
      selectedRunProfileId="mock-legacy-all-pass"; document.getElementById("migrationWorkspace").hidden=false; render();
      renderMigrationTaskBar();
      scrollToElement("timeline");
      showToast("Legacy source imported. Select contiguous imported cards in the timeline; the migration task bar will guide the next action.");
    }).catch(handleError);
  });
  document.getElementById("buildCandidateButton").addEventListener("click", function () {
    var ids=selectedMigrationCardIds();
    var readiness=migrationSelectionReadiness(ids);
    if(!readiness.ready){showToast(readiness.message);return;}
    postJSON("/api/migration/candidate", {card_ids:ids,name:""}).then(function(payload){
      useWorkspace(payload.workspace); migrationCandidateDraft=payload.candidate; openCandidateModal(payload.candidate);
    }).catch(handleError);
  });
  document.getElementById("cancelCandidate").addEventListener("click", function(){document.getElementById("candidateModal").hidden=true;migrationCandidateDraft=null;});
  document.getElementById("confirmPromotion").addEventListener("click", function(){
    if(!migrationCandidateDraft)return;
    var operations=collectCandidateOperations(migrationCandidateDraft);
    postJSON("/api/migration/promote", {candidate_id:migrationCandidateDraft.id,name:document.getElementById("candidateName").value,operations:operations}).then(function(next){
      document.getElementById("candidateModal").hidden=true; migrationCandidateDraft=null; selectedExtractionCards={}; useWorkspace(next);
      var promoted=(workspace.test.cards||[]).filter(function(card){return card.fields&&card.fields["migration.status"]==="promoted_semantic";})[0]; if(promoted)selectedCardId=promoted.id;
      render(); showToast("Human-confirmed candidate promoted to native Vector intent with source provenance preserved.");
    }).catch(handleError);
  });
  document.getElementById("undoPromotionButton").addEventListener("click", function(){
    postJSON("/api/migration/undo",{}).then(function(next){selectedExtractionCards={};useWorkspace(next);var imported=(workspace.test.cards||[]).filter(function(card){return card.type==="imported_atomic";})[0];if(imported)selectedCardId=imported.id;render();showToast("Promotion undone; imported atomic cards restored with provenance intact.");}).catch(handleError);
  });
  document.getElementById("closeConfiguration").addEventListener("click", function () { document.getElementById("configurationRegistry").hidden = true; });
  document.getElementById("reloadConfiguration").addEventListener("click", function () {
    postJSON("/api/configuration/reload", {}).then(function (next) { packageSource = null; configCandidate = null; configDraftText = null; useWorkspace(next); loadPackageSource(selectedPackageId); showToast(next.configuration.status === "active" ? "Configuration reloaded and activated." : "Candidate configuration rejected. Last active packages remain in use."); }).catch(handleError);
  });
  document.getElementById("resetConfiguration").addEventListener("click", function () {
    postJSON("/api/configuration/reset", {}).then(function (next) { packageSource = null; configCandidate = null; configDraftText = null; useWorkspace(next); loadPackageSource(selectedPackageId); showToast("Configuration packages restored to the Slice 008 baseline."); }).catch(handleError);
  });

  document.getElementById("resetButton").addEventListener("click", function () {
    postJSON("/api/reset", {}).then(function (next) {
      selectedCardId = "card-open-status";
      selectedDisplayId = "display.alpha";
      displayPhase = "after";
      inspectorTab = "raw";
      useWorkspace(next);
      showToast("Slice 008 workspace reset to its original content.");
    }).catch(handleError);
  });

  document.getElementById("extractProcedureButton").addEventListener("click", function(){
    var ids=Object.keys(selectedExtractionCards).filter(function(id){return selectedExtractionCards[id];});
    if(!ids.length){showToast("Select one or more contiguous interaction cards first.");return;}
    document.getElementById("extractModal").hidden=false;
  });
  document.getElementById("cancelExtract").addEventListener("click",function(){document.getElementById("extractModal").hidden=true;});
  document.getElementById("confirmExtract").addEventListener("click",function(){
    var ids=Object.keys(selectedExtractionCards).filter(function(id){return selectedExtractionCards[id];});
    postJSON("/api/procedures/extract",{card_ids:ids,procedure_id:document.getElementById("procedureId").value,name:document.getElementById("procedureName").value,revision:document.getElementById("procedureRevision").value,mode:document.getElementById("procedureMode").value}).then(function(payload){document.getElementById("extractModal").hidden=true;selectedExtractionCards={};useWorkspace(payload.workspace);var call=(workspace.test.cards||[]).filter(function(c){return c.type==="call";})[0];if(call){selectedCardId=call.id;render();}showToast("Reusable procedure extracted with a pinned Call Card.");}).catch(handleError);
  });
  document.getElementById("undoProcedureButton").addEventListener("click",function(){postJSON("/api/procedures/undo",{}).then(function(next){selectedExtractionCards={};selectedCardId="card-open-status";useWorkspace(next);showToast("Extraction refactor undone and original cards restored.");}).catch(handleError);});

  loadWorkspace();

  function loadWorkspace() {
    fetch("/api/workspace").then(checkResponse).then(function (response) {
      return response.json();
    }).then(useWorkspace).catch(handleError);
  }

  function useWorkspace(next) {
    workspace = next;
    if (!selectedRunProfileId || !(workspace.run_profiles||[]).some(function(profile){return profile.id===selectedRunProfileId;})) selectedRunProfileId = workspace.default_run_profile || ((workspace.run_profiles||[])[0]||{}).id || "";
    if (!selectedDiscoveryProfileId || !(workspace.discovery_profiles||[]).some(function(profile){return profile.id===selectedDiscoveryProfileId;})) selectedDiscoveryProfileId = workspace.default_discovery_profile || ((workspace.discovery_profiles||[])[0]||{}).id || "";
    if (!findCard(selectedCardId) && workspace.test && workspace.test.cards.length) {
      selectedCardId = workspace.test.cards[0].id;
    }
    render();
    return next;
  }

  function render() {
    renderStatus();
    renderSyncBanner();
    renderTimeline();
    renderProcedureLibrary();
    renderPackages();
    renderDisplay();
    renderCardEditor();
    renderDiagnostics();
    renderInspectorTabs();
    renderInspector();
    renderRunControls();
    renderRunCenter();
    renderMigrationWorkspace();
    renderMigrationTaskBar();
    renderConfigurationRegistry();
  }

  function renderRunControls() {
    var runSelect=document.getElementById("runProfileSelect");
    var discoverySelect=document.getElementById("discoveryProfileSelect");
    runSelect.innerHTML=(workspace.run_profiles||[]).map(function(profile){return '<option value="'+escapeAttribute(profile.id)+'"'+(profile.id===selectedRunProfileId?' selected':'')+'>'+escapeHTML(profile.name)+'</option>';}).join('');
    discoverySelect.innerHTML=(workspace.discovery_profiles||[]).map(function(profile){return '<option value="'+escapeAttribute(profile.id)+'"'+(profile.id===selectedDiscoveryProfileId?' selected':'')+'>'+escapeHTML(profile.name)+'</option>';}).join('');
  }

  function renderRunCenter() {
    var target=document.getElementById("runCenter"); if(!target||!workspace)return;
    var profile=findRunProfile(selectedRunProfileId);
    var discovery=findDiscoveryProfile(selectedDiscoveryProfileId);
    var runHTML='<div class="run-center-column"><span class="section-label">VECTOR-OWNED EXECUTION</span>' +
      (profile?'<div class="run-profile-card"><strong>'+escapeHTML(profile.name)+'</strong><small>'+escapeHTML(profile.id)+' · '+escapeHTML(profile.executor)+' · '+escapeHTML(profile.adapter_id)+'</small><p>'+escapeHTML(profile.description||'')+'</p><div class="profile-facts"><span>fixture <b>'+escapeHTML(profile.fixture||'—')+'</b></span><span>timeout <b>'+profile.timeout_ms+' ms</b></span><span>artifact <b>'+escapeHTML(profile.artifact_filename||'generated artifact')+'</b></span></div></div>':'<div class="empty-state">No run profile selected.</div>');
    if(workspace.result){var run=workspace.result.run||{};runHTML+='<div class="run-record-card"><div class="result-card-header"><strong>Full Vector Result</strong><span class="badge '+escapeAttribute(workspace.result.overall_status)+'">'+escapeHTML(workspace.result.overall_status)+'</span></div><small>'+escapeHTML(run.run_id||workspace.result.run_id)+' · '+escapeHTML((run.profile||{}).name||'profile')+'</small><div class="profile-facts"><span>source <b>'+escapeHTML(run.source_type||'vector_run')+'</b></span><span>artifact <b>'+escapeHTML((run.artifact_hash||'').slice(0,12))+'</b></span><span>raw evidence <b>'+escapeHTML((workspace.result.raw_evidence_hash||'').slice(0,12))+'</b></span><span>normalizer <b>'+escapeHTML(run.normalization_id||'—')+'</b></span></div><p class="hint">This result has compile, trace, operation, card, timing, replay, and raw-evidence linkage.</p></div>';} else {runHTML+='<div class="empty-state">No Vector-owned run yet.</div>';}
    runHTML+='</div>';
    var reports=workspace.external_reports||[];
    var reportHTML='<div class="run-center-column"><span class="section-label">STANDALONE TRF DISCOVERY</span>'+(discovery?'<div class="run-profile-card"><strong>'+escapeHTML(discovery.name)+'</strong><small>'+escapeHTML(discovery.id)+' · '+escapeHTML(discovery.adapter_id)+' · '+escapeHTML(discovery.result_format)+'</small><p>'+escapeHTML(discovery.description||'')+'</p><div class="profile-facts"><span>roots <b>'+escapeHTML((discovery.roots||[]).join(', '))+'</b></span><span>patterns <b>'+escapeHTML((discovery.patterns||[]).join(', '))+'</b></span></div></div>':'');
    if(!reports.length){reportHTML+='<div class="empty-state">No TRF scan has been run. The packaged workspace seeds two sample .trf files.</div>';} else {reportHTML+=reports.map(function(report){return '<details class="external-report-card"><summary><span><strong>'+escapeHTML(report.test_name||report.filename)+'</strong><small>'+escapeHTML(report.filename)+' · '+escapeHTML(report.external_run_id||'no run id')+'</small></span><span class="badge '+escapeAttribute(report.status)+'">'+escapeHTML(report.status)+'</span></summary><div class="physical-only-note"><strong>Physical-only report.</strong> Vector found and normalized this TRF, but no compilation trace proves which semantic cards produced it.</div><div class="profile-facts"><span>hash <b>'+escapeHTML((report.hash||'').slice(0,12))+'</b></span><span>duration <b>'+report.duration_ms+' ms</b></span><span>trace <b>unavailable</b></span></div>'+(report.physical||[]).map(function(step){return '<div class="result-operation"><span class="badge '+escapeAttribute(step.status)+'">'+escapeHTML(step.status)+'</span> <strong>'+escapeHTML(step.generated_id||'physical step')+'</strong><small>'+escapeHTML(step.message||'')+'</small></div>';}).join('')+'<pre>'+escapeHTML(report.raw_evidence||'')+'</pre></details>';}).join('');}
    reportHTML+='</div>'; target.innerHTML=runHTML+reportHTML;
  }

  function renderStatus() {
    var bar = document.getElementById("statusBar");
    var parseClass = workspace.document.parse_status === "valid" ? "valid" : "invalid";
    var modelClass = workspace.model_status === "valid" ? "valid" : "invalid";
    var runText = workspace.can_run ? "Runnable" : "Blocked";
    var hash = workspace.compilation && workspace.compilation.artifact_hash ? workspace.compilation.artifact_hash.slice(0, 12) : "not compiled";
    bar.innerHTML =
      '<span class="status-chip ' + parseClass + '">Syntax ' + escapeHTML(workspace.document.parse_status.toUpperCase()) + '</span>' +
      '<span class="status-chip ' + modelClass + '">Model ' + escapeHTML(workspace.model_status.toUpperCase()) + '</span>' +
      '<span class="status-chip ' + (workspace.can_run ? "valid" : "invalid") + '">' + runText + '</span>' +
      '<span class="status-chip ' + (workspace.configuration.status === "active" ? "valid" : "invalid") + '">Config ' + escapeHTML(workspace.configuration.status.toUpperCase().replace(/_/g, " ")) + '</span>' +
      '<span>Adapter: <strong>' + escapeHTML(workspace.compilation.adapter_id || "—") + "@" + escapeHTML(workspace.compilation.adapter_version || "—") + '</strong></span>' +
      '<span>Artifact: <strong>' + escapeHTML(hash) + '</strong></span>';
    document.getElementById("runButton").disabled = !workspace.can_run || !selectedRunProfileId;
    document.getElementById("scanResultsButton").disabled = !selectedDiscoveryProfileId;
  }

  function renderSyncBanner() {
    var target = document.getElementById("syncBanner");
    var currentHash = (workspace.document.current_hash || "").slice(0, 12);
    var validHash = (workspace.document.last_valid_hash || "").slice(0, 12);
    if (workspace.document.visual_stale) {
      target.className = "sync-banner error";
      target.innerHTML = '<div><strong>RAW TEXT PRESERVED · VISUAL MODEL STALE</strong><small>The canonical file is unparseable. Timeline, display, semantic expansion, target output, and results remain on the persisted last-valid snapshot. Structured edits are disabled until the raw text parses again.</small></div>' +
        '<div class="sync-metadata">current ' + escapeHTML(currentHash) + '<br>last valid ' + escapeHTML(validHash) + '</div>';
      return;
    }
    if (workspace.model_status === "invalid") {
      target.className = "sync-banner warning";
      target.innerHTML = '<div><strong>SYNCHRONIZED WITH SEMANTIC FINDINGS</strong><small>The current cards reflect the current raw intent. The document parses, so visual edits may be used to repair platform or adapter findings, but compile/run remains blocked.</small></div>' +
        '<div class="sync-metadata">source ' + escapeHTML(currentHash) + '<br>model current</div>';
      return;
    }
    target.className = "sync-banner valid";
    target.innerHTML = '<div><strong>FULLY SYNCHRONIZED</strong><small>Raw intent, semantic cards, synthetic display state, target compilation, and focused editing all refer to the same current document.</small></div>' +
      '<div class="sync-metadata">source ' + escapeHTML(currentHash) + '<br>snapshot ' + escapeHTML(validHash) + '</div>';
  }

  function renderTimeline() {
    var target = document.getElementById("timeline");
    if (!workspace.test) {
      target.innerHTML = '<div class="empty-state">No valid semantic model is available.</div>';
      return;
    }
    target.innerHTML = "";
    var migrationMode = isMigrationSelectionMode();
    if (migrationMode) {
      var selection = selectedMigrationCardIds();
      var readiness = migrationSelectionReadiness(selection);
      var guide = document.createElement("div");
      guide.className = "timeline-selection-guide" + (readiness.ready ? " ready" : "");
      guide.innerHTML = '<strong>MIGRATION SELECTION</strong><span>Use the labeled control on each imported card. Choose a contiguous range, such as the first four cards.</span><small>' + escapeHTML(readiness.message) + '</small>';
      target.appendChild(guide);
    }
    workspace.test.cards.forEach(function (card) {
      var wrapper = document.createElement("div");
      wrapper.className = "timeline-card-wrapper" + (selectedExtractionCards[card.id] ? " range-selected" : "");
      var button = document.createElement("button");
      button.type = "button";
      button.className = "timeline-card" + (card.id === selectedCardId ? " selected" : "");
      var state = findCardState(card.id);
      var result = findCardResult(card.id);
      var summary = card.type === "test_definition" ? testDefinitionSummary(card) : (card.type === "call" ? (card.fields.procedure+"@"+card.fields.revision+" · "+card.fields.invocation) : ((card.type === "imported_atomic" || card.type === "imported_composite") ? importedCardSummary(card) : interactionSummary(card, state)));
      var meta = [];
      if (result) meta.push('<span class="badge ' + result.status + '">' + result.status + '</span>');
      if (card.operations && card.operations.length) meta.push('<span class="badge">' + card.operations.length + ' ops</span>');
      if (card.annotations && card.annotations.length) meta.push('<span class="badge">' + card.annotations.length + ' note</span>');
      if (card.type === "imported_atomic" || card.type === "imported_composite") meta.push('<span class="badge warning">' + escapeHTML(card.fields.maturity || card.type) + '</span>');
      if (card.fields && card.fields["migration.status"] === "promoted_semantic") meta.push('<span class="badge valid">PROMOTED</span>');
      button.innerHTML = '<div class="card-type">' + escapeHTML(card.type.replace(/_/g, " ")) + '</div>' +
        '<h3>' + escapeHTML(card.name || card.id) + '</h3>' +
        '<p>' + escapeHTML(summary) + '</p>' +
        '<div class="timeline-meta">' + meta.join("") + '</div>';
      button.addEventListener("click", function () {
        selectedCardId = card.id;
        selectedTranslationOperationId = ""; selectedGeneratedId = ""; selectedTargetField = "";
        var selectedAction = findOperation(card, "display_control");
        if (selectedAction && selectedAction.fields.display) selectedDisplayId = selectedAction.fields.display;
        render();
      });
      wrapper.appendChild(button);

      var selectableForMigration = migrationMode && (card.type === "imported_atomic" || card.type === "imported_composite");
      var selectableForProcedure = !migrationMode && card.type !== "test_definition" && card.type !== "call";
      if (selectableForMigration || selectableForProcedure) {
        var selectButton = document.createElement("button");
        selectButton.type = "button";
        selectButton.className = "card-select-toggle" + (selectedExtractionCards[card.id] ? " selected" : "");
        selectButton.setAttribute("aria-pressed", selectedExtractionCards[card.id] ? "true" : "false");
        selectButton.textContent = selectedExtractionCards[card.id] ? (selectableForMigration ? "✓ Selected for migration" : "✓ Selected") : (selectableForMigration ? "Select for migration" : "Select for procedure");
        selectButton.addEventListener("click", function () {
          selectedExtractionCards[card.id] = !selectedExtractionCards[card.id];
          renderTimeline();
          renderMigrationWorkspace();
          renderMigrationTaskBar();
        });
        wrapper.appendChild(selectButton);
      }
      target.appendChild(wrapper);
    });
  }

  function renderProcedureLibrary() {
    var target=document.getElementById("procedureLibrary"); if(!target)return;
    var procedures=workspace.procedures||[]; if(!procedures.length){target.innerHTML='<div class="empty-state">No reusable procedures extracted yet.</div>';return;}
    target.innerHTML=procedures.map(function(proc){var c=proc.contract||{};return '<div class="procedure-item"><strong>'+escapeHTML(proc.name)+'</strong><small>'+escapeHTML(proc.id)+'@'+escapeHTML(proc.revision)+' · '+escapeHTML((proc.hash||'').slice(0,10))+'</small><div class="contract-mini">requires '+escapeHTML(stateMapText(c.requires))+'<br>ensures '+escapeHTML(stateMapText(c.ensures))+'<br>preserves '+escapeHTML((c.preserves||[]).join(', ')||'none')+'</div></div>';}).join('');
    document.getElementById("undoProcedureButton").disabled=!workspace.can_undo_refactor;
  }
  function stateMapText(values){values=values||{};var keys=Object.keys(values).sort();return keys.length?keys.map(function(k){return k+'='+values[k].value;}).join(', '):'none';}

  function renderPackages() {
    var target = document.getElementById("packageList");
    target.innerHTML = (workspace.packages || []).map(function (pkg) {
      return '<button class="package-item package-button" data-package="' + escapeAttribute(pkg.id) + '"><span>' + escapeHTML(pkg.id) + '</span><span>#' + pkg.resolved_order + ' · ' + escapeHTML(pkg.type) + ' · ' + escapeHTML(pkg.version) + '<br>' + escapeHTML(pkg.status) + ' · ' + escapeHTML(pkg.hash.slice(0, 10)) + '</span></button>';
    }).join("");
    Array.prototype.forEach.call(target.querySelectorAll("[data-package]"), function (button) {
      button.addEventListener("click", function () {
        selectedPackageId = button.getAttribute("data-package"); packageSource = null; configCandidate = null; configDraftText = null;
        document.getElementById("configurationRegistry").hidden = false; renderConfigurationRegistry(); loadPackageSource(selectedPackageId);
      });
    });
  }

  function renderDisplay() {
    var target = document.getElementById("syntheticDisplay");
    var heading = document.getElementById("displayHeading");
    var summary = document.getElementById("stateSummary");
    var tabs = document.getElementById("displayTabs");
    var phaseControls = document.getElementById("displayPhaseControls");
    var stateGrid = document.getElementById("platformStateGrid");
    var card = findCard(selectedCardId);
    var cardState = card ? findCardState(card.id) : null;
    if (!card || !cardState || !workspace.platform || !workspace.platform.displays) {
      heading.textContent = "Platform Context";
      summary.innerHTML = ""; tabs.innerHTML = ""; phaseControls.innerHTML = ""; stateGrid.innerHTML = "";
      target.innerHTML = '<div class="empty-state">Select a card to inspect its platform state.</div>';
      return;
    }
    if (!findDisplay(selectedDisplayId)) selectedDisplayId = workspace.platform.displays.length ? workspace.platform.displays[0].id : "";
    var action = findOperation(card, "display_control");
    var beforeMap = cardState.before && cardState.before.displays ? cardState.before.displays : {};
    var afterMap = cardState.after && cardState.after.displays ? cardState.after.displays : {};
    tabs.innerHTML = (workspace.platform.displays || []).map(function (display) {
      var before = beforeMap[display.id] || {value:"unknown", knowledge:"unknown"};
      var after = afterMap[display.id] || {value:"unknown", knowledge:"unknown"};
      var visible = displayPhase === "before" ? before : after;
      var classes = 'display-tab' + (display.id === selectedDisplayId ? ' selected' : '') + (visible.value === 'unknown' ? ' unknown' : '');
      return '<button class="' + classes + '" data-display="' + escapeAttribute(display.id) + '"><strong>' + escapeHTML(display.name) + '</strong><small>' + escapeHTML(before.value) + ' → ' + escapeHTML(after.value) + '</small></button>';
    }).join("");
    Array.prototype.forEach.call(tabs.querySelectorAll("[data-display]"), function (button) {
      button.addEventListener("click", function () { selectedDisplayId = button.getAttribute("data-display"); renderDisplay(); });
    });
    phaseControls.innerHTML = '<button class="phase-button' + (displayPhase === 'before' ? ' selected' : '') + '" data-phase="before">Before selected card</button><button class="phase-button' + (displayPhase === 'after' ? ' selected' : '') + '" data-phase="after">After selected card</button>';
    Array.prototype.forEach.call(phaseControls.querySelectorAll("[data-phase]"), function (button) {
      button.addEventListener("click", function () { displayPhase = button.getAttribute("data-phase"); renderDisplay(); });
    });
    stateGrid.innerHTML = (workspace.platform.displays || []).map(function (display) {
      var value = (displayPhase === "before" ? beforeMap[display.id] : afterMap[display.id]) || {value:"unknown",knowledge:"unknown",source:""};
      return '<button class="state-tile" data-state-display="' + escapeAttribute(display.id) + '"><strong>' + escapeHTML(display.name) + '</strong><span>' + escapeHTML(value.value) + '</span><small>source: ' + escapeHTML(value.source || 'none') + '</small><span class="knowledge ' + escapeAttribute(value.knowledge || 'unknown') + '">' + escapeHTML(value.knowledge || 'unknown') + '</span></button>';
    }).join("");
    Array.prototype.forEach.call(stateGrid.querySelectorAll("[data-state-display]"), function (button) {
      button.addEventListener("click", function () { selectedDisplayId = button.getAttribute("data-state-display"); renderDisplay(); });
    });
    var display = findDisplay(selectedDisplayId);
    if (!display) { target.innerHTML = '<div class="empty-state">The selected display is not configured.</div>'; return; }
    var stateValue = (displayPhase === "before" ? beforeMap[display.id] : afterMap[display.id]) || {value:"unknown",knowledge:"unknown",source:""};
    heading.textContent = display.name + " · " + (displayPhase === "before" ? "Before" : "After") + " " + (card.name || card.id);
    summary.innerHTML = 'State: <strong>' + escapeHTML(stateValue.value) + '</strong><br>Knowledge: <strong>' + escapeHTML(stateValue.knowledge) + '</strong><br>Source: <strong>' + escapeHTML(stateValue.source || 'none') + '</strong>';
    if (stateValue.value === "unknown" || stateValue.value === "") {
      target.innerHTML = '<div class="unknown-display"><strong>UNKNOWN</strong><span>Vector has no supported screen value for ' + escapeHTML(display.name) + ' at this point in the timeline.</span><span class="maturity-badge ' + escapeAttribute(normalizedMaturity(display.maturity)) + '">' + escapeHTML(normalizedMaturity(display.maturity)) + ' display model</span></div>';
      if (workspace.document.visual_stale) addStaleDisplayNotice(target);
      return;
    }
    var screen = findScreen(display, stateValue.value);
    if (!screen) { target.innerHTML = '<div class="unknown-display"><strong>UNMODELED</strong><span>State ' + escapeHTML(stateValue.value) + ' is not present in the active platform package.</span></div>'; return; }
    var layout = workspace.platform.layouts[display.layout];
    if (!layout) { target.innerHTML = '<div class="empty-state">Layout ' + escapeHTML(display.layout) + ' is unresolved.</div>'; return; }
    var controlsByEdge = {top:[],bottom:[],left:[],right:[]};
    (layout.controls || []).forEach(function (control) { if (controlsByEdge[control.edge]) controlsByEdge[control.edge].push(control); });
    Object.keys(controlsByEdge).forEach(function (edge) { controlsByEdge[edge].sort(function (a,b) { return a.order-b.order; }); });
    var authorable = !!(action && action.fields.display === display.id && displayPhase === "before" && action.fields.screen === screen.id && workspace.document.structured_edits_enabled);
    var context = '<div class="screen-context"><span class="maturity-badge ' + escapeAttribute(normalizedMaturity(display.maturity)) + '">display ' + escapeHTML(normalizedMaturity(display.maturity)) + '</span><span class="maturity-badge ' + escapeAttribute(normalizedMaturity(screen.maturity)) + '">screen ' + escapeHTML(normalizedMaturity(screen.maturity)) + '</span><span class="knowledge ' + escapeAttribute(stateValue.knowledge) + '">' + escapeHTML(stateValue.knowledge) + '</span></div>';
    var effectNote = "";
    if (action && action.fields.display === display.id && displayPhase === "after") {
      var bound = findBoundOperation(card.id, "display_control");
      if (bound && bound.binding && bound.binding.semantic_action) effectNote = '<div class="cross-effect-note"><strong>' + escapeHTML(bound.binding.semantic_action) + '</strong> produced the displayed state through platform configuration. Compare the other display tabs to inspect configured cross-display consequences.</div>';
      effectNote += '<div class="stale-notice"><strong>After state is read-only.</strong> The authored control <strong>' + escapeHTML(action.fields.control || 'unresolved') + '</strong> remains highlighted for context. Switch to <strong>Before selected card</strong> to change the action.</div>';
    } else if (action && action.fields.display === display.id && displayPhase === "before" && action.fields.screen !== screen.id) {
      effectNote = '<div class="stale-notice"><strong>Input-state mismatch.</strong> This card is authored for <strong>' + escapeHTML(action.fields.screen || 'unknown') + '</strong>, but the timeline currently provides <strong>' + escapeHTML(screen.id) + '</strong>. Repair the earlier card or edit the source-screen intent before selecting a control here.</div>';
    }
    var bezel = document.createElement("div");
    bezel.className = "synthetic-bezel" + ((layout.controls || []).length === 0 ? " passive-bezel" : "");
    ["top","bottom","left","right"].forEach(function (edge) {
      if (!controlsByEdge[edge].length) return;
      var edgeEl = document.createElement("div"); edgeEl.className = "bezel-edge " + edge;
      controlsByEdge[edge].forEach(function (layoutControl) {
        var binding = findControl(screen, layoutControl.id);
        var button = document.createElement("button");
        button.className = "bezel-button" + (action && action.fields.control === layoutControl.id ? " selected" : "");
        button.disabled = !binding || !authorable;
        var maturity = binding ? normalizedMaturity(binding.maturity) : "unconfigured";
        button.innerHTML = '<strong>' + escapeHTML(layoutControl.id) + '</strong>' + escapeHTML(binding ? binding.label : "—") + (binding ? '<small>' + escapeHTML(maturity) + '</small>' : '');
        button.title = binding ? binding.semantic_action + " → " + (binding.transition || "unknown") + " · " + maturity : "Unconfigured control";
        if (binding && authorable) button.addEventListener("click", function () { var patches=[{entity_id:action.id,field:"control",value:layoutControl.id,multiline:false}]; previewPatches(patches).then(function(payload){openPatchPreview(payload.preview,patches);}).catch(handleError); });
        edgeEl.appendChild(button);
      });
      bezel.appendChild(edgeEl);
    });
    var screenEl = document.createElement("div"); screenEl.className = "display-screen";
    screenEl.innerHTML = '<div class="display-title">' + escapeHTML(screen.title || screen.name) + '</div><div class="display-elements">' + (screen.elements || []).map(function (element) { return '<div class="display-element"><strong>' + escapeHTML(element.name) + '</strong><br>' + escapeHTML(element.value) + '<br><span class="maturity-badge ' + escapeAttribute(normalizedMaturity(element.maturity)) + '">' + escapeHTML(normalizedMaturity(element.maturity)) + '</span></div>'; }).join("") + '</div>';
    bezel.appendChild(screenEl);
    target.innerHTML = context + effectNote; target.appendChild(bezel);
    if (workspace.document.visual_stale) addStaleDisplayNotice(target);
  }

  function addStaleDisplayNotice(target) {
    var notice = document.createElement("div"); notice.className = "stale-notice"; notice.innerHTML = '<strong>Read-only stale visualization.</strong> Repair the raw syntax to re-enable synthetic control selection.'; target.insertBefore(notice, target.firstChild);
  }

  function renderCardEditor() {
    var target = document.getElementById("cardEditor");
    var heading = document.getElementById("cardEditorHeading");
    var card = findCard(selectedCardId);
    if (!card) {
      target.innerHTML = '<div class="empty-state">No card selected.</div>';
      return;
    }
    heading.textContent = card.name || card.id;
    if (card.type === "test_definition") {
      target.innerHTML = '<div class="operation-list">' +
        '<div class="operation-row"><div><strong>Platform</strong><small>' + escapeHTML(card.fields.platform || "—") + '</small></div></div>' +
        card.initial_states.map(function (state) {
          return '<div class="operation-row"><div><strong>' + escapeHTML(state.display_id) + '</strong><small>' + escapeHTML(state.screen) + ' · ' + escapeHTML(state.knowledge) + '</small></div></div>';
        }).join("") +
        '<div class="operation-row"><div><strong>Purpose</strong><small>' + escapeHTML(card.fields.purpose || "") + '</small></div></div></div>';
      applyStructuredEditGate(target);
      return;
    }
    if (card.type === "imported_atomic" || card.type === "imported_composite") {
      var step=findMigrationStep(card.id);
      target.innerHTML='<div class="imported-card-editor"><span class="section-label">PHYSICAL SOURCE TRUTH</span><h3>'+escapeHTML(card.name)+'</h3><div class="profile-facts"><span>step <b>'+escapeHTML(card.fields.physical_step_id||'—')+'</b></span><span>tag <b>'+escapeHTML(card.fields.physical_tag||'—')+'</b></span><span>order <b>'+escapeHTML(card.fields.physical_order||'—')+'</b></span><span>maturity <b>'+escapeHTML(card.fields.maturity||card.type)+'</b></span></div><div class="section-label">RECOVERED SEMANTIC OPERATIONS</div>'+(card.operations||[]).map(function(op,index){return '<div class="operation-row"><div><strong>'+(index+1)+'. '+escapeHTML(op.kind.replace(/_/g,' '))+'</strong><small>'+escapeHTML(op.id)+' · '+escapeHTML(op.role)+'</small></div><span class="badge">'+escapeHTML(operationSummary(op))+'</span></div>';}).join('')+(step?'<div class="migration-compare-grid"><div><span class="section-label">ORIGINAL PHYSICAL FRAGMENT</span><pre>'+escapeHTML(step.raw_fragment||'')+'</pre></div><div><span class="section-label">PRESERVED UNKNOWN FIELDS</span><pre>'+escapeHTML(JSON.stringify(step.unmapped_fields||{},null,2))+'</pre></div></div>':'')+'<p class="hint">Imported atomic cards are executable through recovered operations, but their higher-level interaction meaning is not authoritative until a human promotes them.</p></div>';
      applyStructuredEditGate(target); return;
    }

    if (card.type === "call") {
      var proc=(workspace.procedures||[]).filter(function(p){return p.id===card.fields.procedure;})[0];
      var inv=(workspace.procedure_invocations||[]).filter(function(i){return i.call_card_id===card.id;})[0];
      var childCards=proc&&proc.document?(proc.document.cards||[]).slice(1):[];
      target.innerHTML='<div class="call-card-editor"><span class="section-label">PINNED REUSABLE CALL</span><h3>'+escapeHTML(card.name)+'</h3><div class="profile-facts"><span>procedure <b>'+escapeHTML(card.fields.procedure)+'</b></span><span>revision <b>'+escapeHTML(card.fields.revision)+'</b></span><span>invocation <b>'+escapeHTML(card.fields.invocation)+'</b></span></div>'+(proc?'<div class="contract-panel"><strong>State contract</strong><p>Requires: '+escapeHTML(stateMapText(proc.contract.requires))+'</p><p>Ensures: '+escapeHTML(stateMapText(proc.contract.ensures))+'</p><p>Preserves: '+escapeHTML((proc.contract.preserves||[]).join(', ')||'none')+'</p></div>':'<div class="stale-notice">Pinned procedure unavailable.</div>')+'<div class="section-label">INLINE INVOKED TIMELINE</div>'+childCards.map(function(c,index){var eid=inv&&inv.card_ids?inv.card_ids[index]:c.id;return '<div class="operation-row"><div><strong>'+escapeHTML(c.name)+'</strong><small>'+escapeHTML(eid)+'</small></div><span class="badge">'+escapeHTML(c.type)+'</span></div>';}).join('')+'<div class="row-actions" style="margin-top:12px"><button id="duplicateCall" class="button primary small">Add Another Invocation</button></div></div>';
      document.getElementById("duplicateCall").addEventListener("click",function(){postJSON("/api/procedures/duplicate-call",{call_card_id:card.id}).then(function(payload){useWorkspace(payload.workspace);selectedCardId=payload.call_card_id;render();showToast("A second linked invocation was added without copying the procedure definition.");}).catch(handleError);});
      applyStructuredEditGate(target); return;
    }

    var action = findOperation(card, "display_control");
    var waits = card.operations.filter(function (operation) { return operation.kind === "fixed_wait"; });
    var assertions = card.operations.filter(function (operation) { return operation.kind === "display_assertion"; });
    var annotation = card.annotations && card.annotations.length ? card.annotations[0] : null;
    var cardState = findCardState(card.id);

    var waitsHTML = waits.length ? waits.map(function (wait, index) {
      var placement = operationPlacement(card, wait);
      return '<div class="editable-operation" data-operation="' + escapeAttribute(wait.id) + '">' +
        '<div class="editable-operation-heading"><div><strong>' + escapeHTML(placement === "before" ? "Before-action wait" : "After-action wait") + '</strong><small>' + escapeHTML(wait.id) + ' · ordered operation ' + (operationIndex(card, wait.id) + 1) + '</small></div>' +
        '<div class="row-actions"><button class="button secondary small move-wait" data-id="' + escapeAttribute(wait.id) + '" data-placement="' + escapeAttribute(placement === "before" ? "after" : "before") + '">Move ' + (placement === "before" ? "After" : "Before") + '</button><button class="button danger small delete-operation" data-id="' + escapeAttribute(wait.id) + '">Remove</button></div></div>' +
        '<div class="form-grid compact-grid">' +
        fieldHTML("Duration (ms)", "waitDuration" + index, wait.fields.duration_ms || "", "number", false) +
        fieldHTML("Reason", "waitReason" + index, wait.fields.reason || "", "text", false) +
        '</div></div>';
    }).join("") : '<div class="empty-state">No waits are attached to this interaction.</div>';

    var assertionsHTML = assertions.length ? assertions.map(function (assertion, index) {
      return '<div class="editable-operation" data-operation="' + escapeAttribute(assertion.id) + '">' +
        '<div class="editable-operation-heading"><div><strong>' + escapeHTML(assertionLabel(assertion)) + '</strong><small>' + escapeHTML(assertion.id) + ' · ordered operation ' + (operationIndex(card, assertion.id) + 1) + '</small></div>' +
        '<button class="button danger small delete-operation" data-id="' + escapeAttribute(assertion.id) + '">Remove</button></div>' +
        '<div class="form-grid assertion-grid">' +
        selectFieldHTML("Role", "assertRole" + index, assertion.role, [{value:"expected_transition", label:"Expected transition"},{value:"consequence", label:"Consequence"}]) +
        selectFieldHTML("Display", "assertDisplay" + index, assertion.fields.display, platformDisplayOptions()) +
        selectFieldHTML("Element", "assertElement" + index, assertion.fields.element, platformElementOptions(assertion.fields.display, cardState)) +
        selectFieldHTML("Operator", "assertOperator" + index, assertion.fields.operator, assertionOperatorOptions()) +
        fieldHTML("Expected value", "assertExpected" + index, assertion.fields.expected || "", "text", true) +
        '</div></div>';
    }).join("") : '<div class="empty-state">No assertions are attached to this interaction.</div>';

    target.innerHTML = '<div class="editor-section"><div class="editor-section-heading"><div><span class="section-label">CARD</span><h3>Interaction</h3></div></div>' +
      '<div class="form-grid">' +
      fieldHTML("Card name", "editCardName", card.name || "", "text", false) +
      fieldHTML("Selected control", "editControl", action ? action.fields.control : "", "text", false) +
      fieldHTML("Annotation", "editAnnotation", annotation ? annotation.content : "", "textarea", true) +
      '</div></div>' +
      '<div class="editor-section"><div class="editor-section-heading"><div><span class="section-label">ORDERED OPERATIONS</span><h3>Waits</h3></div><div class="row-actions"><button id="addBeforeWait" class="button secondary small">+ Before Wait</button><button id="addAfterWait" class="button secondary small">+ After Wait</button></div></div>' + waitsHTML + '</div>' +
      '<div class="editor-section"><div class="editor-section-heading"><div><span class="section-label">OBSERVATIONS</span><h3>Assertions</h3></div><button id="addAssertion" class="button secondary small">+ Add Assertion</button></div>' + assertionsHTML + '</div>' +
      '<div class="form-actions sticky-actions"><button id="applyCardEdits" class="button primary small">Apply Focused Patches</button></div>' +
      '<div class="operation-list ordered-list"><div class="section-label">CANONICAL OPERATION ORDER</div>' + card.operations.map(function (operation, index) {
        return '<div class="operation-row"><div><strong>' + (index + 1) + '. ' + escapeHTML(operation.kind.replace(/_/g, " ")) + '</strong><small>' + escapeHTML(operation.id) + ' · ' + escapeHTML(operation.role) + '</small></div><span class="badge">' + escapeHTML(operationSummary(operation)) + '</span></div>';
      }).join("") + '</div>';

    document.getElementById("applyCardEdits").addEventListener("click", function () {
      var patches = [];
      patches.push({entity_id: card.id, field: "name", value: document.getElementById("editCardName").value, multiline: false});
      if (action) patches.push({entity_id: action.id, field: "control", value: document.getElementById("editControl").value.trim(), multiline: false});
      if (annotation) patches.push({entity_id: annotation.id, field: "content", value: document.getElementById("editAnnotation").value, multiline: true});
      waits.forEach(function (wait, index) {
        patches.push({entity_id: wait.id, field: "duration_ms", value: document.getElementById("waitDuration" + index).value.trim(), multiline: false});
        patches.push({entity_id: wait.id, field: "reason", value: document.getElementById("waitReason" + index).value, multiline: false});
      });
      assertions.forEach(function (assertion, index) {
        patches.push({entity_id: assertion.id, field: "role", value: document.getElementById("assertRole" + index).value, multiline: false});
        patches.push({entity_id: assertion.id, field: "display", value: document.getElementById("assertDisplay" + index).value, multiline: false});
        patches.push({entity_id: assertion.id, field: "element", value: document.getElementById("assertElement" + index).value, multiline: false});
        patches.push({entity_id: assertion.id, field: "operator", value: document.getElementById("assertOperator" + index).value, multiline: false});
        patches.push({entity_id: assertion.id, field: "expected", value: document.getElementById("assertExpected" + index).value, multiline: false});
      });
      previewPatches(patches).then(function (payload) {
        openPatchPreview(payload.preview, patches);
      }).catch(handleError);
    });

    document.getElementById("addBeforeWait").addEventListener("click", function () {
      addWait(card.id, "before");
    });
    document.getElementById("addAfterWait").addEventListener("click", function () {
      addWait(card.id, "after");
    });
    document.getElementById("addAssertion").addEventListener("click", function () {
      addAssertion(card, cardState);
    });

    Array.prototype.forEach.call(target.querySelectorAll(".delete-operation"), function (button) {
      button.addEventListener("click", function () {
        operationCommand({action:"delete", operation_id:button.getAttribute("data-id")}).then(function (next) {
          useWorkspace(next);
          showToast("Operation removed from canonical intent.");
        }).catch(handleError);
      });
    });
    Array.prototype.forEach.call(target.querySelectorAll(".move-wait"), function (button) {
      button.addEventListener("click", function () {
        var placement = button.getAttribute("data-placement");
        operationCommand({action:"relocate", operation_id:button.getAttribute("data-id"), role:placement === "before" ? "before_action" : "after_action", position:placement === "before" ? "before_primary" : "after_primary"}).then(function (next) {
          useWorkspace(next);
          showToast("Wait moved " + placement + " the primary action.");
        }).catch(handleError);
      });
    });

    assertions.forEach(function (assertion, index) {
      var displaySelect = document.getElementById("assertDisplay" + index);
      displaySelect.addEventListener("change", function () {
        var elementSelect = document.getElementById("assertElement" + index);
        replaceSelectOptions(elementSelect, platformElementOptions(displaySelect.value, cardState), "");
      });
    });
    applyStructuredEditGate(target);
  }

  function applyStructuredEditGate(target) {
    if (workspace.document.structured_edits_enabled) return;
    target.classList.add("structured-locked");
    var notice = document.createElement("div");
    notice.className = "stale-notice";
    notice.innerHTML = '<strong>Structured editing locked.</strong> This card is from the last-valid snapshot. Current invalid raw text is preserved and must be repaired in Raw Intent before visual or form edits can be applied.';
    target.insertBefore(notice, target.firstChild);
    Array.prototype.forEach.call(target.querySelectorAll("input, textarea, select, button"), function (control) { control.disabled = true; });
  }

  function addWait(cardId, placement) {
    operationCommand({
      action: "add",
      card_id: cardId,
      kind: "fixed_wait",
      role: placement === "before" ? "before_action" : "after_action",
      position: placement === "before" ? "before_primary" : "after_primary",
      fields: [
        {name:"duration_ms", value:"1000"},
        {name:"reason", value:placement === "before" ? "Prepare for the interaction." : "Allow the result to stabilize."}
      ]
    }).then(function (next) {
      useWorkspace(next);
      showToast((placement === "before" ? "Before" : "After") + " wait added.");
    }).catch(handleError);
  }

  function addAssertion(card, cardState) {
    var action = findOperation(card, "display_control");
    var displayId = action ? action.fields.display : (workspace.platform.displays[0] ? workspace.platform.displays[0].id : "");
    var elementOptions = platformElementOptions(displayId, cardState);
    var elementId = elementOptions.length ? elementOptions[0].value : "page_title";
    var expected = suggestedElementValue(displayId, elementId, cardState);
    operationCommand({
      action: "add",
      card_id: card.id,
      kind: "display_assertion",
      role: "consequence",
      position: "end",
      fields: [
        {name:"display", value:displayId},
        {name:"element", value:elementId},
        {name:"operator", value:"equals"},
        {name:"expected", value:expected}
      ]
    }).then(function (next) {
      useWorkspace(next);
      showToast("Assertion added. Edit its target, operator, and expected value below.");
    }).catch(handleError);
  }

  function operationCommand(payload) {
    return postJSON("/api/operation", payload).then(function (response) { return response.workspace; });
  }

  function operationIndex(card, operationId) {
    for (var index = 0; index < card.operations.length; index++) {
      if (card.operations[index].id === operationId) return index;
    }
    return -1;
  }

  function operationPlacement(card, operation) {
    var action = findOperation(card, "display_control");
    if (!action) return operation.role === "before_action" ? "before" : "after";
    return operationIndex(card, operation.id) < operationIndex(card, action.id) ? "before" : "after";
  }

  function assertionLabel(assertion) {
    return (assertion.role === "expected_transition" ? "Destination assertion" : "Assertion") + ": " + assertion.fields.display + "." + assertion.fields.element;
  }

  function platformDisplayOptions() {
    return (workspace.platform.displays || []).map(function (display) { return {value:display.id, label:display.name}; });
  }

  function platformElementOptions(displayId, cardState) {
    var display = findDisplay(displayId);
    if (!display) return [];
    var state = cardState && cardState.after && cardState.after.displays ? cardState.after.displays[displayId] : null;
    var screen = state ? findScreen(display, state.value) : null;
    var seen = {};
    var elements = [];
    function addElements(sourceScreen) {
      (sourceScreen && sourceScreen.elements ? sourceScreen.elements : []).forEach(function (element) {
        if (!seen[element.id]) {
          seen[element.id] = true;
          elements.push({value:element.id, label:element.name + (screen && sourceScreen.id === screen.id ? " · current screen" : "")});
        }
      });
    }
    addElements(screen);
    (display.screens || []).forEach(addElements);
    return elements;
  }

  function suggestedElementValue(displayId, elementId, cardState) {
    var display = findDisplay(displayId);
    if (!display) return "";
    var state = cardState && cardState.after && cardState.after.displays ? cardState.after.displays[displayId] : null;
    var screen = state ? findScreen(display, state.value) : null;
    var screens = screen ? [screen] : [];
    (display.screens || []).forEach(function (item) { if (!screen || item.id !== screen.id) screens.push(item); });
    for (var i = 0; i < screens.length; i++) {
      var elements = screens[i].elements || [];
      for (var j = 0; j < elements.length; j++) {
        if (elements[j].id === elementId) return elements[j].value || "";
      }
    }
    return "";
  }

  function assertionOperatorOptions() {
    return [
      {value:"equals", label:"Equals"},
      {value:"contains", label:"Contains"},
      {value:"not_equals", label:"Does not equal"},
      {value:"exists", label:"Exists"},
      {value:"does_not_exist", label:"Does not exist"}
    ];
  }

  function selectFieldHTML(label, id, selected, options) {
    return '<div class="field"><label for="' + id + '">' + escapeHTML(label) + '</label><select id="' + id + '">' + options.map(function (option) {
      return '<option value="' + escapeAttribute(option.value) + '"' + (option.value === selected ? ' selected' : '') + '>' + escapeHTML(option.label) + '</option>';
    }).join("") + '</select></div>';
  }

  function replaceSelectOptions(select, options, selected) {
    select.innerHTML = options.map(function (option) {
      return '<option value="' + escapeAttribute(option.value) + '"' + (option.value === selected ? ' selected' : '') + '>' + escapeHTML(option.label) + '</option>';
    }).join("");
  }

  function renderDiagnostics() {
    var target = document.getElementById("diagnostics");
    var all = [];
    (workspace.document.diagnostics || []).forEach(function (diagnostic) { all.push(diagnostic); });
    (workspace.compilation.diagnostics || []).forEach(function (diagnostic) { all.push(diagnostic); });
    ((workspace.configuration && workspace.configuration.diagnostics) || []).forEach(function (diagnostic) { all.push({stage:"configuration",severity:diagnostic.severity,message:diagnostic.message,entity_id:diagnostic.package_id}); });
    var unique = [];
    var seen = {};
    all.forEach(function (diagnostic) {
      var key = [diagnostic.stage, diagnostic.severity, diagnostic.message, diagnostic.entity_id, diagnostic.line].join("|");
      if (!seen[key]) { seen[key] = true; unique.push(diagnostic); }
    });
    if (!unique.length) {
      target.innerHTML = '<div class="empty-state">No findings. The current semantic model and target compilation are valid.</div>';
      return;
    }
    target.innerHTML = unique.map(function (diagnostic) {
      return '<div class="diagnostic ' + escapeHTML(diagnostic.severity || "warning") + '"' + (diagnostic.line ? ' data-line="' + diagnostic.line + '"' : '') + '><div class="stage">' + escapeHTML(diagnostic.stage || "validation") + (diagnostic.entity_id ? ' · ' + escapeHTML(diagnostic.entity_id) : "") + '</div>' + escapeHTML(diagnostic.message) + (diagnostic.line ? '<div class="location">Open raw intent at line ' + diagnostic.line + '</div>' : '') + '</div>';
    }).join("");
    Array.prototype.forEach.call(target.querySelectorAll(".diagnostic[data-line]"), function (item) {
      item.addEventListener("click", function () {
        inspectorTab = "raw";
        renderInspectorTabs();
        renderInspector();
        focusRawLine(parseInt(item.getAttribute("data-line"), 10));
      });
    });
  }

  function renderInspectorTabs() {
    var target = document.getElementById("inspectorTabs");
    var tabs = [
      ["raw", "Raw Intent"],
      ["semantic", "Semantic"],
      ["target", workspace && workspace.compilation && workspace.compilation.adapter_id ? workspace.compilation.adapter_id + " Target" : "Target Artifact"],
      ["provenance", "Provenance"],
      ["results", "Results"]
    ];
    target.innerHTML = "";
    tabs.forEach(function (tab) {
      var button = document.createElement("button");
      button.className = "tab" + (inspectorTab === tab[0] ? " active" : "");
      button.textContent = tab[1];
      button.addEventListener("click", function () {
        inspectorTab = tab[0];
        renderInspectorTabs();
        renderInspector();
      });
      target.appendChild(button);
    });
  }

  function renderInspector() {
    var target = document.getElementById("inspectorContent");
    var card = findCard(selectedCardId);
    if (!card) {
      target.innerHTML = '<div class="empty-state">No card selected.</div>';
      return;
    }
    if (inspectorTab === "raw") {
      var sourceState = workspace.document.visual_stale ? "LAST-VALID SNAPSHOT SOURCE" : "CURRENT CARD SOURCE";
      target.innerHTML = '<div class="raw-state-grid">' +
        '<div class="raw-state-card"><strong>Current canonical source</strong><small>' + escapeHTML((workspace.document.current_hash || "").slice(0, 16)) + ' · ' + escapeHTML(workspace.document.parse_status) + '</small></div>' +
        '<div class="raw-state-card"><strong>Last-valid snapshot</strong><small>' + escapeHTML((workspace.document.last_valid_hash || "").slice(0, 16)) + ' · persisted separately</small></div>' +
        '</div>' +
        '<p class="hint">' + sourceState + ' · selected card lines ' + card.range.start_line + '–' + card.range.end_line + '</p>' +
        '<pre>' + escapeHTML(extractCardSource(card)) + '</pre>' +
        '<div class="field full" style="margin-top:14px"><label>Complete canonical intent</label><textarea id="rawEditor" spellcheck="false" style="min-height:420px">' + escapeHTML(workspace.document.text) + '</textarea></div>' +
        '<div class="raw-toolbar"><div class="row-actions"><button id="applyRaw" class="button primary small">Save and Parse Raw Intent</button>' +
        (workspace.document.visual_stale ? '<button id="loadLastValid" class="button secondary small">Load Last-Valid Text into Editor</button>' : '') +
        '</div><span id="rawPosition" class="raw-position">Line 1 · Column 1</span></div>' +
        (workspace.document.visual_stale ? '<div class="stale-notice"><strong>Invalid text is already saved.</strong> Loading the last-valid snapshot only changes this editor buffer. It does not overwrite the canonical file until you explicitly select Save and Parse.</div>' : '');
      var rawEditor = document.getElementById("rawEditor");
      rawEditor.addEventListener("keyup", updateRawPosition);
      rawEditor.addEventListener("click", updateRawPosition);
      rawEditor.addEventListener("input", updateRawPosition);
      updateRawPosition();
      document.getElementById("applyRaw").addEventListener("click", function () {
        postJSON("/api/raw", {text: rawEditor.value}).then(function (next) {
          useWorkspace(next);
          showToast(next.document.parse_status === "valid" ? "Raw intent parsed and synchronized." : "Raw text saved exactly. Visual views remain on the persisted last-valid snapshot.");
        }).catch(handleError);
      });
      var loadLastValid = document.getElementById("loadLastValid");
      if (loadLastValid) {
        loadLastValid.addEventListener("click", function () {
          rawEditor.value = workspace.document.last_valid_text || "";
          rawEditor.focus();
          updateRawPosition();
          showToast("Last-valid text loaded into the editor buffer only. Save explicitly to replace the invalid canonical source.");
        });
      }
      return;
    }
    if (inspectorTab === "semantic") {
      var operations = (workspace.semantic_operations || []).filter(function (operation) { return operation.card_id === card.id; });
      if (!selectedTranslationOperationId && operations.length) selectedTranslationOperationId = operations[0].id;
      target.innerHTML = staleLensNotice() + '<p class="hint">Card expansion is adapter-neutral. Select an operation to inspect its source range, platform binding, and target traces.</p><div class="semantic-operation-list">' + operations.map(function (operation, index) {
        return '<button class="semantic-operation' + (operation.id === selectedTranslationOperationId ? ' selected' : '') + '" data-semantic-operation="' + escapeAttribute(operation.id) + '"><span>' + (index + 1) + '</span><div><strong>' + escapeHTML(operation.kind) + '</strong><small>' + escapeHTML(operation.role) + ' · source lines ' + operation.source_range.start_line + '–' + operation.source_range.end_line + '</small></div></button>';
      }).join('') + '</div><pre>' + escapeHTML(JSON.stringify(operations.filter(function (operation) { return operation.id === selectedTranslationOperationId; })[0] || {}, null, 2)) + '</pre><div class="row-actions" style="margin-top:10px"><button id="inspectSelectedTarget" class="button primary small">Inspect generated target</button></div>';
      Array.prototype.forEach.call(target.querySelectorAll('[data-semantic-operation]'), function (button) {
        button.addEventListener('click', function () { selectedTranslationOperationId = button.getAttribute('data-semantic-operation'); selectedGeneratedId = ''; selectedTargetField = ''; renderInspector(); });
      });
      document.getElementById('inspectSelectedTarget').addEventListener('click', function () { inspectorTab = 'target'; translationLens = 'local'; renderInspectorTabs(); renderInspector(); });
      return;
    }
    if (inspectorTab === "target") {
      var cardView = workspace.compilation.card_views ? workspace.compilation.card_views[card.id] : null;
      if (!cardView) { target.innerHTML = '<div class="empty-state">No compiled card view is available.</div>'; return; }
      var operationsForCard = (workspace.semantic_operations || []).filter(function (operation) { return operation.card_id === card.id; });
      if (!selectedTranslationOperationId && operationsForCard.length) selectedTranslationOperationId = operationsForCard[0].id;
      var opTraces = (cardView.trace || []).filter(function (trace) { return trace.operation_id === selectedTranslationOperationId; });
      if (!selectedGeneratedId && opTraces.length) selectedGeneratedId = (opTraces.filter(function(t){return t.trace_role === 'evidence';})[0] || opTraces[0]).generated_id;
      var xml = translationLens === 'local' ? cardView.local_xml : (translationLens === 'effective' ? cardView.effective_xml : (workspace.compilation.xml || ''));
      var highlight = selectedTargetField ? findFieldRange(xml, selectedGeneratedId, selectedTargetField) : findGeneratedRange(xml, selectedGeneratedId);
      target.innerHTML = staleLensNotice() +
        '<div class="translation-lenses"><button data-lens="local" class="phase-button' + (translationLens === 'local' ? ' selected' : '') + '">Card-local</button><button data-lens="effective" class="phase-button' + (translationLens === 'effective' ? ' selected' : '') + '">Effective</button><button data-lens="full" class="phase-button' + (translationLens === 'full' ? ' selected' : '') + '">Complete artifact</button></div>' +
        '<div class="translation-grid"><div><span class="section-label">SEMANTIC → TARGET TRACE</span><div class="trace-list">' + (cardView.trace || []).map(function (trace) {
          return '<button class="trace-row' + (trace.generated_id === selectedGeneratedId ? ' selected' : '') + '" data-trace-generated="' + escapeAttribute(trace.generated_id) + '" data-trace-operation="' + escapeAttribute(trace.operation_id || '') + '"><strong>' + escapeHTML(trace.generated_type) + '</strong><small>' + escapeHTML(trace.operation_id || card.id) + ' · ' + escapeHTML(trace.trace_role || 'target') + '</small><small>source ' + trace.source_range.start_line + '–' + trace.source_range.end_line + ' · full target ' + trace.target_range.start_line + '–' + trace.target_range.end_line + '</small></button>';
        }).join('') + '</div><span class="section-label">STRUCTURED TARGET & NAMED SLOTS</span><div class="target-tree">' + renderStructuredTarget(cardView.constructs || []) + '</div></div><div><div class="target-code-heading"><span>' + escapeHTML(translationLens.replace(/_/g,' ')) + '</span><small>same compiler · same templates · focused scope only</small></div>' + renderCodeLines(xml, highlight) + '</div></div>';
      Array.prototype.forEach.call(target.querySelectorAll('[data-lens]'), function (button) { button.addEventListener('click', function () { translationLens = button.getAttribute('data-lens'); renderInspector(); }); });
      Array.prototype.forEach.call(target.querySelectorAll('[data-trace-generated]'), function (button) { button.addEventListener('click', function () { selectedGeneratedId = button.getAttribute('data-trace-generated'); selectedTranslationOperationId = button.getAttribute('data-trace-operation') || selectedTranslationOperationId; selectedTargetField = ''; renderInspector(); }); });
      Array.prototype.forEach.call(target.querySelectorAll('[data-target-line]'), function (line) { line.addEventListener('click', function () { var n=parseInt(line.getAttribute('data-target-line'),10); var trace=findTraceAtRenderedLine(xml,n,cardView.trace||[]); if(trace){selectedGeneratedId=trace.generated_id; selectedTranslationOperationId=trace.operation_id||selectedTranslationOperationId; selectedTargetField=''; renderInspector();} }); });
      return;
    }
    if (inspectorTab === "provenance") {
      var rows = (workspace.compilation.provenance || []).filter(function (item) { return item.card_id === card.id; });
      if (!rows.length) { target.innerHTML = '<div class="empty-state">No generated fields for this card.</div>'; return; }
      target.innerHTML = staleLensNotice() + '<p class="hint">Every target field identifies whether its value came from semantic intent, platform binding, card/test context, or an adapter default.</p><table><thead><tr><th>Target field</th><th>Value</th><th>Source</th><th>Ranges</th></tr></thead><tbody>' + rows.map(function (row, index) {
        var sourceLink = row.source_range && row.source_range.start_line > 0 ? '<button class="link-button" data-source-line="' + row.source_range.start_line + '">source ' + row.source_range.start_line + '–' + row.source_range.end_line + '</button>' : '<span class="muted-source">configuration-owned</span>';
        return '<tr class="provenance-row" data-prov-index="' + index + '"><td><strong>' + escapeHTML(row.target_field) + '</strong><br><small>' + escapeHTML(row.generated_id) + '</small></td><td>' + escapeHTML(row.value) + '</td><td>' + escapeHTML(row.source_kind) + '<br><small>' + escapeHTML(row.source_path) + '</small></td><td>' + sourceLink + '<br><button class="link-button" data-target-generated="' + escapeAttribute(row.generated_id) + '" data-target-field="' + escapeAttribute(row.target_field) + '">target ' + row.target_range.start_line + '</button></td></tr>';
      }).join('') + '</tbody></table>';
      Array.prototype.forEach.call(target.querySelectorAll('[data-source-line]'), function (button) { button.addEventListener('click', function () { inspectorTab='raw'; renderInspectorTabs(); renderInspector(); focusRawLine(parseInt(button.getAttribute('data-source-line'),10)); }); });
      Array.prototype.forEach.call(target.querySelectorAll('[data-target-generated]'), function (button) { button.addEventListener('click', function () { selectedGeneratedId=button.getAttribute('data-target-generated'); selectedTargetField=button.getAttribute('data-target-field'); var row=rows.filter(function(r){return r.generated_id===selectedGeneratedId && r.target_field===selectedTargetField;})[0]; if(row && row.operation_id) selectedTranslationOperationId=row.operation_id; inspectorTab='target'; translationLens='full'; renderInspectorTabs(); renderInspector(); }); });
      return;
    }
    renderResults(target, card);
  }


  function scrollToElement(id) {
    var element=document.getElementById(id);
    if(element && element.scrollIntoView) element.scrollIntoView({behavior:"smooth",block:"start"});
  }

  function renderMigrationTaskBar() {
    var bar=document.getElementById("migrationTaskBar");
    if(!bar)return;
    var active=isMigrationSelectionMode();
    bar.hidden=!active;
    if(!active){bar.innerHTML="";bar.className="migration-task-bar";return;}
    var ids=selectedMigrationCardIds();
    var readiness=migrationSelectionReadiness(ids);
    bar.className="migration-task-bar"+(readiness.ready?" ready":"");
    bar.innerHTML='<div class="migration-task-bar-inner"><div class="migration-task-copy"><strong>Legacy migration is active · '+ids.length+' card'+(ids.length===1?'':'s')+' selected</strong><span>'+escapeHTML(readiness.message)+'</span></div><div class="migration-task-actions"><button type="button" id="goMigrationCards" class="button secondary small">Go to imported cards</button><button type="button" id="goMigrationWorkspace" class="button secondary small">Go to migration record</button><button type="button" id="taskCreateCandidate" class="button primary small"'+(readiness.ready?'':' disabled')+'>Create Candidate Interaction</button></div></div>';
    document.getElementById("goMigrationCards").addEventListener("click",function(){scrollToElement("timeline");});
    document.getElementById("goMigrationWorkspace").addEventListener("click",function(){scrollToElement("migrationWorkspace");});
    document.getElementById("taskCreateCandidate").addEventListener("click",function(){document.getElementById("buildCandidateButton").click();});
  }

  function renderMigrationWorkspace() {
    var panel=document.getElementById("migrationWorkspace"); if(!panel||!workspace)return;
    var summary=document.getElementById("migrationSummary"); var content=document.getElementById("migrationContent");
    var migration=workspace.migration||{}; var record=migration.record;
    document.getElementById("undoPromotionButton").disabled=!migration.can_undo_promotion;
    if(!record){
      document.getElementById("buildCandidateButton").disabled=true;
      summary.innerHTML='<div class="empty-state">No legacy source has been imported. The packaged legacy inbox contains <strong>demo-legacy-procedure.xml</strong>.</div>';
      content.innerHTML='<div class="migration-principle"><strong>Vector preserves physical truth first.</strong><span>Import creates one card per configured physical step or known physical composite. Human promotion comes later.</span></div>';
      return;
    }
    var importedCount=(workspace.test.cards||[]).filter(function(card){return card.type==="imported_atomic"||card.type==="imported_composite";}).length; var promotedCount=(record.promotions||[]).length;
    var selectedMigration=selectedMigrationCardIds(); var selectionReadiness=migrationSelectionReadiness(selectedMigration);
    document.getElementById("buildCandidateButton").disabled=!selectionReadiness.ready;
    summary.innerHTML='<div class="migration-selection-status '+(selectionReadiness.ready?'ready':'')+'"><div><strong>'+selectedMigration.length+' imported cards selected</strong><span>'+escapeHTML(selectionReadiness.message)+'</span></div><button type="button" id="clearMigrationSelection" class="button secondary small"'+(!selectedMigration.length?' disabled':'')+'>Clear selection</button></div><div class="migration-metrics"><div><strong>'+record.physical_fidelity_pct+'%</strong><span>physical fidelity</span></div><div><strong>'+record.mapped_steps+'/'+record.total_steps+'</strong><span>mapped steps</span></div><div><strong>'+record.composite_steps+'</strong><span>physical composites</span></div><div><strong>'+record.unmapped_field_count+'</strong><span>unknown fields preserved</span></div><div><strong>'+promotedCount+' / '+importedCount+'</strong><span>promoted / imported</span></div></div><div class="source-facts"><span>adapter <b>'+escapeHTML(migration.active_adapter_id||'—')+'</b></span><span>source <b>'+escapeHTML(record.source.filename)+'</b></span><span>hash <b>'+escapeHTML((record.source.hash||'').slice(0,16))+'</b></span><span>importer <b>'+escapeHTML(record.source.importer_version)+'</b></span><span>snapshot <b>'+escapeHTML(record.source.snapshot_path)+'</b></span></div>';
    var clearSelection=document.getElementById("clearMigrationSelection"); if(clearSelection){clearSelection.addEventListener("click",function(){selectedExtractionCards={};renderTimeline();renderMigrationWorkspace();renderMigrationTaskBar();});}
    var stepHTML=(record.steps||[]).map(function(step){return '<details class="migration-step"><summary><span><strong>'+escapeHTML(step.physical_id)+'</strong><small>'+escapeHTML(step.tag)+' · card '+escapeHTML(step.card_id)+'</small></span><span class="badge '+(step.composite?'warning':'')+'">'+(step.composite?'COMPOSITE':'ATOMIC')+'</span></summary><div class="profile-facts"><span>order <b>'+step.order+'</b></span><span>recovered operations <b>'+step.recovered_operations.length+'</b></span><span>unmapped fields <b>'+Object.keys(step.unmapped_fields||{}).length+'</b></span></div><div class="migration-compare-grid"><pre>'+escapeHTML(step.raw_fragment||'')+'</pre><pre>'+escapeHTML(JSON.stringify(step.unmapped_fields||{},null,2))+'</pre></div></details>';}).join('');
    var compareHTML=(migration.comparisons||[]).map(function(compare){return '<details class="migration-comparison" open><summary><strong>Original ↔ regenerated · '+escapeHTML(compare.promoted_card_id)+'</strong><span class="badge valid">'+escapeHTML(compare.semantic_status)+'</span></summary><div class="migration-compare-grid"><div><span class="section-label">ORIGINAL PHYSICAL STEPS</span><pre>'+escapeHTML(compare.original_xml||'')+'</pre></div><div><span class="section-label">REGENERATED NATIVE TARGET</span><pre>'+escapeHTML(compare.regenerated_xml||'')+'</pre></div></div></details>';}).join('');
    content.innerHTML='<div class="migration-columns"><div><span class="section-label">IMMUTABLE PHYSICAL RECORD</span>'+stepHTML+'</div><div><span class="section-label">HUMAN PROMOTION RECORD</span>'+(compareHTML||'<div class="empty-state">Select contiguous imported cards in the timeline and create a candidate interaction.</div>')+'</div></div>';
  }

  function openCandidateModal(candidate) {
    migrationCandidateDraft=candidate; document.getElementById("candidateModal").hidden=false; document.getElementById("candidateName").value=candidate.name||"";
    document.getElementById("candidateOriginal").textContent=candidate.original_xml||"";
    document.getElementById("candidateSemantic").textContent=(candidate.operations||[]).map(function(op,index){return (index+1)+'. '+op.kind+' · '+op.role+' · derived from '+op.derived_from;}).join("\n");
    var target=document.getElementById("candidateOperations"); target.innerHTML=(candidate.operations||[]).map(function(op,index){var keys=Object.keys(op.fields||{}).filter(function(key){return key!=="derived_from";}).sort();return '<div class="candidate-operation" data-candidate-index="'+index+'"><div class="editable-operation-heading"><div><strong>'+(index+1)+'. '+escapeHTML(op.kind.replace(/_/g,' '))+'</strong><small>derived from '+escapeHTML(op.derived_from)+'</small></div><span class="badge">HUMAN REVIEW</span></div><div class="form-grid compact-grid"><div class="field"><label>Role</label><input data-candidate-role="'+index+'" value="'+escapeAttribute(op.role)+'"></div>'+keys.map(function(key){return '<div class="field"><label>'+escapeHTML(key.replace(/_/g,' '))+'</label><input data-candidate-field="'+index+'" data-field-name="'+escapeAttribute(key)+'" value="'+escapeAttribute(op.fields[key])+'"></div>';}).join('')+'</div></div>';}).join('');
  }

  function collectCandidateOperations(candidate) {
    return (candidate.operations||[]).map(function(op,index){var fields={};Array.prototype.forEach.call(document.querySelectorAll('[data-candidate-field="'+index+'"]'),function(input){fields[input.getAttribute("data-field-name")]=input.value;});return {id:op.id,kind:op.kind,role:document.querySelector('[data-candidate-role="'+index+'"]').value,fields:fields,derived_from:op.derived_from};});
  }

  function selectedCardIdsInTimeline() {
    if(!workspace.test)return[]; return workspace.test.cards.filter(function(card){return selectedExtractionCards[card.id];}).map(function(card){return card.id;});
  }

  function isMigrationSelectionMode() {
    var panel=document.getElementById("migrationWorkspace");
    return !!(workspace && workspace.migration && workspace.migration.record && panel && !panel.hidden);
  }

  function selectedMigrationCardIds() {
    if(!workspace.test)return[];
    return workspace.test.cards.filter(function(card){
      return selectedExtractionCards[card.id] && (card.type==="imported_atomic" || card.type==="imported_composite");
    }).map(function(card){return card.id;});
  }

  function migrationSelectionReadiness(ids) {
    ids=ids||selectedMigrationCardIds();
    if(!workspace || !workspace.test || !workspace.migration || !workspace.migration.record) return {ready:false,message:"Import a legacy source before selecting cards."};
    if(ids.length<2) return {ready:false,message:ids.length+" selected · select at least two contiguous imported cards."};
    var imported=(workspace.test.cards||[]).filter(function(card){return card.type==="imported_atomic"||card.type==="imported_composite";});
    var positions=ids.map(function(id){return imported.map(function(card){return card.id;}).indexOf(id);}).sort(function(a,b){return a-b;});
    if(positions.some(function(position){return position<0;})) return {ready:false,message:"Only imported atomic or composite cards may be selected for migration."};
    for(var i=1;i<positions.length;i++){if(positions[i]!==positions[i-1]+1)return {ready:false,message:ids.length+" selected · the selected imported cards must be contiguous."};}
    return {ready:true,message:ids.length+" contiguous imported cards selected · ready to create a candidate interaction."};
  }

  function findMigrationStep(cardId) {
    var record=workspace.migration&&workspace.migration.record; if(!record)return null; return (record.steps||[]).filter(function(step){return step.card_id===cardId;})[0]||null;
  }

  function renderConfigurationRegistry() {
    var panel = document.getElementById("configurationRegistry");
    if (!workspace || panel.hidden) return;
    var config = workspace.configuration || {};
    document.getElementById("configurationSummary").innerHTML =
      '<div class="registry-facts"><div><span>Configuration set</span><strong>' + escapeHTML((config.configuration_hash || "").slice(0, 16)) + '</strong></div><div><span>Registry file</span><strong>' + escapeHTML((config.registry_hash || "").slice(0, 16)) + '</strong></div><div><span>Engine API</span><strong>' + escapeHTML(config.engine_api || "—") + '</strong></div><div><span>Status</span><strong class="' + (config.status === "active" ? "text-valid" : "text-danger") + '">' + escapeHTML((config.status || "unknown").replace(/_/g," ")) + '</strong></div><div><span>Source</span><strong>' + (config.editable ? "External · editable" : "Embedded · read only") + '</strong></div></div>' +
      '<div class="resolution-line"><span>Resolved order</span> ' + escapeHTML((config.resolution_order || []).join(" → ")) + '</div>' + renderConfigDiagnostics(config.diagnostics || []);
    var list = document.getElementById("configurationPackages");
    list.innerHTML = (config.packages || []).map(function (pkg) {
      var deps = (pkg.dependencies || []).map(function (dep) { return dep.id + "@" + dep.version; }).join(", ") || "none";
      return '<button class="configuration-package' + (pkg.id === selectedPackageId ? ' selected' : '') + '" data-config-package="' + escapeAttribute(pkg.id) + '"><strong>#' + pkg.resolved_order + ' ' + escapeHTML(pkg.id) + '</strong><span>' + escapeHTML(pkg.type) + ' · ' + escapeHTML(pkg.version) + ' · schema ' + escapeHTML(pkg.schema_version) + '</span><span>' + escapeHTML(pkg.status) + ' · ' + escapeHTML(pkg.hash.slice(0, 16)) + '</span><small>depends: ' + escapeHTML(deps) + '</small></button>';
    }).join("");
    Array.prototype.forEach.call(list.querySelectorAll("[data-config-package]"), function (button) {
      button.addEventListener("click", function () { selectedPackageId=button.getAttribute("data-config-package"); packageSource=null; configCandidate=null; configDraftText=null; renderConfigurationRegistry(); loadPackageSource(selectedPackageId); });
    });
    renderConfigurationEditor();
  }

  function renderConfigurationEditor() {
    var target=document.getElementById("configurationEditor");
    if (!packageSource || packageSource.package.id !== selectedPackageId) { target.innerHTML='<div class="empty-state">Loading package source…</div>'; return; }
    var candidateHTML="";
    if (configCandidate) {
      candidateHTML='<div class="candidate-result ' + (configCandidate.valid ? 'valid' : 'invalid') + '"><strong>' + (configCandidate.valid ? 'Candidate registry is valid' : 'Candidate rejected') + '</strong><span>candidate ' + escapeHTML((configCandidate.candidate_hash || "").slice(0,16)) + '</span>' + renderConfigDiagnostics(configCandidate.diagnostics || []) + '</div>';
    }
    target.innerHTML='<div class="configuration-editor-heading"><div><span class="section-label">PACKAGE SOURCE</span><h3>' + escapeHTML(packageSource.package.id) + '</h3><small>' + escapeHTML(packageSource.package.entry) + ' · active ' + escapeHTML(packageSource.hash.slice(0,16)) + '</small></div></div>' +
      '<textarea id="configurationSourceEditor" class="configuration-source" spellcheck="false">' + escapeHTML(configDraftText == null ? packageSource.text : configDraftText) + '</textarea>' + candidateHTML +
      '<div class="row-actions config-actions"><button id="validateConfigurationCandidate" class="button secondary small">Validate Candidate</button><button id="activateConfigurationCandidate" class="button primary small"' + (!configCandidate || !configCandidate.valid || configCandidateText !== configDraftText ? ' disabled' : '') + '>Activate Package</button></div>';
    var editor=document.getElementById("configurationSourceEditor");
    editor.addEventListener("input",function(){ configDraftText=editor.value; configCandidate=null; configCandidateText=null; var activate=document.getElementById("activateConfigurationCandidate"); if(activate) activate.disabled=true; });
    document.getElementById("validateConfigurationCandidate").addEventListener("click",function(){
      var text=configDraftText; postJSON("/api/configuration/package/preview",{package_id:selectedPackageId,text:text}).then(function(change){configCandidate=change;configCandidateText=text;renderConfigurationEditor();showToast(change.valid ? "Candidate package and complete dependency graph are valid." : "Candidate rejected. Active registry was not changed.");}).catch(handleError);
    });
    var activate=document.getElementById("activateConfigurationCandidate");
    activate.addEventListener("click",function(){
      var text=configDraftText; postJSON("/api/configuration/package/apply",{package_id:selectedPackageId,base_hash:packageSource.hash,text:text}).then(function(response){useWorkspace(response.workspace);configCandidate=response.change;configCandidateText=text;if(response.change.valid){packageSource=null;loadPackageSource(selectedPackageId);showToast("Package activated without recompiling Vector.");}else{renderConfigurationEditor();showToast("Candidate rejected. Last active package remains in use.");}}).catch(handleError);
    });
  }

  function loadPackageSource(id) {
    fetch("/api/configuration/package?id=" + encodeURIComponent(id)).then(checkResponse).then(function(response){return response.json();}).then(function(source){packageSource=source;configDraftText=source.text;configCandidate=null;configCandidateText=null;renderConfigurationRegistry();}).catch(handleError);
  }
  function renderConfigDiagnostics(diagnostics) {
    if (!diagnostics || !diagnostics.length) return "";
    return '<div class="config-diagnostic-list">' + diagnostics.map(function(d){return '<div class="config-diagnostic"><strong>' + escapeHTML(d.code || d.severity || "configuration") + '</strong><span>' + escapeHTML(d.message) + '</span><small>' + escapeHTML([d.package_id,d.object_id,d.field].filter(Boolean).join(" · ")) + '</small></div>';}).join("") + '</div>';
  }

  function renderResults(target, card) {
    if (!workspace.result) { target.innerHTML='<div class="empty-state">No Vector-owned run exists. Choose a run profile and run it. Standalone TRFs are shown in the Run Center and remain physical-only.</div>'; return; }
    var result=findCardResult(card.id); var run=workspace.result.run||{};
    if(card.type==="call"){var callResult=(workspace.result.calls||[]).filter(function(c){return c.call_card_id===card.id;})[0];if(callResult){target.innerHTML='<div class="run-record-card"><div class="result-card-header"><strong>Call Invocation '+escapeHTML(callResult.invocation_id)+'</strong><span class="badge '+escapeAttribute(callResult.status)+'">'+escapeHTML(callResult.status)+'</span></div><small>'+escapeHTML(callResult.procedure_id)+'@'+escapeHTML(callResult.revision)+'</small></div>'+callResult.cards.map(function(child){return '<div class="result-card"><div class="result-card-header"><strong>'+escapeHTML(child.card_name)+'</strong><span class="badge '+escapeAttribute(child.status)+'">'+escapeHTML(child.status)+'</span></div>'+(child.operations||[]).map(function(op){return '<div class="result-operation"><span class="badge '+escapeAttribute(op.status)+'">'+escapeHTML(op.status)+'</span> <strong>'+escapeHTML(op.kind.replace(/_/g,' '))+'</strong></div>';}).join('')+'</div>';}).join('');return;}}
    if(!result){target.innerHTML='<div class="run-record-card"><strong>Immutable Run Record</strong><pre>'+escapeHTML(JSON.stringify(run,null,2))+'</pre></div><pre>'+escapeHTML(workspace.result.raw_evidence)+'</pre>';return;}
    var replay=(workspace.result.replay||[]).filter(function(event){return event.card_id===card.id;});
    target.innerHTML=staleLensNotice()+'<div class="run-record-card"><div class="result-card-header"><strong>Full Vector Result · '+escapeHTML(run.run_id||workspace.result.run_id)+'</strong><span class="badge '+escapeAttribute(workspace.result.overall_status)+'">'+escapeHTML(workspace.result.overall_status)+'</span></div><div class="profile-facts"><span>profile <b>'+escapeHTML((run.profile||{}).name||'—')+'</b></span><span>source <b>'+escapeHTML(run.source_type||'vector_run')+'</b></span><span>normalizer <b>'+escapeHTML(run.normalization_id||'—')+'</b></span><span>raw hash <b>'+escapeHTML((workspace.result.raw_evidence_hash||'').slice(0,12))+'</b></span></div></div>'+
      '<div class="section-label" style="margin:14px 0 8px">TRUTHFUL SEMANTIC REPLAY</div><div class="replay-event-list">'+replay.map(function(event){return '<div class="replay-event"><span class="badge '+escapeAttribute(event.status)+'">'+escapeHTML(event.status)+'</span><div><strong>'+escapeHTML(event.label)+'</strong><small>Intended: '+escapeHTML(event.intended||'—')+'</small><small>Reported: '+escapeHTML(event.reported||'—')+' · '+event.duration_ms+' ms</small>'+(event.expected?'<small>Expected: '+escapeHTML(event.expected)+' · Actual: '+escapeHTML(event.actual||'unknown')+' ('+escapeHTML(event.actual_source||'unknown')+')</small>':'')+'</div></div>';}).join('')+'</div>'+
      '<div class="result-card"><div class="result-card-header"><strong>'+escapeHTML(result.card_name)+'</strong><span class="badge '+escapeAttribute(result.status)+'">'+escapeHTML(result.status)+'</span></div>'+result.operations.map(function(operation){var authored=findOperationById(card,operation.operation_id);var message=operation.physical&&operation.physical.length?operation.physical[0].message:'No physical evidence mapped.';return '<div class="result-operation"><span class="badge '+escapeAttribute(operation.status)+'">'+escapeHTML(operation.status)+'</span> <strong>'+escapeHTML(resultOperationLabel(authored,operation))+'</strong><small>'+escapeHTML(message)+'</small></div>';}).join('')+'</div>'+
      '<div class="section-label" style="margin:14px 0 8px">IMMUTABLE RAW EVIDENCE</div><pre>'+escapeHTML(workspace.result.raw_evidence)+'</pre>';
  }

  function replayStep(label, value) {
    return '<div class="replay-step"><strong>' + escapeHTML(label) + '</strong><br><span style="color:var(--muted)">' + escapeHTML(value || "unknown") + '</span></div>';
  }

  function fieldHTML(label, id, value, type, full) {
    var className = "field" + (full ? " full" : "");
    if (type === "textarea") {
      return '<div class="' + className + '"><label for="' + id + '">' + escapeHTML(label) + '</label><textarea id="' + id + '">' + escapeHTML(value) + '</textarea></div>';
    }
    return '<div class="' + className + '"><label for="' + id + '">' + escapeHTML(label) + '</label><input id="' + id + '" type="' + type + '" value="' + escapeAttribute(value) + '"></div>';
  }

  function previewPatches(patches) {
    return postJSON("/api/patches/preview", {patches: patches});
  }

  function openPatchPreview(preview, patches) {
    pendingPatchPreview = preview;
    pendingPatchSet = patches;
    var content = document.getElementById("patchPreviewContent");
    if (!preview.changes || !preview.changes.length) {
      content.innerHTML = '<div class="no-change">No canonical source values would change.</div>';
      document.getElementById("applyPatchPreview").disabled = true;
    } else {
      content.innerHTML = '<p class="hint">All changes will commit atomically against source hash <strong>' + escapeHTML(preview.base_hash.slice(0, 12)) + '</strong>. If the document changes before application, Vector rejects the patch set.</p>' + preview.changes.map(function (change) {
        return '<div class="patch-change"><div class="patch-change-header">' + escapeHTML(change.entity_id + "." + change.field) + '</div><div class="patch-change-values"><div class="patch-before">' + escapeHTML(change.before) + '</div><div class="patch-after">' + escapeHTML(change.after) + '</div></div></div>';
      }).join("");
      document.getElementById("applyPatchPreview").disabled = false;
    }
    document.getElementById("patchModal").hidden = false;
  }

  function closePatchPreview() {
    pendingPatchPreview = null;
    pendingPatchSet = null;
    document.getElementById("patchModal").hidden = true;
  }

  function applyPendingPatchPreview() {
    if (!pendingPatchPreview || !pendingPatchSet) return;
    postJSON("/api/patches/apply", {base_hash: pendingPatchPreview.base_hash, patches: pendingPatchSet}).then(function (next) {
      closePatchPreview();
      useWorkspace(next);
      showToast("Focused patch set applied atomically and all views resynchronized.");
    }).catch(function (error) {
      closePatchPreview();
      handleError(error);
    });
  }

  function staleLensNotice() {
    return workspace.document.visual_stale ? '<div class="stale-notice"><strong>Last-valid snapshot lens.</strong> This view does not represent the current invalid raw text.</div>' : '';
  }

  function updateRawPosition() {
    var editor = document.getElementById("rawEditor");
    var target = document.getElementById("rawPosition");
    if (!editor || !target) return;
    var before = editor.value.slice(0, editor.selectionStart);
    var lines = before.split("\n");
    target.textContent = "Line " + lines.length + " · Column " + (lines[lines.length - 1].length + 1);
  }

  function focusRawLine(lineNumber) {
    var editor = document.getElementById("rawEditor");
    if (!editor || !lineNumber) return;
    var lines = editor.value.split("\n");
    var start = 0;
    for (var i = 0; i < Math.max(0, lineNumber - 1) && i < lines.length; i++) start += lines[i].length + 1;
    var end = start + (lines[lineNumber - 1] || "").length;
    editor.focus();
    editor.setSelectionRange(start, end);
    updateRawPosition();
  }

  function postJSON(url, body) {
    return fetch(url, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)}).then(checkResponse).then(function (response) { return response.json(); });
  }

  function checkResponse(response) {
    if (response.ok) return response;
    return response.json().then(function (payload) {
      if (payload.workspace) useWorkspace(payload.workspace);
      throw new Error(payload.error || ("Request failed: " + response.status));
    });
  }

  function handleError(error) {
    showToast(error.message || String(error));
    console.error(error);
  }

  function showToast(message) {
    var toast = document.getElementById("toast");
    toast.textContent = message;
    toast.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(function () { toast.hidden = true; }, 4500);
  }

  function findRunProfile(id) { return (workspace.run_profiles||[]).filter(function(profile){return profile.id===id;})[0]||null; }
  function findDiscoveryProfile(id) { return (workspace.discovery_profiles||[]).filter(function(profile){return profile.id===id;})[0]||null; }

  function findCard(id) {
    if (!workspace || !workspace.test) return null;
    return workspace.test.cards.filter(function (card) { return card.id === id; })[0] || null;
  }
  function findCardState(id) { return (workspace.card_states || []).filter(function (state) { return state.card_id === id; })[0] || null; }
  function findCardResult(id) { return workspace.result ? (workspace.result.cards || []).filter(function (card) { return card.card_id === id; })[0] || null : null; }
  function findOperation(card, kind) { return card && card.operations ? card.operations.filter(function (operation) { return operation.kind === kind; })[0] || null : null; }
  function findOperationById(card, id) { return card && card.operations ? card.operations.filter(function (operation) { return operation.id === id; })[0] || null : null; }
  function findBoundOperation(cardId, kind) { return (workspace.semantic_operations || []).filter(function (operation) { return operation.card_id === cardId && operation.kind === kind; })[0] || null; }
  function findDisplay(id) { return (workspace.platform.displays || []).filter(function (display) { return display.id === id; })[0] || null; }
  function findScreen(display, id) { return (display.screens || []).filter(function (screen) { return screen.id === id; })[0] || null; }
  function findControl(screen, id) { return (screen.controls || []).filter(function (control) { return control.id === id; })[0] || null; }

  function testDefinitionSummary(card) {
    return (card.fields.platform || "No platform") + " · " + (card.initial_states ? card.initial_states.length : 0) + " initial display states";
  }

  function importedCardSummary(card) {
    var step=findMigrationStep(card.id); var suffix=step&&step.composite?"physical composite":"physical atomic";
    return (card.fields.physical_step_id||card.id)+" · "+(card.fields.physical_tag||card.type)+" · "+suffix;
  }

  function interactionSummary(card, state) {
    var action = findOperation(card, "display_control");
    var control = action && action.fields.control ? action.fields.control : "control unresolved";
    var display = action ? action.fields.display : "display unresolved";
    var before = state && state.before.displays[display] ? state.before.displays[display].value : "unknown";
    var after = state && state.after.displays[display] ? state.after.displays[display].value : "unknown";
    return display + " · " + before + " → " + after + " · " + control;
  }

  function operationSummary(operation) {
    if (operation.kind === "display_control") return operation.fields.control || "unresolved";
    if (operation.kind === "fixed_wait") return (operation.role === "before_action" ? "before · " : "after · ") + operation.fields.duration_ms + " ms";
    if (operation.kind === "display_assertion") return operation.fields.display + "." + operation.fields.element;
    return operation.kind;
  }

  function resultOperationLabel(authored, result) {
    if (!authored) return result.kind.replace(/_/g, " ");
    if (authored.kind === "display_control") return "Press " + authored.fields.control + " on " + authored.fields.display;
    if (authored.kind === "fixed_wait") return (authored.role === "before_action" ? "Wait before action" : "Wait after action") + " — " + authored.fields.duration_ms + " ms";
    if (authored.kind === "display_assertion") return "Assert " + authored.fields.display + "." + authored.fields.element + " " + authored.fields.operator + " " + authored.fields.expected;
    return authored.kind.replace(/_/g, " ");
  }

  function extractCardSource(card) {
    var source = workspace.document.visual_stale ? workspace.document.last_valid_text : workspace.document.text;
    var lines = source.replace(/\r\n/g, "\n").split("\n");
    return lines.slice(card.range.start_line - 1, card.range.end_line).join("\n");
  }

  function renderConstructs(constructs) {
    var lines = [];
    constructs.forEach(function (construct) { renderConstruct(construct, 0, lines); });
    return lines.join("\n");
  }

  function renderConstruct(construct, depth, lines) {
    var indent = new Array(depth + 1).join("  ");
    lines.push(indent + "<" + construct.tag + ' id="' + construct.id + '">');
    (construct.fields || []).forEach(function (field) { lines.push(indent + "  <" + field.name + ">" + escapeXML(field.value) + "</" + field.name + ">"); });
    if (construct.slots && construct.slots.length) {
      construct.slots.forEach(function (slot) { (slot.children || []).forEach(function (child) { renderConstruct(child, depth + 1, lines); }); });
    } else {
      (construct.children || []).forEach(function (child) { renderConstruct(child, depth + 1, lines); });
    }
    lines.push(indent + "</" + construct.tag + ">");
  }

  function renderStructuredTarget(constructs) {
    function one(construct) {
      var fields=(construct.fields||[]).map(function(f){return '<li class="tree-field">'+escapeHTML(f.name)+' = <strong>'+escapeHTML(f.value)+'</strong></li>';}).join('');
      var slots=(construct.slots||[]).map(function(slot){return '<li class="tree-slot"><span>slot: '+escapeHTML(slot.name)+'</span><ul>'+(slot.children||[]).map(one).join('')+'</ul></li>';}).join('');
      return '<li class="tree-construct"><strong>'+escapeHTML(construct.type)+'</strong><small>'+escapeHTML(construct.id)+'</small><ul>'+fields+slots+'</ul></li>';
    }
    return '<ul class="target-tree-root">'+(constructs||[]).map(one).join('')+'</ul>';
  }

  function renderCodeLines(xml, range) {
    var lines=String(xml||'').replace(/\r\n/g,'\n').split('\n');
    return '<div class="code-lines">'+lines.map(function(line,index){var n=index+1;var active=range&&n>=range.start_line&&n<=range.end_line;return '<div class="code-line'+(active?' highlighted':'')+'" data-target-line="'+n+'"><span>'+n+'</span><code>'+escapeHTML(line)+'</code></div>';}).join('')+'</div>';
  }

  function findGeneratedRange(xml, generatedId) {
    if(!generatedId) return null;
    var lines=String(xml||'').replace(/\r\n/g,'\n').split('\n'); var start=-1, tag='';
    for(var i=0;i<lines.length;i++){if(lines[i].indexOf('id="'+generatedId+'"')>=0){start=i+1;var m=lines[i].match(/<([A-Za-z0-9_:-]+)/);tag=m?m[1]:'';break;}}
    if(start<0) return null;
    for(var j=start;j<lines.length;j++){if(tag&&lines[j].indexOf('</'+tag+'>')>=0)return {start_line:start,end_line:j+1};}
    return {start_line:start,end_line:start};
  }

  function findFieldRange(xml, generatedId, fieldName) {
    var construct=findGeneratedRange(xml,generatedId); if(!construct)return null;
    var lines=String(xml||'').replace(/\r\n/g,'\n').split('\n');
    for(var i=construct.start_line-1;i<construct.end_line;i++){if(lines[i].indexOf('<'+fieldName+'>')>=0)return {start_line:i+1,end_line:i+1};}
    return construct;
  }

  function findTraceAtRenderedLine(xml, lineNumber, traces) {
    var best=null, size=999999;
    (traces||[]).forEach(function(trace){var range=findGeneratedRange(xml,trace.generated_id);if(range&&lineNumber>=range.start_line&&lineNumber<=range.end_line){var current=range.end_line-range.start_line;if(current<size){best=trace;size=current;}}});
    return best;
  }

  function normalizedMaturity(value) { return value || "approved"; }

  function escapeHTML(value) {
    return String(value == null ? "" : value).replace(/[&<>\"]/g, function (character) {
      return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[character];
    });
  }
  function escapeAttribute(value) { return escapeHTML(value).replace(/'/g, "&#39;"); }
  function escapeXML(value) { return escapeHTML(value); }
}());
