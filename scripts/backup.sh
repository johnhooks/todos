#!/bin/sh
# Back up the todos database to $BACKUP_DIR/todos-<date>/todos.db.
#
# SQLite's online backup is used rather than cp: a copy of todos.db taken
# while a server writes can disagree with its -wal file. The result is one
# self-contained file, with no -wal or -shm to keep beside it.
set -eu

src=${TODOS_DB:-$HOME/.local/share/todos/todos.db}
root=${BACKUP_DIR:-$HOME/Documents/backups}

[ -f "$src" ] || { echo "no database at $src" >&2; exit 1; }
case "$src$root" in
*\'*) echo "paths with a single quote are not supported" >&2; exit 1 ;;
esac

dir=$root/todos-$(date +%Y-%m-%d)
# A second backup on the same day gets the time too; mkdir refuses a folder
# that exists, so no backup is ever overwritten.
[ -e "$dir" ] && dir=$dir-$(date +%H%M%S)
umask 077
mkdir -p "$root"
mkdir "$dir"
dest=$dir/todos.db

# .backup only reads the source. The timeout waits out a write in progress
# instead of failing on a locked database. -readonly is not used: SQLite
# cannot open a WAL database read-only when its -shm file is missing.
sqlite3 -bail "$src" ".timeout 5000" ".backup '$dest'"

# The copy inherits WAL mode; a rollback journal keeps it to the one file.
# Switching leaves an unused -shm behind.
sqlite3 -bail "$dest" "PRAGMA journal_mode=DELETE;" >/dev/null
rm -f "$dest-shm"
check=$(sqlite3 "$dest" "PRAGMA integrity_check;")
[ "$check" = ok ] || { echo "backup failed its integrity check: $check" >&2; exit 1; }
issues=$(sqlite3 "$dest" "SELECT COUNT(*) FROM issues;")
echo "Backed up $src to $dest ($issues issues)."
