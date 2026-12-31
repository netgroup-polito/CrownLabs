#!/bin/sh
# Prepare a dedicated Ubuntu VM for a CrownLabs image.
# Close other sessions and remove personal data and secrets before running.
# The clone must receive fresh cloud-init data and regenerate its SSH host keys.
set -eu
export LC_ALL=C

fail() {
  printf 'Error: %s\n' "$*" >&2
  printf 'Check the README: %s\n' 'https://gist.github.com/AndreaUnali/634ef5764f6c7f02aac9713df823bde2#file-readme-md' >&2
  exit 1
}

if [ "${1:-}" != --prepare ] || [ "$#" -ne 1 ]; then
  fail "Usage: sudo sh ${0##*/} --prepare"
fi
[ "$(id -u)" -eq 0 ] || fail "Root privileges are required. Run this script with sudo."
systemd-detect-virt --vm --quiet || fail "Could not verify that this system is running in a virtual machine."

# Check mount points before deleting files, including bind mounts that -xdev can miss.
# Field 5 is the mount point. Allow unrelated mounts in user home directories.
if ! awk '
    $5 ~ /^\/(tmp|var\/(tmp|log))(\/|$)/ { found = 1 }
    $5 == "/home" { found = 1 }
    $5 ~ /^\/(root|home\/[^\/]+)(\/\.bash_history|\/\.ssh(\/authorized_keys2?)?)?$/ { found = 1 }
    END { exit (found ? 1 : 0) }
' /proc/self/mountinfo; then
  fail "Could not rule out a mount in a cleanup path. Review the output of findmnt."
fi

# A completed NoCloud boot may report only the cloud-config schema warning.
# Reject other degraded states before changing any files.
echo "Waiting for cloud-init to finish..."
python3 -I -S - <<'PYTHON' || fail "Cloud-init status check failed. Cleanup has not started."
import json
import subprocess
import sys

result = subprocess.run(
    ["cloud-init", "status", "--wait", "--format", "json"], stdout=subprocess.PIPE
)
try:
    state = json.loads(result.stdout)
except ValueError:
    sys.exit("Invalid cloud-init status output.")
rc = result.returncode
if state.get("status") != "done" or state.get("errors") != []:
    sys.exit("Cloud-init did not finish successfully.")

warnings = state.get("recoverable_errors")
schema_warning = (
    "cloud-config failed schema validation! "
    "You may run 'sudo cloud-init schema --system' to check the details."
)
if rc == 0 and state.get("extended_status") == "done" and warnings == {}:
    sys.exit(0)
if (rc == 2 and state.get("extended_status") == "degraded done"
        and state.get("detail", "").startswith("DataSourceNoCloud ")
        and warnings == {"WARNING": [schema_warning]}):
    print("Warning: cloud-config failed schema validation. Continuing with this warning only.", file=sys.stderr)
else:
    sys.exit("Unexpected cloud-init status or additional errors.")
PYTHON
cloud-init clean --help | grep -q -- '--machine-id' || fail "Could not verify support for 'cloud-init clean --machine-id'."

echo "[1/4] Clearing the APT cache and removing temporary files..."
apt-get clean
# Remove files and symlinks first, then empty directories. Leave sockets in place.
find /tmp /var/tmp -xdev -mindepth 1 \( -type f -o -type l \) -delete
find /tmp /var/tmp -xdev -depth -mindepth 1 -type d -empty -delete

echo "[2/4] Clearing system logs and archived journal entries..."
# Rotate first so the vacuum operation includes previously active journals.
journalctl --rotate --vacuum-size=1
# Preserve the ownership and permissions of active logs. Delete matching archives.
find /var/log -xdev -type f \( -name '*.log' -o -name syslog -o -name wtmp \
  -o -name btmp -o -name lastlog \) -exec truncate -s 0 {} +
find /var/log -xdev -type f \( -name '*.gz' -o -name '*.[0-9]' \) -delete

echo "[3/4] Resetting cloud-init state and the machine ID..."
cloud-init clean --logs --seed --machine-id
# Keep D-Bus from reusing a separate copy of the source machine ID.
if [ -d /var/lib/dbus ]; then
  ln -sfn /etc/machine-id /var/lib/dbus/machine-id
fi

echo "[4/4] Removing saved Bash histories, SSH access grants and SSH host keys..."
# Skip symlinked home and SSH directories to avoid deleting files elsewhere.
for home in /root /home/*; do
  if [ ! -d "$home" ] || [ -L "$home" ]; then
    continue
  fi
  rm -f "$home/.bash_history"
  if [ ! -L "$home/.ssh" ]; then
    rm -f "$home/.ssh/authorized_keys" "$home/.ssh/authorized_keys2"
  fi
done

# Each clone needs its own SSH server identity.
rm -f /etc/ssh/ssh_host_*_key /etc/ssh/ssh_host_*_key.pub
sync

echo "VM preparation complete. In CrownLabs, open Active Instances, select Power off now and wait for Off."
echo "Keep the VM powered off until image creation is complete."
