# nvim-discord-rpc

<p align="center">
  <img src="https://img.shields.io/badge/Neovim-0.7+-57A143?logo=neovim&logoColor=white" alt="Neovim 0.7+"/>
  <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white" alt="Go 1.21+"/>
  <img src="https://img.shields.io/github/license/guidiguidi/nvim-discord-rpc" alt="License"/>
  <img src="https://img.shields.io/github/stars/guidiguidi/nvim-discord-rpc?style=social" alt="GitHub Stars"/>
</p>

## Enhance Your Neovim Experience with Discord Rich Presence

`nvim-discord-rpc` brings dynamic and informative Rich Presence to your Discord profile directly from Neovim. Show your friends what you're coding, the files you're editing, and even your current Neovim mode, all in real-time. This plugin provides a seamless integration, similar to popular IDEs, but meticulously crafted for the Neovim ecosystem.

---

## Key Features

*   **Real-time Updates:** Your Discord status updates instantly as you navigate and edit files in Neovim.
*   **Detailed File Information:** Displays the current file name, its language (filetype), and the active project/workspace.
*   **Neovim Mode Indicators:** Visually differentiate between Normal, Insert, Visual, and Command modes directly in your Rich Presence.
*   **Lightweight & Performant:** Built with a Go daemon for efficient communication with Discord and a Lua plugin for minimal impact on Neovim's performance.
*   **Unobtrusive Design:** Operates silently in the background without any UI elements or pop-ups in your Neovim session.

---

## Architecture Overview

`nvim-discord-rpc` operates through a clever two-part architecture:

*   **Go Daemon:** A standalone Go executable (`nvim-discord-rpc`) handles the direct communication with the local Discord client via its RPC (Remote Procedure Call) interface. It's responsible for sending activity updates to Discord.
*   **Neovim Lua Plugin:** The Lua module (`discord-presence`) running within Neovim monitors your editor's state (current buffer, filetype, working directory, mode changes, etc.). It then formats this information into a JSON payload and sends it to the Go daemon via standard input.

This separation ensures robust performance and minimal resource usage.

---

## Installation Guide

Follow these steps to get `nvim-discord-rpc` up and running.

### 1. Clone the Repository

Start by cloning the project to your local machine:

```bash
git clone https://github.com/guidiguidi/nvim-discord-rpc.git
cd nvim-discord-rpc
```

### 2. Build the Go Daemon

Navigate into the `go-daemon` directory and build the executable. It's recommended to place the compiled binary in your `PATH`.

```bash
cd go-daemon
go mod tidy           # Fetch any Go module dependencies
go build -o nvim-discord-rpc # Compile the daemon

# Recommended: Move the binary to a directory in your PATH
mkdir -p ~/.local/bin
cp nvim-discord-rpc ~/.local/bin/
chmod +x ~/.local/bin/nvim-discord-rpc
```

**Verify Installation:**
Ensure the daemon is accessible from your shell:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc # Or your shell's rc file (e.g., .bashrc)
source ~/.zshrc
which nvim-discord-rpc
```

You should see the path to your `nvim-discord-rpc` executable (e.g., `/Users/you/.local/bin/nvim-discord-rpc`).

### 3. Neovim Plugin Setup (Lazy.nvim Example)

Add `nvim-discord-rpc` to your Neovim configuration using your preferred plugin manager. Here's an example using `Lazy.nvim`:

```lua
-- ~/.config/nvim/lua/plugins/discord-presence.lua
return {
  "guidiguidi/nvim-discord-rpc",
  event = "BufEnter", -- Start the daemon when entering a buffer
  config = function()
    require("discord-presence").setup({
      -- Future configuration options will go here
    })
  end,
}
```

If you are developing locally or testing directly from the cloned repository, you can configure `Lazy.nvim` to use the local path:

```lua
-- ~/.config/nvim/lua/plugins/discord-presence.lua
return {
  dir = "~/Desktop/nvim-discord-rpc", -- Path to your cloned repository
  name = "discord-presence", -- The name of the plugin module
  event = "BufEnter",
  config = function()
    require("discord-presence").setup({})
  end,
}
```

---

## Discord Application Setup

To enable Rich Presence updates, Discord requires you to create your own application. This allows you to customize the presence details and art assets.

1.  **Create a New Application:**
    *   Visit the [Discord Developer Portal](https://discord.com/developers/applications).
    *   Click the **"New Application"** button. Give it a descriptive name, like `Neovim` or `nvim-rpc`.
2.  **Copy Your Client ID:**
    *   Once created, navigate to your application's **"General Information"** page.
    *   Copy the **Application ID** (also known as Client ID). This is a long string of numbers.
3.  **Update the Go Daemon:**
    *   Open the `go-daemon/main.go` file in the cloned repository.
    *   Locate the `config` struct and paste your copied `ClientID`:

    ```go
    var config = &Config{
    	ClientID:   "YOUR_CLIENT_ID_HERE", // â¬… PASTE YOUR CLIENT ID HERE
    	LargeImage: "neovim",
    	LargeText:  "Neovim",
    }
    ```

    *   **Rebuild the Go daemon** after changing `main.go` and replace the existing binary:

    ```bash
    cd go-daemon
    go build -o nvim-discord-rpc
    cp nvim-discord-rpc ~/.local/bin/ # Or wherever you placed it in your PATH
    ```
4.  **Upload Art Assets (Icons):**
    *   In the Discord Developer Portal, navigate to your application's **"Rich Presence" â†’ "Art Assets"** section.
    *   Upload images to represent Neovim and its different modes. The *names* you give these assets in the Developer Portal **must exactly match** the `LargeImage` and `SmallImage` values used in the Go daemon's configuration and the Lua plugin's logic.
    *   **Recommended Asset Names:**
        *   `neovim` (for the main Neovim logo)
        *   `normal` (for Normal mode icon)
        *   `insert` (for Insert mode icon)
        *   `visual` (for Visual/Select mode icon)
        *   `command` (for Command-line mode icon)

    *   *Example:* If `LargeImage` in `main.go` is `neovim`, ensure you've uploaded an asset named `neovim` to your Discord application.

---

## How It Works: A Quick Peek

The Neovim Lua plugin intelligently gathers contextual information from your active buffer:

```lua
-- Example activity data gathered by the Lua plugin
local activity = {
  filename   = "init.lua",
  filetype   = "lua",
  workspace  = "nvim-discord-rpc",
  line_count = 200,
  mode       = "insert",
  git_repo   = "guidiguidi/nvim-discord-rpc", -- (Future enhancement)
}

-- This data is then sent as a JSON payload to the Go daemon:
send_message("update", activity)
```

The Go daemon receives this payload and translates it into a Discord Rich Presence activity, for instance:

```go
// The Go daemon sets the Discord activity
client.SetActivity(client.Activity{
	State:      "Editing init.lua",              // Details about the current file
	Details:    "nvim-discord-rpc â€¢ lua â€¢ 200 lines", // Project context
	LargeImage: "neovim",                        // Main icon (e.g., Neovim logo)
	SmallImage: "insert",                        // Mode icon (e.g., Insert mode)
	-- Timestamps, etc.
})
```

Your Discord profile will then dynamically display this information, providing a glance into your Neovim session.

---

## Configuration Options

The `setup` function for the Lua plugin will eventually expose various customization options.

```lua
require("discord-presence").setup({
  -- Currently no options, but more are planned!
  -- e.g., debounce_time = 1000, -- Delay in ms between updates
  --       blacklist = { "lazy.nvim", "/tmp" }, -- Ignore certain projects/paths
})
```

**Planned Configuration Options:**

*   **`debounce_time`**: Control the delay between activity updates to prevent rapid flickering.
*   **`blacklist`**: Specify workspaces or file paths to ignore, preventing Discord Rich Presence from activating in them.
*   **Custom icon mappings**: More flexible ways to map filetypes or modes to specific Discord art assets.
*   **Idle detection**: Automatically switch to an "idle" or "AFK" status after a period of inactivity.

---

## Testing and Troubleshooting

To ensure everything is working correctly:

1.  **Run Discord:** Make sure your Discord client is open and running.
2.  **Open Neovim:** Launch Neovim with a file, for example: `nvim main.go`.
3.  **Check Daemon Logs:** The Go daemon logs its activity to `/tmp/nvim-discord-rpc.log`. Monitor it for messages:

    ```bash
    tail -f /tmp/nvim-discord-rpc.log
    ```

    You should see output indicating successful connection to Discord RPC and received/updated activity payloads.
4.  **Verify Discord Profile:** Check your Discord user profile; your Neovim activity should now be visible.

---

## Roadmap

We're continuously working to improve `nvim-discord-rpc`. Here are some upcoming features:

*   **Git Branch Display:** Show the current Git branch in your Rich Presence details.
*   **LSP Integration:** Display Language Server Protocol (LSP) information, suchs as active diagnostics (errors/warnings), in your status.
*   **More Flexible Lua Configuration:** Expand the `setup` options for deeper customization.
*   **Screenshots/GIFs:** Add visual demonstrations to this README (contributions welcome!).

---

## Contributing

Contributions are highly welcome! Whether it's reporting bugs, suggesting features, or submitting pull requests, your help makes `nvim-discord-rpc` better for everyone. Please refer to the [contribution guidelines](CONTRIBUTING.md - *to be created*) for more details.

---

## License

This project is open-sourced under the generous [MIT License](LICENSE).

