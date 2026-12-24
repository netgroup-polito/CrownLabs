#!/usr/bin/env bash

# In a CrownLabs job, the arguments are a command to run on the disk of the instance: JupyterLab does not start.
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

exec jupyter-lab \
        --ServerApp.base_url="${CROWNLABS_BASE_PATH}" \
        --ServerApp.token="" \
        --ServerApp.allow_remote_access=True \
        --ServerApp.allow_origin='*' \
        --ServerApp.default_url="${CROWNLABS_BASE_PATH}" \
        --ServerApp.ip="0.0.0.0" \
        --ServerApp.local_hostnames="${CROWNLABS_DOMAIN}"] \
        --port "${CROWNLABS_LISTEN_PORT}"

