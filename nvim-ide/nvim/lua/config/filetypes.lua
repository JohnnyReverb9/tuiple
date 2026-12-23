-- What a file is, where its name does not say it the way PhpStorm reads it.
-- More associations, like the IDE's File Types page, go into settings.json:
--   "file_types": { "inc": "php", "tpl": "smarty" }

local M = {}

-- PHP hides behind many extensions (.do, .inc, .module); the opening tag
-- gives it away. Neovim takes .do for Stata and .inc for half a dozen things.
local function php_or(otherwise)
  return function(path, buf)
    for _, line in ipairs(vim.api.nvim_buf_get_lines(buf, 0, 20, false)) do
      if line:find("<%?php") or line:find("<%?=") or line:find("^%s*<%?%s*$") then
        return "php"
      end
    end
    if type(otherwise) == "function" then
      return otherwise(path, buf)
    end
    return otherwise
  end
end

-- The associations Neovim itself would make, for files that are not PHP.
local function builtin(name)
  return function(path, buf)
    local ok, detect = pcall(require, "vim.filetype.detect")
    if ok and detect[name] then
      return detect[name](path, buf)
    end
  end
end

function M.setup()
  vim.filetype.add({
    extension = vim.tbl_extend("force", {
      ["do"] = php_or("stata"),
      inc = php_or(builtin("inc")),
      module = php_or(nil),
      tpl = "smarty",
      tf = "terraform",
    }, require("config.ide").settings.file_types or {}),
    pattern = {
      -- No extension at all, or one nobody claimed.
      [".*"] = { php_or(nil), { priority = -math.huge } },
    },
  })
end

return M
