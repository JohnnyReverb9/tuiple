-- User settings for this config, kept outside it so the config can stay a
-- symlink into a repository. tuiple's settings screen (the Neovim tab)
-- edits the same file; anything missing falls back to the defaults below.
--
--   ~/.config/nvim-ide/settings.json   (override with $NVIM_IDE_SETTINGS)
--
-- Changes apply on the next start of Neovim (or :restart).

local M = {}

M.defaults = {
  -- Look
  colorscheme = "accent", -- "accent" follows tuiple's accent colour; or any scheme name
  line_numbers = "absolute", -- "absolute" | "relative" | "off"
  insert_cursor = "block", -- "block" | "bar"
  cursorline = true,
  margin = 0, -- column of the right-margin line; 0 = none

  -- Editing
  -- "vim": Vim's modes with the IDE shortcuts on top. "jetbrains": no modes —
  -- always typing, Shift+arrows select, Cmd+C / X / V (config/jetbrains.lua).
  keys = "vim",
  tab_width = 4,
  expand_tab = false, -- false: real tabs
  wrap = false,
  autosave = true, -- write buffers when switching away, like the IDE
  clipboard = true, -- yank / paste through the macOS clipboard
  format_on_save = true,
  -- With format_on_save: false formats only files whose project declares
  -- a formatter (config/style.lua); true formats everything.
  format_always = false,
  style_linters = "config", -- phpcs / sqlfluff: "config" | "always" | "off"
  -- Per-project overrides, keyed by the repository's top directory:
  --   projects = { ["/path/to/repo"] = { format_on_save = "always", style_linters = "off" } }
  -- with "off" | "config" | "always"; tuiple's Project settings tab edits them.
  projects = {},

  -- Completion
  enter_accepts = "after_arrows", -- "after_arrows" | "always" | "never"
  ghost_text = true,
  auto_docs = true,
  signature_help = true,
  -- Grey whole-line suggestions (config/inline.lua): "off", or "local", from a
  -- model running on this machine — needs `brew install llama.cpp`, and
  -- downloads the model (1.6 GB) on the first start. Unloaded when idle.
  inline_ai = "off",
  inline_model = "ggml-org/Qwen2.5-Coder-1.5B-Q8_0-GGUF",

  -- Languages (LazyVim extras, plus a few servers it has no extra for)
  languages = {
    go = true,
    python = true,
    php = true,
    typescript = true, -- JavaScript / TypeScript
    web = true, -- HTML, CSS, Emmet
    tailwind = true,
    c = true, -- C / C++ (clangd), CMake
    shell = true,
    sql = true,
    docker = true,
    json = true,
    yaml = true,
    toml = true,
    markdown = true,
    git = true,
    -- Offered when such a file is opened (config/more_languages.lua).
    rust = false,
    java = false,
    kotlin = false,
    dotnet = false,
    ruby = false,
    dart = false,
    swift = false,
    vue = false,
    svelte = false,
    twig = false,
    xml = false,
    graphql = false,
    prisma = false,
    zig = false,
    terraform = false,
    elixir = false,
    scala = false,
    haskell = false,
    r = false,
  },
  -- What files with an extension are, as on the IDE's File Types page:
  -- { inc = "php" }. PHP is also recognised by its opening tag.
  file_types = {},
  php_lsp = "intelephense", -- "intelephense" | "phpactor"
  python_lsp = "basedpyright", -- "basedpyright" | "pyright"
}

M.path = vim.env.NVIM_IDE_SETTINGS or vim.fn.expand("~/.config/nvim-ide/settings.json")

local function load()
  local settings = vim.deepcopy(M.defaults)
  local f = io.open(M.path, "r")
  if not f then
    return settings
  end
  local raw = f:read("*a")
  f:close()
  local ok, parsed = pcall(vim.json.decode, raw, { luanil = { object = true, array = true } })
  if not ok or type(parsed) ~= "table" then
    vim.schedule(function()
      vim.notify("nvim-ide: cannot read " .. M.path .. ", using defaults", vim.log.levels.WARN)
    end)
    return settings
  end
  return vim.tbl_deep_extend("force", settings, parsed)
end

M.settings = load()

-- reload re-reads the file when it changed since the last read, for the
-- settings that apply without a restart (format on save, style checks).
local stamp
function M.reload()
  local st = vim.uv.fs_stat(M.path)
  local now = st and (st.mtime.sec .. "." .. st.mtime.nsec .. ":" .. st.size) or ""
  if now ~= stamp then
    stamp = now
    M.settings = load()
  end
  return M.settings
end
M.reload()

-- LazyVim extras each language turns on.
M.language_extras = {
  go = { "lang.go" },
  python = { "lang.python" },
  php = { "lang.php" },
  typescript = { "lang.typescript", "linting.eslint" },
  tailwind = { "lang.tailwind" },
  c = { "lang.clangd", "lang.cmake" },
  sql = { "lang.sql" },
  docker = { "lang.docker" },
  json = { "lang.json" },
  yaml = { "lang.yaml" },
  toml = { "lang.toml" },
  markdown = { "lang.markdown" },
  git = { "lang.git" },
  rust = { "lang.rust" },
  java = { "lang.java" },
  kotlin = { "lang.kotlin" },
  dotnet = { "lang.dotnet" },
  ruby = { "lang.ruby" },
  dart = { "lang.dart" },
  vue = { "lang.vue" },
  svelte = { "lang.svelte" },
  twig = { "lang.twig" },
  prisma = { "lang.prisma" },
  zig = { "lang.zig" },
  terraform = { "lang.terraform" },
  elixir = { "lang.elixir" },
  scala = { "lang.scala" },
  haskell = { "lang.haskell" },
  r = { "lang.r" },
}

-- Lazy specs importing the extras of the enabled languages.
function M.extra_specs()
  local specs = {}
  local names = vim.tbl_keys(M.language_extras)
  table.sort(names)
  for _, lang in ipairs(names) do
    if M.settings.languages[lang] then
      for _, extra in ipairs(M.language_extras[lang]) do
        table.insert(specs, { import = "lazyvim.plugins.extras." .. extra })
      end
    end
  end
  return specs
end

return M
