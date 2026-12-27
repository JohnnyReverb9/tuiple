-- One Neovim is one project, as an IDE window is: the tree, git, the terminal
-- and every search work in the same folder, wherever Neovim was started from
-- and whichever window has the cursor.
--
-- The project is the repository (or .idea folder) of the first file opened.
-- A file of another project opened later moves everything there; a library's
-- source reached by a jump, or a stray file, does not.

local M = {}

local fs, uv = vim.fs, vim.uv
local home = fs.normalize(uv.os_homedir() or "~")

local TOP = { ".git", ".idea" }
local MARKERS = {
  "go.mod",
  "composer.json",
  "package.json",
  "pyproject.toml",
  "requirements.txt",
  "Cargo.toml",
  "Gemfile",
  "pom.xml",
  "build.gradle",
  "build.gradle.kts",
  "pubspec.yaml",
  "Package.swift",
  "CMakeLists.txt",
  "Makefile",
}

local current ---@type string?

local function inside(path, dir)
  return path == dir or vim.startswith(path, dir == "/" and dir or dir .. "/")
end

-- The nearest folder above path with one of these in it, never the home
-- folder or anything above it.
local function above(path, names)
  local found = fs.find(names, { path = path, upward = true, stop = fs.dirname(home) })[1]
  local dir = found and fs.dirname(found)
  return dir and not inside(home, dir) and dir or nil
end

-- The path of the file in a buffer; nil for lists, terminals and the like.
local function file_of(buf)
  if not vim.api.nvim_buf_is_valid(buf) or vim.bo[buf].buftype ~= "" then
    return
  end
  local name = vim.api.nvim_buf_get_name(buf)
  if name ~= "" and not name:find("^%w[%w+.-]+://") then
    return fs.normalize(name)
  end
end

-- Libraries live outside the home folder or in its hidden ones.
local function own(dir)
  return inside(dir, home) and not dir:sub(#home + 2):find("^%.")
end

local function set(dir)
  current = dir
  if fs.normalize(uv.cwd() or "") ~= dir then
    vim.cmd.cd({ args = { vim.fn.fnameescape(dir) }, mods = { silent = true } })
  end
end

local function follow(buf)
  local file = file_of(buf)
  if file and vim.fn.isdirectory(file) == 1 then -- nvim some/folder
    return current or set(file)
  end
  if not file or (current and inside(file, current)) then
    return
  end
  local dir = fs.dirname(file)
  local top = above(dir, TOP)
  if not current then
    local cwd = fs.normalize(uv.cwd() or home)
    local here = not inside(home, cwd) and inside(file, cwd) and cwd or nil
    set(top or above(dir, MARKERS) or here or dir)
  elseif top and own(top) then
    set(top)
  end
end

-- The project's folder.
function M.root()
  return current or fs.normalize(uv.cwd() or home)
end

-- The project's repository; nil when it is not in one.
function M.git()
  local found = fs.find(".git", { path = M.root(), upward = true })[1]
  return found and fs.dirname(found)
end

function M.setup()
  -- LazyVim's own pickers ask this too.
  vim.g.root_spec = { "cwd" }
  local group = vim.api.nvim_create_augroup("ide_project", { clear = true })
  vim.api.nvim_create_autocmd({ "BufEnter", "BufFilePost" }, {
    group = group,
    callback = function(ev)
      follow(ev.buf)
    end,
  })
  -- Another folder chosen by hand (:cd, a project from the start screen).
  vim.api.nvim_create_autocmd("DirChanged", {
    group = group,
    callback = function()
      current = fs.normalize(uv.cwd() or home)
    end,
  })
end

-- Windows ---------------------------------------------------------------------------

-- Hides lazygit, which covers the rest; true when it was there.
local function uncover()
  local covered = vim.bo.buftype == "terminal" and vim.api.nvim_win_get_config(0).relative ~= ""
  if covered then
    vim.cmd.hide()
  end
  return covered
end

-- Cmd+1: opens the tree, or moves to it, or closes it when already there.
function M.tree()
  local covered = uncover() -- the cursor is in the tree now if it came from there
  local tree = Snacks.picker.get({ source = "explorer" })[1]
  if not tree then
    Snacks.explorer({ cwd = M.root() })
  elseif tree:is_focused() and not covered then
    tree:close()
  else
    tree:focus("list", { show = true })
  end
end

function M.lazygit()
  if vim.bo.filetype == "snacks_terminal" and vim.api.nvim_buf_get_name(0):find("lazygit$") then
    return vim.cmd.hide()
  end
  local repo = M.git()
  if repo then
    return Snacks.lazygit({ cwd = repo })
  end
  local dir = vim.fn.fnamemodify(M.root(), ":~")
  local choices = { "Create a Git repository", "Cancel" }
  vim.ui.select(choices, { prompt = dir .. " is not in Git" }, function(choice)
    if choice ~= choices[1] then
      return
    end
    local res = vim.system({ "git", "init" }, { cwd = M.root(), text = true }):wait()
    if res.code ~= 0 then
      return vim.notify(vim.trim(res.stderr), vim.log.levels.ERROR, { title = "Git" })
    end
    Snacks.lazygit({ cwd = M.root() })
  end)
end

-- Cmd+J: the same for the terminal; hidden, it goes on running.
function M.terminal()
  local covered = uncover()
  local opts = { cwd = M.root(), count = 1 }
  local term = Snacks.terminal.get(nil, vim.tbl_extend("error", opts, { create = false }))
  if term and term:valid() and (covered or vim.api.nvim_get_current_win() ~= term.win) then
    term:focus()
    vim.cmd.startinsert()
  else
    Snacks.terminal.toggle(nil, opts)
  end
end

return M
