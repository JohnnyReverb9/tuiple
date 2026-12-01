-- Code style follows the project, the way JetBrains IDEs treat it.
--
-- Formatters and style linters only speak where the project asked for
-- them: a php-cs-fixer config, a .prettierrc, a [tool.ruff] section, a
-- .clang-format. Without one, saving leaves the file as it was — with
-- autosave on, saving happens at every buffer switch, and reformatting a
-- legacy file nobody asked to touch makes a diff of the whole thing.
-- Cmd+Alt+L (Reformat code) still formats on request, with whatever
-- formatter the language has.
--
-- The exception are languages with one canonical style (Go's gofmt),
-- which are formatted on save everywhere.
--
-- Indentation is read from the file itself, like the IDE's "detect and
-- use existing file indents"; an .editorconfig wins over both.

local M = {}

local prettier = {
  ".prettierrc", ".prettierrc.json", ".prettierrc.yaml", ".prettierrc.yml", ".prettierrc.json5",
  ".prettierrc.js", ".prettierrc.cjs", ".prettierrc.mjs", ".prettierrc.toml",
  "prettier.config.js", "prettier.config.cjs", "prettier.config.mjs", "prettier.config.ts",
  { "package.json", '"prettier"%s*:' },
  "biome.json", "biome.jsonc",
}
local eslint = {
  "eslint.config.js", "eslint.config.mjs", "eslint.config.cjs", "eslint.config.ts",
  ".eslintrc", ".eslintrc.js", ".eslintrc.cjs", ".eslintrc.json", ".eslintrc.yaml", ".eslintrc.yml",
}
local function join(...)
  local out = {}
  for _, list in ipairs({ ... }) do
    vim.list_extend(out, list)
  end
  return out
end
local web = join(prettier, eslint)
local python = {
  "ruff.toml", ".ruff.toml",
  { "pyproject.toml", "%[tool%.ruff" }, { "pyproject.toml", "%[tool%.black" },
}
local sql = { ".sqlfluff", { "pyproject.toml", "%[tool%.sqlfluff" } }
local clang = { ".clang-format", "_clang-format" }

-- Files that declare a project's code style, per filetype. A string is a
-- file name; a pair is a file that must contain a pattern.
M.markers = {
  php = { ".php-cs-fixer.php", ".php-cs-fixer.dist.php", ".php_cs", ".php_cs.dist" },
  phpcs = { "phpcs.xml", ".phpcs.xml", "phpcs.xml.dist", ".phpcs.xml.dist" },
  javascript = web, javascriptreact = web, typescript = web, typescriptreact = web,
  vue = web, svelte = web,
  css = prettier, scss = prettier, less = prettier, html = prettier,
  json = prettier, jsonc = prettier, yaml = prettier, markdown = prettier, graphql = prettier,
  python = python,
  sql = sql, mysql = sql, plsql = sql,
  sh = { ".editorconfig" }, bash = { ".editorconfig" }, zsh = { ".editorconfig" },
  c = clang, cpp = clang, objc = clang, objcpp = clang, cuda = clang, proto = clang,
  lua = { "stylua.toml", ".stylua.toml" },
  toml = { "taplo.toml", ".taplo.toml" },
}

-- Languages formatted on save without asking: their style is the
-- language's, not a team's.
M.canonical = {
  go = true, gomod = true, gowork = true, rust = true, zig = true,
  terraform = true, hcl = true, dart = true,
}

local cache = {}

local function contains(path, pattern)
  local f = io.open(path, "r")
  if not f then
    return false
  end
  local text = f:read("*a")
  f:close()
  return text:find(pattern) ~= nil
end

--- Reports whether the project of path declares a style for kind (a
--- filetype, or "phpcs").
function M.has(kind, path)
  local markers = M.markers[kind]
  if not markers or path == "" then
    return false
  end
  local dir = vim.fs.dirname(path)
  local key = kind .. "\0" .. dir
  if cache[key] ~= nil then
    return cache[key]
  end
  local found = false
  for _, m in ipairs(markers) do
    local name, pattern = m, nil
    if type(m) == "table" then
      name, pattern = m[1], m[2]
    end
    for _, hit in ipairs(vim.fs.find(name, { path = dir, upward = true, limit = math.huge })) do
      if not pattern or contains(hit, pattern) then
        found = true
        break
      end
    end
    if found then
      break
    end
  end
  cache[key] = found
  return found
end

-- ── Modes ───────────────────────────────────────────────────────────

local function project_root(path)
  if path == "" then
    return nil
  end
  local root = vim.fs.root(path, ".git")
  return root and (vim.uv.fs_realpath(root) or root)
end

--- The mode ("off" | "config" | "always") of kind ("format" or "lint")
--- for a file: its project's override, else the global setting.
function M.mode(kind, path)
  local s = require("config.ide").reload()
  local root = project_root(path)
  local p = root and s.projects and s.projects[root] or {}
  local m = kind == "format" and p.format_on_save or p.style_linters
  if m and m ~= "" then
    return m
  end
  if kind == "lint" then
    return s.style_linters or "config"
  end
  if not s.format_on_save then
    return "off"
  end
  return s.format_always and "always" or "config"
end

--- Whether saving buf should format it.
function M.format_on_save(buf)
  local path = vim.api.nvim_buf_get_name(buf)
  local mode = M.mode("format", path)
  if mode ~= "config" then
    return mode == "always"
  end
  local ft = vim.bo[buf].filetype
  return M.canonical[ft] or M.has(ft, path)
end

--- Whether a style linter (kind: "phpcs" or "sql") runs on path.
function M.lint(kind, path)
  local mode = M.mode("lint", path)
  if mode ~= "config" then
    return mode == "always"
  end
  return M.has(kind, path)
end

-- ── Indentation ─────────────────────────────────────────────────────

--- Reads the indentation the file already uses: tabs, or spaces and how
--- many per level. nil when the file says nothing (new, or flat).
function M.detect_indent(buf)
  local lines = vim.api.nvim_buf_get_lines(buf, 0, math.min(2000, vim.api.nvim_buf_line_count(buf)), false)
  local tabs, spaces = 0, 0
  local widths = {}
  for _, line in ipairs(lines) do
    local lead = line:match("^[ \t]+")
    if lead and line:find("%S") then
      if lead:sub(1, 1) == "\t" then
        tabs = tabs + 1
      elseif #lead >= 2 and not line:match("^%s+%*") then -- not a " * " doc-comment line
        spaces = spaces + 1
        widths[#lead] = (widths[#lead] or 0) + 1
      end
    end
  end
  if tabs + spaces < 3 then
    return nil
  end
  if tabs >= spaces then
    return { expandtab = false }
  end
  -- The widest step most indents are a multiple of.
  for _, step in ipairs({ 8, 4, 2 }) do
    local fit = 0
    for w, n in pairs(widths) do
      if w % step == 0 then
        fit = fit + n
      end
    end
    if fit >= spaces * 0.9 then
      return { expandtab = true, width = step }
    end
  end
  return { expandtab = true, width = 4 }
end

local function apply(buf)
  if not vim.api.nvim_buf_is_valid(buf) or vim.bo[buf].buftype ~= "" then
    return
  end
  vim.b[buf].autoformat = M.format_on_save(buf)
  local ec = vim.b[buf].editorconfig
  if ec and ec.indent_style then
    return -- the project said it
  end
  local ind = M.detect_indent(buf)
  if not ind then
    return
  end
  vim.bo[buf].expandtab = ind.expandtab
  if ind.width then
    vim.bo[buf].shiftwidth = ind.width
    vim.bo[buf].softtabstop = ind.width
  end
end

function M.setup()
  local group = vim.api.nvim_create_augroup("ide_style", { clear = true })
  vim.api.nvim_create_autocmd("FileType", {
    group = group,
    callback = function(ev)
      -- After ftplugins and .editorconfig have had their say.
      vim.schedule(function()
        apply(ev.buf)
      end)
    end,
  })
  -- Settings changed in tuiple (or a style file added) count from the
  -- next time a buffer is entered, without restarting Neovim.
  vim.api.nvim_create_autocmd({ "BufEnter", "FocusGained" }, {
    group = group,
    callback = function(ev)
      local buf = ev.buf
      if vim.api.nvim_buf_is_valid(buf) and vim.bo[buf].buftype == "" and vim.bo[buf].filetype ~= "" then
        vim.b[buf].autoformat = M.format_on_save(buf)
      end
    end,
  })
  -- A new style file changes the verdict for its folder.
  vim.api.nvim_create_autocmd("BufWritePost", {
    group = group,
    callback = function()
      cache = {}
    end,
  })
  -- Buffers opened before this ran (nvim file.php loads the file first).
  for _, buf in ipairs(vim.api.nvim_list_bufs()) do
    if vim.api.nvim_buf_is_loaded(buf) and vim.bo[buf].filetype ~= "" then
      apply(buf)
    end
  end
end

return M
