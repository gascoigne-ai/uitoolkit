# internal

Support code shared by the renderers and the tests. Go keeps it from importing outside this repository.

| Directory | What it is |
|---|---|
| `text/` | font loading, shaping and metrics without a GPU |
| `rendertest/` | a recording fake canvas and the golden suite every renderer passes |

A renderer's own implementation is in the `internal/` of its module under `backend/`. See [../docs/layout.md](../docs/layout.md).
