# Midwinter Feast (Christmas week) — GM Runbook

Two script files:

| File | Purpose | Reuse |
|------|---------|-------|
| `scripts/FEASTITEMS.SCR` | **Permanent** (in `LEGENDS.CFG`): holiday vocabulary, every feast good, the gift-wrapped present and its trinkets, so they keep working after the event | Always loaded |
| `scripts/FEASTSHOPS.SCR` | Hot-loaded. Feast stock in Randolphs, the Tailor's Shop and Aunt Emma's Bakery; the snowman-pin award; ambient echoes | Every Christmas week |

Background: the 1990s game ran holiday events with GM-made items. The live server's GM adjective and noun lists (`GMDOCS/gmadj.txt`, `gmnouns.txt`) contain christmas, holiday, reindeer, gift-wrapped, peppermint, eggnog, ornament, tinsel, wreath and more, but no surviving script uses them. FEASTITEMS defines them.

## Before the feast

1. **Deploy** (once): `FEASTITEMS.SCR`, the updated `LEGENDS.CFG`, and the engine change that adds the `UNWRAP` verb (`engine/internal/engine/engine.go`). Deploy to production as usual (push to `main`, then `prod-update.sh`). This only adds definitions, so nothing changes for players.
2. **Season:** the feast expects winter: snow on the ground for snowmen, winter Fayd descriptions. Christmas week is normally winter on the game calendar. Check with `@season`, and `@season set winter` if needed (`@season release` afterwards).
3. **Don't run it alongside FALLFEST.SCR.** Both replace rooms 199, 359 and 398. Disable FALLFEST first.
4. **Upload as a draft:** GM panel → GM Scripts → upload `FEASTSHOPS.SCR` → **Save as Draft**.
5. **Go live:** select it and click **Activate**. The shops change immediately.

## What players get

| Where | What |
|-------|------|
| 199 Randolphs (`READ SIGN`) | Gift-wrapped presents (red/green/gold/silver, 2 cr), christmas ornaments (1 cr), jingling bells (5 sh), enamelled holly pins (3 cr), snowflake pendants (silver 8 cr, gold 20 cr), reindeer brooches (silver 6 cr, gold 15 cr) |
| 359 Tailor's Shop (`READ SIGN`) | Holiday sweaters (red/green/white/ugly, 5 cr), stocking caps (2 cr), knitted mittens (1 cr), woolen scarves (2 cr), fuzzy earmuffs (1 cr), holiday stockings (1 cr) |
| 398 Aunt Emma's Bakery (`LOOK IN COUNTER`) | Gingerbread men, candy canes, peppermint sticks, fruitcake, roasted chestnuts, eggnog, hot cocoa |

**Presents:** `OPEN`, `UNWRAP` or `RIP PRESENT` gives one of 20 equally likely outcomes. Trinkets: snow globe (2 of the 20), tin soldier, wooden nutcracker, painted top, plush reindeer, red or gold christmas ornament, jingling bell, music box, toy drum, tinsel. Treats: gingerbread man, candy cane, peppermint stick. Also mittens, mistletoe, holiday stocking, a silver snowflake pendant (rare), and sooty coal (the booby prize). `SHAKE PRESENT` gives a hint without opening it.

**Trinket verbs:** `SHAKE GLOBE`, `PLAY SOLDIER`, `PULL NUTCRACKER`, `PLAY TOP`, `HUG REINDEER`, `SHAKE BELL`, `OPEN`/`PLAY MUSIC BOX`, `PLAY DRUM`, `RUB BROOCH`, `TAP CAP`, `LICK CANE`. Tinsel and all the clothing can be worn.

**Holiday stocking:** a small container. `PUT <item> IN STOCKING`, then `GIVE STOCKING TO <player>`.

**Snowmen:** `GET SNOW` outdoors where there is snow, then `PUSH SNOWBALL` 18 times (original 1990s mechanic). While FEASTSHOPS is live, each character's first snowman also gives them "a glistening snowman pin" with "I balled!" written in ice, a tribute to the pin a 90s player wore. The GM channel gets `[Feast] <name> built a snowman and earned a snowman pin.` Casting a spell at a finished snowman animates it (monster 153, winter only, hostile).

## GM aids

| Command | Effect |
|---------|--------|
| `@set FEASTQUIET 1` | Silence the carolers/chestnut-seller ambience (0 = on, the default) |
| `@additem 9630 adj1=259` | A red gift-wrapped present to hand out (152 green, 147 gold, 292 silver) |
| `@additem 9624 adj1=944` | A glistening snowman pin |
| `@setp <player> INTNUM1225 0` | Let a character earn the snowman pin again |

Item numbers for `@additem`: food 9600–9606, clothing 9610–9615, jewelry 9620–9622, trinkets 9640–9650 (see FEASTITEMS.SCR comments).

**Each December:** the snowman pin is recorded per character as `INTNUM1225 = 2026`. Change `2026` to the new year in FEASTSHOPS.SCR (two places), or characters who earned one last year are skipped.

## After the feast

1. GM panel → GM Scripts → **Disable** `FEASTSHOPS.SCR`. The three shops and the snowball revert to the originals immediately, with no restart. Keep it as a draft for next year.
2. `@season release` if you held the season.
3. Everything players bought or unwrapped keeps working: it lives in the permanent FEASTITEMS.SCR.

## Reserved IDs (96xx block)

| Type | FEASTITEMS | FEASTSHOPS |
|------|-----------|-----------|
| NOUNDEF | 9600–9620 | |
| ADJDEF | 9600–9624 | |
| INUMBER | 9600–9606, 9610–9615, 9620–9622, 9624, 9630, 9640–9650 | override of 1568 (snowball) |
| MACRO | 9600–9601 | 9650–9659 reserved |
| CEVENT | | 9650 |

Rooms overridden by FEASTSHOPS: 199, 359, 398.
