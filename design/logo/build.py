"""Makes the site's mark from the original export: python3 design/logo/build.py

learn-go-original.svg is the file from Recraft, untouched. The site gets the same shapes without
the embedded Content Credentials, on a smaller grid of numbers, with the padding trimmed so the
mark is as big as it can be in a browser tab.
"""
import pathlib, re

here = pathlib.Path(__file__).resolve().parent
site = here.parents[1] / 'website'
src = (here / 'learn-go-original.svg').read_text()
paths = re.findall(r'<path ([^>]*?)/>', re.sub(r'<metadata>.*?</metadata>', '', src, flags=re.S))

xs, ys, out = [], [], []
for attrs in paths:
    d = re.search(r'\bd="([^"]+)"', attrs).group(1)
    assert set(re.findall(r'[A-Za-z]', d)) <= set('MCLZ'), 'expected only absolute M, C, L and Z'
    nums = [float(n) for n in re.findall(r'-?\d+(?:\.\d+)?', d)]
    xs += nums[0::2]
    ys += nums[1::2]
    d = re.sub(r'-?\d+\.\d+', lambda m: str(round(float(m.group()))), d)
    fill = re.search(r'fill="([^"]+)"', attrs)
    out.append(f'<path{f" fill={chr(34)}{fill.group(1)}{chr(34)}" if fill else ""} d="{d}"/>')

side = round(max(max(xs) - min(xs), max(ys) - min(ys))) + 8
x = round((max(xs) + min(xs) - side) / 2)
y = round((max(ys) + min(ys) - side) / 2)
svg = (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{x} {y} {side} {side}">'
       '<!-- Learn Go. The gopher was designed by Renee French (CC BY 4.0); adapted. -->'
       + ''.join(out) + '</svg>\n')
for dest in (site / 'public' / 'icon.svg', site / 'src' / 'assets' / 'logo.svg'):
    dest.write_text(svg)
print(len(src), '->', len(svg), 'bytes, viewBox', x, y, side, side, f'({len(out)} paths)')
