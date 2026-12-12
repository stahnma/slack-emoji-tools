# slack-emoji-tools

[![CI](https://github.com/stahnma/slack-emoji-tools/actions/workflows/ci.yml/badge.svg)](https://github.com/stahnma/slack-emoji-tools/actions/workflows/ci.yml)

A CLI for managing custom Slack emoji. Download, list, add, alias, remove and bulk-upload emoji across workspaces -- including free-tier Slack plans.

## Install

```bash
go install github.com/stahnma/slack-emoji-tools@latest
```

Or build from source:

```bash
make build
```

## Quick Start

Run the setup wizard to configure your first workspace:

```bash
slack-emoji-tools init
```

Then try it out:

```bash
# List all custom emoji
slack-emoji-tools list

# Download all emoji to your local machine
slack-emoji-tools grab

# Upload emoji from a directory
slack-emoji-tools upload ./my-emoji/
```

## Getting Credentials

`slack-emoji-tools` uses two types of credentials. The browser cookie is enough for everything; a bot token is an optional, longer-lived way to read emoji.

### Bot token (optional, for `grab` and `list`)

A Slack Bot User OAuth Token with the `emoji:read` scope. This is stable and long-lived. Without one, `grab`, `list` and upload's duplicate check use the browser cookie instead.

1. Go to your [Slack App settings](https://api.slack.com/apps) and create an app (or use an existing one).
2. Under **OAuth & Permissions**, add the `emoji:read` scope.
3. Install the app to your workspace.
4. Copy the **Bot User OAuth Token** (starts with `xoxb-`).

### Browser cookie (for everything)

Every command can run on the `d` session cookie from a browser where you're logged in to Slack. Adding, aliasing and removing emoji need it: they use the same endpoints as Slack's own "Add emoji" dialog, which work on free-tier and other non-Enterprise workspaces without admin API access.

1. Open your Slack workspace in a browser (e.g., `https://mycompany.slack.com`).
2. Open DevTools (F12 or Cmd+Option+I on Mac).
3. Go to **Application** (Chrome) or **Storage** (Firefox) tab.
4. Under **Cookies**, find the cookie named `d` and copy its value (starts with `xoxd-`).

The API token (`xoxc-*`) is derived automatically from the cookie -- you don't need to extract it yourself.

Check it with `slack-emoji-tools whoami`.

When Slack hands back a renewed cookie, `slack-emoji-tools` writes it back to your config file (only that value; comments and other settings are kept), so a session you keep using lasts longer. A cookie from `SLACK_COOKIE` can't be saved this way.

> **Note:** Session cookies still expire, and signing out of that browser session ends it. When you get authentication errors, refresh with:
> ```bash
> slack-emoji-tools init --update-cookie
> ```

## Configuration

The `init` wizard writes a YAML config file to `~/.config/slack-emoji-tools/config.yaml`. You can also create it manually:

```yaml
default_workspace: mycompany

workspaces:
  mycompany:
    bot_token: xoxb-...
    cookie: xoxd-...
    team: mycompany

defaults:
  output_dir: ./emojis
  upload_delay: 1s
```

`defaults` apply to every workspace: `output_dir` for `grab`, `upload_delay` and `auto_suffix` for `upload`. A flag given on the command line (`--output`, `--delay`, `--auto-suffix`) wins over them.

Multiple workspaces are supported. Switch between them with `--workspace`:

```bash
slack-emoji-tools list --workspace othercompany
```

Credentials can also be set via environment variables for quick, single-workspace usage, with no config file:

```bash
export SLACK_TOKEN="xoxb-..."
export SLACK_COOKIE="xoxd-..."
export SLACK_TEAM="mycompany"
```

### Which workspace is used

1. `--workspace NAME`: that workspace from the config file.
2. Otherwise `default_workspace` from the config file.
3. Otherwise the environment variables above.

The environment variables are a fallback, not an override: when the config file names a workspace, they're ignored.

### Where the config file is found

`--config PATH` if given; otherwise the first file named exactly `config.yaml` in the current directory, `~/.config/slack-emoji-tools/` (or `$XDG_CONFIG_HOME/slack-emoji-tools/` if set), `~/Library/Application Support/slack-emoji-tools/` on macOS (where older versions of `init` wrote it), then your home directory. Other names such as `config.toml` are ignored.

## Commands

`slack-emoji-tools help` lists the commands by group; `slack-emoji-tools help <command>` (or `<command> --help`) explains one, with examples. `help credentials` and `help config` cover setup.

### `grab` -- Download emoji

Downloads all custom emoji from a workspace.

```bash
# Download to default location (~/.config/slack-emoji-tools/emojis/{team}/)
slack-emoji-tools grab

# Download to a specific directory
slack-emoji-tools grab --output ./my-emojis

# Include alias emoji (skipped by default)
slack-emoji-tools grab --skip-aliases=false
```

### `list` -- List emoji

Lists custom emoji names. No files are written.

```bash
# Plain text (one per line)
slack-emoji-tools list

# Include aliases
slack-emoji-tools list --include-aliases

# JSON output
slack-emoji-tools list --format json

# CSV output
slack-emoji-tools list --format csv
```

### `upload` -- Bulk upload

Uploads emoji from a directory of image files (.png, .gif, .jpg, .jpeg). Tracks progress so interrupted runs can be safely resumed.

```bash
# Upload all emoji from a directory
slack-emoji-tools upload ./emoji/

# Preview what would be uploaded
slack-emoji-tools upload --dry-run ./emoji/

# Auto-suffix on name conflicts (e.g., wave2, wave3)
slack-emoji-tools upload --auto-suffix ./emoji/

# Slower uploads (be kind to the API)
slack-emoji-tools upload --delay 2s ./emoji/
```

When a name conflict occurs, `slack-emoji-tools` checks if the existing emoji is identical (SHA256 comparison). If the images match, it's treated as already uploaded. Genuine conflicts are recorded for later resolution.

### `status` -- Upload progress

Shows how many emoji have been uploaded, how many have conflicts, and how many remain.

```bash
slack-emoji-tools status ./emoji/
```

### `resolve` -- Fix conflicts

Interactively walk through name conflicts and choose new names.

```bash
slack-emoji-tools resolve ./emoji/
```

### `add`, `alias`, `remove` -- One emoji at a time

```bash
# Add one emoji from a PNG, GIF or JPEG
slack-emoji-tools add partyparrot ./parrot.gif

# ...or straight from a URL
slack-emoji-tools add shakes-fist https://slackmojis.com/emojis/9947-shaking-fist-dark-mode/download

# Another name for an existing emoji (custom or standard)
slack-emoji-tools alias yes +1

# Remove emoji or aliases (asks first; --yes skips the question)
slack-emoji-tools remove oldparrot
slack-emoji-tools remove --yes one two three
```

Names may be given with or without colons. Images over 128KB are resized by Slack, which can fail for large animations. Removing can't be undone, and Slack decides what your account may remove: usually your own emoji, or any if you're an admin. Some workspaces limit who can add emoji at all.

### `whoami` -- Check the cookie

Shows which account and workspace the browser cookie is logged in as. Use it to check a cookie before a long upload, or to see whether it has expired. `check` is an alias.

```bash
slack-emoji-tools whoami
slack-emoji-tools whoami --workspace othercompany
```

### `init` -- Setup wizard

Configure workspaces and credentials interactively.

```bash
# Full setup wizard
slack-emoji-tools init

# Quick cookie refresh
slack-emoji-tools init --update-cookie
```

## Migrating Emoji Between Workspaces

Grab from one workspace, upload to another:

```bash
slack-emoji-tools grab --workspace source --output ./transfer/
slack-emoji-tools upload --workspace destination ./transfer/
```

## Global Flags

| Flag | Description |
|------|-------------|
| `--config` | Explicit config file path |
| `--workspace` | Override default workspace |
| `--verbose` | Enable debug logging |

## Notes

- Session cookies expire periodically, and signing out of the browser session ends them. Renewed cookies are saved to the config file automatically. If you get auth errors, run `slack-emoji-tools init --update-cookie`.
- `upload`, `add` and `alias` use Slack's undocumented `emoji.add` endpoint, and `remove` uses `emoji.remove` (the same ones the web UI uses). They work on free-tier workspaces.
- Rate limits are handled automatically with exponential backoff (2s, 4s, 8s, ..., up to 60s).
- Upload state is tracked per-workspace in `~/.config/slack-emoji-tools/state/{team}/`. Re-running upload is safe and idempotent. On macOS, older versions kept this under `~/Library/Application Support/slack-emoji-tools/`; it is moved to the new place the first time you run `upload`, `status` or `resolve`.
- Be respectful of rate limits. The default 1-second delay between uploads is a reasonable starting point.

## Development

```bash
make help       # Show available targets
make build      # Build the binary
make test       # Run tests
make lint       # Run vet + gofmt
```

See [DEVELOPMENT.md](DEVELOPMENT.md) for project structure and architecture details.

## Like this project?

If you find `slack-emoji-tools` useful, give it a star on GitHub -- it helps others discover the project!

## License

MIT
