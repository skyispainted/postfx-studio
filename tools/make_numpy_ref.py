"""Dump numpy/scipy reference values for engine/numpy_ref_test.go.

    python tools/make_numpy_ref.py tmp/ref
    PFX_REF=tmp/ref go test ./engine -run Numpy

Use the interpreter postfx_title.py runs with (video-matting/.venv): the
float32 exp under test is numpy's AVX2 kernel on that machine.
"""
import os
import sys

import numpy as np
from scipy import ndimage

out = sys.argv[1] if len(sys.argv) > 1 else "tmp/ref"
os.makedirs(out, exist_ok=True)
rng = np.random.default_rng(3)
x = np.concatenate([rng.uniform(-110, 92, 2_000_000), -rng.random(2_000_000) ** 2 * 60,
                    -rng.random(100_000) * 1e-3]).astype(np.float32)
x.tofile(os.path.join(out, "exp_in.bin"))
with np.errstate(over="ignore"):
    np.exp(x).astype(np.float32).tofile(os.path.join(out, "exp_out.bin"))
img = (rng.random((148, 263)) ** 3).astype(np.float32)
img.tofile(os.path.join(out, "g_in32.bin"))
for s in (0.6, 1.0, 3.0, 3.5, 10.0):
    ndimage.gaussian_filter(img, s).tofile(os.path.join(out, f"g32_{s:g}.bin"))
    ndimage.gaussian_filter(img.astype(np.float64) * 1.3, s).tofile(os.path.join(out, f"g64_{s:g}.bin"))
print("wrote", out)
