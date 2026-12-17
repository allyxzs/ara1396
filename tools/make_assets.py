#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark premium dashboard, green terminal window with
traffic-light dots, prompt line, KPI cards and a glowing timeline.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
GREEN = (34, 197, 94)
LIGHT = (74, 222, 128)
PALE = (220, 252, 231)
MUTED = (134, 239, 172)
STOPS = [(1969, "First packet"), (1971, "@ mail"), (1983, "Protocols"),
         (1989, "Hypertext"), (1991, "First page"), (1993, "Pictures"),
         (1998, "Search"), (2004, "Feeds"), (2007, "Pocket web"),
         (2016, "Assistants")]


def font(size, bold=False, mono=False):
    names = []
    if mono:
        names = ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf" if bold
                 else "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"]
    names += ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
              else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for p in names:
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (3, 13, 7))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(3 + int(6 * y / H), 13 + int(16 * y / H), 7 + int(8 * y / H)))
    d.ellipse([-200, -240, 420, 320], fill=GREEN + (52,))
    d.ellipse([840, 440, 1380, 920], fill=(20, 83, 45) + (70,))
    # header pills
    d.rounded_rectangle([48, 34, 330, 90], 28, fill=(255, 255, 255, 18), outline=LIGHT + (110,))
    d.text((72, 48), ">_ ARA 1396", font=font(25, True, mono=True), fill=PALE)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 34, x + 60, 90], 28,
                            fill=GREEN if i == 0 else (255, 255, 255, 20))
        d.text((x + 15, 50), lab, font=font(20, True),
               fill=(4, 18, 10) if i == 0 else PALE)
    d.text((52, 112), "Internet Memory Guide", font=font(42, True), fill=(255, 255, 255))
    d.text((54, 164), "Stories and guided routes — from local metadata only, never fetching a URL.",
           font=font(20), fill=MUTED)
    # terminal window (hero)
    d.rounded_rectangle([48, 212, 1152, 700], 28, fill=(4, 18, 10, 225),
                        outline=LIGHT + (150,), width=2)
    d.rounded_rectangle([48, 212, 1152, 272], 28, fill=(255, 255, 255, 16))
    d.rectangle([48, 244, 1152, 272], fill=(255, 255, 255, 16))
    for i, c in enumerate([(239, 68, 68), (250, 204, 21), GREEN]):
        x = 84 + i * 34
        d.ellipse([x - 9, 233, x + 9, 251], fill=c)
    d.text((210, 230), "ara1396@local: ~/internet-memory", font=font(19, mono=True), fill=MUTED)
    cursor = "_" if int(t * 12) % 2 == 0 else " "
    d.text((80, 292), "$ ara1396 guide --theme all" + cursor,
           font=font(24, True, mono=True), fill=LIGHT)
    # KPI cards
    kpis = [("STOPS", "10"), ("YEARS", "47"), ("CHAPTERS", "6"),
            ("READING", "10 min"), ("MAX GAP", "12 y")]
    for i, (lab, val) in enumerate(kpis):
        x = 80 + i * 208
        d.rounded_rectangle([x, 342, x + 188, 438], 20,
                            fill=(255, 255, 255, 14), outline=LIGHT + (90,))
        d.text((x + 18, 358), lab, font=font(16, True), fill=MUTED)
        d.text((x + 18, 384), val, font=font(34, True), fill=(255, 255, 255))
    # timeline with moving highlight
    y = 560
    x0, x1 = 100, 1100
    d.line([(x0, y), (x1, y)], fill=GREEN, width=6)
    active = min(len(STOPS) - 1, int(t * len(STOPS)))
    for i, (year, label) in enumerate(STOPS):
        x = x0 + (x1 - x0) * (year - 1969) / (2016 - 1969)
        up = i % 2 == 0
        r = 17 if i == active else 11
        d.line([(x, y), (x, y - 44 if up else y + 44)], fill=LIGHT, width=3)
        d.ellipse([x - r, y - r, x + r, y + r],
                  fill=GREEN if i == active else (4, 18, 10),
                  outline=(187, 247, 208), width=4)
        ty = y - 104 if up else y + 56
        lx = min(max(x - 26, 66), 1046)
        d.text((lx, ty), str(year), font=font(20, True, mono=True),
               fill=(255, 255, 255) if i == active else (187, 247, 208))
        d.text((lx, ty + 26), label, font=font(14, mono=True), fill=MUTED)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.45).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=150, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
