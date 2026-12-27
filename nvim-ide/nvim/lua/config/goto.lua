-- "Go to declaration" as the IDE does it: by Cmd+B, by Cmd+click, by the middle
-- button. On the declaration itself it shows the usages, and on the path of a
-- file ({include file="a/b.tpl"}, url: "/modules/x.do") it opens that file.

local M = {}

local fn, api = vim.fn, vim.api

-- The text between the quotes the cursor is in, else the word with its slashes.
local function path_at_cursor()
  local line, col = api.nvim_get_current_line(), api.nvim_win_get_cursor(0)[2] + 1
  if #line > 2000 then
    return
  end
  local from, quote
  for i = 1, #line do
    local c = line:sub(i, i)
    if quote and c == quote then
      if col >= from and col <= i then
        return line:sub(from + 1, i - 1)
      end
      quote = nil
    elseif not quote and (c == '"' or c == "'") then
      from, quote = i, c
    end
  end
  return fn.expand("<cfile>")
end

-- Of files with one name the ones close to this file are the likely ones.
local function nearest_first(files)
  local here = vim.split(vim.fs.normalize(api.nvim_buf_get_name(0)), "/")
  local shared = {}
  for _, f in ipairs(files) do
    local n = 0
    for i, part in ipairs(vim.split(f, "/")) do
      if part ~= here[i] then
        break
      end
      n = i
    end
    shared[f] = n
  end
  table.sort(files, function(a, b)
    if shared[a] ~= shared[b] then
      return shared[a] > shared[b]
    end
    return a < b
  end)
  return files
end

-- Files of the project the text may mean. The server's folders are not ours
-- ("/var/www/site/php/a.php", "/modules/x.do"), so the longest end that some
-- file of the project has is what counts.
function M.files_named(text)
  local path = text:gsub("[?#].*$", ""):gsub("^%a+://[^/]*", ""):gsub("\\", "/")
  if not path:find("%.%w+$") or path:find("[%s*<>|]") then
    return {}
  end
  local here = vim.fs.normalize(vim.fs.joinpath(vim.fs.dirname(api.nvim_buf_get_name(0)), path))
  if path:sub(1, 1) ~= "/" and vim.uv.fs_stat(here) then
    return { here }
  end
  local parts = vim.tbl_filter(function(p)
    return p ~= "" and p ~= "." and p ~= ".."
  end, vim.split(path, "/"))
  if #parts == 0 then
    return {}
  end
  local root = fn.getcwd()
  local name = parts[#parts]
  local cmd = { "rg", "--files", "--no-messages", "--glob", "**/" .. name:gsub("[%[%]{}?*]", "\\%0"), root }
  local ok, res = pcall(function()
    return vim.system(cmd, { text = true }):wait(3000)
  end)
  if not ok or not res.stdout then
    return {}
  end
  local found = vim.split(res.stdout, "\n", { trimempty = true })
  for i = 1, #parts do
    local ending = "/" .. table.concat(parts, "/", i)
    local hits = vim.tbl_filter(function(f)
      return vim.endswith(f, ending)
    end, found)
    if #hits > 0 then
      return nearest_first(hits)
    end
  end
  return {}
end

local function open(file)
  vim.cmd("normal! m'")
  vim.cmd.edit(fn.fnameescape(file))
end

local function open_file_at_cursor()
  local text = path_at_cursor()
  local files = text and M.files_named(text) or {}
  if #files == 1 then
    open(files[1])
  elseif #files > 1 then
    vim.ui.select(files, {
      prompt = "Open",
      format_item = function(f)
        return fn.fnamemodify(f, ":.")
      end,
    }, function(f)
      if f then
        open(f)
      end
    end)
  end
  return #files > 0
end

local function covers(loc, uri, pos)
  local range = loc.targetSelectionRange or loc.range
  if (loc.targetUri or loc.uri) ~= uri or not range then
    return false
  end
  local s, e = range.start, range["end"]
  local after = pos.line > s.line or (pos.line == s.line and pos.character >= s.character)
  local before = pos.line < e.line or (pos.line == e.line and pos.character <= e.character)
  return after and before
end

function M.declaration()
  local buf, win = api.nvim_get_current_buf(), api.nvim_get_current_win()
  if open_file_at_cursor() then
    return
  end
  local method = "textDocument/definition"
  if #vim.lsp.get_clients({ bufnr = buf, method = method }) == 0 then
    return vim.notify("No declaration to go to", vim.log.levels.INFO)
  end
  local cursor = api.nvim_win_get_cursor(win)
  vim.lsp.buf_request_all(buf, method, function(client)
    return vim.lsp.util.make_position_params(win, client.offset_encoding)
  end, function(results)
    -- An answer for a place the cursor has left is of no use.
    if not api.nvim_win_is_valid(win) or api.nvim_get_current_win() ~= win or api.nvim_win_get_buf(win) ~= buf then
      return
    end
    if not vim.deep_equal(api.nvim_win_get_cursor(win), cursor) then
      return
    end
    local uri, any, here = vim.uri_from_bufnr(buf), false, false
    for id, r in pairs(results) do
      local client = vim.lsp.get_client_by_id(id)
      local list = r.result or {}
      if not vim.islist(list) then
        list = { list }
      end
      for _, loc in ipairs(list) do
        any = true
        local pos = client and vim.lsp.util.make_position_params(win, client.offset_encoding).position
        here = here or (pos ~= nil and covers(loc, uri, pos))
      end
    end
    if here then
      Snacks.picker.lsp_references({ include_declaration = false })
    elseif any then
      Snacks.picker.lsp_definitions()
    else
      vim.notify("No declaration found", vim.log.levels.INFO)
    end
  end)
end

-- A click with a modifier or with the middle button. Trees and lists have
-- nothing to declare; there it only moves the cursor.
function M.click()
  local at = fn.getmousepos()
  if at.winid == 0 or at.line == 0 or not api.nvim_win_is_valid(at.winid) then
    return
  end
  api.nvim_set_current_win(at.winid)
  local line = fn.getbufline(api.nvim_win_get_buf(at.winid), at.line)[1] or ""
  local on_text = at.column <= #line
  api.nvim_win_set_cursor(at.winid, { at.line, math.max(0, math.min(at.column - 1, #line)) })
  if on_text and vim.bo.buftype == "" then
    M.declaration()
  end
end

return M
