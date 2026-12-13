# LoFP — Legends of Future Past

Resurrecting a 1990s MUD from original script files. The original game engine source code is lost; only the content scripts and documentation survive. We reverse-engineer a working game from those.

## Architecture

- **Backend**: Go + gorilla/mux + MongoDB at `engine/`
- **Frontend**: React 19 + TypeScript + Vite + Tailwind 4 at `frontend/`
- **Scripts**: `original/scripts/` (Radoff's 1996 originals plus new content; see Script Rules)
- **Game captures**: 'original/csanburn/' (read-only reference, .TXT files)
- Frontend dev server: port 4992, Backend server: port 4993
- Start both: `./start.sh`
- Start both Windows: './start.bat'

## Build Check

```sh
cd engine && go build ./...
cd frontend && npx tsc --noEmit
```

## Reference Documentation

These original documents are the primary sources for game mechanics and world data:

| Document | Path | Description |
|----------|------|-------------|
| GM Manual | `original/GM Pages/MANUAL.DOC` | Comprehensive GM reference: combat, stats, items, monsters, skills, XP tables, all GM commands |
| GM Script Guide | `original/GMSCRIPT.DOC` | Script language reference: room/item/monster definitions, IFVERB/IFENTRY/IFSAY blocks, variables |
| Player Manual | `original/legends/LEGENDS.DOC` | Player-facing docs: commands, spells, psionics, skills, races, crafting |
| Session Capture | `original/legends/shirla.cap` | 1996 gameplay session capture — invaluable for combat output format, spell interactions, original message text |
| Script Config | `original/scripts/LEGENDS.CFG` | Master config listing all .SCR files to load in order |
| GM Pages | `original/GM Pages/` | Additional GM reference materials (various .DOC files) |

When implementing new features, always cross-reference these documents and the session capture to match original behavior.

## Multi-Machine Coordination

Production is currently a single server, but the engine is designed to run as multiple instances. ALL mutable world state must be coordinated via the MongoDB-backed hub (`engine/internal/hub/`):

- **Messages**: broadcasts, whispers, global announcements → published to `events` collection, delivered via Change Streams
- **Player presence**: WHO list, room occupancy → `presence` collection with TTL heartbeat
- **Room state changes**: item open/close/lock, item drops/pickups, script mutations (vals, itembits) → `room_state_change` events via hub
- **Any new mutable state** added to rooms, items, or global data MUST call `notifyRoomChange()` or publish through the hub, or players on different machines will see inconsistent worlds

## After Server Changes

After making changes to the backend (engine/), restart the Go server:
```sh
kill $(lsof -ti:4993) 2>/dev/null; sleep 1; cd engine && go run cmd/lofp/main.go &
```
Load .env first if needed: `source .env`

## Environments and Deployment

Fly.io is not used; `fly.toml` is left over from upstream.

Host names, IPs, paths, and SSH access for these environments are in `CLAUDE.local.md` (gitignored, not in the public repo).

### Dev: Docker Compose

- `deploy/docker-compose.yml` (project name `lofp-deploy`) runs from a repo clone, with secrets in `deploy/.env` (gitignored; template in `deploy/.env.example`).
- Two containers: `lofp` (built from the repo's `Dockerfile`) and `mongo:7` as a single-node replica set `rs0` (the hub needs change streams).
- Ports: web 8080, telnet 4000, SSH game access 4022.
- Update to the latest pushed code: `git pull && cd deploy && sudo docker compose up -d --build && sudo docker builder prune -af`
- Always run the `docker builder prune -af` after an update. Each rebuild adds to Docker's build cache, and on 2026-11-25 it filled the dev disk (about 12 GB of cache on a 22 GB disk): the build failed and MongoDB crashed. The prune only removes reusable build layers, never containers, images in use or the MongoDB volume.
- No email service, Google OAuth, or Turnstile keys are configured. Email/password login works in the web client. Telnet/SSH logins need a verified email, so mark accounts verified by hand:
  ```sh
  cd deploy && sudo docker compose exec mongo mongosh lofp --eval 'db.accounts.updateOne({email:"you@example.com"},{$set:{emailVerified:true}})'
  ```

### Production: lofp.sanburnlab.com

- Not Docker. A git clone at `/srv/lofp/app` owned by an unprivileged `lofp` user, MongoDB 8 running natively (`mongod.service`), nginx on a separate web server in front (it also proxies telnet and SSH game ports).
- **Never run the Vite dev server in production.** The previous production host was compromised through it (Nov 2026). The frontend is built once (`npm run build`) and the engine serves `frontend/dist` itself via `LOFP_STATIC_DIR`; there is no `lofp-frontend` service.
- One systemd service, `lofp`: runs `engine/lofp` as user `lofp` (sandboxed: read-only `/srv/lofp`, no new privileges), working directory `engine/`, environment from `/srv/lofp/lofp.env` (mode 600). Listens on 8080 (web, API, WebSocket), 4000 (telnet), 4022 (SSH). `Restart=always` with no start limit. The engine exits if `MONGODB_URI` is set and MongoDB is unreachable, so systemd retries until the database is up.
- The SSH game host key is `/srv/lofp/ssh_host_ed25519`, passed in as `SSH_HOST_KEY` by the unit's `ExecStart`.
- The engine uses `config/prod.yaml`, adjusted through `lofp.env`: `LOFP_CONFIG=config/prod.yaml`, `LOFP_PORT=8080`, `LOFP_STATIC_DIR`, `LOFP_SCRIPTS_DIR`, `LOFP_CONFIG_FILE`, `MONGODB_URI`, `FRONTEND_URL`, `EMAIL_FROM`, `JWT_SECRET`, `RESEND_API_KEY`. After editing it: `sudo systemctl restart lofp`.
- MongoDB listens on 127.0.0.1 only, with authentication and a keyfile-secured single-node replica set `rs0` (the hub needs change streams). The engine connects as a `readWrite` user on the `lofp` database.
- `prod.yaml` has no default for `JWT_SECRET`. It must be at least 32 characters or the engine panics at startup; if empty, auth (web login, SSH) is disabled. Generate it at a shell prompt: `openssl rand -hex 32`.
- Deploy = push to `main`, then on the server: `sudo sh /srv/lofp/app/deploy/prod-update.sh` (pulls, builds the engine and the static frontend as `lofp`, restarts, checks `/healthz`). Frontend `VITE_*` build variables go in `/srv/lofp/frontend.env`. No more hand-copying files.
- After a crash loop, `sudo systemctl reset-failed lofp` before restarting.
- Real client IPs behind nginx: `LOFP_TRUSTED_PROXIES` (in `lofp.env`) lists the nginx IP. Telnet/SSH connections from it must start with a PROXY protocol v1 header (nginx stream `proxy_protocol on;`), and its HTTP requests take the client IP from the last `X-Forwarded-For` entry (`engine/internal/api/proxyproto.go`). Per-IP caps and rate limits depend on this; enable or disable it on both sides together, or proxied telnet/SSH connections are rejected or garbled.

### Frontend build-time variables

`VITE_GOOGLE_CLIENT_ID` and `VITE_TURNSTILE_SITE_KEY` are baked into the bundle at build time: Docker takes them as build args, production reads them from `/srv/lofp/frontend.env` during `prod-update.sh` (rebuild after changing them). If they're missing, the Google sign-in button and the registration CAPTCHA don't render. `TURNSTILE_SECRET_KEY` must be set server-side at runtime, or `VerifyCaptcha` (`engine/internal/auth/turnstile.go`) silently skips verification.

**Never commit `.env`**: it contains secrets and is in `.gitignore`.

## MUD Client Protocols

Reference: https://wiki.mudlet.org/w/Manual:Supported_Protocols

Telnet server (`engine/internal/api/telnet.go`) implements these protocols:

### GMCP (option 201)
- **Core.Hello** — sent on connect: `{"client":"LoFP","version":<engine.GameVersion>}` (the same constant the in-game `VERSION` command reports)
- **Core.Supports.Set** — handled from client to track subscribed packages
- **Char.Vitals** — sent after every command: `bp`, `maxbp`, `mana`, `maxmana`, `psi`, `maxpsi`, `fatigue`, `maxfatigue`, `position`, `conditions`
- **Char.Status** — sent on login: `name`, `fullname`, `race`, `gender`, `level`, `experience`, `gold`, `silver`, `copper`
- **Char.Stats** — sent on login: `strength`, `agility`, `quickness`, `constitution`, `perception`, `willpower`, `empathy`
- **Room.Info** — sent on every room change (powers Mudlet automapper): `num` (int), `name` (string), `area` (string), `environment` (string), `exits` (map direction→room number)

### MXP (option 91)
- Line mode `\033[1z` = secure line (allows `<send>` tags until newline). NOT `\033[4z`.
- Used for clickable exits: `\033[1z<send href="north">north</send>, <send href="east">east</send>`
- `<send>` is a SECURE tag — only works in secure line mode (`\033[1z`)
- MXP output is gated on `tc.mxpEnabled` — plain clients see normal text

### MCCP2 (option 86)
- After negotiation, sends `IAC SB 86 IAC SE` uncompressed, then ALL subsequent output goes through zlib
- **IMPORTANT**: When MCCP2 is active, ALL data including IAC sequences (like WILL ECHO for password mode) MUST go through `t.write()` (the compressor), NOT `t.conn.Write()` (raw). Sending raw bytes corrupts the zlib stream and causes Mudlet to disconnect.

### MSSP (option 70)
- Sends game metadata (name, player count, website, genre, etc.) for MUD directory crawlers

### MSDP (option 69)
- Variable reporting for TinTin++ compatibility
- Handles REPORT subscriptions, pushes CHARACTER_NAME, HEALTH, MANA, ROOM, etc.

### Password Echo Suppression
- `WILL ECHO` / `WONT ECHO` toggle for password fields
- Must be sent through the compressor when MCCP2 is active
- `enterPasswordMode()` before prompt, `exitPasswordMode()` after reading

### NAWS (option 31)
- Window size negotiation, updates `t.width` for `wordWrap()`

## Script Language

The game world is defined in a custom scripting language (documented in `original/GMSCRIPT.DOC`):
- **Rooms**: `NUMBER`, `NAME`, `*DESCRIPTION_START/END`, `EXIT`, `ITEM`, terrain, lighting
- **Items**: `INUMBER`, `NAME` (noun ref), type, weight, volume, substance, worn slots
- **Monsters**: `MNUMBER`, body parts, stats, AI strategy, weapons, spells
- **Events**: `IFVERB/IFPREVERB/IFSAY/IFENTRY/IFVAR...ENDIF` conditional blocks
- **Variables**: Named variables + internal vars (stats, time, flags, item vals)
- Config file: `original/scripts/LEGENDS.CFG` lists all scripts to load in order

## Current State (v11.5)

- Script parser loads 2273+ rooms, 1990+ items, 297 monsters with case-insensitive file loading
- Full combat system: original [ToHit/Roll] format, weapon crits/slayers, fatigue, weapon clash
- 60+ spells across 5 schools, 30+ psionic disciplines
- Complete crafting: mining, smelting, forging, weaving, dyeing, foraging, alchemy (32 recipes)
- 36 skills with build point costs, prerequisites, and mechanical effects
- Treasure system: coin drops, weapon/armor/scroll/chest drops scaled by monster TREASURE level
- Monster AI: hostile aggro, flee behavior, special attacks, guard, demand-based spawning
- ELSE branches in script conditionals, all portal types supported
- 150+ emotes, race-specific, submit-gated interactions
- Character soft-delete with admin recovery, unique first names
- Security: rate limiting, connection caps, chat flood protection, HTML sanitization
- WebSocket-based real-time multiplayer
- Admin panel for rooms/items/monsters/players/logs
- REPORT command logs player reports, notifies online GMs, and publishes them on the event bus
- Production: single server at lofp.sanburnlab.com (see Environments and Deployment)
  - One instance to avoid multi-instance state desync (monsters, combat, player visibility)
  - Scale to 2+ machines only after implementing full hub-based monster/combat coordination

## Script Rules

`original/scripts/` holds Jon Radoff's 1996 scripts and new content added since.

- **Restoring an engine feature: fix the engine, never the scripts.** The original files are the specification of how the game behaved.
- **New content** (rooms, items, monsters, events) goes into new script files in `original/scripts/`, listed in `LEGENDS.CFG` if they load at startup. Start each new file with a comment header naming the author and date and stating it is new content, not part of the 1996 game.
- **Edit an original file only as a deliberate content change**, never as a workaround. Mark the changed section with a comment (`; [author, version, date] what changed`) and say why in the commit message. Git keeps the original.
- Everything else in `original/` (manuals, captures, docs) stays read-only.
- GM-made scripts reach the repo through `engine/cmd/promote-gm-script` (see "Promoting GM Scripts"), never by writing files on the servers.

## Promoting GM Scripts

GMs build scripts in the web GM panel (stored in MongoDB `gm_scripts`, with drafts and 10 versions of history). Getting a finished one into the game files:

1. In the GM panel a GM can **Import game file…** (copies a disk script into the workspace as a draft, recording its source file and sha256), edit, test it live, **Download** it, and **Mark Ready** when done. Any save clears Ready.
2. On aiportal, in the repo: `cd engine && go run ./cmd/promote-gm-script` asks for an admin email and password (nothing is stored), lists Ready scripts on prod (`-all` for every script, `-file X` for a downloaded file, `-server` for dev), then:
   - warns if the disk file changed since the GM imported it, and lists room/item/monster numbers other `LEGENDS.CFG` scripts also define;
   - backs up an existing file as `X.SCR.bak`, then `.ba2` ... `.ba9`, `.b10` ... (gitignored), keeps its line endings, and writes the new one;
   - adds an author header to a new file, offers to add it to `LEGENDS.CFG` (`-after NAME.SCR` to place it; leave hot-loaded event files out), and re-parses the whole world.
3. Review `git diff`, commit, push, deploy as usual.
4. On restart the engine switches any live workspace script whose content (ignoring comments and whitespace) matches its `LEGENDS.CFG` file to draft, flagged Promoted (`engine/internal/engine/gm_promote.go`), so the world isn't defined twice. Editing and saving it again makes it a normal override.

The servers never write script files: production's `/srv/lofp` is read-only to the engine, and the git checkout must stay clean for `prod-update.sh`.

## Units

| Unit | Code | Path | Description |
|------|------|------|-------------|
| Engine | ENG | `engine` | Go backend: script parser, game engine, command interpreter, MongoDB persistence |
| Frontend | FRONT | `frontend` | React + Tailwind: player UI (text client) and admin interface |
| Scripts | SCR | `original` | Game script files (see Script Rules) and original documentation (read-only reference) |
