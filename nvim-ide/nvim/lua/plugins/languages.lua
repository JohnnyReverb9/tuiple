-- Languages LazyVim has no extra for: HTML, CSS, Emmet, shell.
-- Go, Python, PHP, JS/TS, C/C++ and friends are LazyVim extras, imported
-- in config/lazy.lua for the languages switched on in settings.json.
local langs = require("config.ide").settings.languages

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
        html = { enabled = langs.web, filetypes = { "html", "templ", "blade" } },
        cssls = { enabled = langs.web },
        emmet_language_server = {
          enabled = langs.web,
          filetypes = { "html", "css", "scss", "javascriptreact", "typescriptreact", "php", "blade", "vue" },
        },
        bashls = { enabled = langs.shell },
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
            return vim.fs.find(
              { "phpcs.xml", ".phpcs.xml", "phpcs.xml.dist", ".phpcs.xml.dist" },
              { path = ctx.filename, upward = true }
            )[1] ~= nil
          end,
        },
      },
    },
  },

  -- PHP: php-cs-fixer formats on save only where the project configures
  -- it; otherwise saving a legacy file would rewrite all of it.
  {
    "stevearc/conform.nvim",
    optional = true,
    opts = {
      formatters = {
        php_cs_fixer = {
          condition = function(_, ctx)
            return vim.fs.find(
              { ".php-cs-fixer.php", ".php-cs-fixer.dist.php", ".php_cs", ".php_cs.dist" },
              { path = ctx.filename, upward = true }
            )[1] ~= nil
          end,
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
        virtual_text = {
          severity = { min = vim.diagnostic.severity.WARN },
        },
      },
    },
  },
}
