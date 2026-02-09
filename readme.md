# ðŸŽ® nvim-discord-rpc

Discord Rich Presence integration for Neovim using a Go daemon and a Lua plugin.  
Similar to VS Code rich presence extensions, but built specifically for Neovim.

<p align="center">
  <img src="https://img.shields.io/badge/Neovim-0.7+-57A143?logo=neovim&logoColor=white" />
  <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white" />
  <img src="https://img.shields.io/github/license/guidiguidi/nvim-discord-rpc" />
  <img src="https://img.shields.io/github/stars/guidiguidi/nvim-discord-rpc?style=social" />
</p>

---

## âœ¨ Features

- âš¡ Realâ€‘time Discord Rich Presence from Neovim
- ðŸ“ Shows **current file name**, **filetype**, and **workspace/project**
- âœï¸ Mode indicators: Normal / Insert / Visual / Command
- ðŸŒ¿ Git repository detection (project name)
- ðŸ§  Lightweight architecture: Go daemon + Lua plugin
- ðŸ§© Stays out of your UI, no floating windows or popups

---

## ðŸ§± Architecture

- **Go daemon**  
  The `nvim-discord-rpc` binary connects to the local Discord client via RPC and updates your presence.

- **Neovim Lua plugin**  
  The `discord-presence` Lua module:
  - reads the current buffer, filetype, cwd, mode, etc.
  - reacts to `BufEnter`, `BufWritePost`, `ModeChanged`, etc.
  - sends JSON payloads to the Go daemon over stdin.

---

## ðŸ“¦ Installation

### 1. Clone the repository

```bash
git clone https://github.com/guidiguidi/nvim-discord-rpc.git
cd nvim-discord-rpc
```

### 2. Build the Go daemon

```bash
cd go-daemon
go mod tidy
go build -o nvim-discord-rpc

# Recommended path (macOS / Linux)
mkdir -p ~/.local/bin
cp nvim-discord-rpc ~/.local/bin/
chmod +x ~/.local/bin/nvim-discord-rpc
```

Make sure `~/.local/bin` is in your `PATH`:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
which nvim-discord-rpc
```

You should see something like:

```text
/Users/you/.local/bin/nvim-discord-rpc
```

---

## ðŸ”Œ Plugin setup (Lazy.nvim)

Add this to your Lazy.nvim spec:

```lua
return {
  "guidiguidi/nvim-discord-rpc",
  event = "VeryLazy",
  config = function()
    require("discord-presence").setup({})
  end,
}
```

If you are developing locally from a cloned repo (e.g. on your Desktop):

```lua
return {
  dir = "~/Desktop/nvim-discord-rpc",
  name = "discord-presence",
  event = "VeryLazy",
  config = function()
    require("discord-presence").setup({})
  end,
}
```

---

## ðŸ§¾ Discord Application setup

To let Discord accept Rich Presence updates you need your own application:

1. Open the [Discord Developer Portal](https://discord.com/developers/applications)
2. Click **â€œNew Applicationâ€**, e.g. name it `Neovim`
3. Copy the **Application ID** (Client ID)
4. In `go-daemon/main.go`, set your Client ID:

```go
var config = &Config{
	ClientID:   "YOUR_CLIENT_ID_HERE",
	LargeImage: "neovim",
	LargeText:  "Neovim",
}
```

5. Rebuild the daemon:

```bash
cd go-daemon
go build -o nvim-discord-rpc
cp nvim-discord-rpc ~/.local/bin/
```

### Art Assets (icons)

In **Rich Presence â†’ Art Assets** for your Discord application, upload:

- `neovim` â€“ main Neovim logo
- `normal` â€“ Normal mode icon
- `insert` â€“ Insert mode icon
- `visual` â€“ Visual mode icon
- `command` â€“ Command mode icon

The names must match the values used in the Go code for `LargeImage` / `SmallImage`.

---

## ðŸ” How it works in Neovim

The Lua plugin builds an activity table based on the current buffer:

```lua
local activity = {
  filename   = "main.go",
  filetype   = "go",
  workspace  = "nvim-discord-rpc",
  line_count = 150,
  mode       = "insert",
}
```

Then sends it to the daemon:

```lua
send_message("update", activity)
```

The Go daemon receives the JSON payload and calls:

```go
client.SetActivity(client.Activity{
	State:      "Editing main.go",
	Details:    "nvim-discord-rpc â€¢ go â€¢ 150 lines",
	LargeImage: "neovim",
	SmallImage: "insert",
})
```

In Discord you see, for example:

- **State:** `Editing main.go`
- **Details:** `nvim-discord-rpc â€¢ go â€¢ 150 lines`
- **Large image:** Neovim logo
- **Small image:** mode icon

---

## ðŸ§ª Testing

1. Make sure **Discord is running**
2. Open Neovim with any file:

```bash
nvim main.go
```

3. Check daemon logs:

```bash
tail -f /tmp/nvim-discord-rpc.log
```

You should see something like:

```text
Starting nvim-discord-rpc daemon...
Connected to Discord RPC
Received: {"method":"update", ...}
âœ“ Updated: Editing main.go | nvim-discord-rpc â€¢ go â€¢ 150 lines
```

4. Open your Discord profile â€” the Neovim activity should be visible.

---

## âš™ï¸ Configuration

Currently the plugin exposes a simple `setup`:

```lua
require("discord-presence").setup({
  -- configuration options will be added over time
})
```

Planned configuration options include:

- `blacklist` for workspaces/projects
- `debounce_time` (ms between activity updates)
- custom filetype â†’ icon mappings

---

## ðŸ›£ Roadmap

- [ ] Idle detection (AFK status after X minutes)
- [ ] Show current Git branch in details
- [ ] LSP integration (errors/warnings in presence)
- [ ] More flexible Lua configuration
- [ ] Screenshots and GIFs in this README

Contributions and ideas are welcome!

---

## ðŸ‘¨â€ðŸ’» Development

```bash
git clone https://github.com/guidiguidi/nvim-discord-rpc.git
cd nvim-discord-rpc

cd go-daemon
go mod tidy
go build -o nvim-discord-rpc
cp nvim-discord-rpc ~/.local/bin/
```

In your Neovim config you can point Lazy.nvim to the local directory with `dir = "~/Desktop/nvim-discord-rpc"` while developing.

---

## ðŸ“„ License

This project is licensed under the [MIT License](./LICENSE).
