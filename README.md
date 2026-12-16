# Backup Command

An [xpb](https://github.com/pocketbuilds/xpb) plugin for [PocketBase](https://pocketbase.io/) that adds a CLI command for creating database backups using the built-in PocketBase backup API.

## Installation

1. [Install XPB](https://docs.pocketbuilds.com/installing-xpb).
2. [Use the builder](https://docs.pocketbuilds.com/using-the-builder):

```sh
xpb build --with github.com/pocketbuilds/backup_command@latest
```

## Usage

Create a backup with an auto-generated name:

```sh
./pocketbase backup
```

Create a backup with a custom name:

```sh
./pocketbase backup my_backup
# or
./pocketbase backup --name my_backup
```

A `.zip` extension is added automatically if omitted. Backup names follow the same rules as the PocketBase backups API (`[a-z0-9_-]` characters only, ending in `.zip`).

Backups are stored using the configured PocketBase backups storage (local `pb_data/backups` by default, or S3 if enabled in the app settings).

## Plugin Config

```toml
# pocketbuilds.toml

[backup_command]
# Optional prefix to prepend the command to avoid possible name collisions.
#   - default: "" (no prefix)
command_prefix = ""
```

With a prefix configured, the command becomes:

```sh
./pocketbase myprefix backup
```
