# Learn Go: image prompts for Recraft

The logo has been chosen: the gopher in a suitcase, `logo/learn-go-original.svg`. The mark
ideas and the "no gopher in the mark" rule below are kept as history.

Base images are in `design/base/` (PNG, rendered from the SVGs next to them). Upload one as the
image reference (image-to-image) and use the prompt below it. Keep the strength low to medium so
Recraft refines the shape instead of inventing a new one.

## The brand in one paragraph

Learn Go is the sister site of Learn Rust. Its mark has to sit next to Rust's: **one white symbol on
a rounded-square tile**, flat, no text. Rust's tile is orange (`#c93c00`); Go's is cyan. The idea
behind the name is "past baggage": you arrive with luggage from another language. The wordmark
("Learn **Go**", with Go in cyan) is set in Fredoka 600 on the site, so the image model only makes
the symbol.

**Palette**

| Use | Hex |
| --- | --- |
| Tile, primary | `#00ADD8` |
| Light cyan (dark-mode accent) | `#3fc8e6` |
| Deep teal (light-mode accent) | `#00718a` |
| Ink / dark background | `#16212a` |
| Warm paper (text on dark) | `#f4efe6` |
| Leather tan (luggage accent, use sparingly) | `#d9a066` |
| Coral (errors, danger) | `#ff8075` |

**Don't**: the Go gopher or any animal, the official Go logo (the slanted "GO" with speed lines),
speed lines of any kind, gradients in the mark, 3D, text inside the mark, photo-realism.

Why: the Go logo is one of the Go Trademarks, and the [brand guidelines](https://go.dev/brand) limit
how it may be used. The Gopher is different: the brand page says it "was created by Renee French and
is licensed under the Creative Commons 4.0 Attribution License", so Renee French's gophers could be
used with credit. The site still uses its own mark, so it reads as a sister of Learn Rust and never
looks like an official Go project page. (A gopher in a hero image, credited, would be allowed; an
AI-drawn lookalike is best avoided.)

## 1. The logo mark (pick one direction, or try all three)

Recraft settings: a vector or icon style, the palette above (tile `#00ADD8`, symbol white), output
square 1024×1024, then export SVG.

Shared text to paste at the end of every logo prompt:

> flat vector app icon, a single bold white symbol centred on a rounded-square tile filled with
> solid #00ADD8, geometric shapes, thick even strokes with rounded ends, generous padding, reads
> clearly at 16 pixels, no text, no gradient, no shadow, no gopher, no animal, no speed lines,
> sister icon to a white swoosh on an orange rounded tile

**A. The luggage tag** (base: `base/logo-a-tag.png`). Closest to the placeholder in use today.

> A luggage tag pointing left, with a round eyelet hole near its point and three short horizontal
> lines for the address label, slightly tilted upward as if it's moving forward.

**B. The G with a handle** (base: `base/logo-b-handle-g.png`). The most "brand-like": it's a letter.

> A wide, round capital letter G built from one thick stroke, with a small suitcase carry handle
> sitting on top of the G like the handle on a bag, so the letter reads as a piece of luggage.

**C. The carry-on on the move** (base: `base/logo-c-suitcase-forward.png`). The most playful.

> A small wheeled carry-on suitcase leaning forward mid-stride, handle up, two vertical ribs on
> its body, two round wheels, conveying "on the way somewhere".

After you pick one, ask for a **monochrome version** (the symbol only, in `#16212a` on
transparent) and a **16×16 check** (simplify until it still reads).

What to send back: the SVG of the mark on its tile, and the symbol alone. Replace
`website/public/icon.svg`, then run `sh design/render.sh` to rebuild the social card.

## 2. The social card: already made, not by an image model

`website/public/social-card.png` (1200×630) is built from `design/social-card.html` so its text and
its Go error message are exact. It picks up the new logo automatically when you re-run
`sh design/render.sh`. No prompt needed.

## 3. Banners for the Long reads

See `BANNERS.md`: one prompt per long read, with the gopher as the hero, plus logo ideas.

## 4. Optional extras

**404 page**

> A single suitcase going round alone on an empty airport baggage carousel, slightly tilted, a small
> luggage tag hanging off it. (Then the style text from `BANNERS.md`.)

**Long reads section card** (for the `/articles/` page and its social card)

> An open notebook beside a terminal window showing only abstract bars, a coffee cup, and a single
> cyan bookmark ribbon; cosy, late-evening reading mood. (Then the style text from `BANNERS.md`.)

When the hero images are ready, put them in `website/public/articles/<slug>.png` (and a 1200×630
crop as `<slug>-card.png`) and the pages can use them as their header and social card.
