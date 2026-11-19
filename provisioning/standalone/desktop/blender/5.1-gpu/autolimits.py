import math
import os
import traceback

import bpy
from bpy.app.handlers import persistent

# Backends tried in order of preference: the first one exposing at least one GPU wins
GPU_BACKENDS = ('OPTIX', 'CUDA', 'HIP', 'ONEAPI')

# Retry policy, in case Cycles is not ready yet when Blender starts
RETRY_INTERVAL = 2.0  # seconds
MAX_RETRIES = 5

_gpu_available = False  # True once a GPU backend has been successfully enabled


def setup_gpu():
    """Select the best available GPU backend. Return True on success."""
    global _gpu_available
    if _gpu_available:
        return True

    try:
        prefs = bpy.context.preferences.addons['cycles'].preferences
    except KeyError:
        print("CrownLabs: Cycles add-on not loaded yet")
        return False
    
    if prefs is None:
        # The add-on is listed but its preferences are not instantiated yet
        print("CrownLabs: Cycles preferences not ready yet")
        return False

    for backend in GPU_BACKENDS:
        try:
            prefs.compute_device_type = backend
            prefs.get_devices()  # Refresh the device list for this backend
        except Exception:
            print(f"CrownLabs: error while probing {backend}:")
            traceback.print_exc()
            continue

        # With a working backend, its GPUs are reported with type == backend.
        # (A broken OptiX install still lists the GPU as 'CUDA', so it is skipped here.)
        gpus = [d for d in prefs.devices if d.type == backend]
        print(f"CrownLabs: {backend} -> {[(d.name, d.type) for d in prefs.devices]}")
        if gpus:
            # Use only the GPUs of the chosen backend, not the CPU
            for d in prefs.devices:
                d.use = (d.type == backend)
            _gpu_available = True
            print(f"CrownLabs: Cycles will use {backend}: {[d.name for d in gpus]}")
            return True

    return False  # Not definitive: the caller may retry later


def _retry_gpu_setup():
    """Timer callback: return the delay before the next call, or None to stop."""
    _retry_gpu_setup.attempts += 1
    if setup_gpu():
        return None
    if _retry_gpu_setup.attempts >= MAX_RETRIES:
        print("CrownLabs: no GPU available, Cycles will use the CPU")
        return None
    return RETRY_INTERVAL


_retry_gpu_setup.attempts = 0


@persistent  # Keep across file reloads
def cpulimits_setter(_):  # An argument has to be present for handlers
    # No-op if the GPU is already configured, otherwise try again
    setup_gpu()

    # Render devices are stored per scene: enable GPU rendering on every loaded scene
    if _gpu_available:
        try:
            for scn in bpy.data.scenes:
                scn.cycles.device = 'GPU'
        except Exception as e:
            print("Error while setting render device", e)

    # Limit the CPU threads according to the CrownLabs limits
    try:
        maxThreads = math.ceil(float(os.environ['CROWNLABS_CPU_LIMITS']))  # Round possible floats
        # There might be more than a scene, we cycle them all
        for scn in bpy.data.scenes:
            scn.render.threads_mode = 'FIXED'
            scn.render.threads = maxThreads
    except Exception as e:
        print("Error while setting rendering threads", e)


def register():  # Required method, called on startup
    # Cycles preferences are global, so the backend is chosen once at startup.
    # If Cycles is not ready yet, retry shortly after with a timer.
    if not setup_gpu():
        bpy.app.timers.register(_retry_gpu_setup, first_interval=1.0)

    # Handlers are called on certain events,
    # load_post occurs after a file has been loaded
    bpy.app.handlers.load_post.append(cpulimits_setter)