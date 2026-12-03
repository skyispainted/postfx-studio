"""Render a sequence with the reference postfx_title.py into a temp dir.

    python ref_render.py <src_dir> <out_dir> <level> [seed]

Used by tools/check_equivalence.sh; never writes next to the source.
"""
import os
import sys

sys.path.insert(0, os.environ.get("VIDEO_MATTING", r"E:\projects\video-matting"))
import postfx_title  # noqa: E402

src, out, level = sys.argv[1], sys.argv[2], int(sys.argv[3])
seed = int(sys.argv[4]) if len(sys.argv) > 4 else 7
postfx_title.run(src, out, level, seed)
