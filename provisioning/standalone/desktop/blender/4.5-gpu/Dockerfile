FROM crownlabs/standalone-vnc-base:v0.1.2

ARG BLENDER_VERSION_MAJOR="4.5"
ARG BLENDER_VERSION_MINOR="4"
ENV BLENDER_VER="${BLENDER_VERSION_MAJOR}.${BLENDER_VERSION_MINOR}-linux-x64"
ENV BLENDER_PATH="/bin/${BLENDER_VERSION_MAJOR}"
ENV PATH="$PATH:${BLENDER_PATH}/python/bin/"
ENV TZ="Europe/Rome"

# Il toolkit NVIDIA inietta i driver solo per le capability richieste
ENV NVIDIA_DRIVER_CAPABILITIES=compute,utility,graphics,display

USER root

# Librerie GL/EGL vendor-neutral + dipendenze runtime tipiche di Blender
RUN apt-get update && apt-get install -y --no-install-recommends \
      libglvnd0 libgl1 libglx0 libegl1 libopengl0 \
      libxi6 libxxf86vm1 libxfixes3 libxrender1 libxkbcommon0 libsm6 libgomp1 \
      mesa-utils \
    && rm -rf /var/lib/apt/lists/*

# Registra il vendor NVIDIA per EGL (usato da VirtualGL -d egl)
RUN mkdir -p /usr/share/glvnd/egl_vendor.d && \
    printf '{\n  "file_format_version": "1.0.0",\n  "ICD": { "library_path": "libEGL_nvidia.so.0" }\n}\n' \
      > /usr/share/glvnd/egl_vendor.d/10_nvidia.json

RUN --mount=type=bind,source=./build.sh,target=/build.sh,readonly bash /build.sh

COPY autolimits.py ${BLENDER_PATH}/scripts/startup/crownlabs_autolimits.py
COPY blender.conf /etc/supervisor/conf.d/

USER ${USER}
