local M = {}

local state = {
  daemon_stdin = nil,
  daemon_handle = nil,
  is_connected = false,
}

local function start_daemon()
  if state.daemon_handle then
    return true
  end

  local stdin = vim.loop.new_pipe(false)
  local stdout = vim.loop.new_pipe(false)

  local handle = vim.loop.spawn('nvim-discord-rpc', {
    stdio = { stdin, stdout, 2 }
  }, function(code)
    state.is_connected = false
    state.daemon_handle = nil
  end)

  if not handle then
    return false
  end

  state.daemon_handle = handle
  state.daemon_stdin = stdin
  state.is_connected = true
  return true
end

local function send_message(method, params)
  if not state.daemon_stdin or not state.is_connected then
    return false
  end

  local msg = vim.json.encode({
    method = method,
    params = params,
  }) .. "\n"

  state.daemon_stdin:write(msg)
  return true
end

local function get_activity()
  local buf = vim.api.nvim_get_current_buf()
  local filepath = vim.api.nvim_buf_get_name(buf)

  local filename = "[No Name]"
  if filepath ~= "" then
    filename = vim.fn.fnamemodify(filepath, ":t")
  end

  local filetype = vim.bo[buf].filetype
  if filetype == "" or filetype == nil then
    filetype = "text"
  end

  local line_count = vim.api.nvim_buf_line_count(buf)
  local workspace = vim.fn.fnamemodify(vim.loop.cwd(), ":t")

  local mode_map = {
    n = "normal",
    i = "insert",
    v = "visual",
    V = "visual",
    c = "command",
    R = "replace",
  }
  local mode = mode_map[vim.fn.mode()] or "normal"

  return {
    filename = filename,
    filetype = filetype,
    workspace = workspace,
    line_count = line_count,
    mode = mode,
    git_repo = "",
  }
end

local function update_presence()
  if not state.is_connected then
    return
  end

  local activity = get_activity()
  send_message("update", activity)
end

function M.setup(opts)
  if not start_daemon() then
    return
  end

  local group = vim.api.nvim_create_augroup("DiscordPresence", { clear = true })

  vim.api.nvim_create_autocmd({ "BufEnter", "BufWritePost" }, {
    group = group,
    callback = update_presence,
  })

  vim.api.nvim_create_autocmd("ModeChanged", {
    group = group,
    callback = update_presence,
  })

  vim.defer_fn(update_presence, 1000)
end

return M
