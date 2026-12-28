#!/bin/sh
set -eu

umask_value="${UMASK:-022}"
case "$umask_value" in
  '' | *[!0-7]*)
    echo "homeward: invalid UMASK '$umask_value' (use octal digits such as 022)" >&2
    exit 1
    ;;
esac

# Default path: the image runs as UID 1000 and the app starts directly. If the
# user overrides --user, honor it as long as PUID/PGID were not set to something
# contradictory.
if [ "$(id -u)" != "0" ]; then
  if [ -n "${PUID:-}" ] && [ "$PUID" != "$(id -u)" ]; then
    echo "homeward: PUID=$PUID does not match the container user $(id -u); start with --user 0:0 for PUID/PGID switching" >&2
    exit 1
  fi
  if [ -n "${PGID:-}" ] && [ "$PGID" != "$(id -g)" ]; then
    echo "homeward: PGID=$PGID does not match the container group $(id -g); start with --user 0:0 for PUID/PGID switching" >&2
    exit 1
  fi
  umask "$umask_value"
  exec "$@"
fi

# Optional init path for Unraid and custom host ownership: start as root
# (--user 0:0), normalize the two writable mounts, then drop privileges before
# exec'ing the application.
PUID="${PUID:-1000}"
PGID="${PGID:-1000}"
case "$PUID" in
  '' | *[!0-9]*)
    echo "homeward: invalid PUID '$PUID' (use a numeric UID)" >&2
    exit 1
    ;;
esac
case "$PGID" in
  '' | *[!0-9]*)
    echo "homeward: invalid PGID '$PGID' (use a numeric GID)" >&2
    exit 1
    ;;
esac
if [ "$PUID" -lt 1 ] || [ "$PGID" -lt 1 ]; then
  echo "homeward: PUID and PGID must be non-zero so the application does not run as root" >&2
  exit 1
fi

umask "$umask_value"
mkdir -p /config /photos
chown "$PUID:$PGID" /config /photos
chown -R "$PUID:$PGID" /config
exec su-exec "$PUID:$PGID" "$@"
