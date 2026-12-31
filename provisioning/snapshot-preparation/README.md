# CrownLabs VM image preparation

This page shows how to create a "clean" snapshot, starting from an existing Ubuntu image.
This procedure:
- Removes personal data and secrets, close other sessions and finish provisioning.
- Deletes local SSH authorizations, host keys, saved `bash` histories, selected logs and temporary files.
- Checks that the snapshot will receive fresh `cloud-init` data and SSH access.

## Download and run the script

To prepare a clean _snapshotted_ VM, run the [sanitize.sh](sanitize.sh) by typing the following commands within your source VM:

```sh
curl -fsSL https://raw.githubusercontent.com/netgroup-polito/CrownLabs/master/provisioning/snapshot-preparation/sanitize.sh -o /tmp/sanitize.sh &&
sudo sh /tmp/sanitize.sh --prepare
```

## Power off the source VM and create the image

When the script terminates with the message `VM preparation complete`, follow the steps below:

1. In the CrownLabs dashboard, open the **Active** page to see all your **Active Instances**.
2. Find the source VM by its instance and template names. Under **Actions**, click the blue power icon labeled **Power off**.
3. Wait until the VM status changes to **Off**.
4. In the same row, click the camera icon (**Create New Image**) and follow the prompts. Keep the VM powered off until image creation is complete.

Now you have a new snapshotted (and clean) image, that can be used to create a new VM template.
## Troubleshooting

If a check fails before cleanup, the script stops. Fix the issue and rerun the script. The usage message displays the actual script filename.

## usage

`Error: Usage: sudo sh sanitize.sh --prepare`

Run `sudo sh sanitize.sh --prepare` with exactly one argument. Use the actual filename if you renamed the script. Only proceed on the dedicated source VM.

## root-required

`Error: Root privileges are required. Run this script with sudo.`

Use an account authorized to run `sudo sh sanitize.sh --prepare`. If you lack access, contact the workspace administrator.

## vm-check

`Error: Could not verify that this system is running in a virtual machine.`

Run `systemd-detect-virt --vm` inside the source VM. Confirm the VM identity and that systemd tools are installed. If detection still fails, ask the administrator to check the image.

## mount-check

`Error: Could not rule out a mount in a cleanup path. Review the output of findmnt.`

Run `findmnt -o TARGET,SOURCE,FSTYPE`. Check temporary and log directories, home directories, Bash history and SSH authorization paths for separate or bind mounts. Check that `awk` and `/proc/self/mountinfo` are available. Ask the administrator to confirm the disk layout before retrying. Do not disconnect shared storage blindly.

## cloud-init-failed

`Error: Cloud-init status check failed. Cleanup has not started.`

The script uses Python 3 to check the cloud-init status. It accepts a successful boot and one specific exception on NoCloud VMs. It continues when the status is `degraded done` with exit code 2, no errors and only the cloud-config schema validation warning. For other failures, review `sudo cloud-init status --long` before retrying.

## machine-id-support

`Error: Could not verify support for 'cloud-init clean --machine-id'.`

Run `cloud-init clean --help` and check for `--machine-id` and `--seed`. If unavailable, ask the image maintainer for a compatible cloud-init version before preparing the VM.

## cleanup-failed

A command failed after cleanup began. The original error appears in the terminal. Do not create an image. Some files or SSH keys may already be gone. Keep the current session open. Check the last phase and the command error.

- APT or temporary files: check for an active package operation, read-only filesystems or permissions. Let running package operations finish.
- Logs: check journal availability and filesystem errors.
- Cloud-init or SSH: verify the source image configuration and recovery access with the administrator.

If the resulting state is uncertain, start again with a fresh source VM.

