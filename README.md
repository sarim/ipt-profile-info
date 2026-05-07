# ipt-profile-info

> ⚡ Quick CLI tool to check your IPTorrents profile stats without opening a browser.

A lightweight Go utility that fetches and displays your IPTorrents account statistics—ratio, upload/download totals, invites, bonus points, and active torrents—directly in your terminal. Perfect for quick compliance checks and as a foundation for automation scripts.

## 🎯 Use Case

- ✅ **Ratio Monitoring**: Instantly verify you're above minimum ratio requirements
- ✅ **Bandwidth Tracking**: Keep an eye on upload/download totals between sessions
- ✅ **Invite Management**: See available invites at a glance
- ✅ **Automation Ready**: Structured output makes it easy to extend with alerts, logging, or integrations
- ✅ **No Browser Needed**: Check stats from SSH sessions, cron jobs, or system trays

## ✨ Features

- 🔐 Authenticates via session cookie (no password storage)
- 📊 Parses and formats key profile metrics cleanly
- 🌐 Respects environment variable priority (`.env` file + OS env vars)
- 🛡️ Graceful error handling for auth failures or page changes
- 🧱 Clean, extensible codebase for adding new features

## 📦 Prerequisites

- Go 1.20+
- Git (optional, for cloning)

## 🚀 Installation

```bash
# Clone or create your project directory
git clone https://github.com/sarim/ipt-profile-info ipt-profile-info
cd ipt-profile-info
go mod download
go build
```

## ⚙️ Configuration

Create a `.env` file in the project root:

```env
# Required: IPTorrents session cookie from an active browser session
IPT_COOKIE=cf_clearance=........; uid=.....; pass=......

# Custom User-Agent (mimic your browser)
IPT_USERAGENT=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36
```

> 🔑 **Environment Variable Priority**: OS environment variables override `.env` values.  
> Example: `IPT_COOKIE="..." go run .` will use the CLI-provided cookie.

### 🔐 How to Get Your Cookie & User-Agent

#### Chrome/Edge/Firefox

1. Log in to [IPTorrents](https://www.iptorrents.com)
2. DevTools → **Network** tab → reload home page → click `https://www.iptorrents.com/t` request
3. Copy the values from `User-Agent` header
4. Copy the values from `Cookie` header

> ⚠️ **Important**: Sessions expire. Refresh your cookie periodically or automate renewal.

## ▶️ Usage

```bash
# Run directly with Go
go run .

# Or run the compiled binary
./ipt-profile-info
```

### 📋 Example Output

```sh
📊 IPTorrents User Statistics
══════════════════════════════════
  👤 Username:      JohnDoe
  🎫 Invites:       5
  ⚖️  Ratio:        10
  ⬆️  Uploaded:     500 GB
  ⬇️  Downloaded:   50 GB
  🔼 Active Up:     0
  🔽 Active Down:   0
  🎁 Bonus Points:  30000    
══════════════════════════════════
```

## 🛠️ Extending the Tool

The code is structured for easy modification:

- **Add new fields**: Extend `UserStats` struct + parsing logic in `parseStats()`
- **Change output format**: Add `-json`, `-csv`, or `--quiet` flags
- **Add alerts**: Implement threshold checks with exit codes
- **Support multiple accounts**: Loop over cookie configs

## 📜 License

MIT License — use, modify, and distribute freely. See [LICENSE](LICENSE) for details.

---

> 💡 **Pro Tip**: Combine with `watch` for live updates:  
> `watch -n 300 ./ipt-profile-info` (refreshes every 5 minutes)

*This tool is for personal use. Always comply with IPTorrents' rules and community guidelines.* 🏴‍☠️
