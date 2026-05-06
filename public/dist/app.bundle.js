(() => {
  // public/app.js
  var FIELD_TYPES = [
    "Autocomplete",
    "Attach",
    "Attach Image",
    "Barcode",
    "Button",
    "Check",
    "Code",
    "Color",
    "Column Break",
    "Currency",
    "Data",
    "Date",
    "Datetime",
    "Duration",
    "Dynamic Link",
    "Float",
    "Fold",
    "Geolocation",
    "Heading",
    "HTML",
    "HTML Editor",
    "Icon",
    "Image",
    "Int",
    "JSON",
    "Link",
    "Long Text",
    "Markdown Editor",
    "Password",
    "Percent",
    "Phone",
    "Read Only",
    "Rating",
    "Section Break",
    "Select",
    "Signature",
    "Small Text",
    "Tab Break",
    "Table",
    "Table MultiSelect",
    "Text",
    "Text Editor",
    "Time"
  ];
  var COLOR_OPTIONS = ["Blue", "Cyan", "Gray", "Green", "Light Blue", "Orange", "Pink", "Purple", "Red", "Yellow"];
  var TABS = ["general", "fields", "actions", "links", "permissions", "states", "migration", "json"];
  var FIELDNAME_OPTIONAL_TYPES = /* @__PURE__ */ new Set(["Section Break", "Column Break", "Tab Break", "HTML", "Heading", "Fold"]);
  var OPTION_TYPES = /* @__PURE__ */ new Set(["Link", "Table", "Table MultiSelect", "Dynamic Link"]);
  var INDEXED_COLLECTIONS = ["fields", "actions", "links", "permissions", "states"];
  var LAYOUT_TYPES = /* @__PURE__ */ new Set(["Section Break", "Column Break", "Tab Break", "HTML", "Button", "Heading", "Fold", "Image", "Read Only"]);
  var NUMERIC_TYPES = /* @__PURE__ */ new Set(["Int", "Float", "Currency", "Percent"]);
  var ATTACH_TYPES = /* @__PURE__ */ new Set(["Attach", "Attach Image"]);
  var TABLE_TYPES = /* @__PURE__ */ new Set(["Table", "Table MultiSelect"]);
  var LINK_TYPES = /* @__PURE__ */ new Set(["Link", "Dynamic Link"]);
  var RESERVED_FIELDS = /* @__PURE__ */ new Set([
    "name",
    "owner",
    "creation",
    "modified",
    "modified_by",
    "docstatus",
    "idx",
    "parent",
    "parentfield",
    "parenttype"
  ]);
  var labelManuallySet = false;
  var tableNameManuallySet = false;
  function generateTabTableName(doctypeName) {
    return "tab" + (doctypeName || "");
  }
  function getDocTypeBadge(doc) {
    if (doc.is_core) return { label: "Core", cls: "badge-muted" };
    if (doc.is_child_table) return { label: "Child Table", cls: "badge-purple" };
    if (doc.is_single) return { label: "Single", cls: "badge-cyan" };
    if (doc.is_submittable) return { label: "Submittable", cls: "badge-orange" };
    if (doc.is_tree) return { label: "Tree", cls: "badge-teal" };
    return { label: "Normal", cls: "badge-green" };
  }
  var DEFAULT_STATES = [
    { title: "Draft", color: "Gray", custom: false },
    { title: "Submitted", color: "Green", custom: false },
    { title: "Cancelled", color: "Red", custom: false }
  ];
  var allDocTypes = [];
  var allModules = [];
  var activeDocType = "";
  var appMode = "doctypes";
  var activeTab = "general";
  var currentDoc = createEmptyDocType();
  var selectedModuleSlug = "";
  var currentModule = createEmptyModule();
  var selectedFieldIndex = -1;
  var selectedContext = { type: "doctype", index: -1 };
  var dragFieldIndex = -1;
  var jsonDirty = false;
  var lastSaveMessage = "Ready";
  var lastSaveType = "info";
  var lastJsonPath = "";
  var migrationPlan = null;
  var migrationApplied = [];
  function createEmptyModule() {
    return {
      slug: "",
      name: "",
      label: "",
      description: "",
      version: "0.0.1",
      is_core: false,
      enabled: true,
      path: "",
      module_json_path: "",
      doctype_count: 0
    };
  }
  function createEmptyDocType() {
    const selectedModule = allModules.find((m) => m.slug === selectedModuleSlug);
    const moduleName = selectedModule?.name || "Core";
    return {
      name: "",
      module: moduleName,
      label: "",
      table_name: "",
      is_core: false,
      is_single: false,
      is_submittable: false,
      is_tree: false,
      is_child_table: false,
      allow_import: true,
      allow_export: true,
      track_changes: true,
      controller: "",
      route: "",
      naming_rule: "field:name",
      fields: [],
      actions: [],
      links: [],
      permissions: [],
      states: []
    };
  }
  function el(id) {
    return document.getElementById(id);
  }
  function on(id, eventName, handler) {
    const target = el(id);
    if (target) {
      target.addEventListener(eventName, handler);
    }
  }
  function escapeHTML(value) {
    return String(value ?? "").replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;").replaceAll("'", "&#39;");
  }
  function slugify(value) {
    return String(value || "").trim().toLowerCase().replace(/[^a-z0-9]+/g, "_").replace(/^_+|_+$/g, "");
  }
  function labelize(value) {
    return String(value || "").replaceAll("_", " ").replace(/\b\w/g, (char) => char.toUpperCase());
  }
  function ensureArrays() {
    INDEXED_COLLECTIONS.forEach((key) => {
      currentDoc[key] = Array.isArray(currentDoc[key]) ? currentDoc[key] : [];
    });
  }
  function recalcIndexes() {
    ensureArrays();
    INDEXED_COLLECTIONS.forEach((key) => {
      currentDoc[key].forEach((item, index) => {
        item.idx = index + 1;
      });
    });
  }
  function setStatus(message, type = "info") {
    lastSaveMessage = message;
    lastSaveType = type;
    const status = el("saveStatus");
    if (status) {
      status.textContent = message;
      status.className = `status-pill status-${type}`;
    }
  }
  function markChanged(message = "Unsaved changes") {
    recalcIndexes();
    migrationPlan = null;
    migrationApplied = [];
    if (!jsonDirty || activeTab !== "json") {
      syncJsonEditorFromState();
    }
    setStatus(message, "info");
    renderLayout();
  }
  async function apiGet(url) {
    const res = await fetch(url);
    const ct = res.headers.get("content-type") || "";
    if (!ct.includes("application/json")) {
      const text = await res.text();
      throw new Error(`API returned non-JSON response (${res.status}): ${text.slice(0, 200)}`);
    }
    const data = await res.json();
    if (!res.ok) {
      throw new Error(data.error || `Request failed (${res.status})`);
    }
    return data;
  }
  async function apiPost(url, body) {
    const res = await fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body)
    });
    const ct = res.headers.get("content-type") || "";
    if (!ct.includes("application/json")) {
      const text = await res.text();
      throw new Error(`API returned non-JSON response (${res.status}): ${text.slice(0, 200)}`);
    }
    const data = await res.json();
    if (!res.ok) {
      throw new Error(data.error || `Request failed (${res.status})`);
    }
    return data;
  }
  async function loadDocTypes() {
    setStatus("Loading DocTypes...", "info");
    try {
      const result = await apiGet("/api/core/doctypes");
      allDocTypes = result.data || [];
      renderSidebar();
      setStatus("Ready", "success");
    } catch (err) {
      console.error(err);
      allDocTypes = [];
      setStatus("Could not load DocTypes", "error");
      renderSidebar(`<div class="empty-state">${escapeHTML(err.message)}</div>`);
    }
  }
  async function loadModules() {
    try {
      const result = await apiGet("/api/core/modules");
      allModules = result.data || [];
      if (!selectedModuleSlug && allModules.length) {
        selectedModuleSlug = allModules[0].slug;
      }
      if (!currentModule.name && selectedModuleSlug) {
        const selected = allModules.find((module) => module.slug === selectedModuleSlug);
        currentModule = selected ? { ...createEmptyModule(), ...selected } : createEmptyModule();
      }
      renderLayout();
    } catch (err) {
      console.error(err);
      setStatus("Could not load modules", "error");
    }
  }
  async function loadModule(slug) {
    selectedModuleSlug = slug;
    appMode = "modules";
    setStatus("Loading module...", "info");
    try {
      const result = await apiGet(`/api/core/modules/${encodeURIComponent(slug)}`);
      currentModule = { ...createEmptyModule(), ...result.data || {} };
      setStatus("Module loaded", "success");
      renderLayout();
    } catch (err) {
      console.error(err);
      setStatus("Module load failed", "error");
    }
  }
  async function loadDocType(name) {
    activeDocType = name;
    selectedFieldIndex = -1;
    selectedContext = { type: "doctype", index: -1 };
    migrationPlan = null;
    migrationApplied = [];
    setStatus("Loading DocType...", "info");
    try {
      const encodedName = encodeURIComponent(name);
      const [docResult, fieldsResult, actionsResult, linksResult, permissionsResult, statesResult] = await Promise.all([
        apiGet(`/api/core/doctypes/${encodedName}`),
        apiGet(`/api/core/doctypes/${encodedName}/fields`),
        apiGet(`/api/core/doctypes/${encodedName}/actions`),
        apiGet(`/api/core/doctypes/${encodedName}/links`),
        apiGet(`/api/core/doctypes/${encodedName}/permissions`),
        apiGet(`/api/core/doctypes/${encodedName}/states`)
      ]);
      const doc = docResult.data || {};
      currentDoc = {
        ...createEmptyDocType(),
        name: doc.name || "",
        module: doc.module || "Core",
        label: doc.label || doc.name || "",
        table_name: doc.table_name || "",
        is_core: !!doc.is_core,
        is_single: !!doc.is_single,
        is_submittable: !!doc.is_submittable,
        is_tree: !!doc.is_tree,
        is_child_table: !!doc.is_child_table,
        allow_import: !!doc.allow_import,
        allow_export: !!doc.allow_export,
        track_changes: !!doc.track_changes,
        controller: doc.controller || "",
        route: doc.route || "",
        naming_rule: doc.naming_rule || "autoname",
        fields: fieldsResult.data || [],
        actions: actionsResult.data || [],
        links: linksResult.data || [],
        permissions: permissionsResult.data || [],
        states: statesResult.data || []
      };
      jsonDirty = false;
      labelManuallySet = true;
      tableNameManuallySet = true;
      recalcIndexes();
      syncJsonEditorFromState();
      renderLayout();
      setStatus("Loaded", "success");
    } catch (err) {
      console.error(err);
      setStatus("Load failed", "error");
    }
  }
  function renderLayout() {
    recalcIndexes();
    const isModuleMode = appMode === "modules";
    const title = isModuleMode ? currentModule.label || currentModule.name || "Module Builder" : currentDoc.label || currentDoc.name || "New DocType";
    const subtitle = isModuleMode ? `${currentModule.slug || "Unsaved"} - ${currentModule.version || "0.0.1"} - ${currentModule.path || "No Path"}` : `${currentDoc.name || "Unsaved"} - ${currentDoc.module || "No Module"} - ${currentDoc.table_name || "No Table"}`;
    document.title = `${title} - First Brick`;
    const app = el("app");
    app.innerHTML = `
    <div class="desk-shell">
      <aside id="sidebar" class="sidebar"></aside>
      <main class="desk-main">
        <header class="topbar">
          <div class="awesome-bar">
            <input id="globalSearch" class="control" type="search" placeholder="Search DocTypes, fields, or metadata" />
          </div>
          <div class="status-stack">
            <span id="saveStatus" class="status-pill status-${escapeHTML(lastSaveType)}">${escapeHTML(lastSaveMessage)}</span>
          </div>
        </header>
        <div class="content">
          <div class="breadcrumb">Desk / ${isModuleMode ? "Module Builder" : "DocType Builder"}</div>
          <div class="page-head">
            <div class="page-title">
              <h2>${escapeHTML(title)}</h2>
              <p class="page-kicker">${escapeHTML(subtitle)}</p>
            </div>
            <div class="page-actions">
              <button id="reloadBtn" class="btn btn-secondary">Reload</button>
              ${isModuleMode ? `<button id="syncModuleBtn" class="btn btn-secondary">Sync Module</button><button id="saveModuleBtn" class="btn btn-primary">Save Module</button>` : `<button id="jsonBtn" class="btn btn-secondary">JSON</button><button id="saveBtn" class="btn btn-primary">Save + Sync</button>`}
            </div>
          </div>
          <div class="workspace">
            <section class="main-card">
              <nav id="tabs" class="tabbar" aria-label="DocType builder sections"></nav>
              <div id="activePanel" class="tab-panel"></div>
            </section>
            <aside id="contextPanel" class="context-panel"></aside>
          </div>
        </div>
      </main>
    </div>
  `;
    renderSidebar();
    if (isModuleMode) {
      el("tabs").innerHTML = `<button class="tab-btn active" type="button">Module</button>`;
      renderModuleBuilder();
    } else {
      renderTabs();
      renderActiveTab();
    }
    renderContextPanel();
    bindShellEvents();
  }
  function renderSidebar(fallbackHtml = "") {
    const sidebar = el("sidebar");
    if (!sidebar) {
      return;
    }
    const query = el("doctypeSearch")?.value || "";
    const selectedModule = allModules.find((module) => module.slug === selectedModuleSlug);
    const selectedModuleName = selectedModule?.name || "";
    const filtered = allDocTypes.filter((dt) => {
      const matchesQuery = `${dt.name} ${dt.label} ${dt.module}`.toLowerCase().includes(query.trim().toLowerCase());
      const matchesModule = !selectedModuleName || dt.module === selectedModuleName;
      return matchesQuery && matchesModule;
    });
    const grouped = filtered.reduce((groups, dt) => {
      const module = dt.module || "Other";
      groups[module] = groups[module] || [];
      groups[module].push(dt);
      return groups;
    }, {});
    sidebar.innerHTML = `
    <div class="brand">
      <div class="brand-mark">FB</div>
      <div>
        <h1>First Brick</h1>
        <p>DocType Builder</p>
      </div>
    </div>
    <div class="sidebar-actions">
      <div class="mode-switch">
        <button id="doctypeModeBtn" class="btn ${appMode === "doctypes" ? "btn-soft" : "btn-secondary"}" type="button">DocTypes</button>
        <button id="moduleModeBtn" class="btn ${appMode === "modules" ? "btn-soft" : "btn-secondary"}" type="button">Modules</button>
      </div>
      <button id="newModuleBtn" class="btn btn-secondary full-width">+ New Module</button>
      <button id="newDoctypeBtn" class="btn btn-primary full-width">+ New DocType</button>
      <input id="doctypeSearch" class="sidebar-search" type="search" placeholder="Search DocTypes" value="${escapeHTML(query)}" />
    </div>
    <div class="sidebar-header">
      <span class="sidebar-title">Modules</span>
      <button id="refreshModulesBtn" class="btn btn-link">Refresh</button>
    </div>
    <div class="module-list">
      ${renderModuleList()}
    </div>
    <div class="sidebar-header">
      <span class="sidebar-title">DocTypes</span>
      <button id="refreshBtn" class="btn btn-link">Refresh</button>
    </div>
    <div class="sidebar-meta">${filtered.length} shown \xB7 ${allDocTypes.length} total</div>
    <div id="doctypeList" class="doctype-list">
      ${fallbackHtml || renderGroupedDocTypes(grouped)}
    </div>
  `;
    on("doctypeModeBtn", "click", () => {
      appMode = "doctypes";
      renderLayout();
    });
    on("moduleModeBtn", "click", () => {
      appMode = "modules";
      if (selectedModuleSlug) {
        const selected = allModules.find((module) => module.slug === selectedModuleSlug);
        currentModule = selected ? { ...createEmptyModule(), ...selected } : currentModule;
      }
      renderLayout();
    });
    on("doctypeSearch", "input", () => renderSidebar());
    on("refreshModulesBtn", "click", loadModules);
    on("refreshBtn", "click", loadDocTypes);
    on("newModuleBtn", "click", createNewModuleTemplate);
    on("newDoctypeBtn", "click", createNewDocTypeTemplate);
    sidebar.querySelectorAll("[data-module]").forEach((button) => {
      button.addEventListener("click", () => {
        selectedModuleSlug = button.dataset.module;
        if (appMode === "modules") {
          loadModule(selectedModuleSlug);
        } else {
          renderLayout();
        }
      });
    });
    sidebar.querySelectorAll("[data-doctype]").forEach((button) => {
      button.addEventListener("click", () => loadDocType(button.dataset.doctype));
    });
  }
  function renderGroupedDocTypes(grouped) {
    const modules = Object.keys(grouped).sort();
    if (!modules.length) {
      return `<div class="empty-state">No DocTypes found.</div>`;
    }
    return modules.map((module) => `
    <div class="module-group">
      <div class="module-title">${escapeHTML(module)}</div>
      ${grouped[module].map((dt) => `
        <button class="docitem ${dt.name === activeDocType ? "active" : ""}" data-doctype="${escapeHTML(dt.name)}">
          <strong>${escapeHTML(dt.label || dt.name)}</strong>
          <small>${escapeHTML(dt.name)} \xB7 ${escapeHTML(dt.table_name || "")}</small>
        </button>
      `).join("")}
    </div>
  `).join("");
  }
  function renderModuleList() {
    if (!allModules.length) {
      return `<div class="empty-state">No modules found.</div>`;
    }
    return allModules.map((module) => `
    <button class="docitem ${module.slug === selectedModuleSlug ? "active" : ""}" data-module="${escapeHTML(module.slug)}" type="button">
      <strong>${escapeHTML(module.label || module.name)}</strong>
      <small>${escapeHTML(module.slug)} - ${escapeHTML(module.version || "0.0.1")} - ${module.doctype_count || 0} DocTypes</small>
    </button>
  `).join("");
  }
  function renderTabs() {
    el("tabs").innerHTML = TABS.map((tab) => `
    <button class="tab-btn ${activeTab === tab ? "active" : ""}" data-tab="${tab}">${tab === "json" ? "JSON" : labelize(tab)}</button>
  `).join("");
    el("tabs").querySelectorAll("[data-tab]").forEach((button) => {
      button.addEventListener("click", () => {
        activeTab = button.dataset.tab;
        if (activeTab === "json") {
          syncJsonEditorFromState(true);
        }
        renderLayout();
      });
    });
  }
  function renderActiveTab() {
    const renderers = {
      general: renderGeneralTab,
      fields: renderFieldsTab,
      actions: renderActionsTab,
      links: renderLinksTab,
      permissions: renderPermissionsTab,
      states: renderStatesTab,
      migration: renderMigrationTab,
      json: renderJsonTab
    };
    renderers[activeTab]();
  }
  function renderGeneralTab() {
    const badge = getDocTypeBadge(currentDoc);
    const isChild = !!currentDoc.is_child_table;
    const isSingle = !!currentDoc.is_single;
    const isSubmittable = !!currentDoc.is_submittable;
    const isTree = !!currentDoc.is_tree;
    const isCore = !!currentDoc.is_core;
    const modules = allModules.length ? `<div class="form-field"><label>Module</label><select class="control" data-key="module">${allModules.map((m) => `<option value="${escapeHTML(m.name)}" ${m.name === currentDoc.module ? "selected" : ""}>${escapeHTML(m.label || m.name)}</option>`).join("")}</select></div>` : inputHTML("Module", "module", currentDoc.module);
    const warnings = [];
    if (isCore) warnings.push({ cls: "warn", text: "This is a Core DocType. Some internal properties are protected." });
    if (isChild) warnings.push({ cls: "info", text: "Child Table \u2014 this DocType appears as an editable grid inside parent forms." });
    if (isSingle) warnings.push({ cls: "info", text: "Single DocType \u2014 stores one configuration record, not list records." });
    if (isSubmittable) warnings.push({ cls: "info", text: "Submittable \u2014 documents follow Draft \u2192 Submitted \u2192 Cancelled lifecycle." });
    if (isTree) warnings.push({ cls: "info", text: "Tree \u2014 records can have parent/child hierarchy using a parent link field." });
    const warningHTML = warnings.map((w) => `<div class="mode-warning mode-warning-${w.cls}">${escapeHTML(w.text)}</div>`).join("");
    el("activePanel").innerHTML = `
    ${warningHTML ? `<div class="mode-warnings">${warningHTML}</div>` : ""}
    <div class="form-section">
      <div class="section-head">
        <h3>DocType Name</h3>
        <span class="badge ${badge.cls}">${escapeHTML(badge.label)}</span>
      </div>
      <div class="form-grid two">
        <div class="form-field">
          <label>DocType Name <span class="req">*</span></label>
          <input class="control" data-key="name" type="text" value="${escapeHTML(currentDoc.name)}" placeholder="e.g. Item Category" />
        </div>
        ${modules}
      </div>
    </div>
    <div class="form-section">
      <div class="section-head collapsible-head" id="advNamingToggle">
        <h3>Advanced Naming</h3>
        <span class="collapse-arrow" id="advNamingArrow">\u25BE</span>
      </div>
      <div id="advNamingBody" class="collapsible-body">
        <div class="form-grid">
          <div class="form-field">
            <label>Label</label>
            <input class="control" data-key="label" id="labelField" type="text" value="${escapeHTML(currentDoc.label || currentDoc.name)}" />
          </div>
          <div class="form-field">
            <label>Table Name</label>
            <input class="control" data-key="table_name" id="tableNameField" type="text" value="${escapeHTML(currentDoc.table_name || generateTabTableName(currentDoc.name))}" />
            <small class="field-hint">Auto: ${escapeHTML(generateTabTableName(currentDoc.name || "DocType Name"))}</small>
          </div>
          ${isSingle ? "" : `
            <div class="form-field">
              ${selectHTML("Naming Rule", "naming_rule", currentDoc.naming_rule, ["autoname", "field:name", "series", "manual"])}
              <small class="field-hint">
                <strong>autoname</strong> \u2014 backend generates a unique ID \xB7
                <strong>field:name</strong> \u2014 a field value becomes the document name \xB7
                <strong>manual</strong> \u2014 user enters the name explicitly
              </small>
            </div>
          `}
          ${isChild ? "" : inputHTML("Route", "route", currentDoc.route)}
          ${inputHTML("Controller", "controller", currentDoc.controller)}
        </div>
      </div>
    </div>
    <div class="form-section">
      <h3>Behavior</h3>
      <div class="check-grid">
        ${isChild ? `<div class="check-field muted" title="Child tables cannot be Single"><input type="checkbox" disabled /><span>Single</span></div>` : checkboxHTML("Single", "is_single", isSingle)}
        ${isSingle || isChild ? `<div class="check-field muted" title="Not applicable"><input type="checkbox" disabled /><span>Submittable</span></div>` : checkboxHTML("Submittable", "is_submittable", isSubmittable)}
        ${isChild ? `<div class="check-field muted" title="Child tables cannot be Tree"><input type="checkbox" disabled /><span>Tree</span></div>` : checkboxHTML("Tree", "is_tree", isTree)}
        ${checkboxHTML("Child Table", "is_child_table", isChild)}
        ${isSingle || isChild ? "" : checkboxHTML("Allow Import", "allow_import", currentDoc.allow_import)}
        ${checkboxHTML("Allow Export", "allow_export", currentDoc.allow_export)}
        ${checkboxHTML("Track Changes", "track_changes", currentDoc.track_changes)}
      </div>
      ${isTree ? `
        <div class="tree-actions" style="margin-top:10px">
          ${currentDoc.fields.some((f) => f.fieldname && f.fieldname.startsWith("parent_")) ? "" : `<button id="addParentFieldBtn" class="btn btn-secondary">+ Add Parent Field</button>`}
        </div>
      ` : ""}
      ${isSubmittable ? `<div class="mode-hint">Submittable documents use states (Draft/Submitted/Cancelled). <button id="addDefaultStatesBtn" class="btn btn-link">Add default states</button></div>` : ""}
    </div>
    <div class="form-section">
      <h3>Summary</h3>
      <div class="preview-summary">
        ${metric("Fields", currentDoc.fields.length)}
        ${metric("Actions", currentDoc.actions.length)}
        ${metric("Links", currentDoc.links.length)}
        ${metric("Permissions", currentDoc.permissions.length)}
        ${metric("States", currentDoc.states.length)}
      </div>
    </div>
  `;
    bindDocControls();
    bindAdvancedNamingToggle();
    on("addParentFieldBtn", "click", addParentField);
    on("addDefaultStatesBtn", "click", () => {
      currentDoc.states = DEFAULT_STATES.map((s, i) => ({ ...s, idx: i + 1 }));
      markChanged("Default states added");
    });
  }
  function renderModuleBuilder() {
    const isNew = !currentModule.slug;
    el("activePanel").innerHTML = `
    <div class="form-section">
      <h3>Module</h3>
      <div class="form-grid">
        ${moduleInputHTML("Label <span class='req'>*</span>", "label", currentModule.label)}
        ${moduleInputHTML("Version", "version", currentModule.version || "0.0.1")}
        ${moduleTextareaHTML("Description", "description", currentModule.description)}
      </div>
      <div class="check-grid">
        ${moduleCheckboxHTML("Core Module", "is_core", currentModule.is_core)}
        ${moduleCheckboxHTML("Enabled", "enabled", currentModule.enabled !== false)}
      </div>
    </div>
    <div class="form-section">
      <div class="section-head collapsible-head" id="modAdvToggle">
        <h3>System Fields</h3>
        <span class="collapse-arrow" id="modAdvArrow">\u25B8</span>
      </div>
      <div id="modAdvBody" class="collapsible-body collapsed">
        <div class="form-grid">
          ${moduleInputHTML("Name (system)", "name", currentModule.name)}
          ${moduleInputHTML("Slug (auto)", "slug", currentModule.slug)}
        </div>
        <div class="mode-hint">Name and slug are auto-derived from Label and cannot be changed after creation.</div>
      </div>
    </div>
    <div class="form-section">
      <h3>Files</h3>
      <div class="preview-summary">
        ${metric("DocTypes", currentModule.doctype_count || 0)}
        ${metric("Slug", currentModule.slug || "new")}
      </div>
      ${currentModule.path ? `<div class="context-line"><span>Module Path</span><strong>${escapeHTML(currentModule.path)}</strong></div>` : ""}
      ${currentModule.module_json_path ? `<div class="context-line"><span>module.json</span><strong>${escapeHTML(currentModule.module_json_path)}</strong></div>` : ""}
      ${isNew ? `<div class="mode-hint">Save the module to create files on disk.</div>` : ""}
    </div>
  `;
    bindModuleControls();
    const toggle = el("modAdvToggle");
    const body = el("modAdvBody");
    const arrow = el("modAdvArrow");
    if (toggle && body) {
      toggle.addEventListener("click", () => {
        body.classList.toggle("collapsed");
        if (arrow) arrow.textContent = body.classList.contains("collapsed") ? "\u25B8" : "\u25BE";
      });
    }
  }
  function moduleInputHTML(label, key, value, type = "text") {
    return `<div class="form-field"><label>${label}</label><input class="control" data-module-key="${key}" type="${type}" value="${escapeHTML(value ?? "")}" /></div>`;
  }
  function moduleTextareaHTML(label, key, value) {
    return `<div class="form-field"><label>${label}</label><textarea class="control" data-module-key="${key}" rows="4">${escapeHTML(value ?? "")}</textarea></div>`;
  }
  function moduleCheckboxHTML(label, key, checked) {
    return `<label class="check-field"><input data-module-key="${key}" type="checkbox" ${checked ? "checked" : ""} /><span>${label}</span></label>`;
  }
  function renderFieldsTab() {
    ensureArrays();
    const field = currentDoc.fields[selectedFieldIndex];
    selectedContext = field ? { type: "field", index: selectedFieldIndex } : { type: "doctype", index: -1 };
    el("activePanel").innerHTML = `
    <div class="builder-grid">
      <div class="card">
        <div class="card-head">
          <h3>Fields (${currentDoc.fields.length})</h3>
          <div class="row-actions">
            <button id="addFieldBtn" class="btn btn-primary">Add Field</button>
            <button id="duplicateFieldBtn" class="btn btn-secondary" ${field ? "" : "disabled"}>Duplicate</button>
            <button id="deleteFieldBtn" class="btn btn-danger" ${field ? "" : "disabled"}>Delete</button>
          </div>
        </div>
        <div class="card-body">
          <div class="mode-hint" style="padding:8px 12px 4px">
            System fields (<em>name, owner, creation, modified, docstatus\u2026</em>) are reserved and automatically managed.
          </div>
          <div class="field-list">
            ${currentDoc.fields.length ? currentDoc.fields.map(renderFieldRow).join("") : `<div class="empty-state">No fields yet.</div>`}
          </div>
        </div>
      </div>
      <div class="card">
        <div class="card-head"><h3>Field Properties</h3></div>
        <div class="card-body">${field ? renderFieldEditor(field) : `<div class="empty-state">Select a field to edit properties.</div>`}</div>
      </div>
    </div>
  `;
    on("addFieldBtn", "click", addField);
    on("duplicateFieldBtn", "click", duplicateSelectedField);
    on("deleteFieldBtn", "click", deleteSelectedField);
    bindFieldRows();
    bindFieldEditor();
  }
  function renderFieldRow(field, index) {
    const badges = [
      `<span class="badge blue">${escapeHTML(field.fieldtype || "Data")}</span>`,
      field.required || field.reqd ? `<span class="badge red">Required</span>` : "",
      field.hidden ? `<span class="badge yellow">Hidden</span>` : "",
      field.in_list_view ? `<span class="badge green">List</span>` : ""
    ].join("");
    return `
    <div class="field-row ${index === selectedFieldIndex ? "selected" : ""}" draggable="true" data-index="${index}">
      <div class="drag-handle" title="Drag to reorder">::</div>
      <div class="field-main">
        <div class="field-title">${escapeHTML(field.label || field.fieldname || field.fieldtype || "Untitled")}</div>
        <div class="field-meta">${escapeHTML(field.fieldname || "(no fieldname)")} \xB7 idx ${index + 1}</div>
        <div class="badge-row">${badges}</div>
      </div>
      <div class="row-actions">
        <button class="btn btn-icon" data-move-field="-1" data-index="${index}" title="Move up">\u2191</button>
        <button class="btn btn-icon" data-move-field="1" data-index="${index}" title="Move down">\u2193</button>
      </div>
    </div>
  `;
  }
  function renderFieldEditor(field) {
    const ft = field.fieldtype || "Data";
    const isLayout = LAYOUT_TYPES.has(ft);
    const isSelect = ft === "Select";
    const isLink = LINK_TYPES.has(ft);
    const isTable = TABLE_TYPES.has(ft);
    const isNumeric = NUMERIC_TYPES.has(ft);
    const isAttach = ATTACH_TYPES.has(ft);
    const isData = ft === "Data";
    const showOptions = OPTION_TYPES.has(ft);
    const optionsField = isSelect ? fieldTextareaHTML("Options (one per line)", "options", field.options) : showOptions ? `${fieldInputHTML("Options (DocType)", "options", field.options, "text", "prominent")}${isLink ? `<div class="field-hint">Link target DocType name</div>` : ""}${fieldTextareaHTML("Link Filters", "link_filters", field.link_filters)}` : "";
    const dataFlags = isLayout ? "" : `
    <div class="form-section">
      <h3>Data Flags</h3>
      <div class="check-grid">
        ${fieldCheckboxHTML("Required", "reqd", field.reqd || field.required)}
        ${fieldCheckboxHTML("Hidden", "hidden", field.hidden)}
        ${fieldCheckboxHTML("Read Only", "read_only", field.read_only)}
        ${!isNumeric ? fieldCheckboxHTML("Unique", "unique", field.unique || field.unique_field) : ""}
        ${fieldCheckboxHTML("In List View", "in_list_view", field.in_list_view)}
        ${fieldCheckboxHTML("In Filter", "in_standard_filter", field.in_standard_filter)}
        ${fieldCheckboxHTML("Search Index", "search_index", field.search_index)}
        ${fieldCheckboxHTML("Bold", "bold", field.bold)}
        ${isData ? fieldCheckboxHTML("Translatable", "translatable", field.translatable) : ""}
        ${isAttach ? fieldCheckboxHTML("Public Attachment", "make_attachment_public", field.make_attachment_public) : ""}
        ${isNumeric ? fieldCheckboxHTML("Non Negative", "non_negative", field.non_negative) : ""}
        ${isLink ? fieldCheckboxHTML("Ignore Permissions", "ignore_user_permissions", field.ignore_user_permissions) : ""}
        ${isLink ? fieldCheckboxHTML("Remember Last Selected", "remember_last_selected_value", field.remember_last_selected_value) : ""}
        ${isTable ? fieldCheckboxHTML("Allow Bulk Edit", "allow_bulk_edit", field.allow_bulk_edit) : ""}
      </div>
    </div>
    <div class="form-section">
      <h3>Visibility / Conditions</h3>
      <div class="form-grid two">
        ${fieldInputHTML("Depends On", "depends_on", field.depends_on)}
        ${fieldInputHTML("Mandatory Depends On", "mandatory_depends_on", field.mandatory_depends_on)}
        ${fieldInputHTML("Read Only Depends On", "read_only_depends_on", field.read_only_depends_on)}
        ${fieldInputHTML("Fetch From", "fetch_from", field.fetch_from)}
        ${fieldInputHTML("Placeholder", "placeholder", field.placeholder)}
        ${fieldInputHTML("Perm Level", "permlevel", field.permlevel, "number")}
        ${isNumeric || isData ? fieldInputHTML("Length", "length", field.length, "number") : ""}
        ${isNumeric ? fieldInputHTML("Precision", "precision", field.precision) : ""}
        ${fieldCheckboxHTML("Quick Entry", "allow_in_quick_entry", field.allow_in_quick_entry)}
        ${fieldCheckboxHTML("Virtual", "is_virtual", field.is_virtual)}
      </div>
    </div>
  `;
    return `
    <div class="form-section">
      <h3>Basics</h3>
      <div class="form-grid two">
        ${fieldInputHTML("Label", "label", field.label)}
        ${fieldInputHTML("Fieldname", "fieldname", field.fieldname)}
        ${fieldSelectHTML("Fieldtype", "fieldtype", ft, FIELD_TYPES)}
        ${fieldInputHTML("Default", "default", field.default)}
        ${fieldInputHTML("Description", "description", field.description)}
      </div>
      ${optionsField ? `<div class="form-grid two" style="margin-top:10px">${optionsField}</div>` : ""}
    </div>
    ${dataFlags}
    <div class="form-section">
      <div class="section-head collapsible-head" id="advFieldToggle">
        <h3>Advanced Field Options</h3>
        <span class="collapse-arrow" id="advFieldArrow">\u25B8</span>
      </div>
      <div id="advFieldBody" class="collapsible-body collapsed">
        <div class="form-grid two">
          ${fieldInputHTML("Width", "width", field.width)}
          ${fieldInputHTML("Columns", "columns", field.columns, "number")}
          ${fieldCheckboxHTML("Collapsible", "collapsible", field.collapsible)}
          ${fieldCheckboxHTML("No Copy", "no_copy", field.no_copy)}
          ${fieldCheckboxHTML("Set Only Once", "set_only_once", field.set_only_once)}
          ${fieldCheckboxHTML("Allow On Submit", "allow_on_submit", field.allow_on_submit)}
          ${fieldCheckboxHTML("In Preview", "in_preview", field.in_preview)}
          ${fieldCheckboxHTML("Print Hide", "print_hide", field.print_hide)}
          ${fieldCheckboxHTML("Report Hide", "report_hide", field.report_hide)}
        </div>
      </div>
    </div>
  `;
  }
  function renderActionsTab() {
    renderCollectionTab("actions", "Actions", [
      ["action_name", "Action Name"],
      ["label", "Label"],
      ["action_type", "Action Type"],
      ["handler", "Handler"],
      ["route", "Route"],
      ["method", "Method"],
      ["permission", "Permission"],
      ["visible_when", "Visible When"],
      ["enabled", "Enabled", "checkbox"]
    ], () => ({ action_name: `action_${currentDoc.actions.length + 1}`, label: "New Action", action_type: "server", method: "POST", enabled: true }));
  }
  function renderLinksTab() {
    renderCollectionTab("links", "Links", [
      ["link_doctype", "Link DocType"],
      ["link_fieldname", "Link Fieldname"],
      ["parent_doctype", "Parent DocType"],
      ["table_fieldname", "Table Fieldname"],
      ["group", "Group"],
      ["hidden", "Hidden", "checkbox"],
      ["is_child_table", "Child Table", "checkbox"],
      ["custom", "Custom", "checkbox"]
    ], () => ({ link_doctype: "", link_fieldname: "" }));
  }
  function renderPermissionsTab() {
    const flags = ["if_owner", "read", "write", "create", "delete", "submit", "cancel", "amend", "report", "export", "import", "share", "print", "email", "select", "mask"];
    ensureArrays();
    el("activePanel").innerHTML = `
    <div class="card">
      <div class="card-head">
        <h3>Permissions (${currentDoc.permissions.length})</h3>
        <button id="add-permissions" class="btn btn-primary">Add Permission</button>
      </div>
      <div class="card-body grid-list">
        ${currentDoc.permissions.length ? currentDoc.permissions.map((perm, index) => `
          <div class="grid-row permissions" data-row="permissions" data-index="${index}">
            ${gridInput("permissions", index, "role", "Role", perm.role)}
            ${gridInput("permissions", index, "permlevel", "Perm Level", perm.permlevel, "number")}
            ${gridInput("permissions", index, "idx", "Idx", perm.idx, "number")}
            <div class="row-actions"><button class="btn btn-danger" data-delete-row="permissions" data-index="${index}">Delete</button></div>
            <div class="permission-flags check-grid">${flags.map((flag) => gridCheckbox("permissions", index, flag, labelize(flag), perm[flag])).join("")}</div>
          </div>
        `).join("") : `<div class="empty-state">No permissions yet.</div>`}
      </div>
    </div>
  `;
    on("add-permissions", "click", () => addCollectionRow("permissions", { role: "System Manager", permlevel: 0, read: true, write: true }));
    bindGridControls();
  }
  function renderStatesTab() {
    renderCollectionTab("states", "States", [
      ["title", "Title"],
      ["color", "Color", "select", COLOR_OPTIONS],
      ["custom", "Custom", "checkbox"]
    ], () => ({ title: "Draft", color: "Blue", custom: false }));
  }
  function renderJsonTab() {
    el("activePanel").innerHTML = `
    <div class="card">
      <div class="card-head">
        <h3>JSON</h3>
        <div class="row-actions">
          <button id="formatJsonBtn" class="btn btn-secondary">Format JSON</button>
          <button id="applyJsonBtn" class="btn btn-primary">Apply JSON to Builder</button>
        </div>
      </div>
      <div class="card-body"><textarea id="jsonEditor" spellcheck="false"></textarea></div>
    </div>
  `;
    syncJsonEditorFromState();
    on("jsonEditor", "input", () => {
      jsonDirty = true;
      setStatus("JSON editing", "info");
    });
    on("formatJsonBtn", "click", formatJson);
    on("applyJsonBtn", "click", applyJsonToState);
  }
  function renderMigrationTab() {
    const operations = migrationPlan?.operations || [];
    el("activePanel").innerHTML = `
    <div class="card">
      <div class="card-head">
        <div>
          <h3>Schema Migration</h3>
          <div class="field-meta">${escapeHTML(currentDoc.table_name || "No table")} \xB7 ${migrationPlan ? `${operations.length} operations planned` : "Preview before applying"}</div>
        </div>
        <div class="row-actions">
          <button id="previewMigrationBtn" class="btn btn-secondary">Preview Migration</button>
          <button id="applyMigrationBtn" class="btn btn-primary" ${migrationPlan ? "" : "disabled"}>Apply Migration</button>
        </div>
      </div>
      <div class="card-body">
        ${migrationPlan ? renderMigrationPlanTable(migrationPlan) : `<div class="empty-state">Preview a migration plan to compare DocType metadata with the physical PostgreSQL table.</div>`}
        ${migrationApplied.length ? `
          <div class="form-section">
            <h3>Applied Operations</h3>
            ${renderMigrationOperations(migrationApplied)}
          </div>
        ` : ""}
      </div>
    </div>
  `;
    on("previewMigrationBtn", "click", previewMigration);
    on("applyMigrationBtn", "click", applyMigration);
  }
  function renderMigrationPlanTable(plan) {
    return `
    <div class="form-section">
      <h3>${escapeHTML(plan.doctype)} \xB7 ${plan.exists ? "Existing table" : "New table"}</h3>
      ${plan.operations.length ? renderMigrationOperations(plan.operations) : `<div class="empty-state">No migration operations needed.</div>`}
    </div>
  `;
  }
  function renderMigrationOperations(operations) {
    return `
    <div class="migration-table">
      <div class="migration-row migration-head">
        <span>Action</span>
        <span>Table</span>
        <span>Column</span>
        <span>Fieldtype</span>
        <span>Message</span>
        <span>SQL</span>
      </div>
      ${operations.map((operation) => `
        <div class="migration-row ${operation.dangerous ? "dangerous" : ""}">
          <span><span class="badge ${migrationBadge(operation)}">${escapeHTML(operation.action)}</span></span>
          <span>${escapeHTML(operation.table || "")}</span>
          <span>${escapeHTML(operation.column || operation.fieldname || "")}</span>
          <span>${escapeHTML(operation.fieldtype || "")}</span>
          <span>${escapeHTML(operation.message || "")}${operation.dangerous ? " Dangerous" : ""}</span>
          <code>${escapeHTML(operation.sql || "")}</code>
        </div>
      `).join("")}
    </div>
  `;
  }
  function migrationBadge(operation) {
    if (operation.dangerous || operation.action === "warning") {
      return "yellow";
    }
    if (operation.action === "create_table" || operation.action === "add_column") {
      return "green";
    }
    if (operation.action === "skip_field") {
      return "";
    }
    return "blue";
  }
  function renderCollectionTab(collectionName, title, columns, factory) {
    ensureArrays();
    const collection = currentDoc[collectionName];
    el("activePanel").innerHTML = `
    <div class="card">
      <div class="card-head">
        <h3>${title} (${collection.length})</h3>
        <button id="add-${collectionName}" class="btn btn-primary">Add ${title.slice(0, -1)}</button>
      </div>
      <div class="card-body grid-list">
        ${collection.length ? collection.map((item, index) => `
          <div class="grid-row" style="--cols: ${Math.min(columns.length, 4)}" data-row="${collectionName}" data-index="${index}">
            ${columns.map((column) => renderGridControl(collectionName, index, column, item)).join("")}
            <div class="row-actions">
              <button class="btn btn-icon" data-move-row="${collectionName}" data-index="${index}" data-dir="-1" title="Move up">\u2191</button>
              <button class="btn btn-icon" data-move-row="${collectionName}" data-index="${index}" data-dir="1" title="Move down">\u2193</button>
              <button class="btn btn-danger" data-delete-row="${collectionName}" data-index="${index}">Delete</button>
            </div>
          </div>
        `).join("") : `<div class="empty-state">No ${title.toLowerCase()} yet.</div>`}
      </div>
    </div>
  `;
    on(`add-${collectionName}`, "click", () => addCollectionRow(collectionName, factory()));
    bindGridControls();
  }
  function renderContextPanel() {
    const messages = validateDocType(false);
    const selected = getSelectedContextItem();
    el("contextPanel").innerHTML = `
    <div class="context-section">
      <div class="context-title">
        <h3>Context</h3>
        <span class="badge blue">${escapeHTML(activeTab.toUpperCase())}</span>
      </div>
      ${contextLine("DocType", currentDoc.name || "Unsaved")}
      ${contextLine("Module", currentDoc.module || "None")}
      ${contextLine("Table", currentDoc.table_name || "None")}
      ${contextLine("Selected", selected.label)}
    </div>
    <div class="context-section">
      <h3>Selected Properties</h3>
      ${selected.html}
    </div>
    <div class="context-section">
      <h3>Validation</h3>
      <div class="validation-list">
        ${messages.length ? messages.map((msg) => `<div class="validation-item ${msg.type}">${escapeHTML(msg.text)}</div>`).join("") : `<div class="validation-item">No blocking validation messages.</div>`}
      </div>
    </div>
    <div class="context-section">
      <h3>Sync Status</h3>
      ${contextLine("State", jsonDirty ? "JSON has edits" : lastSaveMessage)}
      ${contextLine("JSON Path", lastJsonPath || "Not written in this session")}
      ${contextLine("Indexes", "Recalculated on save")}
      ${contextLine("Storage", "Database + JSON file")}
    </div>
  `;
  }
  function getSelectedContextItem() {
    if (activeTab === "fields" && currentDoc.fields[selectedFieldIndex]) {
      const field = currentDoc.fields[selectedFieldIndex];
      return {
        label: field.label || field.fieldname || "Field",
        html: [
          contextLine("Fieldname", field.fieldname || "None"),
          contextLine("Type", field.fieldtype || "Data"),
          contextLine("Required", field.required || field.reqd ? "Yes" : "No"),
          contextLine("List View", field.in_list_view ? "Yes" : "No")
        ].join("")
      };
    }
    return {
      label: currentDoc.label || currentDoc.name || "DocType",
      html: [
        contextLine("Fields", currentDoc.fields.length),
        contextLine("Actions", currentDoc.actions.length),
        contextLine("Links", currentDoc.links.length),
        contextLine("Permissions", currentDoc.permissions.length),
        contextLine("States", currentDoc.states.length)
      ].join("")
    };
  }
  function inputHTML(label, key, value, type = "text") {
    return `<div class="form-field"><label>${label}</label><input class="control" data-key="${key}" type="${type}" value="${escapeHTML(value ?? "")}" /></div>`;
  }
  function selectHTML(label, key, value, options) {
    return `<div class="form-field"><label>${label}</label><select class="control" data-key="${key}">${options.map((option) => `<option value="${escapeHTML(option)}" ${option === value ? "selected" : ""}>${escapeHTML(option)}</option>`).join("")}</select></div>`;
  }
  function checkboxHTML(label, key, checked) {
    return `<label class="check-field"><input data-key="${key}" type="checkbox" ${checked ? "checked" : ""} /><span>${label}</span></label>`;
  }
  function fieldInputHTML(label, key, value, type = "text", extra = "") {
    return `<div class="form-field ${extra}"><label>${label}</label><input class="control" data-field-key="${key}" type="${type}" value="${escapeHTML(value ?? "")}" /></div>`;
  }
  function fieldSelectHTML(label, key, value, options) {
    return `<div class="form-field"><label>${label}</label><select class="control" data-field-key="${key}">${options.map((option) => `<option value="${escapeHTML(option)}" ${option === value ? "selected" : ""}>${escapeHTML(option)}</option>`).join("")}</select></div>`;
  }
  function fieldTextareaHTML(label, key, value) {
    return `<div class="form-field"><label>${label}</label><textarea class="control" data-field-key="${key}" rows="4">${escapeHTML(value ?? "")}</textarea></div>`;
  }
  function fieldCheckboxHTML(label, key, checked) {
    return `<label class="check-field"><input data-field-key="${key}" type="checkbox" ${checked ? "checked" : ""} /><span>${label}</span></label>`;
  }
  function gridInput(collectionName, index, key, label, value, type = "text") {
    return `<div class="form-field"><label>${label}</label><input class="grid-input" data-grid="${collectionName}" data-index="${index}" data-key="${key}" type="${type}" value="${escapeHTML(value ?? "")}" /></div>`;
  }
  function gridCheckbox(collectionName, index, key, label, checked) {
    return `<label class="check-field"><input data-grid="${collectionName}" data-index="${index}" data-key="${key}" type="checkbox" ${checked ? "checked" : ""} /><span>${label}</span></label>`;
  }
  function renderGridControl(collectionName, index, column, item) {
    const [key, label, type = "text", options = []] = column;
    if (type === "checkbox") {
      return gridCheckbox(collectionName, index, key, label, item[key]);
    }
    if (type === "select") {
      return `<div class="form-field"><label>${label}</label><select class="grid-input" data-grid="${collectionName}" data-index="${index}" data-key="${key}">${options.map((option) => `<option value="${escapeHTML(option)}" ${option === item[key] ? "selected" : ""}>${escapeHTML(option)}</option>`).join("")}</select></div>`;
    }
    return gridInput(collectionName, index, key, label, item[key], type);
  }
  function metric(label, value) {
    return `<div class="metric"><strong>${escapeHTML(value)}</strong><span>${escapeHTML(label)}</span></div>`;
  }
  function contextLine(label, value) {
    return `<div class="context-line"><span>${escapeHTML(label)}</span><strong>${escapeHTML(value)}</strong></div>`;
  }
  function bindShellEvents() {
    on("saveBtn", "click", saveDocType);
    on("saveModuleBtn", "click", saveModule);
    on("syncModuleBtn", "click", syncModule);
    on("jsonBtn", "click", () => {
      activeTab = "json";
      syncJsonEditorFromState(true);
      renderLayout();
    });
    on("reloadBtn", "click", () => {
      if (appMode === "modules" && selectedModuleSlug) {
        loadModule(selectedModuleSlug);
      } else if (activeDocType) {
        loadDocType(activeDocType);
      } else {
        renderLayout();
      }
    });
    on("globalSearch", "input", (event) => {
      const q = event.target.value.trim().toLowerCase();
      if (!q) {
        return;
      }
      const hit = currentDoc.fields.findIndex((field) => `${field.label} ${field.fieldname} ${field.fieldtype}`.toLowerCase().includes(q));
      if (hit >= 0) {
        activeTab = "fields";
        selectedFieldIndex = hit;
        renderLayout();
      }
    });
  }
  function bindModuleControls() {
    document.querySelectorAll("[data-module-key]").forEach((control) => {
      control.addEventListener("input", () => {
        const key = control.dataset.moduleKey;
        currentModule[key] = control.type === "checkbox" ? control.checked : control.value;
        if (key === "label" && !currentModule.slug) {
          currentModule.name = control.value;
          currentModule.slug = slugify(control.value);
          const nameInput = document.querySelector("[data-module-key='name']");
          const slugInput = document.querySelector("[data-module-key='slug']");
          if (nameInput) nameInput.value = currentModule.name;
          if (slugInput) slugInput.value = currentModule.slug;
        }
        setStatus("Unsaved changes", "info");
      });
    });
  }
  async function saveModule() {
    const label = currentModule.label?.trim() || currentModule.name?.trim();
    if (!label) {
      alert("Module label is required.");
      return;
    }
    const name = currentModule.name?.trim() || label;
    const slug = currentModule.slug?.trim() || slugify(label);
    if (!/^[a-z][a-z0-9_]*$/.test(slug)) {
      alert("Module slug must use lowercase letters, numbers, and underscores, and cannot start with a number.");
      return;
    }
    if (!currentModule.version?.trim()) {
      currentModule.version = "0.0.1";
    }
    setStatus("Saving module...", "info");
    try {
      const result = await apiPost("/api/core/modules", {
        name,
        slug,
        label,
        description: currentModule.description || "",
        version: currentModule.version,
        is_core: !!currentModule.is_core,
        enabled: currentModule.enabled !== false
      });
      const saved = result.data || {};
      currentModule = { ...createEmptyModule(), ...saved };
      selectedModuleSlug = currentModule.slug;
      await loadModules();
      const savedPath = result.module_json_path || saved.path || "";
      setStatus(savedPath ? `Saved to disk \xB7 ${savedPath}` : "Module saved", "success");
      renderLayout();
    } catch (err) {
      console.error(err);
      setStatus("Module save failed", "error");
      alert(err.message);
    }
  }
  async function syncModule() {
    const slug = currentModule.slug?.trim() || selectedModuleSlug;
    if (!slug) {
      alert("Select or save a module before syncing.");
      return;
    }
    setStatus("Syncing module...", "info");
    try {
      const result = await apiPost(`/api/core/modules/${encodeURIComponent(slug)}/sync`, {});
      const synced = result.data || {};
      currentModule = { ...createEmptyModule(), ...synced };
      await loadModules();
      setStatus(`Synced: ${synced.doctype_count ?? 0} DocTypes`, "success");
      renderLayout();
    } catch (err) {
      console.error(err);
      setStatus("Module sync failed", "error");
      alert(err.message);
    }
  }
  function createNewModuleTemplate() {
    currentModule = {
      ...createEmptyModule(),
      name: "",
      slug: "",
      label: "",
      description: "",
      version: "0.0.1",
      is_core: false,
      enabled: true
    };
    selectedModuleSlug = "";
    appMode = "modules";
    setStatus("New module \u2014 enter a Label and click Save Module", "info");
    renderLayout();
  }
  function bindDocControls() {
    document.querySelectorAll("[data-key]").forEach((control) => {
      control.addEventListener("input", () => {
        const key = control.dataset.key;
        const val = control.type === "checkbox" ? control.checked : control.value;
        currentDoc[key] = val;
        if (key === "name") {
          if (!labelManuallySet) {
            currentDoc.label = val;
            const labelEl = el("labelField");
            if (labelEl) labelEl.value = val;
          }
          if (!tableNameManuallySet && !currentDoc.is_core) {
            currentDoc.table_name = generateTabTableName(val);
            const tnEl = el("tableNameField");
            if (tnEl) tnEl.value = currentDoc.table_name;
          }
          activeDocType = val;
        }
        if (key === "label") {
          labelManuallySet = true;
        }
        if (key === "table_name") {
          tableNameManuallySet = true;
        }
        if (key === "is_child_table" && val) {
          currentDoc.is_single = false;
          currentDoc.is_submittable = false;
          currentDoc.is_tree = false;
          currentDoc.route = "";
        }
        if (key === "is_single" && val) {
          currentDoc.is_child_table = false;
          currentDoc.is_submittable = false;
          currentDoc.is_tree = false;
        }
        if (key === "is_submittable" && val) {
          currentDoc.is_single = false;
          currentDoc.is_child_table = false;
          if (!currentDoc.states || currentDoc.states.length === 0) {
            currentDoc.states = DEFAULT_STATES.map((s, i) => ({ ...s, idx: i + 1 }));
          }
        }
        if (key === "is_tree" && val) {
          currentDoc.is_single = false;
          currentDoc.is_child_table = false;
        }
        markChanged();
      });
    });
  }
  function bindAdvancedNamingToggle() {
    const toggle = el("advNamingToggle");
    const body = el("advNamingBody");
    const arrow = el("advNamingArrow");
    if (!toggle || !body) return;
    body.classList.add("collapsed");
    if (arrow) arrow.textContent = "\u25B8";
    toggle.addEventListener("click", () => {
      body.classList.toggle("collapsed");
      if (arrow) arrow.textContent = body.classList.contains("collapsed") ? "\u25B8" : "\u25BE";
    });
  }
  function addParentField() {
    ensureArrays();
    const slug = slugify(currentDoc.name || "doctype");
    const fieldname = `parent_${slug}`;
    if (currentDoc.fields.some((f) => f.fieldname === fieldname)) {
      alert("Parent field already exists.");
      return;
    }
    currentDoc.fields.push({
      fieldname,
      label: `Parent ${currentDoc.name || "DocType"}`,
      fieldtype: "Link",
      options: currentDoc.name || "",
      idx: currentDoc.fields.length + 1
    });
    selectedFieldIndex = currentDoc.fields.length - 1;
    activeTab = "fields";
    markChanged("Parent field added");
  }
  function bindFieldRows() {
    document.querySelectorAll(".field-row").forEach((row) => {
      const index = Number(row.dataset.index);
      row.addEventListener("click", () => {
        selectedFieldIndex = index;
        renderLayout();
      });
      row.addEventListener("dragstart", () => {
        dragFieldIndex = index;
        row.classList.add("dragging");
      });
      row.addEventListener("dragend", () => row.classList.remove("dragging"));
      row.addEventListener("dragover", (event) => event.preventDefault());
      row.addEventListener("drop", (event) => {
        event.preventDefault();
        moveField(dragFieldIndex, index);
      });
    });
    document.querySelectorAll("[data-move-field]").forEach((button) => {
      button.addEventListener("click", (event) => {
        event.stopPropagation();
        moveField(Number(button.dataset.index), Number(button.dataset.index) + Number(button.dataset.moveField));
      });
    });
  }
  function bindFieldEditor() {
    document.querySelectorAll("[data-field-key]").forEach((control) => {
      control.addEventListener("input", () => updateSelectedField(control));
    });
    const advToggle = el("advFieldToggle");
    const advBody = el("advFieldBody");
    const advArrow = el("advFieldArrow");
    if (advToggle && advBody) {
      advToggle.addEventListener("click", () => {
        advBody.classList.toggle("collapsed");
        if (advArrow) advArrow.textContent = advBody.classList.contains("collapsed") ? "\u25B8" : "\u25BE";
      });
    }
  }
  function bindGridControls() {
    document.querySelectorAll("[data-grid]").forEach((control) => {
      control.addEventListener("input", () => {
        const collection = currentDoc[control.dataset.grid];
        const item = collection[Number(control.dataset.index)];
        const key = control.dataset.key;
        item[key] = control.type === "checkbox" ? control.checked : control.type === "number" ? Number(control.value || 0) : control.value;
        selectedContext = { type: control.dataset.grid, index: Number(control.dataset.index) };
        markChanged();
      });
    });
    document.querySelectorAll("[data-delete-row]").forEach((button) => {
      button.addEventListener("click", () => {
        currentDoc[button.dataset.deleteRow].splice(Number(button.dataset.index), 1);
        markChanged("Row deleted");
      });
    });
    document.querySelectorAll("[data-move-row]").forEach((button) => {
      button.addEventListener("click", () => {
        const collection = currentDoc[button.dataset.moveRow];
        const from = Number(button.dataset.index);
        const to = from + Number(button.dataset.dir);
        if (to < 0 || to >= collection.length) {
          return;
        }
        const [item] = collection.splice(from, 1);
        collection.splice(to, 0, item);
        markChanged("Rows reordered");
      });
    });
  }
  function addField() {
    ensureArrays();
    const next = currentDoc.fields.length + 1;
    currentDoc.fields.push({ fieldname: `field_${next}`, label: `Field ${next}`, fieldtype: "Data", idx: next });
    selectedFieldIndex = currentDoc.fields.length - 1;
    markChanged("Field added");
  }
  function duplicateSelectedField() {
    const source = currentDoc.fields[selectedFieldIndex];
    if (!source) {
      return;
    }
    const copy = JSON.parse(JSON.stringify(source));
    copy.label = `${copy.label || copy.fieldname || "Field"} Copy`;
    copy.fieldname = uniqueFieldname(`${slugify(copy.fieldname || copy.label || "field")}_copy`);
    currentDoc.fields.splice(selectedFieldIndex + 1, 0, copy);
    selectedFieldIndex += 1;
    markChanged("Field duplicated");
  }
  function deleteSelectedField() {
    if (selectedFieldIndex < 0) {
      return;
    }
    currentDoc.fields.splice(selectedFieldIndex, 1);
    selectedFieldIndex = Math.min(selectedFieldIndex, currentDoc.fields.length - 1);
    markChanged("Field deleted");
  }
  function moveField(from, to) {
    if (from < 0 || to < 0 || from >= currentDoc.fields.length || to >= currentDoc.fields.length || from === to) {
      return;
    }
    const [item] = currentDoc.fields.splice(from, 1);
    currentDoc.fields.splice(to, 0, item);
    selectedFieldIndex = to;
    markChanged("Fields reordered");
  }
  function updateSelectedField(control) {
    const field = currentDoc.fields[selectedFieldIndex];
    if (!field) {
      return;
    }
    const key = control.dataset.fieldKey;
    field[key] = control.type === "checkbox" ? control.checked : control.type === "number" ? Number(control.value || 0) : control.value;
    if (key === "label" && !field.fieldname) {
      field.fieldname = slugify(control.value);
    }
    if (key === "fieldtype") {
      renderLayout();
    } else {
      markChanged();
    }
  }
  function addCollectionRow(collectionName, item) {
    ensureArrays();
    currentDoc[collectionName].push({ ...item, idx: currentDoc[collectionName].length + 1 });
    selectedContext = { type: collectionName, index: currentDoc[collectionName].length - 1 };
    markChanged(`${labelize(collectionName.slice(0, -1))} added`);
  }
  function uniqueFieldname(base) {
    const names = new Set(currentDoc.fields.map((field) => field.fieldname));
    let candidate = base;
    let index = 2;
    while (names.has(candidate)) {
      candidate = `${base}_${index}`;
      index += 1;
    }
    return candidate;
  }
  function validateDocType(throwOnError = true) {
    recalcIndexes();
    const messages = [];
    const error = (text) => messages.push({ type: "error", text });
    const warn = (text) => messages.push({ type: "warn", text });
    if (!currentDoc.name) error("DocType name is required.");
    if (!currentDoc.module) error("Module is required.");
    if (!currentDoc.is_core && !currentDoc.table_name) {
      currentDoc.table_name = generateTabTableName(currentDoc.name || "doctype");
    }
    if (currentDoc.is_core && !currentDoc.table_name) {
      error("Table name is required for core DocTypes.");
    }
    if (currentDoc.table_name && !/^[a-z][a-z0-9_]*$/.test(currentDoc.table_name)) {
      error("Table name must use lowercase letters, numbers, and underscores, and cannot start with a number.");
    }
    if (currentDoc.is_child_table && currentDoc.is_single) error("A DocType cannot be both Child Table and Single.");
    if (currentDoc.is_child_table && currentDoc.is_submittable) error("A Child Table cannot be Submittable.");
    if (currentDoc.is_single && currentDoc.is_child_table) error("A Single DocType cannot be a Child Table.");
    if (currentDoc.is_submittable && (!currentDoc.states || currentDoc.states.length === 0)) {
      warn("Submittable DocType has no states. Draft/Submitted/Cancelled will be auto-added on save.");
    }
    for (const field of currentDoc.fields || []) {
      if (!field.fieldtype) {
        error(`Field type is required for ${field.label || field.fieldname || "an unnamed field"}.`);
        continue;
      }
      if (OPTION_TYPES.has(field.fieldtype) && !field.options) {
        error(`Field "${field.label || field.fieldname}" (${field.fieldtype}) requires Options (target DocType).`);
      }
      if (field.fieldtype === "Select" && !field.options) {
        warn(`Select field "${field.label || field.fieldname}" has no options defined.`);
      }
      if (!FIELDNAME_OPTIONAL_TYPES.has(field.fieldtype)) {
        if (!field.fieldname) {
          error(`Fieldname is required for ${field.label || field.fieldtype || "a field"}.`);
        } else if (!/^[a-z_][a-z0-9_]*$/.test(field.fieldname)) {
          error(`Invalid fieldname: "${field.fieldname}" \u2014 use lowercase letters, numbers, underscores.`);
        } else if (RESERVED_FIELDS.has(field.fieldname)) {
          error(`"${field.fieldname}" is a reserved system field and cannot be used as a DocField. System fields (name, owner, creation, etc.) are automatically managed.`);
        }
      }
    }
    const seen = /* @__PURE__ */ new Set();
    for (const field of currentDoc.fields || []) {
      if (!FIELDNAME_OPTIONAL_TYPES.has(field.fieldtype) && field.fieldname) {
        if (seen.has(field.fieldname)) {
          error(`Duplicate fieldname: "${field.fieldname}".`);
        }
        seen.add(field.fieldname);
      }
    }
    if (!currentDoc.fields.length) {
      warn("This DocType has no fields yet.");
    }
    const blocking = messages.filter((msg) => msg.type === "error");
    if (throwOnError && blocking.length) {
      throw new Error(blocking.map((msg) => msg.text).join("\n"));
    }
    return messages;
  }
  async function saveDocType() {
    setStatus("Saving...", "info");
    try {
      if (!currentDoc.label) currentDoc.label = currentDoc.name;
      if (!currentDoc.is_core && !currentDoc.table_name) {
        currentDoc.table_name = generateTabTableName(currentDoc.name);
      }
      if (currentDoc.is_submittable && (!currentDoc.states || currentDoc.states.length === 0)) {
        currentDoc.states = DEFAULT_STATES.map((s, i) => ({ ...s, idx: i + 1 }));
      }
      validateDocType(true);
      const result = await apiPost("/api/core/doctypes", currentDoc);
      activeDocType = currentDoc.name;
      lastJsonPath = result.json_path || "";
      jsonDirty = false;
      labelManuallySet = false;
      tableNameManuallySet = false;
      syncJsonEditorFromState(true);
      await loadDocTypes();
      const savedMsg = lastJsonPath ? `Saved to disk \xB7 Synced to DB \xB7 ${lastJsonPath}` : "Saved to disk \xB7 Synced to DB";
      setStatus(savedMsg, "success");
      renderLayout();
    } catch (err) {
      console.error(err);
      setStatus("Save failed", "error");
      alert(err.message);
      renderLayout();
    }
  }
  async function previewMigration() {
    if (!currentDoc.name) {
      alert("Save the DocType before previewing a migration plan.");
      return;
    }
    setStatus("Previewing migration...", "info");
    try {
      const result = await apiGet(`/api/core/doctypes/${encodeURIComponent(currentDoc.name)}/migration-plan`);
      migrationPlan = result.data;
      migrationApplied = [];
      activeTab = "migration";
      setStatus("Migration plan ready", "success");
      renderLayout();
    } catch (err) {
      console.error(err);
      setStatus("Migration preview failed", "error");
      alert(err.message);
      renderLayout();
    }
  }
  async function applyMigration() {
    if (!currentDoc.name) {
      alert("Save the DocType before applying a migration.");
      return;
    }
    setStatus("Applying migration...", "info");
    try {
      const result = await apiPost(`/api/core/doctypes/${encodeURIComponent(currentDoc.name)}/apply-migration`, {});
      migrationApplied = result.applied || [];
      const refreshed = await apiGet(`/api/core/doctypes/${encodeURIComponent(currentDoc.name)}/migration-plan`);
      migrationPlan = refreshed.data;
      activeTab = "migration";
      setStatus(`Applied ${migrationApplied.length} operations`, "success");
      renderLayout();
    } catch (err) {
      console.error(err);
      setStatus("Migration apply failed", "error");
      alert(err.message);
      renderLayout();
    }
  }
  function syncJsonEditorFromState(force = false) {
    const editor = el("jsonEditor");
    if (!editor) {
      return;
    }
    if (!force && jsonDirty && activeTab === "json") {
      return;
    }
    editor.value = JSON.stringify(currentDoc, null, 2);
    jsonDirty = false;
  }
  function applyJsonToState() {
    try {
      const parsed = JSON.parse(el("jsonEditor").value);
      currentDoc = {
        ...createEmptyDocType(),
        ...parsed,
        fields: parsed.fields || [],
        actions: parsed.actions || [],
        links: parsed.links || [],
        permissions: parsed.permissions || [],
        states: parsed.states || []
      };
      activeDocType = currentDoc.name || "";
      selectedFieldIndex = -1;
      jsonDirty = false;
      labelManuallySet = true;
      tableNameManuallySet = true;
      recalcIndexes();
      renderLayout();
      setStatus("JSON applied", "success");
    } catch (err) {
      setStatus("Invalid JSON", "error");
      alert(`Invalid JSON: ${err.message}`);
    }
  }
  function formatJson() {
    try {
      const editor = el("jsonEditor");
      editor.value = JSON.stringify(JSON.parse(editor.value), null, 2);
      setStatus("JSON formatted", "success");
    } catch (err) {
      setStatus("Invalid JSON", "error");
      alert(`Invalid JSON: ${err.message}`);
    }
  }
  function createNewDocTypeTemplate() {
    const selectedModule = allModules.find((m) => m.slug === selectedModuleSlug);
    const moduleName = selectedModule?.name || (allModules.length ? allModules[0].name : "Core");
    currentDoc = {
      ...createEmptyDocType(),
      name: "",
      module: moduleName,
      label: "",
      table_name: "",
      naming_rule: "field:name",
      fields: [],
      actions: [],
      links: [],
      permissions: [
        { role: "System Manager", permlevel: 0, read: true, write: true, create: true, delete: true, report: true, export: true, print: true, email: true, idx: 1 }
      ],
      states: []
    };
    activeDocType = "";
    appMode = "doctypes";
    activeTab = "general";
    selectedFieldIndex = -1;
    selectedContext = { type: "doctype", index: -1 };
    jsonDirty = false;
    labelManuallySet = false;
    tableNameManuallySet = false;
    syncJsonEditorFromState(true);
    setStatus(moduleName ? `New DocType in module: ${moduleName}` : "New DocType \u2014 enter a name to start", "info");
    renderLayout();
  }
  renderLayout();
  loadDocTypes();
  loadModules();
})();
//# sourceMappingURL=app.bundle.js.map
