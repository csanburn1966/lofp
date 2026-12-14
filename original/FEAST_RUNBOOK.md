# Midwinter Feast (Christmas week) — GM Runbook

Two script files:

| File | Purpose | Reuse |
|------|---------|-------|
| `scripts/FEASTITEMS.SCR` | **Permanent** (in `LEGENDS.CFG`): holiday vocabulary, every feast good, the gift-wrapped present and its trinkets, so they keep working after the event | Always loaded |
| `scripts/FEASTSHOPS.SCR` | Hot-loaded. Feast stock in Randolphs, the Tailor's Shop, Aunt Emma's Bakery and the Saloon; the feast tree; the aelfen on a shelf; the snowman-pin award; ambient echoes | Every Christmas week |

Background: the 1990s game ran holiday events with GM-made items. The live server's GM adjective and noun lists (`GMDOCS/gmadj.txt`, `gmnouns.txt`) contain christmas, holiday, reindeer, gift-wrapped, peppermint, eggnog, ornament, tinsel, wreath and more, but no surviving script uses them. FEASTITEMS defines them.

## Before the feast

1. **Deploy** (once): `FEASTITEMS.SCR`, the updated `LEGENDS.CFG`, and the engine changes the feast needs: the `UNWRAP` verb, `PUT ... ON TOP OF ...`, and the script commands `ADDEXP` and `ITEMCVT`, the variables `POISONED`/`DISEASED`, and `STRCAT` expanding `%` codes. Deploy to production as usual (push to `main`, then `prod-update.sh`). This only adds definitions, so nothing changes for players.
2. **Season:** the feast expects winter: snow on the ground for snowmen, winter Fayd descriptions. Christmas week is normally winter on the game calendar. Check with `@season`, and `@season set winter` if needed (`@season release` afterwards).
3. **Don't run it alongside FALLFEST.SCR.** Both replace rooms 199, 359 and 398. Disable FALLFEST first.
   If the server hasn't restarted since last year's feast, `@set FEASTEND 0` after activating, or the tree and aelfen won't appear.
4. **Upload as a draft:** GM panel → GM Scripts → upload `FEASTSHOPS.SCR` → **Save as Draft**.
5. **Go live:** select it and click **Activate**. The shops change immediately; the tree and the aelfen appear within a minute.

## What players get

| Where | What |
|-------|------|
| 199 Randolphs (`READ SIGN`) | Gift-wrapped presents (red/green/gold/silver, 2 cr), christmas ornaments (1 cr), jingling bells (5 sh), enamelled holly pins (3 cr), snowflake pendants (silver 8 cr, gold 20 cr), reindeer brooches (silver 6 cr, gold 15 cr) |
| 359 Tailor's Shop (`READ SIGN`) | Holiday sweaters (red/green/white/ugly, 5 cr), stocking caps (2 cr), knitted mittens (1 cr), woolen scarves (2 cr), fuzzy earmuffs (1 cr), holiday stockings (1 cr) |
| 398 Aunt Emma's Bakery (`LOOK IN COUNTER`) | Gingerbread men, candy canes, peppermint sticks, fruitcake, roasted chestnuts, eggnog, hot cocoa |
| 199 Randolphs, for the tree | Tinsel (silver/gold, 3 sh), twinkling lights (5 sh), stars for the top (gold 2 cr, silver 1 cr) |
| 3176 Saloon (`READ SIGN`) | Hot buttered rum (2 cr), sugarplum cordial (3 cr), emberfrost mead (4 cr): four sips each |

**Feast drinks** (every sip): hot buttered rum restores 5 fatigue, 5 mana and 5 psi, up to the maximum; sugarplum cordial casts Haste (20 minutes a sip, stacking); emberfrost mead heals 10 body points and cures poison and disease (it casts the cure only when you have it).

**The feast tree** stands by the fountain in Bazaar Center (206). `PUT RED ORNAMENT ON TREE` hangs a decoration (christmas ornaments, tinsel, jingling bells, candy canes, twinkling lights), up to 12; `PUT GOLD STAR ON TOP OF TREE` crowns it (one star). The decoration is used up. `LOOK TREE` or `EXAMINE TREE`: "You see a pine tree with a red christmas ornament, some gold tinsel and a gold star on the very top." The decorations are saved (PVALs) and survive a restart.

**Emberfrost Vale:** `CONCENTRATE ON TREE` opens a portal to the feast's hunting grounds for 15 minutes. See `EMBERFROST_RUNBOOK.md`.

**The aelfen on a shelf:** a little felt aelfen hides in one of 24 Fayd rooms (Main Street, the bazaar, Elm Street, Park Avenue, the Poor Quarter, Rosy's Cantina, the Saloon) and moves every 24 hours. The first time a character `LOOK`s at, `GET`s or `TOUCH`es it in each hiding place, they get 25 experience per level; after that it just winks at them until it moves. A server restart restarts its 24-hour clock (it stays put longer, never shorter).

**Presents:** `OPEN`, `UNWRAP` or `RIP PRESENT` gives one of 20 equally likely outcomes. Trinkets: snow globe (2 of the 20), tin soldier, wooden nutcracker, painted top, plush reindeer, red or gold christmas ornament, jingling bell, music box, toy drum, tinsel. Treats: gingerbread man, candy cane, peppermint stick. Also mittens, mistletoe, holiday stocking, a silver snowflake pendant (rare), and sooty coal (the booby prize). `SHAKE PRESENT` gives a hint without opening it.

**Trinket verbs:** `SHAKE GLOBE`, `PLAY SOLDIER`, `PULL NUTCRACKER`, `PLAY TOP`, `HUG REINDEER`, `SHAKE BELL`, `OPEN`/`PLAY MUSIC BOX`, `PLAY DRUM`, `RUB BROOCH`, `TAP CAP`, `LICK CANE`. Tinsel and all the clothing can be worn.

**Holiday stocking:** a small container. `PUT <item> IN STOCKING`, then `GIVE STOCKING TO <player>`.

**Snowmen:** `GET SNOW` outdoors where there is snow, then `PUSH SNOWBALL` 18 times (original 1990s mechanic). While FEASTSHOPS is live, each character's first snowman also gives them "a glistening snowman pin" with "I balled!" written in ice, a tribute to the pin a 90s player wore. The GM channel gets `[Feast] <name> built a snowman and earned a snowman pin.` Casting a spell at a finished snowman animates it (monster 153, winter only, hostile).

## GM aids

| Command | Effect |
|---------|--------|
| `@set FEASTQUIET 1` | Silence the carolers/chestnut-seller ambience (0 = on, the default) |
| `@set TREERESET 1` | Take every decoration off the tree (within a minute) |
| `@set AELFTICK 1439` | Move the aelfen within a minute |
| `@set FEASTEND 1` | End of feast: remove the tree and the aelfen and strip the tree (within a minute; then reads 2) |
| `@additem 9630 adj1=259` | A red gift-wrapped present to hand out (152 green, 147 gold, 292 silver) |
| `@additem 9624 adj1=944` | A glistening snowman pin |
| `@setp <player> INTNUM1225 0` | Let a character earn the snowman pin again |

Item numbers for `@additem`: food 9600–9606, Saloon drinks 9607–9609, clothing 9610–9615, jewelry 9620–9622, trinkets 9640–9650, lights 9661, star 9662 (see FEASTITEMS.SCR comments). The tree (9660) and aelfen (9663) are placed by FEASTSHOPS; don't `@additem` them.

**Each December:** the snowman pin is recorded per character as `INTNUM1225 = 2026`. Change `2026` to the new year in FEASTSHOPS.SCR (two places), or characters who earned one last year are skipped.

## After the feast

1. `@set FEASTEND 1` and wait a minute: the tree and the aelfen go, and the tree is stripped for next year. (Skip this and they stay until the next restart.)
2. GM panel → GM Scripts → **Disable** `FEASTSHOPS.SCR`. The four shops and the snowball revert to the originals immediately, with no restart. Keep it as a draft for next year.
3. `@season release` if you held the season.
4. Everything players bought or unwrapped keeps working: it lives in the permanent FEASTITEMS.SCR.

## Reserved IDs (96xx block)

| Type | FEASTITEMS | FEASTSHOPS |
|------|-----------|-----------|
| NOUNDEF | 9600–9624 | |
| ADJDEF | 9600–9627 | |
| INUMBER | 9600–9615, 9620–9622, 9624, 9630, 9640–9650, 9660–9663 | override of 1568 (snowball) |
| MACRO | 9600–9606 | 9650–9652 (9653–9659 reserved) |
| CEVENT | | 9650, 9651 |
| PVAL | tree: 9600–9613, 9621–9633, 9661–9673; aelfen: 9640–9641 | |
| INTNUM | 9626 (aelfen found), 1225 (snowman pin) | |
| Room item ref | | 95 aelfen, 96 tree |

Rooms overridden by FEASTSHOPS: 199, 359, 398, 3176.
