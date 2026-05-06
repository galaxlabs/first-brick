const FIELD_TYPES = [
  "Autocomplete", "Attach", "Attach Image", "Barcode", "Button", "Check", "Code", "Color",
  "Column Break", "Currency", "Data", "Date", "Datetime", "Duration", "Dynamic Link", "Float",
  "Fold", "Geolocation", "Heading", "HTML", "HTML Editor", "Icon", "Image", "Int", "JSON",
  "Link", "Long Text", "Markdown Editor", "Password", "Percent", "Phone", "Read Only",
  "Rating", "Section Break", "Select", "Signature", "Small Text", "Tab Break", "Table",
  "Table MultiSelect", "Text", "Text Editor", "Time"
];

const COLOR_OPTIONS = ["Blue", "Cyan", "Gray", "Green", "Light Blue", "Orange", "Pink", "Purple", "Red", "Yellow"];
const TABS = ["general", "fields", "actions", "links", "permissions", "states", "migration", "json"];
const FIELDNAME_OPTIONAL_TYPES = new Set(["Section Break", "Column Break", "Tab Break", "HTML", "Heading", "Fold"]);
const STRUCTURE_TYPES = new Set(["Section Break", "Column Break", "Tab Break", "HTML", "Button", "Heading", "Fold"]);
const OPTION_TYPES = new Set(["Link", "Table", "Table MultiSelect", "Dynamic Link"]);
const INDEXED_COLLECTIONS = ["fields", "actions", "links", "permissions", "states"];

let allDocTypes = [];
let allModules = [];
let activeDocType = "";
let appMode = "doctypes";
let activeTab = "general";
let currentDoc = createEmptyDocType();
let selectedModuleSlug = "";
let currentModule = createEmptyModule();
let selectedFieldIndex = -1;
let selectedContext = { type: "doctype", index: -1 };
let dragFieldIndex = -1;
let jsonDirty = false;
let lastSaveMessage = "Ready";
let lastSaveType = "info";
let lastJsonPath = "";
let migrationPlan = null;
let migrationApplied = [];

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
  return {
    name: "",
    module: "Core",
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
    naming_rule: "autoname",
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
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function slugify(value) {
  return String(value || "")
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "");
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
  if (!res.ok) {
    throw new Error(await res.text());
  }
  return res.json();
}

async function apiPost(url, body) {
  const res = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  });
  const data = await res.json();
  if (!res.ok) {
    throw new Error(data.error || "Request failed");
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
    currentModule = { ...createEmptyModule(), ...(result.data || {}) };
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
  const subtitle = isModuleMode
    ? `${currentModule.slug || "Unsaved"} - ${currentModule.version || "0.0.1"} - ${currentModule.path || "No Path"}`
    : `${currentDoc.name || "Unsaved"} - ${currentDoc.module || "No Module"} - ${currentDoc.table_name || "No Table"}`;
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
    <div class="sidebar-meta">${filtered.length} shown · ${allDocTypes.length} total</div>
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
          <small>${escapeHTML(dt.name)} · ${escapeHTML(dt.table_name || "")}</small>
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
  el("activePanel").innerHTML = `
    <div class="form-section">
      <h3>Identity</h3>
      <div class="form-grid">
        ${inputHTML("Name", "name", currentDoc.name)}
        ${inputHTML("Label", "label", currentDoc.label)}
        ${inputHTML("Module", "module", currentDoc.module)}
        ${inputHTML("Table Name", "table_name", currentDoc.table_name)}
        ${selectHTML("Naming Rule", "naming_rule", currentDoc.naming_rule, ["autoname", "field:name", "series", "manual"])}
        ${inputHTML("Controller", "controller", currentDoc.controller)}
        ${inputHTML("Route", "route", currentDoc.route)}
      </div>
    </div>
    <div class="form-section">
      <h3>Behavior</h3>
      <div class="check-grid">
        ${checkboxHTML("Single", "is_single", currentDoc.is_single)}
        ${checkboxHTML("Submittable", "is_submittable", currentDoc.is_submittable)}
        ${checkboxHTML("Tree", "is_tree", currentDoc.is_tree)}
        ${checkboxHTML("Child Table", "is_child_table", currentDoc.is_child_table)}
        ${checkboxHTML("Allow Import", "allow_import", currentDoc.allow_import)}
        ${checkboxHTML("Allow Export", "allow_export", currentDoc.allow_export)}
        ${checkboxHTML("Track Changes", "track_changes", currentDoc.track_changes)}
        ${checkboxHTML("Core", "is_core", currentDoc.is_core)}
      </div>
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
}

function renderModuleBuilder() {
  el("activePanel").innerHTML = `
    <div class="form-section">
      <h3>Module</h3>
      <div class="form-grid">
        ${moduleInputHTML("Name", "name", currentModule.name)}
        ${moduleInputHTML("Slug", "slug", currentModule.slug)}
        ${moduleInputHTML("Label", "label", currentModule.label)}
        ${moduleInputHTML("Version", "version", currentModule.version || "0.0.1")}
        ${moduleTextareaHTML("Description", "description", currentModule.description)}
      </div>
      <div class="check-grid">
        ${moduleCheckboxHTML("Core", "is_core", currentModule.is_core)}
        ${moduleCheckboxHTML("Enabled", "enabled", currentModule.enabled !== false)}
      </div>
    </div>
    <div class="form-section">
      <h3>Files</h3>
      <div class="preview-summary">
        ${metric("DocTypes", currentModule.doctype_count || 0)}
        ${metric("Slug", currentModule.slug || "new")}
      </div>
      <div class="context-line"><span>Module Path</span><strong>${escapeHTML(currentModule.path || "Not written yet")}</strong></div>
      <div class="context-line"><span>module.json</span><strong>${escapeHTML(currentModule.module_json_path || "Not written yet")}</strong></div>
    </div>
  `;
  bindModuleControls();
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
        <div class="field-meta">${escapeHTML(field.fieldname || "(no fieldname)")} · idx ${index + 1}</div>
        <div class="badge-row">${badges}</div>
      </div>
      <div class="row-actions">
        <button class="btn btn-icon" data-move-field="-1" data-index="${index}" title="Move up">↑</button>
        <button class="btn btn-icon" data-move-field="1" data-index="${index}" title="Move down">↓</button>
      </div>
    </div>
  `;
}

function renderFieldEditor(field) {
  const isSelect = field.fieldtype === "Select";
  const showOptions = OPTION_TYPES.has(field.fieldtype);
  return `
    <div class="form-section">
      <h3>Basics</h3>
      <div class="form-grid two">
        ${fieldInputHTML("Label", "label", field.label)}
        ${fieldInputHTML("Fieldname", "fieldname", field.fieldname)}
        ${fieldSelectHTML("Fieldtype", "fieldtype", field.fieldtype || "Data", FIELD_TYPES)}
        ${isSelect ? fieldTextareaHTML("Options", "options", field.options) : fieldInputHTML("Options", "options", field.options, "text", showOptions ? "prominent" : "")}
        ${fieldInputHTML("Default", "default", field.default)}
        ${fieldInputHTML("Description", "description", field.description)}
      </div>
    </div>
    <div class="form-section">
      <h3>Display Flags</h3>
      <div class="check-grid ${STRUCTURE_TYPES.has(field.fieldtype) ? "muted" : ""}">
        ${fieldCheckboxHTML("Required", "required", field.required || field.reqd)}
        ${fieldCheckboxHTML("Reqd", "reqd", field.reqd || field.required)}
        ${fieldCheckboxHTML("Hidden", "hidden", field.hidden)}
        ${fieldCheckboxHTML("Read Only", "read_only", field.read_only)}
        ${fieldCheckboxHTML("Unique", "unique", field.unique || field.unique_field)}
        ${fieldCheckboxHTML("In List View", "in_list_view", field.in_list_view)}
        ${fieldCheckboxHTML("In Standard Filter", "in_standard_filter", field.in_standard_filter)}
        ${fieldCheckboxHTML("Search Index", "search_index", field.search_index)}
        ${fieldCheckboxHTML("Quick Entry", "allow_in_quick_entry", field.allow_in_quick_entry)}
        ${fieldCheckboxHTML("Bold", "bold", field.bold)}
        ${fieldCheckboxHTML("Translatable", "translatable", field.translatable)}
      </div>
    </div>
    <div class="form-section">
      <h3>Layout and Validation</h3>
      <div class="form-grid two">
        ${fieldInputHTML("Columns", "columns", field.columns, "number")}
        ${fieldInputHTML("Width", "width", field.width)}
        ${fieldInputHTML("Length", "length", field.length, "number")}
        ${fieldInputHTML("Precision", "precision", field.precision)}
        ${fieldInputHTML("Perm Level", "permlevel", field.permlevel, "number")}
        ${fieldInputHTML("Depends On", "depends_on", field.depends_on)}
        ${fieldInputHTML("Mandatory Depends On", "mandatory_depends_on", field.mandatory_depends_on)}
        ${fieldInputHTML("Read Only Depends On", "read_only_depends_on", field.read_only_depends_on)}
        ${fieldInputHTML("Fetch From", "fetch_from", field.fetch_from)}
        ${fieldInputHTML("Placeholder", "placeholder", field.placeholder)}
        ${fieldTextareaHTML("Link Filters", "link_filters", field.link_filters)}
        ${fieldCheckboxHTML("Collapsible", "collapsible", field.collapsible)}
        ${fieldCheckboxHTML("Non Negative", "non_negative", field.non_negative)}
        ${fieldCheckboxHTML("Virtual", "is_virtual", field.is_virtual)}
      </div>
    </div>
  `;
}

function renderActionsTab() {
  renderCollectionTab("actions", "Actions", [
    ["action_name", "Action Name"], ["label", "Label"], ["action_type", "Action Type"], ["handler", "Handler"],
    ["route", "Route"], ["method", "Method"], ["permission", "Permission"], ["visible_when", "Visible When"],
    ["enabled", "Enabled", "checkbox"]
  ], () => ({ action_name: `action_${currentDoc.actions.length + 1}`, label: "New Action", action_type: "server", method: "POST", enabled: true }));
}

function renderLinksTab() {
  renderCollectionTab("links", "Links", [
    ["link_doctype", "Link DocType"], ["link_fieldname", "Link Fieldname"], ["parent_doctype", "Parent DocType"],
    ["table_fieldname", "Table Fieldname"], ["group", "Group"], ["hidden", "Hidden", "checkbox"],
    ["is_child_table", "Child Table", "checkbox"], ["custom", "Custom", "checkbox"]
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
    ["title", "Title"], ["color", "Color", "select", COLOR_OPTIONS], ["custom", "Custom", "checkbox"]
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
          <div class="field-meta">${escapeHTML(currentDoc.table_name || "No table")} · ${migrationPlan ? `${operations.length} operations planned` : "Preview before applying"}</div>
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
      <h3>${escapeHTML(plan.doctype)} · ${plan.exists ? "Existing table" : "New table"}</h3>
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
              <button class="btn btn-icon" data-move-row="${collectionName}" data-index="${index}" data-dir="-1" title="Move up">↑</button>
              <button class="btn btn-icon" data-move-row="${collectionName}" data-index="${index}" data-dir="1" title="Move down">↓</button>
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
  on("jsonBtn", "click", () => {
    activeTab = "json";
    syncJsonEditorFromState(true);
    renderLayout();
  });
  on("reloadBtn", "click", () => activeDocType ? loadDocType(activeDocType) : renderLayout());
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

function bindDocControls() {
  document.querySelectorAll("[data-key]").forEach((control) => {
    control.addEventListener("input", () => {
      const key = control.dataset.key;
      currentDoc[key] = control.type === "checkbox" ? control.checked : control.value;
      if (key === "label" && !currentDoc.name) {
        currentDoc.name = control.value;
      }
      if ((key === "label" || key === "name") && !currentDoc.table_name) {
        currentDoc.table_name = slugify(control.value);
      }
      activeDocType = currentDoc.name || "";
      markChanged();
    });
  });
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
  if (!currentDoc.table_name) error("Table name is required.");
  if (currentDoc.table_name && !/^[a-z][a-z0-9_]*$/.test(currentDoc.table_name)) {
    error("Table name must use lowercase letters, numbers, and underscores, and cannot start with a number.");
  }

  const seen = new Set();
  for (const field of currentDoc.fields || []) {
    if (!field.fieldtype) {
      error(`Field type is required for ${field.label || field.fieldname || "an unnamed field"}.`);
    }
    if (!FIELDNAME_OPTIONAL_TYPES.has(field.fieldtype)) {
      if (!field.fieldname) {
        error(`Fieldname is required for ${field.label || field.fieldtype || "a field"}.`);
      } else if (!/^[a-z_][a-z0-9_]*$/.test(field.fieldname)) {
        error(`Invalid fieldname: ${field.fieldname}.`);
      } else if (seen.has(field.fieldname)) {
        error(`Duplicate fieldname: ${field.fieldname}.`);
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
    validateDocType(true);
    const result = await apiPost("/api/core/doctypes", currentDoc);
    activeDocType = currentDoc.name;
    lastJsonPath = result.json_path || "";
    jsonDirty = false;
    syncJsonEditorFromState(true);
    await loadDocTypes();
    setStatus(lastJsonPath ? `Saved: ${lastJsonPath}` : "Saved + synced", "success");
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
  currentDoc = {
    ...createEmptyDocType(),
    name: "Test DocType",
    label: "Test DocType",
    table_name: "test_doctype",
    naming_rule: "field:name",
    fields: [
      { fieldname: "name", label: "Name", fieldtype: "Data", required: true, unique: true, in_list_view: true, idx: 1 },
      { fieldname: "description", label: "Description", fieldtype: "Small Text", idx: 2 },
      { fieldname: "enabled", label: "Enabled", fieldtype: "Check", default: "1", in_list_view: true, idx: 3 }
    ],
    actions: [{ action_name: "reload", label: "Reload", action_type: "server", handler: "core.test.reload", method: "POST", permission: "System Manager", enabled: true, idx: 1 }],
    links: [],
    permissions: [{ role: "System Manager", permlevel: 0, read: true, write: true, create: true, idx: 1 }],
    states: []
  };
  activeDocType = "";
  activeTab = "general";
  selectedFieldIndex = 0;
  selectedContext = { type: "doctype", index: -1 };
  jsonDirty = false;
  syncJsonEditorFromState(true);
  setStatus("Draft", "info");
  renderLayout();
}

renderLayout();
loadDocTypes();
