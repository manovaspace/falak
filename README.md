# Fryto Ops

Phone-first inventory ledger for Fryto (localStorage MVP). White field, anabi red mark, charcoal type.

## Setup

```bash
pnpm install
pnpm dev
```

Open [http://localhost:16001](http://localhost:16001).

## Demo path (kitchen trial)

PIN is a **local demo gate only — not real security**.

| Role | PIN |
| --- | --- |
| Manager | `1111` |
| Staff | `2222` |

Suggested walkthrough:

1. Unlock with Manager `1111` (or Staff `2222` for movement-only).
2. **Receive** — pick an item, qty, destination location (e.g. Walk-in cooler). Optional unit price.
3. **Transfer** — move some qty to a line location (e.g. Cold prep rail). Insufficient stock is rejected.
4. **Waste** — remove qty with a required reason (spoiled / damaged / prep error / other).
5. Open **Balances** — confirm item × location quantities.
6. Open **Audit** — filter by type/item/date/actor.
7. Manager: **Data** — export JSON backup, import, or reset + re-seed.

Staff cannot edit Catalog or Locations.

## Scripts

| Command | Description |
| --- | --- |
| `pnpm dev` | Dev server on port **16001** |
| `pnpm build` | Production build |
| `pnpm start` | Start production server on **16001** |
| `pnpm typecheck` | TypeScript check |
| `pnpm lint` | Biome check |
| `pnpm format` | Biome format |
| `pnpm selfcheck` | Domain assert demo (receive→transfer→waste) |
| `pnpm clean` | Remove `.next` |

## License

Proprietary — see [LICENSE](./LICENSE).
