#!/usr/bin/env python3
"""Render the static UI mockups in scripts/mockups/ to WebP screenshots.

Screenshots land in site/assets/images/app/ and are referenced by the landing
page gallery in site/data/home/{en,zh}.yaml. Run from anywhere:

    /srv/venv/bin/python3 scripts/mockups/shoot.py
"""
from __future__ import annotations

import functools
import http.server
import pathlib
import socketserver
import threading

from PIL import Image
from playwright.sync_api import sync_playwright

ROOT = pathlib.Path(__file__).resolve().parents[2]
OUT = ROOT / "site" / "assets" / "images" / "app"
PORT = 8791
VIEWPORT = {"width": 1440, "height": 900}
PAGES = ["login-en", "login-zh", "mailbox-en", "mailbox-zh"]


class QuietHandler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *args):  # noqa: D401 - silence request logging
        pass


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    handler = functools.partial(QuietHandler, directory=str(ROOT))
    httpd = socketserver.TCPServer(("127.0.0.1", PORT), handler)
    server = threading.Thread(target=httpd.serve_forever, daemon=True)
    server.start()

    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(channel="chrome", headless=True)
            context = browser.new_context(
                viewport=VIEWPORT,
                device_scale_factor=2,
                reduced_motion="reduce",
            )
            for name in PAGES:
                page = context.new_page()
                page.goto(f"http://127.0.0.1:{PORT}/scripts/mockups/{name}.html")
                page.wait_for_load_state("networkidle")
                for frame in page.frames:
                    if frame is not page.main_frame:
                        frame.wait_for_load_state("networkidle")
                page.evaluate("document.fonts.ready")
                page.wait_for_timeout(200)
                page.screenshot(path=str(OUT / f"{name}.png"))
                page.close()
            browser.close()
    finally:
        httpd.shutdown()
        httpd.server_close()

    for name in PAGES:
        png = OUT / f"{name}.png"
        webp = OUT / f"{name}.webp"
        with Image.open(png) as im:
            im = im.convert("RGB").resize((VIEWPORT["width"], VIEWPORT["height"]), Image.LANCZOS)
            im.save(webp, "WEBP", quality=84, method=6)
        png.unlink()
        print(f"{webp.relative_to(ROOT)}  {webp.stat().st_size // 1024} KB")


if __name__ == "__main__":
    main()
