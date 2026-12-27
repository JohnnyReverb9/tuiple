-- Grey whole-line suggestions, like the IDE's full line completion: Tab takes
-- the line, Option+Right a word of it, anything else goes on typing.
--
-- They come from a small code model running on this machine (llama.cpp's
-- llama-server), so no code leaves it and it works for any language. Off
-- until settings.json says  "inline_ai": "local"  (tuiple: , → Neovim).

local M = {}

local api, fn = vim.api, vim.fn
local ide = require("config.ide").settings

local PORT = tonumber(vim.env.NVIM_IDE_LLAMA_PORT) or 8012
local URL = ("http://127.0.0.1:%d"):format(PORT)
local DELAY = 120 -- ms of quiet before asking
-- Context, in lines and at most so many bytes. What follows the cursor is read
-- anew for every letter, so there is little of it. What precedes it is
-- remembered as long as it begins at the same line, hence the steps.
local BEFORE, BEFORE_BYTES, STEP = 200, 6000, 16
local AFTER, AFTER_BYTES = 10, 500
local MAX_LINE = 400 -- bytes; minified code is not worth asking about
local MAX_LINES = 6 -- of a suggestion on an empty line
-- Seconds without a question after which the server frees the model's memory;
-- the next question loads it again.
local IDLE = tonumber(vim.env.NVIM_IDE_LLAMA_IDLE) or 300

local ns = api.nvim_create_namespace("ide_inline")
local shown ---@type { buf: integer, row: integer, col: integer, text: string }?
local asking ---@type vim.SystemObj?
local ticket = 0 -- only the latest question's answer counts
local ready = false

-- The server ----------------------------------------------------------------------

local job
local function notify(text, level)
  vim.notify(text, level or vim.log.levels.INFO, { title = "Line completion" })
end

-- done(up, busy): busy while a server loads the model or downloads it.
local function healthy(done)
  vim.system({ "curl", "-s", "--noproxy", "*", "-m", "2", "-o", "/dev/null", "-w", "%{http_code}", URL .. "/health" }, {
    text = true,
  }, function(res)
    done(res.stdout == "200", res.stdout == "503")
  end)
end

local waiting = false
local wait

-- Of several Neovims opened together one starts the server: the port would
-- accept a server of each. A folder is the lock, held until the server answers
-- its first questions; one left behind counts for ten seconds.
local function first_to_start()
  local lock = ("%s/nvim-ide-llama-%d.lock"):format(vim.uv.os_tmpdir(), PORT)
  local held = vim.uv.fs_stat(lock)
  if held and os.time() - held.mtime.sec > 10 then
    vim.uv.fs_rmdir(lock)
  end
  if not vim.uv.fs_mkdir(lock, 448) then
    return false
  end
  vim.defer_fn(function()
    vim.uv.fs_rmdir(lock)
  end, 5000)
  return true
end

-- Uses the server another Neovim started, or starts one that ends with this.
local function start()
  healthy(vim.schedule_wrap(function(up, busy)
    if up then
      ready = true
      return
    end
    if job or waiting then
      return
    end
    if busy then
      return wait()
    end
    if fn.executable("llama-server") == 0 then
      return notify("Needs llama.cpp: brew install llama.cpp", vim.log.levels.WARN)
    end
    if not first_to_start() then
      return vim.defer_fn(start, 1500)
    end
    job = fn.jobstart({
      "llama-server",
      "-hf",
      ide.inline_model,
      "--host",
      "127.0.0.1",
      "--port",
      tostring(PORT),
      "-ngl",
      "99",
      "-c",
      "8192",
      "-np",
      "1",
      "-b",
      "4096", -- the server cuts the context to a part of this
      "-ub",
      "1024",
      "--cache-reuse",
      "64",
      "--sleep-idle-seconds",
      tostring(IDLE),
      -- Only editors ask it: by default any web page could, and could read
      -- the code last sent.
      "--cors-origins",
      "localhost",
      "--no-slots",
      "--no-ui",
    }, {
      on_exit = function(_, code)
        job, ready = nil, false
        if code ~= 0 and code ~= 143 and vim.v.exiting == vim.NIL then
          notify(("llama-server stopped (exit code %d)"):format(code), vim.log.levels.WARN)
        end
      end,
    })
    wait()
  end))
end

-- The first start downloads the model, which takes as long as it takes.
function wait()
  waiting = true
  local waited = 0
  local timer = assert(vim.uv.new_timer())
  timer:start(1000, 1000, function()
    waited = waited + 1
    healthy(vim.schedule_wrap(function(ok, busy)
      if timer:is_closing() then
        return
      end
      if ok or not (job or busy) then
        ready, waiting = ok, false
        timer:close()
        if ok and waited > 20 then
          notify("Ready")
        end
      elseif waited == 15 then
        notify("Preparing the model; the first time it is downloaded")
      end
    end))
  end)
end

-- What is on screen ---------------------------------------------------------------

function M.visible()
  return shown ~= nil
end

local function hide()
  if shown then
    if api.nvim_buf_is_valid(shown.buf) then
      api.nvim_buf_clear_namespace(shown.buf, ns, 0, -1)
    end
    shown = nil
  end
end

local function show(buf, row, col, text)
  hide()
  if text:gsub("%s", "") == "" then
    return
  end
  local lines = vim.split(text, "\n")
  local below = {}
  for i = 2, #lines do
    below[#below + 1] = { { (lines[i]:gsub("\t", (" "):rep(vim.bo[buf].tabstop))), "Comment" } }
  end
  api.nvim_buf_set_extmark(buf, ns, row, col, {
    virt_text = { { lines[1], "Comment" } },
    virt_text_pos = "inline",
    virt_lines = #below > 0 and below or nil,
    right_gravity = true,
  })
  shown = { buf = buf, row = row, col = col, text = text }
end

local function menu_open()
  local ok, blink = pcall(require, "blink.cmp")
  return ok and blink.is_menu_visible()
end

-- Asking --------------------------------------------------------------------------

-- The model may repeat what already follows the cursor, or run on.
local function tidy(text, line_before, line_after)
  text = text:gsub("\r", "")
  if line_before:find("%S") or line_after:find("%S") then
    text = text:match("^[^\n]*")
  else
    local lines = vim.split(text, "\n")
    local out = {}
    for i, l in ipairs(lines) do
      if #out >= MAX_LINES or (i > 1 and not l:find("%S")) then
        break
      end
      out[#out + 1] = l
    end
    text = table.concat(out, "\n")
  end
  text = text:gsub("%s+$", "")
  local rest = vim.trim(line_after)
  if rest ~= "" and #text > #rest and vim.endswith(text, rest) then
    text = text:sub(1, #text - #rest)
  end
  return text
end

local function before_cursor(buf, row)
  local first = math.max(0, row - BEFORE)
  first = first - first % STEP
  local lines = api.nvim_buf_get_lines(buf, first, row, false)
  local size = 0
  for _, l in ipairs(lines) do
    size = size + #l + 1
  end
  local from = 1
  while size > BEFORE_BYTES and from <= #lines do
    for i = from, math.min(from + STEP - 1, #lines) do
      size = size - #lines[i] - 1
    end
    from = from + STEP
  end
  if from > #lines then
    return ""
  end
  return table.concat(lines, "\n", from) .. "\n"
end

local function after_cursor(buf, row, rest)
  local text = rest .. "\n" .. table.concat(api.nvim_buf_get_lines(buf, row + 1, row + 1 + AFTER, false), "\n")
  if #text <= AFTER_BYTES then
    return text
  end
  -- Not through the middle of a character.
  return text:sub(1, AFTER_BYTES + vim.str_utf_start(text, AFTER_BYTES + 1))
end

local function ask()
  local buf = api.nvim_get_current_buf()
  if vim.bo[buf].buftype ~= "" or not vim.bo[buf].modifiable or fn.mode():sub(1, 1) ~= "i" or menu_open() then
    return
  end
  if not ready then
    return
  end
  local row, col = unpack(api.nvim_win_get_cursor(0))
  row = row - 1
  local line = api.nvim_get_current_line()
  local before, after = line:sub(1, col), line:sub(col + 1)
  -- In the middle of a word there is nothing to add.
  if after:find("^[%w_]") or #line > MAX_LINE then
    return
  end
  local multi = not before:find("%S") and not after:find("%S")
  local body = vim.json.encode({
    input_prefix = before_cursor(buf, row),
    prompt = before,
    input_suffix = after_cursor(buf, row, after),
    n_predict = multi and 96 or 40,
    temperature = 0,
    stop = multi and { "\n\n" } or { "\n" },
    stream = false,
    cache_prompt = true,
    t_max_predict_ms = 800,
  })
  ticket = ticket + 1
  local mine, tick = ticket, api.nvim_buf_get_changedtick(buf)
  asking = vim.system(
    { "curl", "-s", "--noproxy", "*", "-m", "10", "-H", "Content-Type: application/json", "-d", "@-", URL .. "/infill" },
    { stdin = body, text = true },
    vim.schedule_wrap(function(res)
      if mine ~= ticket then
        return
      end
      asking = nil
      if res.code == 7 then
        ready = false -- the Neovim that ran the server is gone
        return start()
      end
      local ok, answer = pcall(vim.json.decode, res.stdout or "")
      if not ok or type(answer) ~= "table" or type(answer.content) ~= "string" then
        return
      end
      local at = api.nvim_win_get_cursor(0)
      if
        not api.nvim_buf_is_valid(buf)
        or api.nvim_get_current_buf() ~= buf
        or api.nvim_buf_get_changedtick(buf) ~= tick
        or at[1] - 1 ~= row
        or at[2] ~= col
        or fn.mode():sub(1, 1) ~= "i"
        or menu_open()
      then
        return
      end
      show(buf, row, col, tidy(answer.content, before, after))
    end)
  )
end

local timer = assert(vim.uv.new_timer())

local function cancel()
  timer:stop()
  ticket = ticket + 1
  if asking then
    asking:kill("sigterm")
    asking = nil
  end
end

-- Typing what the suggestion says keeps the rest of it on screen.
local function follow()
  if not shown or shown.buf ~= api.nvim_get_current_buf() then
    return false
  end
  local row, col = unpack(api.nvim_win_get_cursor(0))
  if row - 1 ~= shown.row or col <= shown.col then
    return row - 1 == shown.row and col == shown.col
  end
  local typed = api.nvim_get_current_line():sub(shown.col + 1, col)
  if vim.startswith(shown.text, typed) and #typed < #shown.text then
    show(shown.buf, shown.row, col, shown.text:sub(#typed + 1))
    return true
  end
  return false
end

local function changed()
  if follow() then
    return
  end
  cancel()
  hide()
  timer:start(DELAY, 0, vim.schedule_wrap(ask))
end

-- Taking it (plugins/completion.lua has Tab) ----------------------------------------

local function insert(text)
  local s = shown
  if not s then
    return false
  end
  cancel()
  hide()
  local lines = vim.split(text, "\n")
  fn.feedkeys(vim.keycode("<C-g>u"), "n") -- one Cmd+Z takes it back
  vim.schedule(function()
    api.nvim_buf_set_text(s.buf, s.row, s.col, s.row, s.col, lines)
    api.nvim_win_set_cursor(0, { s.row + #lines, #lines[#lines] + (#lines == 1 and s.col or 0) })
  end)
  return true
end

function M.accept()
  return shown ~= nil and not menu_open() and insert(shown.text)
end

function M.accept_word()
  if not shown or menu_open() then
    return false
  end
  local rest = shown.text
  local word = rest:match("^%s*[%w_]+") or rest:match("^%s*[^%w_%s]+") or rest
  return insert(word)
end

function M.setup()
  if ide.inline_ai ~= "local" then
    return
  end
  local group = api.nvim_create_augroup("ide_inline", { clear = true })
  api.nvim_create_autocmd({ "TextChangedI", "CursorMovedI" }, { group = group, callback = changed })
  api.nvim_create_autocmd({ "InsertLeave", "BufLeave" }, {
    group = group,
    callback = function()
      cancel()
      hide()
    end,
  })
  api.nvim_create_autocmd("User", {
    group = group,
    pattern = "BlinkCmpMenuOpen",
    callback = function()
      cancel()
      hide()
    end,
  })
  api.nvim_create_autocmd(
    "User",
    { group = group, pattern = "BlinkCmpMenuClose", callback = vim.schedule_wrap(changed) }
  )
  api.nvim_create_autocmd("VimLeavePre", {
    group = group,
    callback = function()
      if job then
        fn.jobstop(job)
      end
    end,
  })
  start()
end

return M
