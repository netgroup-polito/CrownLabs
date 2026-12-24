#!/usr/bin/env bash

# In a CrownLabs job, the arguments are a command to run on the disk of the instance: the editor does not start.
if [ "$CROWNLABS_JOB" == "true" ]; then
    if [ -z "$1" ] || [ "${1:0:1}" == "-" ] || [[ "$1" == */* && -d "$1" ]]; then
        echo "A job on this image needs a command: set the arguments of the job, for example: python3 train.py" >&2
        exit 64
    fi
    cd "$CROWNLABS_RUN_FOLDER/../.." || exit
    # Python writes its output at once, so that the log is complete even if the job is stopped.
    export PYTHONUNBUFFERED=1
    exec "$@"
fi

shopt -s dotglob

TARGETDIR="$VSCODE_SRV_DIR/workspace"

# Check if in the passed arguments is specified to disable workspace through the option --disable-marketplace
for ARGUMENT in "$@"; do
    if [ "$ARGUMENT" == "--disable-marketplace" ] ; then
        export EXTENSIONS_GALLERY='{"serviceUrl": ""}'
    fi
    if [ "$ARGUMENT" == "--load-example" ] ; then
        if [ ! -f "$VSCODE_SRV_DIR/workspace/.vscode/.startup" ]; then
            rm -rf "$VSCODE_SRV_DIR"/workspace/*
            mkdir -p "$VSCODE_SRV_DIR/workspace/.vscode/"
            cp -R /example_project/* "$VSCODE_SRV_DIR/workspace"
            echo "[Persistent Only Feature]" > "$VSCODE_SRV_DIR/workspace/.vscode/.startup"
            echo "If your CrownLabs instance is persistent, delete this file if you want to reset the workspace on next startup." >> "$VSCODE_SRV_DIR/workspace/.vscode/.startup"
        fi
    fi
    if [ -d "$ARGUMENT" ] ; then
        TARGETDIR="$ARGUMENT"
    fi
done

exec \
code-server \
--disable-update-check \
--auth none \
--bind-addr 0.0.0.0:"${CROWNLABS_LISTEN_PORT}" \
--user-data-dir "$VSCODE_SRV_DIR/data" \
--extensions-dir "$VSCODE_SRV_DIR/extensions" \
--disable-telemetry \
"$TARGETDIR"
