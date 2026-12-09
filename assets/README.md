# assets/

Non-code **media**: binary and large files the game ships with. This README
fixes the convention before the first asset lands (git cannot track empty
directories).

## What belongs here

Binary / large media that decorates the game but is neither code nor
declarative content:

- `music/` — soundtrack (appears with the first asset).
- `sfx/` — sound effects (appears with the first asset).
- `fonts/` — font files (appears with the first asset).
- `graphics/` — sprites, tiles, UI art (appears with the first asset).

Subdirectories are created **with the first asset of that kind** — the planned
set is listed here so the convention is fixed up front, but empty directories
are not committed.

## Git-LFS candidates

Binary / large files here are the project's **Git-LFS candidates**. Whether to
enable LFS (and for which subdirectories) is decided at scale, when the first
large assets actually land — not before. Until then, assets are committed
normally.

## What does NOT belong here

- **Code** → `engine/` / `cmd/`.
- **Declarative text content** → `data/` (see `data/README.md`).
- **Runtime / generated artifacts** (save games, caches, build output) →
  `saves/` / `.cache/` (gitignored), never committed. Assets are source media,
  not generated output.
