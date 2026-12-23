-- Any other language, the way the IDE suggests a plugin for a file it does
-- not know: opening one offers its support once, and highlighting (which is
-- small) comes without asking.

local ide = require("config.ide")
local M = {}

-- filetype → the switch in settings.json, and what it needs on this machine.
local by_filetype = {
  rust = "rust",
  java = "java",
  kotlin = "kotlin",
  cs = "dotnet",
  fsharp = "dotnet",
  ruby = "ruby",
  eruby = "ruby",
  dart = "dart",
  swift = "swift",
  vue = "vue",
  svelte = "svelte",
  twig = "twig",
  xml = "xml",
  graphql = "graphql",
  prisma = "prisma",
  zig = "zig",
  terraform = "terraform",
  hcl = "terraform",
  ["terraform-vars"] = "terraform",
  elixir = "elixir",
  eelixir = "elixir",
  heex = "elixir",
  scala = "scala",
  sbt = "scala",
  haskell = "haskell",
  r = "r",
  rmd = "r",
}

local info = {
  rust = { "Rust", "cargo" },
  java = { "Java", "java" },
  kotlin = { "Kotlin", "java" },
  dotnet = { "C# / F#", "dotnet" },
  ruby = { "Ruby", "gem" },
  dart = { "Dart / Flutter", "dart" },
  swift = { "Swift", "sourcekit-lsp" },
  vue = { "Vue" },
  svelte = { "Svelte" },
  twig = { "Twig" },
  xml = { "XML" },
  graphql = { "GraphQL" },
  prisma = { "Prisma" },
  zig = { "Zig", "zig" },
  terraform = { "Terraform", "terraform" },
  elixir = { "Elixir", "elixir" },
  scala = { "Scala", "java" },
  haskell = { "Haskell", "ghc" },
  r = { "R", "R" },
}

-- Languages already offered, so that "no" is asked for only once.
local asked_path = vim.fn.stdpath("state") .. "/nvim-ide-languages.json"

local function read(path)
  local f = io.open(path, "r")
  if not f then
    return {}
  end
  local ok, value = pcall(vim.json.decode, f:read("*a"))
  f:close()
  return ok and type(value) == "table" and value or nil
end

local function write(path, value)
  vim.fn.mkdir(vim.fs.dirname(path), "p")
  local tmp = path .. ".tmp"
  local f = assert(io.open(tmp, "w"))
  f:write(vim.json.encode(value, { indent = "  ", sort_keys = true }), "\n")
  f:close()
  assert(vim.uv.fs_rename(tmp, path))
end

-- Turns a language on in settings.json, leaving the rest of the file alone.
function M.enable(lang)
  local settings = read(ide.path)
  if not settings then
    return false -- unreadable: not ours to overwrite
  end
  settings.languages = settings.languages or {}
  settings.languages[lang] = true
  write(ide.path, settings)
  ide.settings.languages[lang] = true
  return true
end

local function offer(lang)
  local asked = read(asked_path) or {}
  if asked[lang] then
    return
  end
  local label, tool = info[lang][1], info[lang][2]
  local missing = tool and vim.fn.executable(tool) == 0
  local prompt = label .. " support is off" .. (missing and (" (it will also need `%s`)"):format(tool) or "")
  local yes, no = "Turn on", "No, thanks"
  vim.ui.select({ yes, no }, { prompt = prompt }, function(choice)
    if not choice then
      return -- closed without an answer: ask again another day
    end
    asked[lang] = true
    write(asked_path, asked)
    if choice == no then
      vim.notify(label .. " can be turned on later in tuiple: , → Neovim")
    elseif not M.enable(lang) then
      vim.notify("Cannot read " .. ide.path .. "; nothing changed", vim.log.levels.ERROR)
    else
      -- No restart from here: Neovim 0.12 freezes when a menu asks for one.
      vim.notify(label .. " is on. Reopen Neovim to install what it needs")
    end
  end)
end

-- Installs the parser of a language seen for the first time.
local function highlight(buf)
  local lang = vim.treesitter.language.get_lang(vim.bo[buf].filetype)
  local ok, ts = pcall(require, "nvim-treesitter")
  if not lang or not ok or not ts.get_installed or vim.fn.executable("tree-sitter") == 0 then
    return
  end
  if vim.tbl_contains(ts.get_installed("parsers"), lang) or not vim.tbl_contains(ts.get_available(), lang) then
    return
  end
  ts.install({ lang }):await(vim.schedule_wrap(function(err)
    if err or not vim.api.nvim_buf_is_valid(buf) then
      return
    end
    LazyVim.treesitter.get_installed(true)
    pcall(vim.treesitter.start, buf, lang)
  end))
end

local function opened(buf)
  if not vim.api.nvim_buf_is_valid(buf) or vim.bo[buf].buftype ~= "" or vim.api.nvim_buf_get_name(buf) == "" then
    return
  end
  highlight(buf)
  local lang = by_filetype[vim.bo[buf].filetype]
  if lang and not ide.settings.languages[lang] and buf == vim.api.nvim_get_current_buf() then
    offer(lang)
  end
end

function M.setup()
  vim.api.nvim_create_autocmd("FileType", {
    group = vim.api.nvim_create_augroup("nvim_ide_more_languages", {}),
    callback = function(ev)
      vim.defer_fn(function()
        opened(ev.buf)
      end, 300)
    end,
  })
  -- The file Neovim was started with came before this.
  vim.defer_fn(function()
    opened(vim.api.nvim_get_current_buf())
  end, 300)
end

return M
