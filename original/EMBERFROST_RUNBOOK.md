# Emberfrost Vale (Midwinter Feast hunting grounds) — GM Runbook

Baron Ember and Baron Ice, brothers, are at war again. Their mother, the Feastmother, keeps a feast camp at the north end of the vale and pays experience for help.

One permanent script file, `scripts/EMBERFROST.SCR` (in `LEGENDS.CFG`, after `FEASTITEMS.SCR`). The area is always loaded but only reachable while the feast tree stands in Bazaar Center (206), i.e. while `FEASTSHOPS.SCR` is live. The tree's `CONCENTRATE` script is in `FEASTITEMS.SCR` (item 9660).

Engine changes it needs (deploy with it): `FORAGE` runs a room's `IFPREVERB FORAGE -1` blocks (`bare_verbs.go`), the region property `MINE_METALS` (`crafting.go`), and `CONCENTRATE ON <item>` (`engine.go`).

## Getting in and out

- `CONCENTRATE ON TREE` in 206 opens a swirling portal beside the tree for 15 minutes (concentrating again resets the 15 minutes). `GO PORTAL`.
- The portal closes early when the tree is taken away (`@set FEASTEND 1`).
- The camp has a permanent portal back to 206, so nobody is stranded after the feast.
- Players who die in the vale depart to the Feast Camp (region `DEPART 9800`).
- The camp's cocoa pot: `GET COCOA` (or `TAKE`) gives a cup of the bakery's hot cocoa (item 9606), one at a time.

## Map

West is heat, east is cold. Levels are guidance only; nothing is gated.

| Rooms | Area | Monsters (levels) | Mining (MINE) | Special forage |
|---|---|---|---|---|
| 9800–9801 | Feast Camp | the Feastmother | | |
| 9810–9815 | The Front | both sides, 1–10 | 9812, 9814: copper, iron | |
| 9820–9825 | Cinderreach | heat, 11–20 | 9823, 9825: fiery steel, silver | 9821, 9824: emberbloom |
| 9840–9845 | Rimeholt | cold, 11–20 | 9843, 9845: icy steel, silver | 9841, 9844: rimefrost lily |
| 9830–9834 | Cinderhorn slopes | heat, 21–30 | 9832, 9834: fiery gold, randar | 9831, 9833 |
| 9850–9854 | Rimespire slopes | cold, 21–30 | 9852, 9854: icy gold, randar | 9851, 9853 |
| 9835 / 9855 | Skies above each peak (AERIAL) | ember drake / frost wyrm | | |
| 9836 / 9856 | Lair mouths | magma / glacial elementals, the lieutenants | elkyri (fiery / icy) | |
| 9837 / 9857 | Throne rooms | Baron Ember / Baron Ice | | |

The front connects to Cinderreach at 9812 and 9814 (west) and to Rimeholt at 9813 and 9815 (east).

- **Flying only:** the High Ledges (9834, 9854) have `EXIT ABOVE` to the skies. Players must `FLY` (Drakin, or the Flight discipline) and `ASCEND`. Anyone whose flight ends in the sky falls back to the ledge.
- **Mining:** half of all finds outside the Front are fiery or icy ore (region `MINE_ADJ`). The engine pays 800 experience for every elemental ore, whatever the metal. That's the engine's existing rule, and it's generous for 11th–20th level miners.
- **Foraging:** the eight special-forage rooms give their side's flower (5 + Wood Lore)% of the time; otherwise FORAGE finds the terrain's usual herbs.

## Monsters

Heat creatures take no heat damage and double cold damage; cold creatures the reverse.

| # | Monster | Notes |
|---|---|---|
| 9800 | fire spirit | sparks (heat special) |
| 9801 | fire lizard | fire breath 1–6; skins: fire lizard scale |
| 9802 | smoldering skeleton | lesser undead |
| 9803 | frost sprite | casts Ice Bolt (119) |
| 9804 | ice newt | bite plus 1–6 cold; skins: ice newt skin |
| 9805 | frozen corpse | rusty longsword (drops it), guards the frost sprite |
| 9806 | cinder hound | up to 3 per room, bite 2–12 heat; skins: cinder hound fang |
| 9807 | magma slug | flaming goo 2–8 |
| 9808 | shimmering wraith | hides and backstabs (HIDESKILL 50), scorched dagger, magic weapon to hit |
| 9809 | greater winter worg | cold breath; skins: winter worg pelt |
| 9810 | slush golem | casts Frost Ray (120), guards the snow banshee |
| 9811 | snow banshee | casts Spectral Sword (345) |
| 9812 | fire salamander | black iron scimitar (+5, drops it), blade-of-flame special |
| 9813 | ash troll | extra body points; skins: ash troll hide |
| 9814 | furnace wight | scalding smoke special, fatigue drain |
| 9815 | frost giant scout | thrown boulder special |
| 9816 | snow yeti | roar casts Fear (200); skins: snow-white yeti pelt |
| 9817 | frozen stalker | icicle special, hides |
| 9818 / 9822 | magma / glacial elemental | lair mouths |
| 9819 / 9823 | ember drake / frost wyrm | the skies; breath, claws and bite; skins: fiery drake hide / icy wyrm hide |
| 9820 / 9824 | flamebound captain / blizzard knight | lair mouths; Mystic Armor; flaming or freezing sword special; drop a smoking / frosty broadsword (+8, 30% heat or cold flare); back 20 minutes after death |
| 9821 / 9825 | Baron Ember / Baron Ice | throne rooms; Flaming Sphere + Globe of Protection II / Freezing Sphere + Slow; summon fire spirits / frost sprites; sing; drop an ember / frozen crown; back 30 minutes after death |
| 9826 | Feastmother | the camp; put back within a minute if she is ever missing |

Players target them as `ATTACK BARON` (each is alone in his throne room) or `ATTACK BARON EMBER` / `ATTACK BARON ICE`. Monster names match from the start, so `ATTACK EMBER` doesn't.

**Approximations** (things the engine can't do for monsters; each uses the closest existing mechanic):

- Inferno Blade and Winter Blade: the salamander and the lieutenants get a flaming or freezing weapon special attack instead.
- Spell Shield: Baron Ember has Globe of Protection II and high magic resistance instead.
- The ash troll's Body Restoration II: monsters can't heal, so it has extra body points.
- Stuns: the yeti's roar casts Fear, and the furnace wight's smoke does heat damage but doesn't stun.
- The magma slug's splash hits one target, not everyone.
- On the Front the two armies don't actually fight each other. Ambient echoes (CEVENT 9805) show the battle.

The crowns: worn, `RUB CROWN` casts Inferno Blade (ember) or Winter Blade (frozen), 10 charges. They can be recharged with Charge Wand.

## Quests (the Feastmother)

`SAY QUEST` (or `TASK`) in the camp lists the quests; `SAY BARON` (or `BROTHER`, `SONS`) gives the story. Players `GIVE <item> TO FEASTMOTHER`, one item at a time. Each quest can be done once per character per feast year.

| Quest | Bring | Experience |
|---|---|---|
| 1 | fire lizard scale + ice newt skin | 2,500 |
| 2 | cinder hound fang + winter worg pelt | 15,000 |
| 3 | ash troll hide + snow-white yeti pelt | 40,000 |
| 4 | fiery drake hide + icy wyrm hide | 100,000 |
| 5 | emberbloom + rimefrost lily | 250 × level |
| 6 | any fiery ore + any icy ore | 250 × level |
| 7 | ember crown + frozen crown (she hands them back, marked; a marked crown doesn't count again) | 150,000 |

Per character: `INTNUM9801`–`9807` = the year a quest was finished; `INTNUM9811`–`9817` / `9821`–`9827` = the year its heat / cold half was handed in.

**Each December:** change `EQUAL DUMMY8 2026` in MACRO 9820 to the new year, or nobody can do the quests again. `@setp <player> INTNUM980x 0` (and the two halves) lets one character repeat a quest.

## GM aids

| Command | Effect |
|---|---|
| `@set EFCLOSED 1` | The tree no longer opens the portal (0 = opens, the default) |
| `@set EFPORTAL 15` | Close the Bazaar portal within a minute |
| `@peek PVAL9800` / `PVAL9801` | Baron Ember / Baron Ice: 0 due, 1 alive, 2 just killed, 3 dead (timer `EBTIMER` / `IBTIMER`, 15-second ticks, back at 120) |
| `@peek PVAL9802` / `PVAL9803` | Flamebound captain / blizzard knight, same values (timer `FCTIMER` / `BKTIMER`, back at 80) |
| `@set EBTIMER 119` | Bring a dead Baron Ember back within 30 seconds (likewise `IBTIMER`, `FCTIMER 79`, `BKTIMER 79`) |
| `@set FCLIVE 0` / `@set BKLIVE 0` | Only if you `@zap`ped a lieutenant: lets him respawn. Setting this while he is alive makes a second one |

A `@zap`ped baron comes back by himself (his throne room is empty). A restart puts all four bosses back unless they were dead, in which case their timers start again.

## Reserved IDs (98xx block)

| Type | IDs |
|---|---|
| NUMBER | 9800–9801, 9810–9815, 9820–9825, 9830–9837, 9840–9845, 9850–9857 |
| INUMBER | 9800 portal, 9801–9808 skins, 9809–9810 flowers, 9811–9812 crowns, 9813–9814 broadswords, 9815 scimitar, 9816 cocoa pot |
| MNUMBER | 9800–9826 |
| NOUNDEF / ADJDEF / MADJDEF | 9800–9802 / 9800–9809 / 9800–9815 |
| MACRO | 9800, 9810–9814, 9820–9827, 9830–9834 |
| CEVENT | 9800–9805 |
| REGIONDEF, MONSTER_GROUP | 9800–9807, 9801–9809 |
| PVAL | 9800–9803 |
| INTNUM | 9801–9807, 9811–9817, 9821–9827 |
| Room item refs | 97 in 206 (the portal); 0 and 1 in 9800 (portal, cocoa pot); 20 and 21 in the lair rooms (crowns, swords) |
