# data/map/

Placeholder for world map data. This directory will hold the source map data
(geography, location definitions, region boundaries, terrain, resources) that
the engine loads to build a world.

It is intentionally empty of data for now: the engine builds a small
deterministic placeholder world from a seed (see `engine/world.go`). Real
map-data sourcing is a later slice. Until then this directory documents the
intended home for map data within the locked project layout (see
`data/README.md` and `docs/architecture.md`).
