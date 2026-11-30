#!/bin/sh
set -eu

# Preserve ownership repair for existing default volumes.
mkdir -p /var/lib/jkb/files
chown -R jkb:jkb /var/lib/jkb

# Match the paths used by the application, including custom mounted directories.
database_path=${JKB_DATABASE_PATH:-./storage/jkb.sqlite}
storage_path=${JKB_STORAGE_PATH:-./storage/files}
database_directory=$(dirname "$database_path")

mkdir -p "$database_directory" "$storage_path"
chown jkb:jkb "$database_directory"
chown -R jkb:jkb "$storage_path"
# Existing databases may have been created by an administrative command as root.
for file in "$database_path" "$database_path-wal" "$database_path-shm"; do
    if [ -f "$file" ]; then
        chown jkb:jkb "$file"
    fi
done

exec su-exec jkb:jkb "$@"
