-- Search Everywhere: files, classes, symbols and actions in one list, the
-- recent files before anything is typed. "name:42" goes to a line.
-- Find Action is the same list with nothing but the actions.
--
-- A double Shift opens it too, once iterm/double_shift.py is installed: the
-- terminal alone never tells a program that Shift was pressed.

local M = {}

local api, fn = vim.api, vim.fn

-- How many of each kind make it into the list.
local LIMIT = { file = 40, class = 15, symbol = 15, action = 8 }
-- How long the list waits for the language servers before it shows without
-- their answer; what comes later is added below.
local PATIENCE = 200 -- ms

-- Project files -------------------------------------------------------------------

local function list_files(root, done)
  local commands = {
    { "fd", "--type", "f", "--hidden", "--exclude", ".git", "--color", "never" },
    { "rg", "--files", "--hidden", "--glob", "!.git", "--color", "never" },
    { "git", "ls-files", "--cached", "--others", "--exclude-standard" },
  }
  for _, cmd in ipairs(commands) do
    if fn.executable(cmd[1]) == 1 then
      return vim.system(cmd, { cwd = root, text = true }, function(res)
        done(vim.split(res.stdout or "", "\n", { trimempty = true }))
      end)
    end
  end
  done({})
end

local function recent_files(root)
  local current, seen, out = api.nvim_buf_get_name(0), {}, {}
  local function add(path)
    if path ~= "" and path ~= current and not seen[path] and vim.startswith(path, root .. "/") then
      seen[path] = true
      if vim.uv.fs_stat(path) then
        out[#out + 1] = path:sub(#root + 2)
      end
    end
  end
  local buffers = fn.getbufinfo({ buflisted = 1 })
  table.sort(buffers, function(a, b)
    return a.lastused > b.lastused
  end)
  for _, b in ipairs(buffers) do
    add(b.name)
  end
  for _, path in ipairs(vim.v.oldfiles) do
    if #out >= LIMIT.file then
      break
    end
    add(fn.fnamemodify(path, ":p"))
  end
  return out
end

-- Actions -------------------------------------------------------------------------

local pretty_keys = {
  { "<leader>", "Space " },
  { "S%-D%-", "Cmd+Shift+" },
  { "M%-D%-", "Cmd+Option+" },
  { "M%-C%-", "Ctrl+Option+" },
  { "M%-S%-", "Option+Shift+" },
  { "D%-", "Cmd+" },
  { "M%-", "Option+" },
  { "C%-", "Ctrl+" },
  { "S%-", "Shift+" },
  { "[<>]", "" },
}

local function pretty(lhs)
  lhs = lhs:gsub("^" .. vim.pesc(vim.g.mapleader or "\\"), "<leader>")
  lhs = lhs:gsub("D%-(%u)>", function(letter)
    return "S-D-" .. letter .. ">"
  end)
  for _, p in ipairs(pretty_keys) do
    lhs = lhs:gsub(p[1], p[2])
  end
  return (lhs:gsub("%+(%l)$", function(letter)
    return "+" .. letter:upper()
  end))
end

-- Everything that has a shortcut with a description, then the commands.
local function actions()
  local out, seen = {}, {}
  local maps = vim.list_extend(api.nvim_buf_get_keymap(0, "n"), api.nvim_get_keymap("n"))
  -- The IDE's own shortcut is the one to show when there are several.
  table.sort(maps, function(a, b)
    local x, y = a.lhs:find("D%-") and 0 or 1, b.lhs:find("D%-") and 0 or 1
    return x ~= y and x < y or x == y and a.lhs < b.lhs
  end)
  for _, m in ipairs(maps) do
    if m.desc and m.desc ~= "" and not m.desc:find("^:help") and not seen[m.desc] and not m.lhs:find("Mouse") then
      seen[m.desc] = true
      out[#out + 1] = { where = "action", name = m.desc, keys = pretty(m.lhs), lhs = m.lhs }
    end
  end
  for name, def in pairs(vim.tbl_extend("force", api.nvim_get_commands({}), api.nvim_buf_get_commands(0, {}))) do
    if type(name) == "string" then
      local about = type(def.definition) == "string" and def.definition or ""
      out[#out + 1] =
        { where = "action", name = name, keys = ":" .. name, cmd = name, nargs = def.nargs, about = about }
    end
  end
  return out
end

local function run(action)
  if action.cmd then
    if action.nargs == "0" or action.nargs == "?" or action.nargs == "*" then
      return vim.cmd(action.cmd)
    end
    return api.nvim_feedkeys(":" .. action.cmd .. " ", "n", false) -- it wants an argument
  end
  local lhs = api.nvim_replace_termcodes(action.lhs, true, false, true)
  if fn.mode():sub(1, 1) ~= "n" then
    lhs = api.nvim_replace_termcodes("<C-\\><C-n>", true, false, true) .. lhs
  end
  api.nvim_feedkeys(lhs, "m", false)
end

-- Matching ------------------------------------------------------------------------

-- The best matches of query among items by the text key gives, best first;
-- names that begin with it lead, as in the IDE.
local function match(items, query, key, limit)
  local texts, by_text = {}, {}
  for _, item in ipairs(items) do
    local text = key(item)
    if by_text[text] then
      table.insert(by_text[text], item)
    else
      by_text[text] = { item }
      texts[#texts + 1] = text
    end
  end
  local found = fn.matchfuzzy(texts, query, { limit = limit * 5 })
  local lower = query:lower()
  local groups = { {}, {}, {} }
  for _, text in ipairs(found) do
    local at = text:lower():find(lower, 1, true)
    vim.list_extend(groups[at == 1 and 1 or at and 2 or 3], by_text[text])
  end
  local out = {}
  for _, group in ipairs(groups) do
    vim.list_extend(out, group)
  end
  return vim.list_slice(out, 1, limit)
end

local function basename(path)
  return path:match("[^/]*$")
end

local function match_files(files, query)
  if query:find("/", 1, true) then
    return match(files, query, function(f)
      return f
    end, LIMIT.file)
  end
  local out = match(files, query, basename, LIMIT.file)
  if #out < LIMIT.file then
    local have = {}
    for _, f in ipairs(out) do
      have[f] = true
    end
    for _, f in
      ipairs(match(files, query, function(f)
        return f
      end, LIMIT.file))
    do
      if not have[f] and #out < LIMIT.file then
        out[#out + 1] = f
      end
    end
  end
  return out
end

-- Symbols -------------------------------------------------------------------------

local classes = { Class = true, Struct = true, Interface = true, Enum = true, Module = true, Trait = true }
local noise = { File = true, Variable = true, String = true, Number = true, Boolean = true, Array = true, Key = true }

-- Asks every server with a project index; done(symbols) comes once per answer.
local function ask_symbols(buf, query, done)
  local pending = 0
  for _, client in ipairs(vim.lsp.get_clients({ bufnr = buf, method = "workspace/symbol" })) do
    pending = pending + 1
    local sent = client:request("workspace/symbol", { query = query }, function(_, result)
      pending = pending - 1
      local out = {}
      for _, s in ipairs(result or {}) do
        local kind = vim.lsp.protocol.SymbolKind[s.kind] or "Unknown"
        if not noise[kind] and s.location and s.location.uri then
          local start = s.location.range and s.location.range.start or { line = 0, character = 0 }
          out[#out + 1] = {
            where = classes[kind] and "class" or "symbol",
            name = s.name,
            kind = kind,
            path = vim.uri_to_fname(s.location.uri),
            pos = { start.line + 1, start.character },
          }
        end
      end
      done(out)
    end, buf)
    if not sent then
      pending = pending - 1
    end
  end
  return function()
    return pending
  end
end

-- The list ------------------------------------------------------------------------

local function format(item, picker)
  if item.where == "action" then
    return {
      { "⌘ ", "Special" },
      { item.name },
      { "  " .. (item.keys or ""), "SnacksPickerComment" },
    }
  end
  if item.where == "file" then
    return require("snacks.picker.format").filename(item, picker)
  end
  local icon = picker.opts.icons.kinds[item.kind] or picker.opts.icons.kinds.Unknown
  return {
    { icon, "SnacksPickerIcon" .. item.kind },
    { " " .. item.name },
    { "  " .. item.short, "SnacksPickerDir" },
  }
end

function M.open(opts)
  opts = opts or {}
  local only = opts.only
  local root = vim.fs.normalize(LazyVim.root())
  local buf = api.nvim_get_current_buf()
  local recent, all_actions = recent_files(root), actions()
  local files
  if only ~= "action" then
    list_files(root, function(found)
      files = found
    end)
  end

  local function as_file(path, line)
    return {
      where = "file",
      text = path,
      file = path,
      cwd = root,
      pos = line and { line, 0 } or nil,
    }
  end

  Snacks.picker.pick({
    title = only == "action" and "Find action" or "Search everywhere",
    live = true,
    supports_live = true,
    show_empty = true,
    formatters = { file = { filename_first = true } },
    format = format,
    finder = function(_, ctx)
      local query, line = vim.trim(ctx.filter.search), nil
      query = query:gsub(":(%d+)$", function(digits)
        line = tonumber(digits)
        return ""
      end)

      local symbols, waiting = {}, nil
      if query ~= "" and only ~= "action" then
        waiting = ask_symbols(buf, query, function(found)
          vim.list_extend(symbols, found)
        end)
      end
      local found_actions = {}
      if query ~= "" or only == "action" then
        found_actions = query == "" and all_actions
          or match(all_actions, query, function(a)
            return a.name
          end, only and 200 or LIMIT.action)
      end

      return function(cb)
        local function add_actions()
          for _, a in ipairs(found_actions) do
            cb(vim.tbl_extend("force", { text = a.name, preview = { text = a.about or "" } }, a))
          end
        end
        if only == "action" then
          return add_actions()
        end
        if query == "" then
          for _, path in ipairs(recent) do
            cb(as_file(path, line))
          end
          return
        end

        local shown = 0
        local count = { class = 0, symbol = 0 }
        local function add_symbols(where)
          for i = 1, #symbols do
            local s = symbols[i]
            if s.where == where and not s.shown and count[where] < LIMIT[where] then
              s.shown, count[where], shown = true, count[where] + 1, shown + 1
              s.short = vim.startswith(s.path, root .. "/") and s.path:sub(#root + 2) or s.path
              cb(vim.tbl_extend("force", { text = s.name, file = s.path }, s))
            end
          end
        end

        local waited = 0
        while not files or (waiting() > 0 and waited < PATIENCE) do
          ctx.async:sleep(10)
          waited = waited + 10
        end
        add_symbols("class")
        local matched = ctx.async:schedule(function()
          return match_files(files, query)
        end)
        for _, path in ipairs(matched) do
          cb(as_file(path, line))
        end
        add_symbols("symbol")
        add_actions()
        while waiting() > 0 and waited < 5000 do
          ctx.async:sleep(20)
          waited = waited + 20
        end
        add_symbols("class")
        add_symbols("symbol")
      end
    end,
    preview = function(ctx)
      if ctx.item.where == "action" then
        ctx.preview:reset()
        ctx.preview:set_lines({ ctx.item.name, "", ctx.item.keys or "", ctx.item.about or "" })
        return
      end
      return Snacks.picker.preview.file(ctx)
    end,
    layout = only == "action" and { preset = "select" } or nil,
    confirm = function(picker, item, action)
      if item and item.where == "action" then
        picker:close()
        return vim.defer_fn(function()
          run(item)
        end, 30)
      end
      return require("snacks.picker.actions").jump(picker, item, action)
    end,
  })
end

return M
