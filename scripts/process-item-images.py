#!/usr/bin/env python3
"""Strip backgrounds, crop, and export hero/logo WebPs for Fryto Ops items."""

from __future__ import annotations

import re
from pathlib import Path

from PIL import Image
from rembg import remove

STAGING = Path(__file__).resolve().parents[1] / "apps/web/public/items/_staging"
OUT_ROOT = Path(__file__).resolve().parents[1] / "apps/web/public/items"

HERO_MAX = 768
LOGO_SIZE = 256
PAD = 8

NAME_RE = re.compile(r"^(?P<slug>.+)-(?P<role>hero|logo)\.(png|webp|jpe?g)$", re.I)


def alpha_bbox(im: Image.Image) -> tuple[int, int, int, int] | None:
    if im.mode != "RGBA":
        im = im.convert("RGBA")
    alpha = im.getchannel("A")
    bbox = alpha.getbbox()
    return bbox


def crop_pad(im: Image.Image, pad: int = PAD) -> Image.Image:
    bbox = alpha_bbox(im)
    if not bbox:
        return im
    l, t, r, b = bbox
    l = max(0, l - pad)
    t = max(0, t - pad)
    r = min(im.width, r + pad)
    b = min(im.height, b + pad)
    return im.crop((l, t, r, b))


def fit_max(im: Image.Image, max_side: int) -> Image.Image:
    w, h = im.size
    scale = min(1.0, max_side / max(w, h))
    if scale >= 1.0:
        return im
    nw, nh = max(1, int(w * scale)), max(1, int(h * scale))
    return im.resize((nw, nh), Image.Resampling.LANCZOS)


def to_square(im: Image.Image, size: int) -> Image.Image:
    im = fit_max(im, size - PAD * 2)
    canvas = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    x = (size - im.width) // 2
    y = (size - im.height) // 2
    canvas.paste(im, (x, y), im)
    return canvas


def process_one(path: Path) -> None:
    m = NAME_RE.match(path.name)
    if not m:
        print(f"skip (name): {path.name}")
        return
    slug = m.group("slug")
    role = m.group("role").lower()
    print(f"processing {path.name} -> {slug}/{role}.webp")
    src = Image.open(path).convert("RGBA")
    cut = remove(src)
    if not isinstance(cut, Image.Image):
        cut = Image.open(cut).convert("RGBA")
    else:
        cut = cut.convert("RGBA")
    cut = crop_pad(cut)
    if role == "logo":
        out = to_square(cut, LOGO_SIZE)
    else:
        out = fit_max(cut, HERO_MAX)
    dest_dir = OUT_ROOT / slug
    dest_dir.mkdir(parents=True, exist_ok=True)
    dest = dest_dir / f"{role}.webp"
    out.save(dest, "WEBP", quality=90, method=6)
    print(f"  wrote {dest} ({out.size[0]}x{out.size[1]})")


def main() -> None:
    files = sorted(STAGING.glob("*.*"))
    if not files:
        raise SystemExit(f"no files in {STAGING}")
    for path in files:
        if path.name.startswith("."):
            continue
        process_one(path)
    print("done")


if __name__ == "__main__":
    main()
