-- The project tree comes back with the folders that were open in it, for each
-- project apart, as the IDE's Project window does.

local M = {}

local fs, uv = vim.fs, vim.uv
local FILE = vim.fn.stdpath("state") .. "/nvim-ide-tree.json"
local MOST = 500 -- folders of one project

local shown = {} ---@type table<string, string[]> project -> what the file has for it

local function read()
  local f = io.open(FILE, "r")
  if not f then
    return {}
  end
  local ok, data = pcall(vim.json.decode, f:read("*a"))
  f:close()
  return ok and type(data) == "table" and data or {}
end

-- By way of a second file: two Neovims may be leaving at once.
local function write(data)
  local tmp = ("%s.%d"):format(FILE, uv.os_getpid())
  vim.fn.mkdir(fs.dirname(FILE), "p")
  local f = io.open(tmp, "w")
  if not f then
    return
  end
  f:write(vim.json.encode(data))
  f:close()
  uv.fs_rename(tmp, FILE)
end

-- A folder open inside a closed one counts too: it shows when that one opens.
local function open_folders(root)
  local tree, found = require("snacks.explorer.tree"), {}
  local node = tree:node(root)
  if node then
    tree:walk(node, function(n)
      if n ~= node and n.dir and n.open and #found < MOST then
        found[#found + 1] = n.path:sub(#root + 2)
      end
    end, { all = true })
  end
  return found
end

-- Before the tree of a project is first drawn in this Neovim.
function M.restore(root)
  root = fs.normalize(root)
  if shown[root] then
    return
  end
  local saved = read()[root]
  shown[root] = type(saved) == "table" and saved or {}
  local tree = require("snacks.explorer.tree")
  for _, dir in ipairs(shown[root]) do
    local path = type(dir) == "string" and root .. "/" .. dir
    if path and vim.fn.isdirectory(path) == 1 then
      tree:find(path).open = true
    end
  end
end

function M.save()
  local changed = {}
  for root, before in pairs(shown) do
    local now = open_folders(root)
    if not vim.deep_equal(now, before) then
      changed[root] = now
      shown[root] = now
    end
  end
  if next(changed) == nil then
    return
  end
  local data = read()
  for root, dirs in pairs(changed) do
    data[root] = #dirs > 0 and dirs or nil
  end
  for root in pairs(data) do
    if not uv.fs_stat(root) then
      data[root] = nil
    end
  end
  write(data)
end

M.source = {
  config = function(opts)
    M.restore(opts.cwd or uv.cwd() or ".")
    return require("snacks.picker.source.explorer").setup(opts)
  end,
}

-- On leaving the tree as well: a closed terminal window ends Neovim abruptly.
function M.setup()
  local group = vim.api.nvim_create_augroup("ide_tree_folders", { clear = true })
  vim.api.nvim_create_autocmd("VimLeavePre", { group = group, callback = M.save })
  vim.api.nvim_create_autocmd("WinLeave", {
    group = group,
    callback = function()
      if vim.bo.filetype == "snacks_picker_list" then
        M.save()
      end
    end,
  })
end

return M
