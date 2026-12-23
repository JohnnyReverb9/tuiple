-- Languages LazyVim has no extra for: HTML, CSS, Emmet, shell, XML, GraphQL, Swift.
-- Go, Python, PHP, JS/TS, C/C++ and friends are LazyVim extras, imported
-- in config/lazy.lua for the languages switched on in settings.json.
local langs = require("config.ide").settings.languages

-- Template languages are HTML to the servers that only know HTML.
local templates = { smarty = true, blade = true, twig = true, templ = true }
local function as_html(_, filetype)
  return templates[filetype] and "html" or filetype
end

return {
  {
    "nvim-treesitter/nvim-treesitter",
    opts = {
      ensure_installed = {
        "bash",
        "c",
        "cpp",
        "css",
        "scss",
        "html",
        "javascript",
        "typescript",
        "tsx",
        "php",
        "phpdoc",
        "python",
        "go",
        "sql",
        "make",
        "dockerfile",
      },
    },
  },

  {
    "neovim/nvim-lspconfig",
    opts = {
      servers = {
        html = {
          enabled = langs.web,
          filetypes = { "html", "templ", "blade", "smarty", "twig" },
          get_language_id = as_html,
        },
        cssls = { enabled = langs.web },
        emmet_language_server = {
          enabled = langs.web,
          filetypes = {
            "html",
            "css",
            "scss",
            "javascriptreact",
            "typescriptreact",
            "php",
            "blade",
            "vue",
            "smarty",
            "twig",
          },
          get_language_id = as_html,
        },
        bashls = { enabled = langs.shell },
        lemminx = { enabled = langs.xml },
        graphql = { enabled = langs.graphql },
        sourcekit = { enabled = langs.swift, mason = false }, -- comes with Xcode
        -- PHP with other extensions is part of the project too; without
        -- this its classes and functions are not in the index.
        intelephense = {
          settings = {
            intelephense = {
              files = { associations = { "*.php", "*.phtml", "*.inc", "*.module", "*.do" } },
            },
          },
        },
      },
    },
  },

  {
    "mason-org/mason.nvim",
    opts = { ensure_installed = langs.shell and { "shfmt", "shellcheck" } or {} },
  },

  {
    "stevearc/conform.nvim",
    opts = {
      formatters_by_ft = {
        sh = { "shfmt" },
        zsh = { "shfmt" },
      },
    },
  },

  -- Markdown: no line-length warnings (MD013); see .markdownlint.yaml
  -- PHP: phpcs only where the project has a ruleset. Without one it falls
  -- back to PEAR, which flags every line of most real code for layout
  -- alone (trailing spaces, brace placement, tabs) — hundreds of notes
  -- that drown the real problems and slow the editor down.
  {
    "mfussenegger/nvim-lint",
    opts = {
      linters = {
        ["markdownlint-cli2"] = {
          prepend_args = { "--config", vim.fn.stdpath("config") .. "/.markdownlint.yaml" },
        },
        phpcs = {
          condition = function(ctx)
            return require("config.style").lint("phpcs", ctx.filename)
          end,
        },
        -- sqlfluff without a .sqlfluff judges every dialect by ANSI SQL:
        -- Postgres and Oracle syntax come out as errors, slowly.
        sqlfluff = {
          condition = function(ctx)
            return require("config.style").lint("sql", ctx.filename)
          end,
        },
      },
    },
  },

  -- PHP: php-cs-fixer only where the project configures it (or format on
  -- save is set to "always" for it); otherwise the language server's
  -- gentler formatter serves Cmd+Alt+L.
  {
    "stevearc/conform.nvim",
    optional = true,
    opts = {
      formatters = {
        php_cs_fixer = {
          -- or wherever format on save is "always" for the project.
          condition = function(_, ctx)
            local style = require("config.style")
            return style.has("php", ctx.filename) or style.mode("format", ctx.filename) == "always"
          end,
          -- Without a project config, PSR-12 given outright: run bare,
          -- php-cs-fixer writes a .php-cs-fixer.dist.php into the project
          -- and edits its .gitignore instead of formatting.
          args = function(_, ctx)
            if require("config.style").has("php", ctx.filename) then
              return { "fix", "$FILENAME" }
            end
            return { "fix", "--rules=@PSR12", "--using-cache=no", "$FILENAME" }
          end,
        },
      },
    },
  },

  -- Go: goimports (gofmt plus imports), the format every Go tool agrees
  -- on. gofumpt is stricter and rewrites code gofmt accepts — a diff in
  -- any repository that does not use it.
  {
    "stevearc/conform.nvim",
    optional = true,
    opts = function(_, opts)
      opts.formatters_by_ft = opts.formatters_by_ft or {}
      opts.formatters_by_ft.go = { "goimports" }
    end,
  },
  {
    "neovim/nvim-lspconfig",
    opts = {
      servers = {
        gopls = { settings = { gopls = { gofumpt = false } } },
        -- basedpyright's default is its strictest mode, which flags
        -- every untyped value; "standard" is pyright's — real errors.
        -- A pyrightconfig.json or [tool.basedpyright] still overrides.
        basedpyright = {
          settings = { basedpyright = { analysis = { typeCheckingMode = "standard" } } },
        },
      },
    },
  },

  -- Inline messages only for warnings and errors. Hints and notes (an
  -- untyped property, say) keep their sign in the gutter and show on
  -- hover or with ]d, without a line of text at the end of every row.
  {
    "neovim/nvim-lspconfig",
    opts = {
      diagnostics = {
        -- With JetBrains keys insert mode never ends, so neither would the wait.
        update_in_insert = require("config.ide").settings.keys == "jetbrains",
        virtual_text = {
          severity = { min = vim.diagnostic.severity.WARN },
        },
      },
    },
  },
}
