-- JetBrains keys (settings.json `keys` = "jetbrains"): Neovim without modes.
--
-- A file is always ready for typing, Shift+arrows and the mouse select, a
-- typed character replaces the selection, and Cmd+C / X / V / Z do what they
-- do in every Mac application. The IDE shortcuts of config/keymaps.lua keep
-- working, over a selection too; this file adds the ones a modal editor had
-- no need for.
--
-- Vim is still underneath: Ctrl+O runs one normal-mode command, and
-- :VimKeys (also in Find Action) switches the modes back on until it is run
-- again. Lists, trees and other special windows behave as usual.

local M = {}

local map = vim.keymap.set
local api, fn = vim.api, vim.fn

local function keys(s, mode)
  api.nvim_feedkeys(api.nvim_replace_termcodes(s, true, false, true), mode or "n", false)
end

-- Staying in insert mode ----------------------------------------------------------

M.vim_keys = false -- :VimKeys
local hold = false -- a jump is on its way and needs normal mode

local function is_text(buf)
  return vim.bo[buf].buftype == "" and vim.bo[buf].modifiable and not vim.bo[buf].readonly
end

-- Whatever ended in normal mode over a file goes back to typing, and a
-- visual selection becomes one that typing replaces. Runs scheduled, after
-- the command that changed the mode is through; one that is not through yet
-- (a paste, a mapping waiting for more) is asked about again shortly.
local function settle(tries)
  tries = type(tries) == "number" and tries or 5
  if tries == 0 or hold or M.vim_keys or fn.getcmdwintype() ~= "" then
    return
  end
  local mode = api.nvim_get_mode()
  if not is_text(0) then
    -- Typing mode follows the cursor into a tree or a list, whose keys (Enter,
    -- a double click) only work outside it. A second click there selects.
    local list = vim.bo.filetype == "snacks_picker_list"
    if vim.bo.buftype ~= "" and not vim.bo.modifiable and mode.mode:find(list and "^[isvV]" or "^i") then
      keys("<C-\\><C-n>")
    end
    return
  end
  local busy = mode.blocking or fn.state("mo") ~= "" or fn.reg_executing() ~= "" or fn.reg_recording() ~= ""
  if mode.mode == "n" then
    if not busy then
      vim.cmd.startinsert()
    end
  elseif mode.mode:find("^[vV\22]") then
    if not busy then
      return keys("<C-g>")
    end
  else
    return
  end
  vim.defer_fn(function()
    settle(tries - 1)
  end, 40)
end

-- The selection -------------------------------------------------------------------

local kinds = { s = "v", S = "V", ["\19"] = "\22", v = "v", V = "V", ["\22"] = "\22" }

-- The selected lines of text and the kind of selection; nil without one.
local function selection()
  local kind = kinds[fn.mode()]
  if kind then
    return fn.getregion(fn.getpos("v"), fn.getpos("."), { type = kind }), kind
  end
end

-- Where the selection starts and ends, for nvim_buf_set_text.
local function range(kind)
  local a, b = fn.getpos("v"), fn.getpos(".")
  if a[2] > b[2] or (a[2] == b[2] and a[3] > b[3]) then
    a, b = b, a
  end
  local last = #fn.getline(b[2])
  if kind == "V" then
    return a[2] - 1, 0, b[2] - 1, last
  end
  return a[2] - 1, math.min(a[3] - 1, #fn.getline(a[2])), b[2] - 1, math.min(b[3] - 1, last)
end

-- Cmd+C: the selection, or the current line when there is none.
function M.copy()
  local lines, kind = selection()
  fn.setreg("+", lines or { api.nvim_get_current_line() }, kind or "V")
end

function M.cut()
  local selected = selection() ~= nil
  M.copy()
  if selected then
    keys('<C-g>"_d')
  else
    vim.cmd("delete _")
  end
end

-- Cmd+D over a selection: the same text once more, right after it.
function M.duplicate()
  local lines, kind = selection()
  if not lines then
    return
  end
  local _, _, row, col = range(kind)
  if kind == "V" then
    api.nvim_buf_set_lines(0, row + 1, row + 1, true, lines)
  else
    api.nvim_buf_set_text(0, row, col, row, col, lines)
  end
end

-- Cmd+V over a selection replaces it and leaves the cursor after the text.
-- (iTerm2 pastes; long text arrives in pieces, which are collected first.)
local function paste_over_selection()
  local paste = vim.paste
  local pieces
  vim.paste = function(lines, phase)
    local kind = kinds[fn.mode()]
    if not pieces and (phase > 1 or not kind or kind == "\22" or M.vim_keys or not is_text(0)) then
      return paste(lines, phase)
    end
    if pieces and #lines > 0 then
      pieces[#pieces] = pieces[#pieces] .. lines[1]
      vim.list_extend(pieces, lines, 2)
    elseif not pieces then
      pieces = #lines > 0 and vim.list_slice(lines) or { "" }
    end
    if phase == 1 or phase == 2 then
      return true
    end
    local text = pieces
    pieces = nil
    if not kind then
      return paste(text, -1) -- the selection went away meanwhile
    end
    local r1, c1, r2, c2 = range(kind)
    api.nvim_buf_set_text(0, r1, c1, r2, c2, text)
    keys("<Esc>")
    api.nvim_win_set_cursor(0, { r1 + #text, #text[#text] + (#text == 1 and c1 or 0) })
    return true
  end
end

-- Neovim selects a snippet's field up to its last character, counting on that
-- character being part of the selection; here it is not, so take it in.
function M.whole_field()
  if fn.mode() == "s" then
    keys("<C-g>olo<C-g>", "ni")
  end
end

local function snippet_fields()
  local jump = vim.snippet.jump -- expanding one jumps to its first field
  vim.snippet.jump = function(...)
    jump(...)
    keys("<Cmd>lua require('config.jetbrains').whole_field()<CR>")
  end
end

-- Tab / Shift+Tab over a selection move its lines, as many times as pressed.
function M.indent(dir)
  local a, b = fn.line("v"), fn.line(".")
  if a > b then
    a, b = b, a
  end
  local width = fn.shiftwidth()
  local unit = vim.bo.expandtab and (" "):rep(width) or "\t"
  for row = a, b do
    -- Edited in place: the > command would drop the selection.
    if dir > 0 then
      if fn.getline(row) ~= "" then
        api.nvim_buf_set_text(0, row - 1, 0, row - 1, 0, { unit })
      end
    else
      local lead = fn.getline(row):match("^\t") or fn.getline(row):match("^ +") or ""
      api.nvim_buf_set_text(0, row - 1, 0, row - 1, math.min(#lead, width), { "" })
    end
  end
end

-- Moving --------------------------------------------------------------------------

local function to(row, col)
  api.nvim_win_set_cursor(0, { row, col })
end

-- To the end of the next word, or the start of the previous one.
function M.word(dir)
  if dir > 0 and fn.mode() == "i" and require("config.inline").accept_word() then
    return -- a word of the grey suggestion
  end
  local row, col = unpack(api.nvim_win_get_cursor(0))
  local line = api.nvim_get_current_line()
  if dir > 0 then
    if col >= #line then
      return row < api.nvim_buf_line_count(0) and to(row + 1, 0)
    end
    local stop = fn.matchend(line:sub(col + 1), [[^\s*\%(\k\+\|\%(\k\@!\S\)\+\)]])
    to(row, stop < 0 and #line or col + stop)
  else
    if col == 0 then
      return row > 1 and to(row - 1, #fn.getline(row - 1))
    end
    to(row, math.max(0, fn.match(line:sub(1, col), [[\%(\k\+\|\%(\k\@!\S\)\+\)\s*$]])))
  end
end

-- Home goes to the first character of the line, from there to the margin.
function M.line_edge(dir)
  local row, col = unpack(api.nvim_win_get_cursor(0))
  local line = api.nvim_get_current_line()
  if dir > 0 then
    return to(row, #line)
  end
  local text = #line:match("^%s*")
  to(row, col == text and 0 or text)
end

-- Find ----------------------------------------------------------------------------

-- Cmd+F: search as you type; a selection inside one line is what to look for.
-- While the line of Cmd+F is open, Enter steps through the matches and Esc
-- closes it where the cursor is, as in the IDE. A / typed in Vim's own way
-- keeps Vim's Enter and Esc.
local finding = false

function M.find()
  local lines, kind = selection()
  local text = ""
  if lines and kind == "v" and #lines == 1 then
    text = fn.escape(lines[1], [[\/.*$^~[]])
  end
  local function open()
    finding = true
    keys(fn.mode():sub(1, 1) == "i" and "<C-\\><C-o>/" or "/")
    api.nvim_feedkeys(text, "n", false)
  end
  if not lines then
    return open()
  end
  -- Leaving a selection ends in either mode, and only after a moment.
  keys("<Esc>")
  vim.defer_fn(open, 20)
end

local function in_find()
  return finding and fn.getcmdtype() == "/" and fn.getcmdline() ~= ""
end

local function close_find()
  local ok, line = pcall(fn.search, fn.getcmdline(), "nw")
  if not ok or line == 0 then
    return "<C-c>" -- nothing found: back to where it began
  end
  vim.schedule(function()
    vim.cmd("nohlsearch")
  end)
  return "<CR>"
end

-- Cmd+G / Cmd+Shift+G: next / previous occurrence of what was looked for.
function M.occurrence(dir)
  local pattern = fn.getreg("/")
  if pattern == "" then
    return M.find()
  end
  if fn.search(pattern, dir > 0 and "w" or "bw") == 0 then
    return vim.notify("Not found: " .. pattern)
  end
  vim.v.hlsearch = 1
  vim.cmd("silent! foldopen!")
end

function M.go_to_line()
  vim.ui.input({ prompt = "Go to line[:column] " }, function(answer)
    local line, col = (answer or ""):match("^%s*(%d+):?(%d*)")
    if line then
      vim.cmd("normal! m'")
      local row = math.max(1, math.min(tonumber(line), api.nvim_buf_line_count(0)))
      to(row, math.min(math.max((tonumber(col) or 1) - 1, 0), #fn.getline(row)))
      vim.cmd("normal! zz")
    end
  end)
end

-- Editor tabs ---------------------------------------------------------------------

-- Cmd+W closes the file; with the last one Neovim itself, which is the way
-- back to tuiple or the shell it was opened from.
function M.close()
  if not is_text(0) then
    return vim.cmd("silent! close")
  end
  if #fn.getbufinfo({ buflisted = 1 }) <= 1 then
    return vim.cmd("confirm qall")
  end
  Snacks.bufdelete()
end

-- Git -----------------------------------------------------------------------------

local function git(args, done)
  local root = LazyVim.root.git()
  local env = { GIT_TERMINAL_PROMPT = "0", GIT_MERGE_AUTOEDIT = "no" }
  vim.system(vim.list_extend({ "git" }, args), { cwd = root, text = true, env = env }, vim.schedule_wrap(done))
end

local function report(title)
  return function(res)
    local text = vim.trim((res.stdout or "") .. "\n" .. (res.stderr or ""))
    vim.notify(text ~= "" and text or "done", res.code == 0 and vim.log.levels.INFO or vim.log.levels.ERROR, {
      title = title,
    })
    vim.cmd("silent! checktime")
  end
end

-- Cmd+T: Update Project.
function M.update_project()
  vim.cmd("silent! wall")
  vim.notify("Updating…", vim.log.levels.INFO, { title = "Update project" })
  git({ "pull" }, report("Update project"))
end

-- Cmd+Shift+K: push, after showing what would go.
function M.push()
  git({ "log", "--oneline", "@{upstream}..HEAD" }, function(res)
    local args, question = { "push" }, nil
    if res.code ~= 0 then
      args, question = { "push", "--set-upstream", "origin", "HEAD" }, "Push this branch to origin for the first time?"
    elseif vim.trim(res.stdout) == "" then
      return vim.notify("Nothing to push", vim.log.levels.INFO, { title = "Push" })
    else
      question = "Push these commits?\n\n" .. vim.trim(res.stdout)
    end
    if fn.confirm(question, "&Push\n&Cancel", 1) == 1 then
      git(args, report("Push"))
    end
  end)
end

-- Jumps ---------------------------------------------------------------------------

-- Go to declaration with a single answer jumps without showing a list. The
-- picker asks insert mode to stop first, which Neovim only does on the next
-- key — so the jump would sit there until one is pressed. Leave insert mode
-- for it instead.
local function jump_at_once()
  local actions = require("snacks.picker.actions")
  local jump = actions.jump
  actions.jump = function(...)
    if fn.mode():sub(1, 1) ~= "i" or not is_text(0) then
      return jump(...)
    end
    local args = vim.F.pack_len(...)
    hold = true
    keys("<C-\\><C-n>")
    vim.defer_fn(function()
      hold = false
      local ok, err = pcall(jump, vim.F.unpack_len(args))
      vim.schedule(settle)
      if not ok then
        error(err)
      end
    end, 10)
  end
end

-- Setup ---------------------------------------------------------------------------

local function options()
  local opt = vim.opt
  opt.selection = "exclusive" -- the cursor stands between characters
  opt.selectmode = "mouse,key"
  opt.keymodel = "startsel,stopsel"
  opt.whichwrap = "b,s,<,>,[,]"
  opt.virtualedit = "block,onemore"
  opt.guicursor = "n-c-sm:block,i-ci-ve-v:ver25,r-cr-o:hor20"
end

local function autocmds()
  local group = api.nvim_create_augroup("ide_jetbrains", { clear = true })
  api.nvim_create_autocmd("CmdlineLeave", {
    group = group,
    callback = function()
      finding = false
    end,
  })
  api.nvim_create_autocmd("ModeChanged", {
    group = group,
    pattern = { "*:n", "*:[vV\22]*" },
    callback = vim.schedule_wrap(settle),
  })
  -- A paste over a selection, for one, ends as if Ctrl+O had been pressed,
  -- with the next letter taken for a command. Only Ctrl+O itself may do that.
  api.nvim_create_autocmd("ModeChanged", {
    group = group,
    pattern = "*:niI",
    callback = function()
      if vim.v.event.old_mode ~= "i" and vim.v.event.old_mode ~= "ic" then
        vim.defer_fn(function()
          if fn.mode(1) == "niI" and fn.state("mo") == "" then
            keys("<Esc>")
          end
        end, 10)
      end
    end,
  })
  api.nvim_create_autocmd({ "BufEnter", "WinEnter", "BufWinEnter" }, {
    group = group,
    callback = vim.schedule_wrap(settle),
  })
  -- One long insert would be one undo step. A pause in the typing ends a
  -- step instead, so Cmd+Z takes back a word or a line, not the whole hour.
  local seen
  api.nvim_create_autocmd("CursorHoldI", {
    group = group,
    callback = function(ev)
      local now = ev.buf .. ":" .. api.nvim_buf_get_changedtick(ev.buf)
      if seen ~= now and not M.vim_keys then
        seen = now
        keys("<C-g>u")
      end
    end,
  })
end

-- The shortcuts of config/keymaps.lua are written for the modes they make
-- sense in there. Here everything happens in insert or select mode, so each
-- gets a counterpart in those.
local function adopt()
  local function ide_key(lhs)
    return lhs:find("^<[SM]?%-?D%-")
      or lhs:find("^<[SMD]?%-?F%d+>$")
      or lhs:find("^<M%-%d>$")
      or lhs == "<M-Up>"
      or lhs == "<M-Down>"
      or lhs == "<M-CR>"
      or lhs == "<M-C-O>"
      or lhs == "<M-S-Up>"
      or lhs == "<M-S-Down>"
  end
  local by_mode = {}
  for _, mode in ipairs({ "n", "i", "x" }) do
    by_mode[mode] = {}
    for _, m in ipairs(api.nvim_get_keymap(mode)) do
      if ide_key(m.lhs) then
        by_mode[mode][m.lhs] = m
      end
    end
  end
  local all = vim.tbl_extend("keep", {}, by_mode.n, by_mode.i, by_mode.x)
  for lhs, any in pairs(all) do
    local n, i, x = by_mode.n[lhs], by_mode.i[lhs], by_mode.x[lhs]
    if not i and n then
      if n.callback and n.expr ~= 1 then
        map("i", lhs, n.callback, { desc = n.desc })
      elseif n.rhs and n.rhs:find("^<Cmd>") then
        map("i", lhs, n.rhs, { desc = n.desc })
      else
        map("i", lhs, "<C-o>" .. lhs, { remap = true, desc = n.desc })
      end
    end
    map("s", lhs, (x and "<C-g>" or "<Esc>") .. lhs, { remap = true, desc = any.desc })
  end
end

local function shortcuts()
  local both = { "i", "s" }
  local all = { "n", "i", "s", "x" }
  local me = "<Cmd>lua require('config.jetbrains')."

  map(all, "<D-c>", M.copy, { desc = "Copy" })
  map(all, "<D-x>", M.cut, { desc = "Cut" })
  map("s", "<D-d>", M.duplicate, { desc = "Duplicate selection" })
  map("s", "<D-a>", "<Esc><D-a>", { remap = true, desc = "Select all" })
  -- A selection typed over or erased never lands in the clipboard.
  map("s", "<BS>", '<C-g>"_d', { desc = "Delete selection" })
  map("s", "<Del>", '<C-g>"_d', { desc = "Delete selection" })
  map("s", "<D-BS>", '<C-g>"_d', { desc = "Delete selection" })
  map("i", "<M-BS>", "<C-g>u<C-w>", { desc = "Delete word" })
  map("i", "<M-Del>", '<C-o>"_de', { desc = "Delete to word end" })

  for lhs, dir in pairs({ ["<Tab>"] = 1, ["<S-Tab>"] = -1 }) do
    map("s", lhs, function()
      if vim.snippet.active({ direction = dir }) then
        vim.snippet.jump(dir)
      else
        M.indent(dir)
      end
    end, { desc = dir > 0 and "Indent selection" or "Unindent selection" })
  end
  map("i", "<S-Tab>", function()
    return vim.snippet.active({ direction = -1 }) and "<Cmd>lua vim.snippet.jump(-1)<CR>" or "<C-d>"
  end, { expr = true, desc = "Unindent line" })

  -- By words with Option, to the edges of the line with Cmd; Shift selects.
  -- (<M-b> and <M-f> are what iTerm2's own profile sends for Option+arrows.)
  local moves = {
    { { "<M-Left>", "<M-b>" }, "<M-S-Left>", "word(-1)", "Word left" },
    { { "<M-Right>", "<M-f>" }, "<M-S-Right>", "word(1)", "Word right" },
    { { "<D-Left>", "<Home>" }, { "<S-D-Left>", "<S-Home>" }, "line_edge(-1)", "Line start" },
    { { "<D-Right>", "<End>" }, { "<S-D-Right>", "<S-End>" }, "line_edge(1)", "Line end" },
  }
  for _, m in ipairs(moves) do
    local go = me .. m[3] .. "<CR>"
    for _, lhs in ipairs(m[1]) do
      map("i", lhs, go, { desc = m[4] })
      map("s", lhs, "<Esc>" .. go, { desc = m[4] })
    end
    for _, lhs in ipairs(type(m[2]) == "table" and m[2] or { m[2] }) do
      map("i", lhs, "<C-\\><C-o>v<C-g>" .. go, { desc = "Select: " .. m[4] })
      map("s", lhs, go, { desc = "Select: " .. m[4] })
    end
  end

  map(all, "<D-f>", M.find, { desc = "Find in file" })
  for lhs, dir in pairs({ ["<D-g>"] = 1, ["<S-D-g>"] = -1, ["<D-G>"] = -1 }) do
    map({ "n", "i" }, lhs, function()
      M.occurrence(dir)
    end, { desc = dir > 0 and "Next occurrence" or "Previous occurrence" })
    map("s", lhs, "<Esc>" .. lhs, { remap = true })
    map("c", lhs, dir > 0 and "<C-g>" or "<C-t>", { desc = "Next / previous match while typing" })
  end
  for lhs, m in pairs({ ["<CR>"] = "<C-g>", ["<S-CR>"] = "<C-t>", ["<Esc>"] = close_find }) do
    map("c", lhs, function()
      if not in_find() then
        return lhs == "<S-CR>" and "<CR>" or lhs == "<Esc>" and "<C-c>" or lhs
      end
      return type(m) == "function" and m() or m
    end, { expr = true, desc = "Find in file: next, previous, close" })
  end
  -- Esc clears what search and completion left on screen; there is no mode
  -- to leave.
  map("i", "<Esc>", function()
    if not is_text(0) then
      return keys("<Esc>") -- a list or a prompt has its own idea of it
    end
    vim.cmd("nohlsearch")
    if vim.snippet.active() then
      vim.snippet.stop()
    end
    if M.vim_keys then
      keys("<Esc>")
    end
  end, { desc = "Clear search highlight" })
  map("s", "<Esc>", "<Esc>", { desc = "Drop the selection" })

  local function add(lhs, rhs, desc)
    for _, l in ipairs(type(lhs) == "table" and lhs or { lhs }) do
      map({ "n", "i" }, l, rhs, { desc = desc })
      map("s", l, "<Esc>" .. l, { remap = true, desc = desc })
    end
  end
  add("<D-w>", M.close, "Close file")
  add({ "<S-D-[>", "<D-{>" }, "<Cmd>BufferLineCyclePrev<CR>", "Previous editor tab")
  add({ "<S-D-]>", "<D-}>" }, "<Cmd>BufferLineCycleNext<CR>", "Next editor tab")
  add("<D-l>", M.go_to_line, "Go to line")
  add("<D-n>", vim.lsp.buf.code_action, "Generate / intention actions")
  for lhs, m in pairs({ ["<D-1>"] = "<M-1>", ["<D-9>"] = "<M-9>", ["<D-k>"] = "<M-9>" }) do
    local desc = lhs == "<D-1>" and "Project tree" or "Commit (lazygit)"
    map({ "n", "i", "s", "t" }, lhs, m, { remap = true, desc = desc })
  end
  add({ "<S-D-k>", "<D-K>" }, M.push, "Push")
  add("<D-t>", M.update_project, "Update project (git pull)")
  add({ "<S-D-c>", "<D-C>" }, function()
    fn.setreg("+", api.nvim_buf_get_name(0))
    vim.notify("Copied the path")
  end, "Copy path")
end

function M.setup()
  options()
  adopt()
  shortcuts()
  autocmds()
  jump_at_once()
  paste_over_selection()
  snippet_fields()
  api.nvim_create_user_command("VimKeys", function()
    M.vim_keys = not M.vim_keys
    vim.notify(M.vim_keys and "Vim modes are on — :VimKeys returns to JetBrains keys" or "JetBrains keys are on")
    if M.vim_keys then
      vim.cmd.stopinsert()
    else
      vim.schedule(settle)
    end
  end, { desc = "Switch between JetBrains keys and Vim modes" })
  require("config.iterm").setup()
  vim.schedule(settle)
end

return M
