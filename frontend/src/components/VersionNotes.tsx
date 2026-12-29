export default function VersionNotes({ onBack }: { onBack: () => void }) {
  return (
    <div className="flex items-start justify-center h-full p-8 overflow-y-auto">
      <div className="max-w-3xl w-full font-mono">
        <div className="flex items-center justify-between mb-6">
          <h1 className="text-amber-500 text-2xl font-bold">Version Notes</h1>
          <button onClick={onBack} className="text-gray-400 hover:text-white text-sm">&larr; Back</button>
        </div>

        <div className="space-y-6 text-sm">
          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.28.1 &mdash; December 29, 2026</h2>
            <p className="text-gray-400 mb-3">A release of fixes. Healing and curing spells now work on the creature you name instead of falling back to you, monsters can carry trunks as they did in the original game, and the object remembers that you have read its rules.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Healing and curing spells</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Body Restoration I, II and III heal the summoned creature you cast them on. Before, they healed you instead. Skeletons, zombies and other undead creatures have no life force to restore, so use Reconstruction on those</li>
                  <li>Cure Poison and Cure Disease work on any creature in the room, summoned or wild, as well as on players</li>
                  <li>If you mistype the name of a target for these spells, or for Invigoration or Regeneration, you are told it isn&rsquo;t there and keep your mana and prepared spell. Before, the spell was cast on you</li>
                  <li>Invigoration and Regeneration have no effect on creatures. Casting them on one now says so and costs nothing</li>
                  <li>The owner of a summoned creature is told when someone else heals or cures it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Treasure</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Monsters can drop trunks, as they did in the original game</li>
                  <li>Treasure containers are now picked evenly. Before, most were strongboxes and caskets, so expect to see more chests and coffers</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: The object</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The object shows its rules only until you have read them through. Before, they came back after you left the room or logged out</li>
                </ul>
              </div>
            </div>
          </section>
          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.28.0 &mdash; December 28, 2026</h2>
            <p className="text-gray-400 mb-3">Players can open their own shops: claim a booth on Vendors&rsquo; Row, south of the Farmers Market, stock it and sell even while you&rsquo;re offline, and take custom orders through notes left at the counter. Crafters sign their work with a maker&rsquo;s mark, smiths and miners have a Guild storeroom off the Foundry, and a keen blade now sells for more than a dull one. Most of this release comes from our GM Witchlet.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Market booths</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Vendors&rsquo; Row, south of the Farmers Market&rsquo;s South End, has booths players can run. BOOTH CLAIM takes an empty one, BOOTH NAME and BOOTH DESCRIBE set its sign and look, and BOOTH STOCK &lt;item&gt; FOR &lt;price&gt; puts something out, priced in gold, silver or copper</li>
                  <li>Shoppers use BROWSE to see what a booth sells, BROWSE &lt;number&gt; for a closer look, and BUY to buy it. The money waits in the till until the owner uses BOOTH COLLECT, so a booth sells while its owner is offline</li>
                  <li>BOOTH STATUS shows your till, recent sales and goods from anywhere. BOOTH PRICE and BOOTH REMOVE change or take back a piece, and BOOTH PACK gives up the spot. Your goods and money are kept for the next booth you claim</li>
                  <li>Each player runs one booth of up to 20 pieces. A booth left untended for 30 days can be claimed by someone else, and its owner keeps the goods and money. HELP BOOTH lists every command</li>
                  <li>Customers can leave the owner a note, such as a custom order, with BOOTH NOTE &lt;text&gt;. The owner reads them with BOOTH NOTES and replies with BOOTH ANSWER &lt;number&gt; &lt;text&gt;, and the customer reads the answer with BOOTH NOTES at that booth. Only the two of them can read a note</li>
                  <li>Gamemasters: BOOTH EVICT closes the booth you stand in. Its owner keeps the goods and money</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Maker&rsquo;s marks</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Finished weapons, armor, jewelry, weaving and woodwork record who made them. EXAMINE and BROWSE show it, for example &ldquo;Stamped into the metal: a tiny witch&rsquo;s hat, the mark of Witchlet.&rdquo;</li>
                  <li>MAKERSMARK &lt;design&gt; chooses the design that goes with your name on new work, and MAKERSMARK CLEAR goes back to just your name. Pieces made before this release have no mark</li>
                  <li>Gamemasters: @editem &lt;item&gt; maker and @editem &lt;item&gt; makersmark change or clear an item&rsquo;s mark</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: The Foundry Storeroom</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Foundry has a door north to the Crafters Guild&rsquo;s storeroom. Miners with Mining 3 can sell ore and metal to its ore bin, metal cage and elemental vault, and smiths and jewelers with Weaponsmithing 3 or Jeweler 3 can open them and take what they need</li>
                  <li>What the Guild has paid for can&rsquo;t be sold again, but what you make from it can</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: The Library</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Library&rsquo;s people and places room holds a new journal: ask a Lorekeeper about SKULL HOUSE to read Soulcatcher Blackscythe&rsquo;s account of Malthesia&rsquo;s Keep</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Crafting prices</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A forged weapon, shield or piece of armor sells for 5% more for each point of edge, so a +18 steel shuriken sells for 114 copper instead of 60. Pieces with no edge sell for what they did before</li>
                  <li>Goods made from Guild materials sell for a fair price. Jewelry and weapons from Guild metal are priced like those from metal you mined yourself, and cloth and leather goods by the lower of the shop price and the skill they take. Before, a ring from Guild gold sold for 13 copper</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Help and usage lines show &lt; and &gt;, such as BUY &lt;item&gt;, instead of &amp;lt;item&amp;gt;</li>
                  <li>Mudlet and other MXP clients show the &lt; and &gt; characters in game text, and text written by other players can no longer restyle what they see</li>
                </ul>
              </div>
            </div>
          </section>
          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.27.0 &mdash; December 23, 2026</h2>
            <p className="text-gray-400 mb-3">Weavers can sign their work: at Dyeing/Weaving 15 and up, EMBROIDER adds a design to the name of a cloth or leather item, and EMBELLISH gives it a description of its own. Guild masters can INITIATE new members themselves, sheep can be sheared where they live, and crafted goods sell for what their materials cost and a little more. Most of this release comes from our GM Witchlet.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Embroidery</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>EMBROIDER &lt;item&gt; WITH &lt;text&gt; stitches a design onto a cloth or leather item, which then reads, for example, &ldquo;a silk scarf embroidered with silver stars&rdquo;</li>
                  <li>EMBELLISH &lt;item&gt; AS &lt;text&gt; gives that one item its own description, shown when anyone examines it, even after it is dropped, picked up or given away</li>
                  <li>Both need Dyeing/Weaving 15 or higher, a loom, a needle and a length of thread, which is used up. A weaver can embroider one item a week (a design and a description) at level 15, two at 20, three at 25 and so on</li>
                  <li>Replacing a design or description asks you to confirm with YES first</li>
                  <li>Gamemasters: @editem &lt;item&gt; examinetext sets or clears one item&rsquo;s own description, and @resetembroidery &lt;player&gt; gives a weaver a fresh week</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Initiating members</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Masters and High Masters of a guild, and Priests and High Priests of a temple or cult, can INITIATE &lt;player&gt; into their organization. The new member must be in the room and kneeling, and joins at the first rank</li>
                  <li>Someone of high rank in more than one organization uses the one whose training room they stand in, or names it: INITIATE &lt;player&gt; &lt;organization&gt;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Crafting and trade</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Woven, wooden and jeweled goods sell for the cost of their materials plus 1 copper for each skill level the item needs, whether the materials were bought or foraged. Before, goods from foraged materials could sell for many times more than the same goods from bought ones</li>
                  <li>Cured hides, pelts and skins keep the value of the raw skin. A 300-copper pelt no longer becomes a 1-copper fur</li>
                  <li>The Weaver Workshop in Fayd has a door north to the weavers&rsquo; storage room</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Sheep can be sheared in the grasslands where they live. The wool goes straight into your pack, and shearing waits until you have finished what you were doing</li>
                  <li>The first bite of a fresh thesnia leaf works. Before, the first EAT did nothing and said nothing</li>
                  <li>Gamemasters: @spawning room off and @spawning world off last 30 minutes, then monsters spawn again by themselves, so spawning can&rsquo;t stay off after a GM logs out. Turning it off again restarts the 30 minutes, and @spawning shows the time left</li>
                </ul>
              </div>
            </div>
          </section>
          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.26.1 &mdash; December 19, 2026</h2>
            <p className="text-gray-400 mb-3">Bags are easier to carry: what&rsquo;s inside a container now counts for half its weight toward your load. Smiths can work icy randar and other two-word metals by name, and ANOINT finds the weapon in your hand.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Carrying</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Items inside a container count for half their weight, rounded down, toward your load (the Load shown by STAT), since packed gear is easier to manage. The container itself still counts in full, and a bag inside a bag isn&rsquo;t halved twice</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>ANOINT and POISON coat the weapon in your hand, main hand first and then off hand. Carrying another weapon of the same name in your pack no longer gets you told that you must be wielding it</li>
                  <li>WORK finds a metal by its full name when it has more than one adjective, such as WORK ICY RANDAR METAL. REINFORCE does too</li>
                  <li>An elemental or dyed metal is as hard to forge, and gives as much experience, as the metal it is made of. Icy iron works like iron, whichever word you type for it</li>
                  <li>Gamemasters: spells cast while under @invis are seen only by other GMs. The target and everyone else in the room see nothing, and casting no longer gives away your position</li>
                </ul>
              </div>
            </div>
          </section>
          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.26.0 &mdash; December 17, 2026</h2>
            <p className="text-gray-400 mb-3">Bodies can be carried to safety: GET a fallen friend and take them with you, or bring them along with Bend Space II. PUT ALL and GET ALL ... FROM move whole groups of items into and out of containers. The great bosses now resist magic as they resist weapons, and the cast readout shows your real chance against the target.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Carrying the fallen</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>GET &lt;player&gt; (or TAKE, or CARRY) picks up someone who is dead, unconscious, sleeping or submitting, as the original manual describes. DROP &lt;name&gt;, RELEASE or PUTDOWN sets them down</li>
                  <li>A body stays on your shoulder until you set it down. It doesn&rsquo;t slip free when its player types LOOK; it goes if the player is raised and acts, if they DEPART, or if you die or attack</li>
                  <li>Bend Space II takes dead group members along, and anyone the caster or a group member is carrying</li>
                  <li>When a group moves, a member who is carrying someone brings them along</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Containers</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>PUT ALL IN &lt;container&gt; puts away everything you carry in your hands and pack, and PUT ALL &lt;item&gt; IN &lt;container&gt; everything of one kind (PUT ALL TORCHES IN SACK). Worn and wielded items stay where they are, and whatever doesn&rsquo;t fit stays with you</li>
                  <li>GET ALL FROM &lt;container&gt; and GET ALL &lt;item&gt; FROM &lt;container&gt; take everything, or everything of one kind, out of a container. GET ALL FROM 2 SACK uses your second sack</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Magic and combat</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A creature&rsquo;s magic resistance is no longer capped. The great bosses, such as Baron Ember, resist spells as they resist weapons: a caster needs Spellcraft in the 30s or 40s to reach them reliably, not 18</li>
                  <li>The [Success: N%] readout when casting at a creature shows your chance against that creature, not your bare Spellcraft chance. A spell that every target resists now reads as a failure</li>
                  <li>A surprise backstab from hiding goes past a creature&rsquo;s guard and strikes the intended target. Open attacks are still turned aside by the guard</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Creatures that fight with fists or charges no longer drop their fists when killed</li>
                  <li>Rubbing the ember or frozen crown now puts Inferno Blade or Winter Blade on the weapon you are wielding, and spends no charge when you aren&rsquo;t wielding one</li>
                  <li>CONCENTRATE on a creod staff adds its stored mana instead of lowering yours. TURN PAGE and TURN STAFF no longer unbind the staff from its owner; only books have pages</li>
                  <li>With two of the same magic item, using one no longer changes the other</li>
                  <li>The New Havarth Mining Company offices have their desks, sign, map, strongbox, rack and workbench back. Reported by Witchlet</li>
                </ul>
              </div>
            </div>
          </section>
          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.25.0 &mdash; December 14, 2026</h2>
            <p className="text-gray-400 mb-3">The Midwinter Feast has its own hunting grounds. Concentrate on the feast tree in Bazaar Center to step through to Emberfrost Vale, where Baron Ember and Baron Ice are at war again and their mother, the Feastmother, pays well for help. Monsters now drop poison potions, webbed creatures struggle instead of fighting, and CAST works only with a prepared spell, as in the original game.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Emberfrost Vale (Midwinter Feast)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>While the feast tree stands in Bazaar Center, CONCENTRATE ON TREE opens a portal to the Feastmother&rsquo;s camp for 15 minutes. A portal in the camp always leads back, and anyone who falls in the vale wakes at the camp</li>
                  <li>Fire on the west side of the vale, ice on the east, and four kinds of ground: the Front, where both armies&rsquo; youngest troops clash (to about level 10); Cinderreach and Rimeholt (to 20); the slopes of the Cinderhorn and the Rimespire (to 30); and, reachable only by flying, each Baron&rsquo;s lair near the peak (40 and up). Creatures of fire shrug off heat and suffer double from cold, and creatures of ice the reverse</li>
                  <li>The deeper you go, the better the mining: copper and iron on the Front, steel and silver further in, gold and randar on the slopes, elkyri in the lairs. Away from the Front, half of what you dig is fiery or icy ore</li>
                  <li>Many of the vale&rsquo;s creatures can be skinned, and foragers with Wood Lore can find an emberbloom on the fire side or a rimefrost lily on the ice side</li>
                  <li>The Barons&rsquo; lieutenants carry smoking and frosty broadswords that flare with heat or cold. The Barons themselves sing, summon help, and drop an ember or frozen crown that casts Inferno Blade or Winter Blade when worn and rubbed</li>
                  <li>The Feastmother has seven tasks for you, each worth experience once per Midwinter. SAY QUEST in her camp, and GIVE her what she asks for. She looks over the Barons&rsquo; crowns and hands them back, marked with a sprig of holly so they count only once</li>
                  <li>There&rsquo;s hot cocoa by her fire: GET COCOA</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Items and combat</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Monsters can now drop poison potions, with a stronger poison from monsters that carry better treasure. Drink it and you are poisoned at that level; ANOINT a weapon with it and the weapon carries it, up to what your Trap &amp; Poison Lore allows. ANALYZE tells you how strong it is</li>
                  <li>A webbed or tentacled creature can&rsquo;t advance or attack. It struggles against the web instead, and a guard no longer gets dragged into a fight by one that was webbed before it noticed you</li>
                  <li>Tapping, rubbing, pushing, pulling, turning or concentrating on an item that does nothing now shows the room what you did</li>
                  <li>CAST casts only the spell you have prepared, as in the original game. With nothing prepared you are told &ldquo;You have not prepared a spell.&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>CONCENTRATE ON &lt;item&gt; works the same as CONCENTRATE &lt;item&gt;</li>
                  <li>GIVE 2 CROWN TO &lt;creature&gt; gives your second crown. It used to be read as two gold crowns, and only players can take money. To a player, GIVE 2 CROWN still means two gold coins: use GIVE SECOND CROWN for the item</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.24.0 &mdash; December 13, 2026</h2>
            <p className="text-gray-400 mb-3">Spells strike where they land: a blast to the head or body hurts far more than one to a hand or tail. Mastery now adds damage in proportion to the spell, every spell takes 3 seconds to prepare as it did in the original game, and Slow cancels mastery just as Haste does.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Magic</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Damage spells now hit a part of the creature and the damage depends on where: a hit to the head, body or back does double, an arm or leg the damage rolled, and a hand, paw or tail half. The location in the message is the one that counted. This covers every damage spell, Energy Maelstrom and Siryx&rsquo;s Terrible Tentacles included; Call Meteor&rsquo;s fire and its blow each land on their own spot</li>
                  <li>Spell mastery adds 2% of the damage rolled for each rank, always at least 1, instead of a flat amount. MASTER shows the new bonus</li>
                  <li>Preparing any spell takes 3 seconds, as in the original game: 2 once you have mastered it, 1 under Haste, 6 under Slow. Some spells used to take 2 or 5. Creatures take the same 3 seconds to cast</li>
                  <li>Slow now cancels mastery like Haste does, as the manual says: a slowed caster pays the full mana or psi cost and gets no mastery damage bonus</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.23.0 &mdash; December 13, 2026</h2>
            <p className="text-gray-400 mb-3">Game Masters can bring the game&rsquo;s own script files into the GM workspace, download their work, and mark a finished script ready to become a permanent part of the game. Once it ships with the game, the workspace copy steps aside by itself so nothing is defined twice.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: For Game Masters</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><strong>Import game file&hellip;</strong> in the GM panel copies any of the game&rsquo;s script files into the workspace as a draft, under its own name or a new one. Nothing changes in the game until you activate it</li>
                  <li><strong>Download</strong> saves the script you are editing to your own computer</li>
                  <li><strong>Mark Ready</strong> tells the admins a script is finished and should become a permanent game file. Saving the script again clears the mark, so what gets promoted is always what you marked</li>
                  <li>A workspace script that now ships as a game file is retired to a draft by itself when the server restarts and shows as <strong>PROMOTED</strong>, so its rooms, items and monsters aren&rsquo;t loaded twice. Edit and save it again to make it a workspace override once more</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The server answers an unknown or mistyped API request with &ldquo;not found&rdquo; instead of the game&rsquo;s web page</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.22.0 &mdash; December 11, 2026</h2>
            <p className="text-gray-400 mb-3">Mages can make their own spell scrolls. Buy a blank scroll and ink at the Scrivener&rsquo;s, prepare the scroll with Rite of Preparation, cast your spell into it and WRITE it down. Weapon poison now wears off after a number of swings, MASTER needs the Spellcraft the manual asks for, and Bend Space II takes the whole group no matter who casts it.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Scribing scrolls</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Scrivener&rsquo;s in Fayd sells blank scrolls (40 gold crowns) and ink (12 gold crowns). READ SIGN there for the steps</li>
                  <li>CAST Rite of Preparation at a blank scroll to make it a prepared scroll, then prepare any spell you know (reagents as normal) and CAST it at the prepared scroll. The spell settles on the scroll instead of taking effect</li>
                  <li>WRITE SCROLL WITH INK to finish it. Writing costs the spell&rsquo;s mana again and 2 + the spell&rsquo;s level in fatigue; if you are too tired or low on mana, nothing is used up and you can try again later</li>
                  <li>Plain ink holds spells of level 1-5. Cast Enchantment I at ink for enchanted ink (levels 6-10), Enchantment II with a spider eye for ensorcelled ink (11-20), or Enchantment III with an imp toe for eldritch ink (21 and up). Stronger ink works for lower-level spells too</li>
                  <li>The finished scroll of &lt;spell&gt; can be chanted or learned from like any other. An unfinished one can&rsquo;t, and EXAMINE shows how far along it is</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Magic and combat</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Weapon poison lasts 3 swings plus 2 more per rank of Trap &amp; Poison Lore. Every swing, hit or miss, uses one, and you are told when it is used up</li>
                  <li>MASTER needs twice as many ranks of Spellcraft as the spell&rsquo;s level, as the manual says. It used to check the spell&rsquo;s school skill instead</li>
                  <li>Bend Space II takes the caster&rsquo;s whole group along, even when a member who isn&rsquo;t the leader casts it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: For Game Masters</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>@mastery shows the player&rsquo;s Spellcraft and warns when a rank you set is one they couldn&rsquo;t have bought</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.21.0 &mdash; December 9, 2026</h2>
            <p className="text-gray-400 mb-3">The Midwinter Feast comes to Fayd for Christmas week, with feast goods and gift-wrapped presents in the shops, holiday drinks in the Saloon, a feast tree to decorate and an aelfen on a shelf to find. Thieves, thugs and other skulkers hide in the shadows and backstab again, as they did in the original. TRAP, POISON, FRENZY and new COMMAND orders now work as the manual describes.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Midwinter Feast (Christmas week)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Randolphs, the Tailor&rsquo;s Shop and Aunt Emma&rsquo;s Bakery stock feast goods: gift-wrapped presents, ornaments, holiday sweaters, stocking caps, gingerbread men, eggnog and more. READ SIGN in each shop</li>
                  <li>OPEN, UNWRAP or RIP a gift-wrapped present to find one of 20 surprises. SHAKE it first for a hint</li>
                  <li>The Saloon pours hot buttered rum, sugarplum cordial and emberfrost mead, each with its own effect on every sip</li>
                  <li>A feast tree stands by the fountain in Bazaar Center. PUT ornaments, tinsel or lights ON TREE (up to 12) and a star ON TOP OF TREE</li>
                  <li>An aelfen on a shelf hides somewhere in Fayd and moves every day. Find it (LOOK, GET or TOUCH) for 25 experience per level, once per hiding place</li>
                  <li>Build your first snowman of the year (GET SNOW, then PUSH SNOWBALL) to earn a snowman pin</li>
                  <li>Holiday items you keep go on working all year</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Creatures that hide</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Creatures the original game gave a hiding skill, such as thieves, thugs, ravagers and stalkers, hide in the shadows again. A hidden creature isn&rsquo;t listed in the room and can&rsquo;t be targeted</li>
                  <li>It strikes from hiding with a backstab (&ldquo;A thief reveals itself.&rdquo; then &ldquo;A thief backstabs at you&rdquo;), with a better chance to hit and double damage. In a fight it may slip back into the shadows</li>
                  <li>SEARCH can find one, See Hidden always does, and any damage drives it out</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Traps and poison (Trap &amp; Poison Lore)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>TRAP &lt;container&gt; WITH &lt;trap&gt; sets a poison needle, black needle or gas vent (sold in the chest shops) on a closed container. Whoever opens it or picks its lock sets it off. The black needle needs rank 2 and the gas vent rank 5</li>
                  <li>Disarming a trap a player set gives no experience</li>
                  <li>POISON or ANOINT &lt;weapon&gt; WITH &lt;potion&gt;: a sip of a Body Destruction I, II or III potion coats your wielded weapon with a level 1, 2 or 3 poison. Your skill rank must be at least the poison&rsquo;s level</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Combat and commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>FRENZY is for the Murg only, as the manual says. A frenzied Murg fights in the berserk stance and stays on their feet at 0 body points until the next blow kills them. Any other stance ends the frenzy</li>
                  <li>COMMAND: summoned and controlled creatures also take KILL (same as ATTACK), ECHO (same as SAY) and a direction, such as COMMAND NORTH</li>
                  <li>WEAR in a full slot names what you&rsquo;re already wearing there</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Saloon darts work as RECALL BOARD describes: taking a dart no longer removes the board, THUMP BOARD clears it, CAST DART throws, POINT AT BOARD works, and a dart reads &ldquo;a dart&rdquo;</li>
                  <li>Three exits in the western wasteland maze led to the wrong rooms</li>
                  <li>OFFENSIVE now reads &ldquo;You adopt an offensive combat stance.&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: For Game Masters</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Room listings show GMs hidden and invisible players and creatures, tagged (H) hidden, (I) Invisibility, (P) Phantom Form or (G) @invis</li>
                  <li>The Midwinter Feast runbook is in original/FEAST_RUNBOOK.md. Scripts gain ADDEXP, ITEMCVT, POISONED and DISEASED, and STRCAT expands % codes</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.20.0 &mdash; December 6, 2026</h2>
            <p className="text-gray-400 mb-3">Death has a price again. Eternity, Inc. sells insurance as it did in the original: every citizen holds five free policies, more cost 100 gold crowns and up, and DEPART uses one when your spirit goes to Eternity&rsquo;s waiting room. Necromancers can raise the dead as ghouls with Raise Undead, and the dark and healing rites of necromancy can now shift alignment. Two Weapons, Legerdemain, Combat Maneuvering, Jeweler and Spellcraft now work as the manual describes, foraging follows the seasons, and a server crash and a fortune cookie that could disconnect you are fixed.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Eternity, Inc. insurance</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Every character holds five free policies; existing characters receive theirs the next time they log in. No one may hold more than five</li>
                  <li>Buy more at Eternity, Inc. in the Fayd bazaar: say &ldquo;I want to buy a policy&rdquo; or type BUY POLICY. The first costs 100 gold crowns, and each one after costs 100 more than the last</li>
                  <li>A sign in the office explains how it works, and STAT shows how many policies you hold</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: DEPART</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Your spirit goes to your region&rsquo;s departing place instead of always the City Gate. A few places allow no departing at all</li>
                  <li>Departing to Eternity&rsquo;s waiting room uses up a policy. Without one, you must wait for someone to raise you</li>
                  <li>You arrive as the original game had it: lying down, at 1 body point, with a long round time</li>
                  <li>Rooms with their own departing rules, such as the Deep Realms temple, apply them again</li>
                  <li>Ghouls who depart come back as ghouls</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Raise Undead</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Spell 352 (Necromancy, level 23) raises a dead player as an undead ghoul, with all the strengths and weaknesses of the undead. It takes deadly nightshade, used up when you prepare the spell</li>
                  <li>Ghouls rasp instead of saying. They keep their original race, and Breath of Life makes them living again</li>
                  <li>A ghoul who dies again needs another Raise Undead to rise as a ghoul</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Necromancy and alignment</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Raise Undead always lowers the caster&rsquo;s alignment</li>
                  <li>Animate Skeleton and Animate Zombie have a 1 in 100 chance to lower it; Wight Animation, Control Undead I-III, Contagion, Poison, Wither Limb and Death Scythe a 1 in 50 chance</li>
                  <li>Turn Undead I-III, Destroy Undead I-III, Cure Poison, Cure Disease and Regeneration have a 1 in 50 chance to raise it. Summon Spectral Warrior and Speak with Dead are neutral</li>
                  <li>A spell that has no effect doesn&rsquo;t count</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Skills</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>CANT needs Legerdemain rank 6 (Climbing no longer counts), and learning Legerdemain needs Stealth</li>
                  <li>Two Weapons: blunt, missile, thrown and polearm weapons can&rsquo;t be paired. Bows, guns and polearms need both hands, so no shield or second weapon</li>
                  <li>Combat Maneuvering adds 5 pounds of carrying capacity per rank. Moving while overloaded costs 1 fatigue</li>
                  <li>Jewelers set bonus charges in the spell-holding jewelry they make: 5-10, plus 1 per 5 ranks of Jeweler, or 2 per 5 ranks on an exceptional roll. Enchant an Item adds them</li>
                  <li>Wands and rods need Spellcraft to use. Magical jewelry still doesn&rsquo;t</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Foraging and reagents</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Foraging follows the seasons: each season has its own finds, so mandrake root grows only in spring and summer</li>
                  <li>Deadly nightshade can be foraged in swamps in spring and summer, as rarely as mandrake root on the plains, and is sold in herb shops</li>
                  <li>Breath of Life and Charge Wand need mandrake root; babich root no longer passes for it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Items and scripts</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The psi potion ritual works on potions in flasks and vials, and the potion keeps its ritual state when dropped and picked up</li>
                  <li>Spells cast at an item run the item&rsquo;s own script: Commune with Nature grows the silvered manango berry, and the berry absorbs spells</li>
                  <li>Bite-counted foods run out as they should</li>
                  <li>Wielding a second weapon says it goes to your off hand, and scripts that check the wielded weapon, such as shaping creod with the eldritch hammer, now match it</li>
                  <li>Room flags reset when you enter a room, as the GM manual says</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The server no longer crashes every minute or so, logging everyone out, as it did after v15.19.0</li>
                  <li>Eating the last fortune cookie you carried no longer disconnects you, and fortunes reach the Game Masters again</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: For Game Masters</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>@who, @lwho and @num show player numbers</li>
                  <li>The statue in room 917 explains how to set @intnum3</li>
                </ul>
              </div>
            </div>
          </section>
          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.19.0 &mdash; December 4, 2026</h2>
            <p className="text-gray-400 mb-3">The world has a pulse again. The original game ran a global script for every player every three seconds, and it now runs here too, bringing back the daily chance of finding creod in the Vith mines, the lich&rsquo;s transformation, drug and ritual effects, and many other area hooks that had been silent. Damage done by traps, falls and other scripted dangers now wounds and can kill, as it did in the original. Items can be given Seek IDs so scripts can find them, and damaging psionics grow stronger with training.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: The world pulse (Room X)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Every three seconds each player runs the original global script in the room where they stand, as the 1990s game did</li>
                  <li>Creod can be found again: on some days the Vith mines (rooms 2201-2223) yield a single piece to a lucky miner</li>
                  <li>Area hooks for the Druid, Ilzar, Kreebonker, Garin&rsquo;s sword and Llyerdae run again, including the backlash for holding Sorcerous Summons too long</li>
                  <li>Game Masters are left out of the pulse, as in the original</li>
                  <li>The pulse no longer empties the Virtual Cafe&rsquo;s dollars, which the original script did every three seconds</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Becoming a lich can be completed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>After the ritual, the new lich dies, is carried away and returns undead where they fell, as the original scripts intended</li>
                  <li>Scripts can now kill and revive (EQUAL DEAD), which also restores Kreebonker&rsquo;s resurrection machine and Pat&rsquo;s robot collar</li>
                  <li>Raise Undead works when a script casts it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Scripted damage</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Traps, falls, holy ground and other scripted harm now hit like any other blow: a body part, a wound and a damage line such as &quot;Feeble blow to head. [15 Damage]&quot;</li>
                  <li>Exactly 0 body points knocks you out and less kills you, the same rule combat uses. Be careful: some of these dangers do over 100 damage</li>
                  <li>Poison, disease and body-only harm take body points without a wound</li>
                  <li>Scripted damage now interrupts a prepared spell</li>
                  <li>Damage amounts held in script variables now work; 24 such dangers had been doing nothing</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Seek IDs (for Game Masters)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Items can carry a Seek ID: @editem &lt;player&gt; &lt;item&gt; seek &lt;n&gt;, shown by @iexamine</li>
                  <li>Scripts that use IFSEEK find that item wherever it is, so its holder hears warnings and whispers meant for them, such as the Crimson Band leaders&rsquo; telepathic alarm at the Fayd gate</li>
                  <li>No items have Seek IDs yet; those scripts stay quiet until a GM assigns them</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Psionics</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Kinetic Thrust, Pyrokinetics, Cryokinetics, Electrify and Pain do 1 more damage for each level of Mind over Matter or Mind over Mind you have beyond the discipline&rsquo;s level</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.18.0 &mdash; December 3, 2026</h2>
            <p className="text-gray-400 mb-3">Psionics now work the way the old manuals describe. The Mind over Mind attacks stun instead of wounding, the psychic screens guard the mind instead of the body, and the screen-breakers, Clairvoyance, Eject and Cloak Aura join the disciplines you can learn. Levitate, Call on Inner Power, Force Field, Ethereal Projection and Focus Skill now do what their descriptions say, and creatures use the new psionics against you too. Carrying a heavy load now shows, though it isn&rsquo;t enforced yet, and the Fayd gate leads under the gatehouse in every season.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Mind over Mind attacks</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Psychic Blast stuns for 6-12 seconds and Psychic Crush for 6-21; neither does damage any more</li>
                  <li>Terror stuns for 6-21 seconds and leaves the victim 25 worse on defense while it lasts</li>
                  <li>Pain does 5-20 damage, stuns for 8-21 seconds and drops the victim to their knees</li>
                  <li>Confuse puts -40 on the victim&rsquo;s next attack, spell or psionic roll</li>
                  <li>Warp Mind leaves the victim unable to attack, cast, use psionics or do much of anything for 12-24 seconds</li>
                  <li>Disruption drops all of the target&rsquo;s maintained disciplines; on a creature, its psychic defenses and force walls stay down for a minute</li>
                  <li>Domination is the psionic counterpart of the Domination spells: a creature of up to 150 body points obeys your COMMANDs for ten minutes</li>
                  <li>Undead and creatures without a normal nervous system are immune to mental attacks</li>
                  <li>Attack disciplines no longer cost a round time to prepare, only to project</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Psychic Probe, and new: Eject</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A successful Psychic Probe leaves its target open to all your further mental attacks with no chance to resist. You hold one probe at a time</li>
                  <li>Eject (#26) casts a hostile probe out of your own mind. Creatures probe players too</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Psychic defenses, and new: the screen-breakers</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Psychic Screen, Shield, Barrier and Fortress no longer add to physical defense. They stop mental attacks outright, and add 15, 25, 35 and 50 to resisting physical psionics such as Kinetic Thrust</li>
                  <li>New: Psychic Penetration (#24) crumples a Screen, Psychic Invasion (#30) a Shield or Screen, Psychic Insinuation (#35) a Barrier or anything weaker, and Psychic Siege (#40) any of them</li>
                  <li>A creature&rsquo;s crumpled defense comes back after a minute. Yours stays down until you raise it again</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Clairvoyance and Cloak Aura; Focus Skill works</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Clairvoyance (#25): PROJECT &lt;mark number&gt; shows you a room you have marked: its description, what lies there, who is there and the exits, without going there</li>
                  <li>Cloak Aura (#27) is maintained, and while it is up Aura Sense and Truename learn nothing about you</li>
                  <li>Focus Skill now works: PSI FOCUS adds 25 to your next attack, spell or psionic roll</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Mind over Matter</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Levitate no longer lifts you into the air; it lets you carry 50% more</li>
                  <li>Call on Inner Power turns 10 fatigue into 10 psi, with a 20 second round time. If you have less than 10 fatigue left, the rest comes out of your body</li>
                  <li>Force Field now costs 75 on offense as well as giving 75 on defense, for creatures as well as players</li>
                  <li>Ethereal Projection is level 24, as documented. Attacking, advancing, casting or projecting a hostile discipline phases you back, ends the discipline and stops its psi upkeep</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Carrying weight</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>How much you can carry depends on your Strength, Strength spells included, and Levitate adds half again</li>
                  <li>Standing up with a heavy load is a struggle: &quot;You struggle to your feet under the weight of all your equipment.&quot; Picking up more than you can manage warns you</li>
                  <li>For now these are messages only: no extra round time, and nothing is refused</li>
                  <li>STAT&rsquo;s Load now counts what you wear and wield and what is inside your containers</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Fayd gate leads to Under the Gatehouse in every season. In winter, spring and summer it went straight to Main Street, and the guards and greeting at the outer gate were missing</li>
                  <li>Creatures summoned or brought in by a GM or a script now have their Wall of Force and Force Field defenses</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.17.0 &mdash; December 2, 2026</h2>
            <p className="text-gray-400 mb-3">Telepathy and Contact are now psionic disciplines you switch on and off with PSI, and while one is active you can THINK and hear the thoughts of others; Contact also opens private CONTACT sendings. Every maintained psionic discipline now draws psi each minute it stays up, as the old manuals describe. Disarming a trap now earns experience, as picking a lock does.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Telepathy and Contact</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>PSI TELEPATHY and PSI CONTACT turn the Mind over Mind disciplines Telepathy (#19) and Contact (#20) on and off. Each costs its psi once to raise and is listed as [ACTIVE] while up</li>
                  <li>While either is active you can THINK to everyone open to telepathy and you hear their THINKs. Contact also lets you CONTACT one person privately; Telepathy alone does not</li>
                  <li>THINK and CONTACT themselves cost no psi. With the discipline off, THINK and CONTACT tell you which one to enable</li>
                  <li>Ephemerals and Telepathor implants still open and close their minds with TELEPATHY, as before</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Maintained psionic disciplines</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Maintained disciplines (Levitate, Flight, Speed, Wall of Force, Force Field, the psychic screens and shields, Telepathy, Contact and the rest) now draw psi every minute while active: one psi per five levels of the discipline, rounded up, minimum one. Contact costs 1 a minute, Speed 3, Force Field 4</li>
                  <li>If you can&rsquo;t pay for everything you are maintaining, the costliest disciplines drop first until the rest are affordable, and you are told which ones you lack the energy to hold</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Disarming traps</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Successfully disarming a trap earns experience, the way picking a lock does: 25 XP per level of the trap, whatever kind of trap it is. A trapped chest&rsquo;s level is the level of the monster that dropped it, so a level 1 trap is worth 25 XP, level 10 is worth 250 and level 20 is worth 500, up to 1250 at level 50 and above. Traps set in place in the world count as level 1</li>
                  <li>Finding the trap, failing, or setting it off earns nothing</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.16.1 &mdash; November 29, 2026</h2>
            <p className="text-gray-400 mb-3">Fayd&rsquo;s lawkeepers now take anyone who attacks a townsperson alive and haul them off in chains to the Lockup, instead of killing them. Control Undead goes by the kind of undead, as the old spell lists describe, so Control Undead III can bind a spectral lord again. Wither Limb no longer works on the undead, and Identify names an item for the spell it holds.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Fayd&rsquo;s Law</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Attack a townsperson in front of a lawkeeper or enforcer and you&rsquo;re guilty of Assault (class VI). Kill a townsperson (not an animal) and it&rsquo;s Murder (class VIII)</li>
                  <li>A lawkeeper or enforcer that beats you down inside the city walls no longer kills you. You&rsquo;re subdued with 1 body point and no fatigue or mana, the room sees a group of lawkeepers haul you away in chains to face justice, and you&rsquo;re taken to the Lockup for your crime or your warrant, whichever is worse</li>
                  <li>Wanted players beaten by the law are hauled off the same way, at once</li>
                  <li>Outside the city walls, the law still fights to the death</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Control Undead</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Control Undead no longer goes by body points. Control Undead I binds lesser undead (skeletons, zombies, ghouls, lesser wights), II also binds greater undead (mummies, shadow gnomen, greater wights), and III binds any undead, spectral lords included</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Wither Limb</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Wither Limb has no effect on undead players or undead monsters: there is no living flesh to wither</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Identify</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Identify names an item for the spell it holds, e.g. &ldquo;a wand of Fire Bolt&rdquo;, whether you carry it or it lies in the room. An item that already has a name of its own keeps it</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.16.0 &mdash; November 28, 2026</h2>
            <p className="text-gray-400 mb-3">Fayd has law again: high-ranking Lawkeepers can issue warrants, lawkeepers and enforcers take wanted players alive, and the guilty serve their time in the Lockup or pay their way out. Seventeen spells that were on the lists but did nothing now work, monsters&rsquo; webs, fears and other non-damage spells finally have their effects, and the Turn Undead spells now drive off and destroy the undead instead of just doing damage. Reading a scroll now takes Spellcraft, and once read, a scroll is named for its spell.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Fayd&rsquo;s Law</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>High-ranking Lawkeepers can WARRANT a player for a crime from the codex of Fayd, class I (petty theft) to IX (treason). WARRANT &lt;name&gt; 0 lifts it</li>
                  <li>Lawkeepers can ARREST a wanted player, who may SUBMIT and come along quietly. Lawkeeper and enforcer NPCs also arrest wanted players they recognize within the city walls, and a wanted player they defeat is taken alive rather than slain. Hiding, a disguise or another form keeps them from recognizing you</li>
                  <li>The arrested are taken to the Lockup behind the Lawkeeper HQ for 40 seconds per class of crime. The sentence only runs while you are in the Realms</li>
                  <li>PAY your fine (10 gold crowns for petty theft, up to 810 for treason) to get out early, or PAY &lt;name&gt; at the HQ to pay someone else&rsquo;s</li>
                  <li>The lawkeeper badge&rsquo;s call for reinforcements works</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Spells That Now Work</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Wight Animation (336) raises a greater wight from wight dust, and Summon Spectral Warrior accepts ghoul dust however you came by it</li>
                  <li>Disjunction ends every spell in the room, on friend and foe alike, and is the only way besides time out of an Imprisonment bubble</li>
                  <li>Unstun, Dispel Invisibility and Analyze Ore (an ore&rsquo;s purity, no Mining needed)</li>
                  <li>True Aim adds 20 ranks of missile skill for 10 seconds</li>
                  <li>Tree Door steps you into a tree here and out at a marked place that has trees</li>
                  <li>Ride the Lightning makes you immune to electricity and turns it into mana, even past your maximum. Outdoors in a storm, lightning strikes you once a minute</li>
                  <li>Claws of the Elder Wolf lets your claws strike creatures only magic weapons can hurt</li>
                  <li>Free Action keeps you from being snared or webbed</li>
                  <li>Form Lock locks its target into their current form, and Wolf Form turns you into a wolf until you TRANSFORM back</li>
                  <li>Energy Maelstrom knocks everyone in the room over and rages for half a minute, damaging hostile creatures</li>
                  <li>Creeping Death holds a creature in place and hurts it every few seconds</li>
                  <li>Wall of Thorns surrounds its target: they can&rsquo;t leave or advance, and every melee attack they make tears them on the thorns</li>
                  <li>Tindarath&rsquo;s Chaotic Summons calls up a guard, and what comes depends on the component</li>
                  <li>Wither Limb withers an arm or a leg for good, until Regeneration restores it. It never takes both arms or both legs. A withered arm can&rsquo;t hold a shield or second weapon, and a withered leg slows every move</li>
                  <li>Plant Snare now works on monsters</li>
                  <li>Players can resist Wither Limb and Wall of Thorns, as they can Truename. Someone who has SUBMITted barely resists</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Turn Undead</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Turn Undead I, II and III no longer do damage. The undead are now split into three tiers, from skeletons and ghouls up to liches and skeletal lords</li>
                  <li>Turn Undead I makes tier 1 and 2 undead flee in fear</li>
                  <li>Turn Undead II has a 50% chance to destroy tier 1 undead outright, and otherwise takes half their remaining body points. Tier 2 and 3 undead flee</li>
                  <li>Turn Undead III destroys tier 1 undead, has a 50% chance to destroy tier 2 (otherwise taking half their remaining body points), and makes tier 3 flee</li>
                  <li>Frightened undead flee for 30 seconds, or cower without attacking if they can&rsquo;t get away. Destroyed undead give experience as a normal kill</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Scrolls</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Only characters with at least one rank of Spellcraft can read a scroll. Others are told they don&rsquo;t understand what is written on it, whether they EXAMINE it or try to LEARN from it</li>
                  <li>Once someone with Spellcraft examines a scroll, it is named for its spell, e.g. &ldquo;an old scroll of Summon Water Elemental&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Monsters&rsquo; Spells and Psionics</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Monsters&rsquo; non-damage spells now have their real effects instead of a 1-point bolt of energy: a giant spider&rsquo;s Web, a werewolf&rsquo;s Fear and Disjunction, Slow, Slumber, Plant Snare and their own protective spells</li>
                  <li>Scripts and items that cast these spells, the cures, Mist, Slime and Phantom Form, Mindlink and Claw Growth now work on players too</li>
                  <li>Monsters use the psionic disciplines their scripts actually name</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Psionics</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Psionic numbers now follow the player manual (psi 6 is Capacitance)</li>
                  <li>Capacitance drains all of an item&rsquo;s charges at once, 5 psi each and more for stronger spells, and can take you past your maximum psi</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Doors and Guards</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The automatic steel door opens when you walk through it</li>
                  <li>Mist and slime forms and Ephemerals slip under shut doors and past guards, leaving the rest of their group behind</li>
                  <li>Anyone or anything being carried is left behind at a shut door</li>
                  <li>Guarding someone ends when you leave the room</li>
                  <li>Climbing a guarded gate takes getting past the guard</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Accounts</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Each address is limited to three new accounts an hour across the web, telnet and SSH, not just the web</li>
                  <li>Resending a verification email is limited to three times an hour</li>
                  <li>If the verification email can&rsquo;t be sent, you&rsquo;re told so and can resend it later, instead of being told to check your email</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>GM <code className="text-amber-300">@snd</code> now reaches the room while the GM is hidden or invisible, and <code className="text-amber-300">@exclude</code> (echo to the room except one player) works at all</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.15.0 &mdash; November 23, 2026</h2>
            <p className="text-gray-400 mb-3">Drakin finally look like drakin: new drakin choose the color and pattern of their scales instead of skin and hair. Combat is back to the original rules: your level no longer pads your attack and defense, and Combat Maneuvering now speeds up readying a shield or second weapon rather than your attacks. Jewelry treasure now comes in metals from tin to alzyron, and Sergeant Aldren hands a dagger to newcomers who arrive unarmed.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Drakin Scales</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Drakin no longer choose skin color, hair style or hair color when they are created, since drakin have no hair. Instead they choose a primary and a secondary scale color (olive green, sea green, light green, violet, crimson, orange, brown, ochre or jet black) and, when the two differ, how the secondary color is laid on: bands, stripes, spots, splotches, blotches or streaks</li>
                  <li>Drakin eyes are red, black, yellow or green, as in the original game</li>
                  <li>Looking at a drakin now shows their scales, e.g. &ldquo;yellow eyes and olive green scales with crimson stripes&rdquo;</li>
                  <li>Existing drakin have been given scales of their own</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Combat Modifiers No Longer Grow With Level</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Your attack and defend modifiers used to gain 3 points for every level you reached. The original game had no such bonus, so they now come from your skills, stats, stance and equipment alone</li>
                  <li>Higher-level characters will notice their modifiers are lower than before. Train your weapon skills and Dodging &amp; Parrying to raise them</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Combat Maneuvering and Wielding</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Combat Maneuvering now does what its description says: each level takes a second off the time it takes to ready a shield or second weapon. It no longer shortens attacks</li>
                  <li>Readying your main weapon takes no time. Readying a shield takes 3 seconds and an off-hand weapon 5, less a second per level of Combat Maneuvering, down to 2</li>
                  <li>A main-gauche can be readied in your off hand beside your weapon, like a shield, without the Two Weapon skill</li>
                  <li>Wielding and putting away off-hand items now reads the way it did originally: &ldquo;You wield a shield.&rdquo; and &ldquo;You put away a shield.&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Jewelry Treasure</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Jewelry found on monsters and in chests is now made of a metal: tin, copper, brass, bronze, silver, gold, platinum or alzyron. Weaker monsters mostly carry plain, tin and copper pieces, while richer hoards turn up silver, gold, platinum and alzyron far more often</li>
                  <li>Precious metals are worth more when sold: up to eight times as much as plain jewelry</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: New Player Tutorial and Starting Gear</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New characters no longer start with a dagger. Instead Sergeant Aldren hands one over when the lesson reaches wielding a weapon, if you have none</li>
                  <li>New characters&rsquo; tunic and breeches now come in a random color: blue, red, green, brown, yellow, violet or white</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The new-character clothing message said WEAR TUNIC twice. It now says WEAR BOOTS for the boots</li>
                  <li>Jewelry dropped by a monster no longer reads &ldquo;A a ring lies among the remains.&rdquo;</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.14.0 &mdash; November 23, 2026</h2>
            <p className="text-gray-400 mb-3">New arrivals in Fayd now have a guide: Sergeant Aldren Fairweather meets every new character at the city gate and walks them through the basics, one command at a time. The New Havarth Mining Company&rsquo;s survey assignments are now a permanent part of the world, and the game has moved to a new, hardened server where connection limits finally apply to each player rather than to everyone at once.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Sergeant Aldren&rsquo;s New Player Tutorial</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Sergeant Aldren Fairweather of the gate watch greets new characters as they enter Fayd and teaches the essentials in a natural conversation: looking around, checking and wearing your belongings, wielding a weapon, your stats and fatigue, picking up and examining objects, speaking and gestures, finding your way, skills, experience and help</li>
                  <li>Commands to try appear in [SQUARE BRACKETS]. Aldren notices when you&rsquo;ve done each one and moves on by himself, and if you seem stuck he reminds you what he&rsquo;s waiting for</li>
                  <li>The lesson never holds you at the gate: walk off whenever you like, and Aldren picks up where you left off when you come back, even after you disconnect. <code>SKIP TUTORIAL</code> ends it at any time</li>
                  <li>Anyone can <code>SAY TRAINING</code> at the gate for a refresher run through the basics</li>
                  <li><code>LOOK ALDREN</code> to see the sergeant. He doesn&rsquo;t take kindly to being attacked</li>
                  <li>Every new character now starts with a dagger</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: New Havarth Mining Company Quests Are Permanent</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>&ldquo;The Surveyor&rsquo;s Commission&rdquo; survey assignments, the surveyor&rsquo;s instrument and the masterwork mining axe now load with the world itself instead of as a GM add-on, so they are always available</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: New Server</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The game now runs on a new, hardened production server, and the web client is served as a fast prebuilt site</li>
                  <li>Connection limits and login rate limits now apply to each player&rsquo;s own address. Previously every player shared one address behind the web server, so a few busy players could block everyone else</li>
                  <li>The server now refuses to run without its database rather than silently not saving progress</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.13.0 &mdash; November 19, 2026</h2>
            <p className="text-gray-400 mb-3">Your Spellcraft now matters long after the cast: beneficial spells last longer the more Spellcraft you have and the more you have mastered them. Stalker lips, the Teiw healer and other magic finally staunch bleeding wounds with the long-lost Staunch Flow, magic items and places now cast their spells every time, and the Library of Fayd has a new entry on the city of Nyraine.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Spell Duration Grows With Spellcraft</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Beneficial timed spells (Mystic Armor, the Globes, Strength, Agility, Haste, Fly, Light, Night Vision, Camouflage, the elemental shields and the rest) now last longer as your Spellcraft rises. Up to Spellcraft 10 you get the usual duration; each 60 ranks above that adds the base duration again, so Spellcraft 70 doubles it and Spellcraft 116 nearly triples it</li>
                  <li>Each rank of mastery in a spell adds another tenth of its duration, as the manual always promised</li>
                  <li>Durations never stretch past three times the base, and recasting still adds one cast&rsquo;s worth up to the 4-hour limit</li>
                  <li>Cast messages now show how long your spell will really last, and Divine Blessing shows seconds when needed (&ldquo;90 seconds&rdquo;)</li>
                  <li>Hostile spells such as Slow, Silence, Paranoia and Imprison are unchanged</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Staunch Flow</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The long-lost spell #342, Staunch Flow, stops your wounds from draining body points while it lasts. The wounds stay open, so they bleed again when the magic fades unless they&rsquo;ve been tended</li>
                  <li>Eating stalker lips, invoking the bloodied armor and paying the healer in Teiw all grant it. <code>HEALTH</code> tells you when your bleeding has been staunched</li>
                  <li>Staunch Flow cannot be learned from scrolls or teachers and never turns up in treasure</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Magic Items and Places Always Cast</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Spells cast by items, rooms and quests sometimes failed to happen at all. They now always take effect, and the strength they were scripted with sets how long they last, just like a caster&rsquo;s Spellcraft</li>
                  <li>This means the Teiw healer, who used to take your coins and do nothing, now actually tends your wounds</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: The City of Nyraine in the Library</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>SAY NYRAINE</code> in the Library of Fayd&rsquo;s people and places room for a traveler&rsquo;s account of the rebuilt coastal city. It is also listed under <code>SAY INDEX</code></li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.12.1 &mdash; November 19, 2026</h2>
            <p className="text-gray-400 mb-3">Doors, ropes and passages that move you now behave: pushing the door out of the Hall of Statues actually takes you to the ledge, pulling the Abandoned Dig&rsquo;s ropes shows its round time, and people left behind can see which way you went. Hasted casters are now told why their mastered spells cost more.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Doors and Passages That Move a Group</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Pushing the door in Karthemos, Hall of Statues gave the message about spilling out onto the ledge, but left everyone in the room. It now takes you, and anyone with you, out to the ledge</li>
                  <li>The same applied to every <code>PUSH</code>, <code>PULL</code>, <code>TOUCH</code>, <code>TURN</code>, <code>TAP</code>, <code>RUB</code>, <code>KICK</code> or <code>PUT</code> that is meant to move everyone in the room. Those all move the group now</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Round Time on Scripted Objects</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Pulling the ropes in the Abandoned Dig, and other scripted <code>PUSH</code>, <code>PULL</code>, <code>TURN</code> and similar actions, set a round time without showing it. They now show <code>[Round: N sec]</code> like everything else</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Seeing Where People Went</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When someone left through a scripted exit, a passage, or something they climbed, everyone left behind only saw &ldquo;X leaves.&rdquo; Now you see &ldquo;X goes north.&rdquo;, &ldquo;X goes through a narrow crack.&rdquo; or &ldquo;X climbs a frayed rope.&rdquo;, the same as ordinary movement. This matters most when you aren&rsquo;t in their group, or after a group disbands</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Haste and Mastery</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Casting a mastered spell while hasted now tells you why it costs full price: &ldquo;Your mastery of that spell is negated by your haste spell.&rdquo; (or &ldquo;by your psionic speed.&rdquo;)</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.12.0 &mdash; November 15, 2026</h2>
            <p className="text-gray-400 mb-3">Scripted traps across the realms finally hurt: falling rocks, boiling oil, firepots and more now deal the damage they always promised. Rooms that react to <code>DIG</code>, <code>CLIMB</code> and other bare commands work again, <code>SEARCH</code> no longer doubles up in rooms with their own search, <code>MINE WITH</code> lets you choose your tool, and haste now cancels every benefit of mastery.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Scripted Traps</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Traps that damage everyone in a room did nothing at all. About 70 of them now work: falling rocks, boiling oil, firepots, flying shrapnel, poison dust, the ceiling that slams down, and more</li>
                  <li>A trap can also hit the room next door. Digging out the counterweight in the Abandoned Dig rains rocks on anyone in the shaft bottom below</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Room Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>DIG</code>, <code>CLIMB</code>, <code>DRINK</code>, <code>DROP</code>, <code>GET</code>, <code>PULL</code>, <code>PUSH</code>, <code>READ</code>, <code>RUB</code>, <code>THUMP</code>, <code>TURN</code>, <code>USE</code>, <code>YELL</code>, <code>GO</code>, <code>BUY</code>, <code>GIVE</code> and <code>WIELD</code> on their own answered &ldquo;Dig what?&rdquo; even in rooms built to react to them. Those rooms respond again, like digging in the Abandoned Dig&rsquo;s lower shaft</li>
                  <li>Rooms can now react before you <code>SIT</code>, <code>KNEEL</code>, <code>LAY</code>, <code>STAND</code>, <code>PRAY</code> or <code>RECALL</code>, not only after</li>
                  <li>In a room with its own search, <code>SEARCH</code> gave the ordinary search and then the room&rsquo;s, with two round times. Now you get only the room&rsquo;s</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Choosing a Mining Tool</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>MINE WITH &lt;tool&gt;</code> mines with a particular tool you carry. Plain <code>MINE</code> uses the first mining tool in the order <code>INVENTORY</code> lists them</li>
                  <li>Some special mining tools add ranks of Mining while you use them</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Haste and Mastery</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Haste, from the spell or psionic Speed, now cancels the psi and mana discount from psionic and spell mastery, not just the damage bonus. While hasted you pay full price</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.11.0 &mdash; November 13, 2026</h2>
            <p className="text-gray-400 mb-3">Psionicists finally have something to spend build points on besides skills. Psionic mastery works like spell mastery: each rank in a discipline lowers its psi cost, and attack disciplines hit harder. <code>PROJECT</code> and <code>PSI</code> now show their round time, and the Mind over Mind attacks take a round like everything else.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Psionic Mastery</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>MASTER PSI &lt;discipline name or number&gt;</code> buys a rank of mastery in a discipline you know. <code>MASTER &lt;discipline name&gt;</code> also works when the name isn&rsquo;t one of your spells</li>
                  <li>Costs 8 build points for the first rank and 4 for each rank after. A discipline can be mastered up to its level plus one</li>
                  <li>Requires the discipline&rsquo;s school (Mind over Matter or Mind over Mind) at twice the discipline&rsquo;s level, the same rule as spell mastery</li>
                  <li>Each rank lowers the discipline&rsquo;s psi cost by 1, down to half its base cost</li>
                  <li>Attack disciplines deal +1.5 damage per rank. As with spell mastery, haste (including Speed) cancels the bonus</li>
                  <li>For disciplines that don&rsquo;t do damage, mastery stops once the cost is halved, so you never spend build points on a rank that does nothing</li>
                  <li><code>PSI</code> shows each discipline&rsquo;s cost after mastery, with a star for each rank</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Psionic Round Time</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>PROJECT</code>, and <code>PSI</code> when it readies an attack, now show their round time: <code>[Round: 5 sec]</code></li>
                  <li>Psychic Blast, Psychic Crush, Terror, Pain, Confuse, Disruption and Warp Mind now take 5 seconds of round time, like the Mind over Matter attacks. Before, they took none</li>
                  <li>Haste and slow now change <code>PROJECT</code>&rsquo;s round time, as they already did for <code>PSI</code></li>
                  <li>A projection that fails to focus now takes round time too. Before, the psi was spent with no round time</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM: @mastery</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>@mastery &lt;player&gt; psi &lt;discipline # or name&gt; &lt;level&gt;</code> sets a player&rsquo;s psionic mastery rank, refunding build points when it&rsquo;s lowered. <code>@mastery &lt;player&gt;</code> lists psionic mastery after spell mastery</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.10.0 &mdash; November 11, 2026</h2>
            <p className="text-gray-400 mb-3">Enchanters can now make their own magic items. Enchant an Item (244) works at last: prepare a blank wand, rod, amulet, orb or other spell-holding item with Rite of Preparation, cast the spell you want into it, then call down a storm&rsquo;s lightning to charge it. Charge Wand no longer loses its mandrake root when you mistype the target, and picking the second of two wands by number now counts the way <code>INVENTORY</code> lists them.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Enchant an Item</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Works on blank amulets, idols, medallions, necklaces, orbs, pendants, rings, rods, talismans and wands. Unique items with their own scripted magic can&rsquo;t be enchanted</li>
                  <li><strong>Step 1:</strong> <code>PREPARE 412</code> (Rite of Preparation) and <code>CAST</code> it at the blank item: &ldquo;A pale shimmer washes over an ivory wand and fades, leaving it hollow and waiting for a spell.&rdquo;</li>
                  <li><strong>Step 2:</strong> prepare the spell you want the item to hold and <code>CAST</code> it at the item. Instead of taking effect, it&rsquo;s bound into the item. It can be a spell you know, a scroll you <code>CHANT</code>, or a spell from another magic item. Rite of Preparation, Charge Wand and Enchant an Item themselves can&rsquo;t be bound</li>
                  <li><strong>Step 3:</strong> outdoors, during a thunderstorm, gale or hurricane, <code>PREPARE 244 WITH DIAMOND</code> and <code>CAST</code> it at the item. A bolt of lightning pours every last ounce of your magic into it: your remaining mana becomes charges (at least one), and you&rsquo;re left with no mana or fatigue. The diamond turns to dust</li>
                  <li>Wait until your mana is full before step 3: the more you have left, the more charges the item gets</li>
                  <li>A mistake costs nothing, and your spell stays prepared: the wrong item, an item already prepared or holding a spell, no storm, or not being outdoors</li>
                  <li><code>IDENTIFY</code> and Detect Magic show when an item has been prepared, or holds a spell that hasn&rsquo;t been enchanted yet</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Charge Wand</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Charge Wand can only recharge an item that has been enchanted. It can&rsquo;t stand in for Enchant an Item on an item whose spell was just bound</li>
                  <li>Mistyping the item no longer uses up your mandrake root. Before, the mana came back but the root was gone</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Picking a Magic Item by Number</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>CAST 2 WAND</code> with Charge Wand, Identify, Detect Magic, Rite of Preparation or Enchant an Item now counts in the order <code>INVENTORY</code> lists your things: hands first, then what you&rsquo;re wearing, then your pack. Before, it counted your pack first, so &ldquo;2 wand&rdquo; could mean the wand in your hand</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Treasure</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Magic jewelry found as treasure no longer holds Rite of Preparation</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.9.1 &mdash; November 9, 2026</h2>
            <p className="text-gray-400 mb-3">Groups no longer get stuck after a scripted portal breaks them up, and followers now see which way their leader went. Build points update the moment you earn experience, TEND shows its round time, a webbed creature stays down when woken, others see you train, and GMs can pick an item by number with <code>@editem</code>.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Groups Broken by a Portal</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When a portal that makes everyone go through on their own (like the forge arch in the ghoul city) breaks up a group, the group now breaks up cleanly. Before, a follower was left &ldquo;already following someone&rdquo; with no group, and couldn&rsquo;t be held or follow anyone until they typed <code>LEAVE</code></li>
                  <li>Anyone still stuck this way is freed the next time someone tries to <code>HOLD</code> them, or they try to <code>FOLLOW</code></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Following</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Followers now see which way their leader went: &ldquo;You follow Moordread east.&rdquo;, &ldquo;You follow Moordread through a black archway.&rdquo; or &ldquo;You follow Moordread, climbing a pile of rubble.&rdquo; Before, it only said &ldquo;You follow Moordread.&rdquo;</li>
                  <li>Climbing through something now shows &ldquo;Moordread climbs a pile of rubble.&rdquo; to the room, instead of &ldquo;goes through&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Build Points</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Build points and level now update as soon as you earn experience, from crafting, mining, healing, picking locks or anything else, with the same &ldquo;[+3 build points! Total: 33]&rdquo; and level-up messages a kill gives. Before, they only caught up at your next kill or when you checked <code>STATUS</code> or <code>EXP</code></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: TEND Round Time</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>TEND</code> now shows its round time, e.g. &ldquo;[Round: 4 sec]&rdquo;. Tending another player showed none, and tending yourself or a creature always said 5 seconds, even when haste made it shorter</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Web and Sleep</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A webbed creature that&rsquo;s woken by an attack stays down until the web wears off, then stands up. Before, it stood up while still caught in the web</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Training</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Others in the room now see when you train a skill: &ldquo;Cypress trains in Healing.&rdquo;, or &ldquo;Cypress trains in Healing with Moordread.&rdquo; when another player is teaching it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM: @editem</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>@editem</code> can now pick one of several matching items by number: <code>@editem 4 ancient scroll val3 119</code>, or <code>fourth</code> or <code>4th</code>. It counts in the order <code>INVENTORY</code> lists them, and now also finds a shield or weapon in your off hand</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.9.0 &mdash; November 7, 2026</h2>
            <p className="text-gray-400 mb-3">Poison and disease now wear off the way they did in the original game, getting weaker each minute until they&rsquo;re gone. Necromancers get two new spells, Poison and Contagion, and poisoned weapons finally hurt monsters. GMs can act while dead, and a summoned creature told to speak no longer gives away its master.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Poison and Disease Wear Off</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A poison or disease now does its level in damage the first minute, then one less each minute, until it wears off: a level 20 poison does 20, then 19, then 18, and is gone after 20 minutes. &ldquo;The poison leaves you.&rdquo; / &ldquo;The disease leaves you.&rdquo; Before, they lasted until someone cured them</li>
                  <li>A new poison or disease only replaces the one you already have if it&rsquo;s stronger</li>
                  <li>Creatures that poison or sicken with their attacks now do it at their full strength. Before, every one of them did it at level 1</li>
                  <li>The poison tick now reads &ldquo;Poison burns in your veins.&rdquo;, as in the original game, and <code>HEALTH</code> shows the current level: &ldquo;You are currently suffering from poison (level 9).&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Poison and Contagion</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Poison (spell 321, Necromancy level 17) poisons a creature, and Contagion (spell 320, Necromancy level 23) infects it with disease. Both get stronger with your Spellcraft skill, up to level 50</li>
                  <li>The creature takes damage every minute until the poison or disease wears off, and if it kills the creature, you get the experience</li>
                  <li>Undead and creatures without a normal life force can&rsquo;t be poisoned or diseased</li>
                  <li>Monsters that know these spells now cast them, and so do the items and traps that use them. Cure Poison and Cure Disease still cure them</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Poisoned Weapons</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A poisoned weapon now poisons the monster it hits, at the weapon&rsquo;s poison level. Before, you only saw &ldquo;Your weapon delivers its venom!&rdquo; and nothing happened</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: GMs While Dead</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>GM characters can now use any command while dead, unconscious or stunned</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: COMMAND SAY</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When you tell a summoned or controlled creature to <code>COMMAND SAY</code> something, the people around you hear only the creature, not you ordering it to speak. Every other <code>COMMAND</code> still shows your order</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.8.0 &mdash; November 6, 2026</h2>
            <p className="text-gray-400 mb-3">Necromancers get Wail of the Banshee, a sonic scream that strikes every creature you&rsquo;ve targeted at once. Insect Swarm now works as it did in the original game: the insects hold their victim in place and keep biting until they die off or are driven away. The meditation in the receding dimension works again.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Wail of the Banshee</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Wail of the Banshee (spell 312, Necromancy level 20) sends out an ear-piercing sonic scream that strikes every creature you&rsquo;ve chosen with <code>TARGET</code>, each one resisting on its own. With no targets chosen, it hits a single creature</li>
                  <li>It deals 12 to 35 damage, about the same as Body Destruction III. It&rsquo;s pure necromantic force, so no creature is immune to it</li>
                  <li>Like Body Destruction, it&rsquo;s Minor Dark Necromancy, and calling on the forces of death can occasionally cost you a point of alignment</li>
                  <li>Monsters that know the spell, such as the chaos mage, can now cast it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Insect Swarm</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Insect Swarm (spell 522) now swarms its victim instead of striking once. &ldquo;Insects suddenly boil up from the ground and swarm over you!&rdquo;, then &ldquo;You are being devoured by insects!&rdquo; every 5 seconds for a minute</li>
                  <li>While swarmed you can&rsquo;t move, retreat or stand up, and your prompt shows the I (immobilized) code. You can still fight and cast spells</li>
                  <li>To get rid of the insects, cast Freedom or Dispel Lesser Magic, take Mist or Slime Form, <code>TRANSFORM</code> if you&rsquo;re a wolfling, or get caught in a Plant Snare. &ldquo;The insects drop off and die.&rdquo; <code>STRUGGLE</code> won&rsquo;t shake them off</li>
                  <li>Cast on a monster, the swarm keeps it from wandering off or fleeing while the insects bite it every 5 seconds. It can still fight back, and if the insects kill it, you get the experience</li>
                  <li>Monsters, items and traps that cast Insect Swarm now use the new swarm too</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: The I Prompt Code</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The I (immobilized) prompt code now also shows while you&rsquo;re held by Plant Snare or an insect swarm, not just by Immobilize</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Meditating in the Receding Dimension</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Sitting in the receding dimension and saying &ldquo;OM...&rdquo; now starts the meditation, and saying it again while in the trance casts Body Restoration III on you, as the room intended. Before, nothing happened</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.7.1 &mdash; November 5, 2026</h2>
            <p className="text-gray-400 mb-3">Immobilize no longer leaves its victim rooted to the spot forever: the hold now wears off after two minutes. It can be resisted, can&rsquo;t be used on other players, and no longer leaves a monster unable to fight back. The icon is now crafted with the Jeweler skill, and the error box some players saw pop up while playing is gone.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Immobilize</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Being Immobilized, by the psionic discipline or by an Imprisonment Rune trap on a chest, now wears off after two minutes. Before, nothing ever ended it, so a character could stay rooted to the spot for good. Anyone still stuck is freed the next time they log in</li>
                  <li>The hold also ends if you die, and pauses while you&rsquo;re logged out, like other harmful effects</li>
                  <li>Immobilize can now be resisted. A monster&rsquo;s resistance to psionics, or to magic if it has none, can shake it off, the same way it resists psionic attacks</li>
                  <li>Immobilize can&rsquo;t be used on other players, the same as other psionic attacks</li>
                  <li>An Immobilized monster can no longer wander off or flee, but it fights back as usual, and shows as &ldquo;(immobilized)&rdquo; in the room. Before, it was frozen completely and for good, and never fought back</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Crafting an Icon</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The icon is a Jeweler&rsquo;s item and now needs Jeweler skill 19. It no longer shows up in a weaponsmith&rsquo;s craft list as needing no skill</li>
                  <li><code>CRAFT ICON</code> now starts the usual crafting routine, and you choose the metal with <code>WORK &lt;metal&gt;</code>. Before, it made an icon at once from the first metal in your pack</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Error Box in the Web Client</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Some players occasionally saw a large error message about a missing <code>.env</code> file appear over the game. It came from automated scanners probing the server, not from anything the player did. It no longer appears, and the server now refuses those probes</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.7.0 &mdash; November 4, 2026</h2>
            <p className="text-gray-400 mb-3">You can now mark items with <code>NOSELL</code> so a merchant won&rsquo;t buy them by accident. Necromancers get Turn Undead III and Control Undead III. Fly no longer stops working after you log back in, scripted objects now react when you open or close them, and playing an instrument you&rsquo;re holding works even with spares in your pack.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: NOSELL</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>NOSELL &lt;item&gt;</code> marks an item so merchants won&rsquo;t buy it from you. <code>NOSELL</code> it again to clear the mark, and <code>NOSELL</code> on its own lists everything you&rsquo;ve marked, including items inside your containers</li>
                  <li><code>SELL SWORD</code> passes over marked swords and sells the first unmarked one. If every sword you have is marked, the merchant refuses. <code>SELL ALL</code> leaves marked items behind and tells you how many it kept</li>
                  <li>Marked items show <code>(nosell)</code> in your inventory, and <code>APPRAISE</code> reminds you of the mark</li>
                  <li>The mark stays on an item when you put it in a container, the bank, or wear or wield it. Dropping it or giving it away clears the mark</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Turn Undead III and Control Undead III</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Turn Undead III (spell 304, level 16) is a stronger Turn Undead II, dealing 20 to 60 damage. Like the other Turn Undead spells, it only harms the undead</li>
                  <li>Control Undead III (spell 310, level 21) takes control of undead with up to 400 body points, twice as many as Control Undead II</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Fly After Logging In</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>If you logged out with Fly still running and stayed away longer than its remaining time, you came back with the spell showing as active but couldn&rsquo;t take off, and casting it again didn&rsquo;t help. Fly now carries its remaining time over properly, and casting it again fixes a character already caught by this</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Scripts That React to Opening and Closing</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Scripts that react after you open or close something now run. They run whether or not the attempt succeeds, as in the original game. For example, the drawer in the janitor&rsquo;s office now has its message, and some doors lock themselves again when closed</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Playing a Held Instrument</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>With more than one of the same instrument, <code>PLAY</code> now uses the one you&rsquo;re holding. Before, it could pick a spare from your pack and tell you to hold it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Gender in GMCP</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>MUD clients using GMCP were told every character was male. Female characters are now reported correctly</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.6.0 &mdash; November 2, 2026</h2>
            <p className="text-gray-400 mb-3">Following a group leader reads cleanly now: you see &ldquo;You follow Chandra.&rdquo; and then the room, and everyone else sees one line for the whole group. Psionic disciplines above your Mind over Matter or Mind over Mind rank can no longer be used, and losing a skill rank now takes away the spells and disciplines that rank supported. Witchlet has also added a wrist tattoo.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Moving as a Group</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When your leader moves, you now see &ldquo;You follow Chandra.&rdquo; before the new room, instead of &ldquo;Chandra arrives.&rdquo; and &ldquo;Chandra&rsquo;s group arrives.&rdquo; after it</li>
                  <li>People in the room you leave see only &ldquo;Chandra&rsquo;s group goes east.&rdquo;, and people in the room you enter see only &ldquo;Chandra&rsquo;s group arrives.&rdquo;, as in the original game. A leader moving alone still gets the usual messages</li>
                  <li>The same applies when a group goes through a portal. Groups carried along by Bend Space no longer see their own &ldquo;appears out of nowhere&rdquo; message</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Psionic Disciplines Above Your Rank</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code>PSI</code> with a discipline&rsquo;s name or number no longer lets you use one your school rank doesn&rsquo;t cover. You need some Psionics training and Mind over Matter or Mind over Mind at the discipline&rsquo;s level, the same rule the <code>PSI</code> list already used</li>
                  <li>A discipline you prepared but no longer qualify for fizzles when you <code>PROJECT</code> it. You can always release one you&rsquo;re maintaining</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Losing Skill Ranks</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When a skill rank is lost, through <code>UNLEARN</code> or a GM lowering it, you forget spells whose school rank is now too low, and maintained or prepared psionic disciplines you no longer qualify for are released. You&rsquo;re told what was lost</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Wrist Tattoo</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Witchlet has made a tattoo worn on the wrist. Like the other tattoos, it can&rsquo;t simply be taken off: removing it tears it out, and the skin with it</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.5.0 &mdash; October 29, 2026</h2>
            <p className="text-gray-400 mb-3">A very hard hit is no longer almost certain to be a critical. At the hardest odds, only one hit in six is now an Excellent Hit instead of five in six. Potions and enchanted items that cast Night Vision, Light, Haste or Fly now add to a spell you already have running, as casting it yourself does.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Excellent Hits on Hard Targets</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>An Excellent Hit now needs a roll of 96 or more <em>and</em> at least 5 above the ToHit. At ToHit 91 or less nothing changes. At 92 it takes a 97, and so on up to ToHit 95, where only a 100 is excellent</li>
                  <li>This applies to everyone: players, creatures attacking players, and creatures fighting each other or elementals</li>
                  <li>Any hit on a stunned or knocked-down target is still an automatic Excellent Hit</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Spells from Potions and Items</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Night Vision and Light from a potion or an autocast item now actually work. Before, they showed a message and did nothing</li>
                  <li>Night Vision, Light, Haste and Fly from a potion or item now add 20 minutes to the spell if it&rsquo;s already running, up to 4 hours, and tell you how many minutes are left. Haste and Fly used to reset to 20 minutes, which could cut a longer spell short</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Haste and Psionic Speed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Casting Haste on someone maintaining Speed, or using a Haste item while you are, no longer cuts Speed off after 4 hours. The spell tells you they&rsquo;re already maintaining Speed instead</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Damaged Weapons</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fighting with a damaged weapon still makes you less likely to hit, but it can no longer make a target impossible to hit. ToHit tops out at 95 like every other attack</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.4.1 &mdash; October 27, 2026</h2>
            <p className="text-gray-400 mb-3">Drinks with their own scripted messages show them again. Iced tea now tastes chilled and bitter, and hot tea warms you from the inside, instead of every drink giving only the plain sip message.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Scripted Drink Messages</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">DRINK</code> and <code className="text-amber-300">SIP</code> now run a drink&rsquo;s own scripted reactions. Tea, for one, has different messages for iced and hot, and they appear after the usual sip line</li>
                  <li>A drink whose script replaces the normal drinking with its own action now does so, as eating already did for scripted food</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.4.0 &mdash; October 24, 2026</h2>
            <p className="text-gray-400 mb-3">Your spells no longer wear off while you&rsquo;re logged out. Log off with 40 minutes of Haste left and you&rsquo;ll still have 40 minutes when you return. The weather makes more sense too: no more heavy snow at 39 degrees in spring, and it rains far less often. Miners can <code className="text-amber-300">SURVEY</code> an area to learn its ore grade, and Yshtarin&rsquo;s Confounding Translocation can now send other players to your mark.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Spells Pause While You&rsquo;re Offline</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Every timed spell on you stops counting down when you log off and picks up where it left off when you log back in. This includes Mindlink, Haste, Fly, Mystic Armor, the strength and agility spells, Heat and Cold Shield, Camouflage, Light, Night Vision, Divine Blessing, Resist Weather, Claw Growth, the Repel Plants spells, and Wizard&rsquo;s Armor and the other defense spells</li>
                  <li>Spells on your own items pause too, including items in containers and in the bank: Storm, Inferno and Winter Blade, and an hour of Tempering. Items left on the ground keep counting down</li>
                  <li>Harmful effects pause as well. Logging off won&rsquo;t wait out a Silence, Imprison, Slow, Paranoia or an entangle</li>
                  <li>Spells keep their time through a server restart</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Weather and Temperature</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Each region now has its own temperatures for each season, taken from the original world files. They vary from day to day and are cooler at night</li>
                  <li>Snow falls only when it&rsquo;s at or below freezing, and rain only when it&rsquo;s above it. Snow can no longer come in summer or a warm spring</li>
                  <li>Some regions are wetter or drier than others, as the original world files set out</li>
                  <li>Storms clear up more readily. It used to rain or snow about two thirds of the time. It&rsquo;s now closer to a quarter in an average region</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: SURVEY</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>With the Mining skill, <code className="text-amber-300">SURVEY</code> tells you whether the area can be mined, and if so, whether its ore is grade A, B or C. Each survey takes 2 seconds</li>
                  <li>Places with special survey messages in their scripts still show them</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Targeting Players and Translocation</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">TARGET</code> works on players in the room again, as it did in the original game. Players and creatures share the limit of 9 targets, and <code className="text-amber-300">TARGET</code> on its own lists both</li>
                  <li>Yshtarin&rsquo;s Confounding Translocation (246) sends up to four of your targets, creatures or players, to your marked location. Creatures go first</li>
                  <li>Chain Lightning, Flaming Arrows and Siryx&rsquo;s Terrible Tentacles never harm players, since there is no player-versus-player combat. You&rsquo;ll see a notice that the spell passed them by</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Thesnia Leaf</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Eating or drinking more thesnia while its telepathy is still running now adds 20 minutes, up to 4 hours, as recasting Mindlink does. It tells you how many minutes are left</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.3.0 &mdash; October 23, 2026</h2>
            <p className="text-gray-400 mb-3">Three commands that only said &ldquo;coming soon&rdquo; now work: <code className="text-amber-300">BREAK</code> smashes things open, <code className="text-amber-300">STALK</code> lets the stealthy shadow someone unseen, and <code className="text-amber-300">SELFTRAIN</code> lets you push a skill past what any teacher offers. Treasure chests are dangerous again. Their traps go off whether the chest is on the floor or in your hands, and <code className="text-amber-300">DISARM</code> finds and removes them. Picking locks now looks and plays as it did in the original game, and <code className="text-amber-300">UNLEARN</code> returns every build point you spent.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: BREAK &lt;object&gt; WITH &lt;object&gt;</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Smash an item with something made of stronger stuff (synonym <code className="text-amber-300">DESTROY</code>). Wood breaks against stone, stone against metal, and so on. Nothing breaks against a weaker material</li>
                  <li>It can take many tries. A hammer or an axe helps, and so does a strong arm. Each attempt takes 5 seconds, halved when you&rsquo;re hasted</li>
                  <li>A broken container spills what&rsquo;s inside onto the floor. Potions, vials, flasks and bottles inside are destroyed, and each gem has an even chance of coming out chipped or cracked if it wasn&rsquo;t already</li>
                  <li>Breaking a trapped chest sets off its trap</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: STALK</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">STALK &lt;player or creature&gt;</code> follows them like <code className="text-amber-300">FOLLOW</code>, but quietly. You don&rsquo;t join their group, and no one sees you come and go</li>
                  <li>Needs the Stealth skill. Each time your quarry moves, you make a Stealth roll against their Perception. Fail it and you lose track of them</li>
                  <li><code className="text-amber-300">STALK</code> on its own, <code className="text-amber-300">LEAVE</code>, <code className="text-amber-300">FOLLOW</code> or <code className="text-amber-300">HOLD</code> ends it, and so does walking off on your own</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: SELFTRAIN</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SELFTRAIN &lt;skill&gt;</code> raises a skill you already know without a teacher or a fee. It costs 1 build point more than <code className="text-amber-300">TRAIN</code> would</li>
                  <li>Your build point totals keep track of which ranks you trained yourself, so the extra point is always counted correctly</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Trapped Chests</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Chests and other containers from treasure have always come with traps, but a trap only worked while the chest sat on the floor. Since most adventurers pick a chest up first, traps never went off. Now they go off wherever the chest is, when it is opened, its lock is picked or it is broken</li>
                  <li>An acid trap eats the lockpick working on it, and an explosive trap destroys the chest and everything inside, as in the original game</li>
                  <li><code className="text-amber-300">DISARM &lt;object&gt;</code> works as the original manual describes. With Trap &amp; Poison Lore, the first try finds the trap and the next tries remove it. Your skill rank and Perception improve your chances, and harder traps lower them. Each attempt takes 5 seconds, and a very bad fumble sets the trap off</li>
                  <li>It also works on chests you are carrying (<code className="text-amber-300">DISARM MY CHEST</code>)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: PICK and UNLEARN</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">PICK</code> now shows your chance and roll, with the original game&rsquo;s messages. Each attempt takes 5 seconds, halved by the Haste spell or the psionic Speed ability. Some locks really are beyond you now: your chance can drop to 0%</li>
                  <li><code className="text-amber-300">PICK CHEST WITH LOCK</code> and other shortened lockpick names now work</li>
                  <li><code className="text-amber-300">UNLEARN</code> returns every build point you spent on that rank, including the extra point for a self-trained one. As the manual says, it can be used once per level. It also accepts a skill number</li>
                  <li>Unlearning a rank of Endurance now takes back the 4 body points it gave you</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When <code className="text-amber-300">@edsk</code> lowers a skill, self-trained ranks come off first and their extra build point is returned. It now reports the change to the player&rsquo;s build points, and it won&rsquo;t set a skill below 0</li>
                  <li>A trap in an item&rsquo;s <code className="text-amber-300">VAL4</code> now works on any container that opens or any door, wherever it is, and <code className="text-amber-300">DISARM</code> can find and remove it. Potion containers and vessels in the middle of a <code className="text-amber-300">BREW</code> keep their own <code className="text-amber-300">VAL4</code> meanings and are never treated as trapped</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.2.0 &mdash; October 21, 2026</h2>
            <p className="text-gray-400 mb-3">Enchanters gain a new level 28 spell, Tempering, which hardens a weapon or shield against breaking, for an hour or, with a rare polished diamond, for good. Aelfen can finally <code className="text-amber-300">CALL</code> a woodland creature to serve them. Mass Invisibility now hides your whole group, Mindlink can be extended by casting it again, and CyberTech now serves humans only. GMs can work through player reports from the GM page, and look up adjective and noun numbers there.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Tempering (223)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A new level 28 Enchantment spell. <code className="text-amber-300">PREPARE 223</code>, then <code className="text-amber-300">CAST &lt;weapon or shield&gt;</code>, makes the item much harder to break in a weapon clash. It works on anything you wield, hold, wear or carry</li>
                  <li>Prepared on its own, the tempering lasts one hour. Casting it again on the same item resets the hour; the time doesn&rsquo;t add up</li>
                  <li>Prepared with a large or huge diamond that a Highlander has polished with <code className="text-amber-300">MOLD</code> (<code className="text-amber-300">PREPARE 223 WITH DIAMOND</code>), the tempering is permanent. The diamond is used up only if the spell succeeds</li>
                  <li>Tempering never stacks. An item that is permanently tempered can&rsquo;t be tempered again</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Aelfen CALL</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Aelfen can now <code className="text-amber-300">CALL</code> a woodland creature to be their familiar, as described in the original player manual. It answers the same way the druid spell Call Animal does, with the same animals</li>
                  <li>It only works in the wilderness (forest, mountains, plains, swamp, jungle or wasteland), and you can have only one called creature at a time</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Spells and Cyberware</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Mass Invisibility (212) now turns every member of your group in the room invisible along with you. Any group member can cast it, not just the leader</li>
                  <li>Casting Mindlink on someone who already has it adds 20 minutes, up to the usual maximum, instead of doing nothing. Eating or drinking thesnia no longer cuts a longer telepathy short</li>
                  <li>CyberTech&rsquo;s devices were built for humans, and the surgery now turns other races away before taking any money</li>
                  <li>Summoned creatures&rsquo; messages now give the right command for watching a room: <code className="text-amber-300">COMMAND &lt;creature&gt; WATCH</code></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: World</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>All three Fayd restaurants that list grilled shrimp on their menu now sell it, in every season</li>
                  <li>The Crafters Guild&rsquo;s weavers&rsquo; cabinet, cooler and rack no longer turn away dyes and materials you found by searching or by foraging in the Caldis Forest as &ldquo;already purchased&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The GM page has a new <strong>Reports</strong> tab listing players&rsquo; <code className="text-amber-300">REPORT</code>s, with a count of unresolved ones on the tab. GMs can mark reports done, reopen them and reply, as on the Admin page. Replies are credited to the GM character</li>
                  <li>Number Ranges now covers <strong>Adjectives</strong>, <strong>Monster Adjectives</strong> and <strong>Nouns</strong> (<code className="text-amber-300">ADJDEF</code>, <code className="text-amber-300">MADJDEF</code>, <code className="text-amber-300">NOUNDEF</code>), with free gaps, reservations and a searchable list of every number, its word and the script that defines it</li>
                  <li><code className="text-amber-300">ITEMWORTH</code> now gives the same full value SELL starts from, so items found by SEARCH or made by <code className="text-amber-300">NEWITEM</code> have a worth too. A negative crafted value (<code className="text-amber-300">CRAFTEDVALUE=-1</code> on <code className="text-amber-300">NEWITEM</code>/<code className="text-amber-300">NEWPUT</code>) marks an item as having no resale value, and its <code className="text-amber-300">ITEMWORTH</code> reads 0</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.1.0 &mdash; October 19, 2026</h2>
            <p className="text-gray-400 mb-3">Guarding is reworked: <code className="text-amber-300">GUARD</code> no longer switches itself off, the new <code className="text-amber-300">UNGUARD</code> command stops it, and a guarding elemental now steps in front of monsters and fights them for you. The way into the sewers beneath Fayd is open again, scripted exits written with short directions (such as <code className="text-amber-300">D</code> or <code className="text-amber-300">NE</code>) now work across the world, and the Night Shades&rsquo; hideout is part of the game. GMs can export a character from the live server and import it into their own.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Guarding</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">GUARD &lt;target&gt;</code> only starts guarding. Using it on someone or something you already guard tells you so, instead of quietly stopping</li>
                  <li>New <code className="text-amber-300">UNGUARD &lt;target&gt;</code> stops guarding a person, doorway or item. <code className="text-amber-300">UNGUARD</code> on its own stops guarding everything, and <code className="text-amber-300">GUARD</code> on its own lists what you&rsquo;re guarding</li>
                  <li>Summoned creatures work the same way: <code className="text-amber-300">COMMAND &lt;creature&gt; GUARD ME</code> starts, and <code className="text-amber-300">COMMAND &lt;creature&gt; UNGUARD ME</code> (or <code className="text-amber-300">UNGUARD &lt;name&gt;</code>) stops</li>
                  <li>A guarding elemental now blocks monsters that come for you: &ldquo;The ogre advances towards you, but the earth elemental blocks its way!&rdquo; The monster fights the elemental, not you, so you&rsquo;re free to move, cast or retreat</li>
                  <li>A monster already fighting you turns to face your elemental when it steps in, and if the elemental falls, the shock still stuns you</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: World</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Mullock Heaps are back on the map, southeast of Broadway. Sit by the chute between the bins and slide down into the sewers beneath Fayd</li>
                  <li>Scripted exits written with a short direction now work, as they did in the original game. Among them: the knife gang in the alleys, the Thief&rsquo;s shop back room, the crawlway, the mountain trail, the PeeWee ladder and some deadly traps. Explore carefully</li>
                  <li>The Night Shades&rsquo; hideout is now part of the world. Knocking on the hidden panel in their safe house leads the way in</li>
                  <li>Robotic cleaners no longer wander out of the mall into the Caldis Forest and Blackthorn</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Combat, Crafting and Cyberware</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Bare-handed punches now do crushing damage and no longer cause bleeding. A Wolfling in wolf form still claws</li>
                  <li>The loom refuses mismatched materials: leather armor needs a hide (leather, suede, doeskin, fur and so on), and cloth armor needs a woven fabric. Ordinary garments still take any material</li>
                  <li>Any cyberware implant now stops you casting spells, and Coriam Seeds can no longer restore Empathy while an implant is installed</li>
                  <li>A Wolfling in wolf form who <code className="text-amber-300">HOLD</code>s someone takes them by the scruff of the neck, not by the hand</li>
                  <li>Skinning messages show a disguised player&rsquo;s disguise, not their name</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Admin &rarr; Players has an <strong>Export</strong> button that downloads the selected character as a <code className="text-amber-300">.lofp-player.json</code> file, and <strong>Import Character&hellip;</strong> loads one into an account you choose, optionally under a new name. Imported characters get a fresh ID, and anyone standing in a room that doesn&rsquo;t exist on your server lands in room 201. Both actions are logged</li>
                  <li>@GM channel lines are shown in bold magenta in the web client, telnet and SSH, and read &ldquo;@GM Name SAYS: &hellip;&rdquo;</li>
                  <li><code className="text-amber-300">@cyberware &lt;player&gt; remove all</code> removes every implant and restores the player&rsquo;s spellcasting</li>
                  <li>Room scripts match directions in either form: <code className="text-amber-300">IFPREVERB D -1</code> and <code className="text-amber-300">IFPREVERB DOWN -1</code> now behave the same</li>
                  <li><code className="text-amber-300">NSHADES.SCR</code> is now loaded from <code className="text-amber-300">LEGENDS.CFG</code>, ahead of <code className="text-amber-300">FAYDINDR.SCR</code></li>
                  <li>The mall&rsquo;s spawn groups 35 and 36 were renumbered to 124 and 125. They had been sharing group numbers with the Caldis Forest and Blackthorn</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v15.0.0 &mdash; October 18, 2026</h2>
            <p className="text-gray-400 mb-3">A major update: CyberTech is open for business. Implants bought in Fayd are now grafted onto your body as they were in the original game, trading Empathy for strength, speed, sharper senses, telepathy or full-body plating. The calendar gains the seven Feast Days of the Feast of the Great Moon that open each year, and a new <code className="text-amber-300">DATECVT</code> command converts between real and in-game dates. Fighting alongside your group now helps you hit, with Wolflings fighting as a pack. Sorcerous Summons finally calls its demons, and a number of bugs are fixed, including a shop that disconnected players.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Cyberware</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Buying an implant at CyberTech now installs it. You&rsquo;re sedated and wake on the operating table in the surgery, sore and woozy. <code className="text-amber-300">INFO</code> lists your implants under &ldquo;Cyberware:&rdquo;</li>
                  <li>Bionic Arms raise Strength, Bionic Legs raise Quickness, and Reflexors raise Agility and Quickness. Each comes in Alpha, Beta, Gamma and Omega grades, and an Omega Arm alone adds 24 Strength</li>
                  <li>Bionic Eyes raise Perception, and from Beta up they let you see in the dark. Bionic Ears sharpen your hearing, making it easier to find someone hiding and to notice someone sneaking in</li>
                  <li>The Telepathor gives you permanent telepathy. <code className="text-amber-300">TELEPATHY</code> turns it on or off, and <code className="text-amber-300">THINK</code> sends your thoughts. It doesn&rsquo;t grant <code className="text-amber-300">CONTACT</code></li>
                  <li>Cyberplate Armor protects your body, arms, back and legs: 70% at Alpha, up to 85% at Omega. It weighs nothing and can&rsquo;t be lost or damaged</li>
                  <li>When Cyberplate is installed, any body armor, shoulder or thigh guards and bracers you&rsquo;re wearing go into your pack, and you can&rsquo;t wear them again. Helms, gloves, gauntlets and boots still fit, and so do cloaks</li>
                  <li>Every implant drains Empathy, and your mana shrinks with it. Heavy cyberware can end your spellcasting altogether</li>
                  <li>Buying a higher grade replaces the implant you have. You can&rsquo;t buy the same grade twice or a lower one. Ephemerals can&rsquo;t receive implants</li>
                  <li>Implants bought before this update, which sat uselessly in your pack, are installed automatically the next time you log in</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Feast of the Great Moon</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Each year now opens with the seven Feast Days of the Feast of the Great Moon, the New Year&rsquo;s celebration, before Abra. The year is 343 days long, as in the original lore</li>
                  <li><code className="text-amber-300">TIME</code> reads, for example, &ldquo;It is the third day of the Feast of the Great Moon, 1047&rdquo;. The Feast is not a month, and it counts as winter</li>
                  <li>Today&rsquo;s date and time stay exactly where they were. Only future years gain the Feast Days</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: DATECVT</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">DATECVT 10-25-2026</code> tells you which in-game days a real date covers. Add a time, such as <code className="text-amber-300">DATECVT 10-25-2026 3:30pm</code>, for the exact in-game moment</li>
                  <li><code className="text-amber-300">DATECVT GAME Manta 14 1047</code> (or <code className="text-amber-300">GAME 3-14-1047</code>, or <code className="text-amber-300">GAME FEAST 3 1047</code>) gives the real date and time span. <code className="text-amber-300">DATECVT NOW</code> and <code className="text-amber-300">DATECVT TODAY</code> also work</li>
                  <li>Replies give the in-game day of the week and use the server&rsquo;s time zone, which is named in the reply. Dates far from today are estimates, because the game clock pauses while the server is down</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Group Fighting Bonus</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fighting with your group gives +2% to hit for every group member in the room, counting yourself. It applies to weapons, claws, bites and backstabs</li>
                  <li>Wolflings fight as a pack: each Wolfling in the group is worth +5% to a Wolfling. In a group of 3 Wolflings and 2 Humans, the Humans get +10% and the Wolflings +19%</li>
                  <li>Your attack modifier in <code className="text-amber-300">INFO</code> includes the bonus</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Sorcerous Summons</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Sorcerous Summons I (139) tears open the air and calls a lesser demon. Sorcerous Summons II (140) calls a greater demon. Neither demon can be controlled, and each attacks everyone, including whoever summoned it</li>
                  <li>A badly fumbled cast simply fails instead of backfiring</li>
                  <li>Creatures that know these spells, such as the vith drone and the winged panther, now really summon a demon, and won&rsquo;t summon another while theirs is still alive</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Hiding, Surfaces and Repairs</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Darkness and night now help you <code className="text-amber-300">HIDE</code>, not just make you harder to find: +20% in an unlit dark room, and +10% outdoors between 7pm and 5am</li>
                  <li><code className="text-amber-300">GET</code> now picks items up off tables, workbenches and other surfaces in the room when there&rsquo;s no match on the floor. <code className="text-amber-300">GET 2 LOCKPICK</code> counts floor items first, then those on surfaces</li>
                  <li><code className="text-amber-300">LOOK ON</code> a surface lists what&rsquo;s on it, and <code className="text-amber-300">LOOK IN</code> a surface shows the same. Surfaces no longer show as &ldquo;(open)&rdquo; or &ldquo;(closed)&rdquo;</li>
                  <li><code className="text-amber-300">REPAIR</code> accepts numbers and ordinals: <code className="text-amber-300">REPAIR 4 BROADSWORD</code> or <code className="text-amber-300">REPAIR FOURTH BROADSWORD</code></li>
                  <li>The Reconstruction spell can now target your undead pet instead of always targeting you. It only works on undead creatures</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Pushing coins at the Key&rsquo;n Anchor locksmith disconnected you and lost your money. The purchase now works and leaves your item on the workbench. Similar crashes are prevented when other scripted items are flipped or read</li>
                  <li>Mindlink&rsquo;s telepathy (from the spell, herb or potion) now wears off after an hour as intended. It used to last forever</li>
                  <li>Dispel no longer strips an Ephemeral&rsquo;s natural telepathy or a Telepathor&rsquo;s</li>
                  <li>The day of the month was off by one: the last day of each month showed as the 1st. Dates now count correctly</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New <code className="text-amber-300">@cyberware &lt;player&gt;</code> lists a player&rsquo;s implants. <code className="text-amber-300">@cyberware &lt;player&gt; add &lt;kind&gt; &lt;grade&gt;</code> installs one, and <code className="text-amber-300">remove &lt;kind&gt;</code> takes one out, undoing its stat changes. The kinds are arm, leg, ear, armor, telepathor, reflexor and eye</li>
                  <li>The script variable <code className="text-amber-300">MONTH</code> is 13 during the Feast Days, as GMSCRIPT.DOC describes. <code className="text-amber-300">DATE</code> is now the day of the month (1&ndash;28, or 1&ndash;7 during the Feast), as documented, instead of the day of the year</li>
                  <li>The <code className="text-amber-300">INTANGIBLE</code> item flag is now read from scripts</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v14.0.0 &mdash; October 16, 2026</h2>
            <p className="text-gray-400 mb-3">A major update: darkness is real. Rooms the original game marked as dark can no longer be seen in without a light, as it worked in 1996. Torches, lanterns, the Light and Night Vision spells all matter again, and races that see in the dark finally have that edge. Two races also gain the abilities the manual always promised. Ephemerals are untouchable by ordinary weapons until they go on the attack, and Mechanoids can switch their emotions off for sharper skills. GMs can now set a character&rsquo;s race, including undead, and have a new view of free room, item and creature numbers. <code className="text-amber-300">@dupe</code> now makes a true copy.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Darkness</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>In a dark room, <code className="text-amber-300">LOOK</code> shows only the room&rsquo;s name, &ldquo;It is too dark to see anything.&rdquo;, and the exits. You can&rsquo;t see the description, items or people there</li>
                  <li>Looking in a direction, into a container, or at anything, as well as <code className="text-amber-300">READ</code>, <code className="text-amber-300">SEARCH</code> and <code className="text-amber-300">SKIN</code>, gets &ldquo;It is too dark to do that.&rdquo; Peering into a dark room next door shows only its name</li>
                  <li>A lit torch, lantern or flashlight lights the room for everyone there, whether it&rsquo;s held, worn, carried or lying on the floor. So does anyone with the Light spell active</li>
                  <li>Murgs, Highlanders and Ephemerals see in the dark, as does anyone under the Night Vision spell</li>
                  <li>Only rooms the game marks as dark are affected. Night-time doesn&rsquo;t darken other rooms</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Light and Night Vision Spells, LIGHT</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Light spell (113) now surrounds you with a glow that lights dark rooms for 20 minutes. Night Vision (520) lets you see in the dark for 20 minutes. Casting either again adds more time, up to 4 hours</li>
                  <li>You&rsquo;re told when each one wears off</li>
                  <li><code className="text-amber-300">LIGHT</code> now finds a torch you&rsquo;re holding in either hand or wearing, not just one in your pack. It tells you if the item is already lit, and the room sees you light it</li>
                  <li>You can&rsquo;t light anything underwater: &ldquo;You can&rsquo;t do that underwater.&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Ephemeral Abilities</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Ordinary weapons, claws and bites pass harmlessly through an Ephemeral. Spells, psionics, elemental attacks and magical creatures still harm them</li>
                  <li>Going on the offense draws an Ephemeral onto the physical plane for 30 seconds: preparing a spell, choosing a psionic discipline, or advancing on or attacking a target. While on the physical plane they can be hurt like anyone else. Each further attack resets the 30 seconds. You and the room see &ldquo;becomes more substantial&rdquo; and, later, &ldquo;becomes more ethereal&rdquo;</li>
                  <li>Ephemerals don&rsquo;t bleed</li>
                  <li>Ephemerals can&rsquo;t pick up, wield, wear, accept or buy anything over 2 pounds. Gear an Ephemeral already has is left alone</li>
                  <li>Darkness gives someone hiding no advantage against an Ephemeral&rsquo;s <code className="text-amber-300">SEARCH</code></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Mechanoid EMOTE and UNEMOTE</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">UNEMOTE</code> switches a Mechanoid to the analytical half of its brain. Mining, smelting, forging, repairing, foraging, gem molding, hiding, sneaking, skinning, picking locks, disarming traps, legerdemain and scripted skill checks all get +10% to their chance of success. Combat, spells and psionics are unchanged</li>
                  <li>While unemoted, a Mechanoid intones everything it says (&ldquo;Alpe intones, &hellip;&rdquo;) and can&rsquo;t use emotional emotes such as <code className="text-amber-300">LAUGH</code>, <code className="text-amber-300">SMILE</code> or <code className="text-amber-300">CRY</code>. Gestures like <code className="text-amber-300">NOD</code>, <code className="text-amber-300">BOW</code> and <code className="text-amber-300">WAVE</code> still work</li>
                  <li><code className="text-amber-300">EMOTE</code> switches back to normal. Every Mechanoid starts in this mode</li>
                  <li>New Mechanoid emotes: <code className="text-amber-300">BEEP</code>, <code className="text-amber-300">CLICK</code> and <code className="text-amber-300">BUZZ</code></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Mindlink Messages</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Casting Mindlink (403) on yourself now reads &ldquo;You gesture.&rdquo; then &ldquo;You feel the power of your mind expanding.&rdquo;, and the room sees that you seem changed</li>
                  <li>Casting it on someone else shows you placing your fingers upon their temples, and they feel the power of their mind expanding</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Items Losing Details When Moved</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Picking up or dropping an item could lose some of its details: writing on a note, sigils, a blade imbue, or other stored values. <code className="text-amber-300">GET ALL</code> also lost an item&rsquo;s tail. Every way of moving an item between the floor and your hands now keeps all of them</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@dupe</code> now makes an exact copy, including the item&rsquo;s tail, written text, sigils, blade imbue, crafted value and item bits, and the contents of a container</li>
                  <li><code className="text-amber-300">@set race</code> now works after <code className="text-amber-300">@edpl</code>. Give the race as a number or a name. An unknown name lists the valid races</li>
                  <li>GMs can set races players can&rsquo;t choose at creation: Vampire (9) and the racial groups 21&ndash;31 (Extraplanar, Undead, Construct and others)</li>
                  <li>An undead or vampire character is immune to poison, disease and bleeding, and any they have is cured when the race is set. Healing harms them, and undead-only spells work for them</li>
                  <li>Making a character Ephemeral turns on its innate telepathy, and changing away from Ephemeral turns it off. Changing a Wolfling to another race ends wolf form</li>
                  <li>The GM panel has a new Number Ranges tab. It shows which room, item and creature numbers are in use, the free ranges between them, and any numbers used twice. Room, item and creature numbers have no upper limit</li>
                  <li>The Number Ranges tab includes a reservation list, so a block of numbers can be noted as set aside for a GM. Reservations are only a reference: nothing stops GMs working in the same numbers when they collaborate</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v13.9.0 &mdash; October 14, 2026</h2>
            <p className="text-gray-400 mb-3">You can now help a fallen friend back to their feet with <code className="text-amber-300">PULL</code>. Speaking in cant no longer gives you away to people who can&rsquo;t understand it, and keeps your capitalization. A mug of ale poured for you by script now actually has ale in it. Scripts can read and set an item&rsquo;s crafted value, so every place that buys goods can use the same price. The API docs link and the MUD client connection details on the main page are fixed.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Help Someone to Their Feet</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">PULL &lt;player&gt;</code> on someone lying down now stands them up. They see &ldquo;&lt;you&gt; helps you to your feet.&rdquo; and everyone else sees &ldquo;&lt;you&gt; helps &lt;them&gt; to his/her feet.&rdquo;</li>
                  <li>It doesn&rsquo;t work on someone who is unconscious, asleep, dead, or held fast by webs, plants, tentacles and the like. In those cases <code className="text-amber-300">PULL</code> works as before</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Cant Is Truly Secret</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When you use <code className="text-amber-300">CANT</code>, people who can&rsquo;t understand it no longer see &ldquo;&lt;name&gt; mutters something under their breath.&rdquo; They now see nothing at all</li>
                  <li>Those who can understand cant still hear what you said, as before</li>
                  <li>Your cant message keeps the capitalization you typed instead of being shown in all capitals</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Empty Mug of Ale</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Asking Torm for a taste in the Foresters crafts area gave you a pint mug that looked empty. <code className="text-amber-300">LOOK IN</code> now shows the ale, whether the mug is on the floor or in your hands</li>
                  <li>You can <code className="text-amber-300">DRINK</code> the ale from the mug once you&rsquo;re holding it. The same applies to any drink a script pours into a cup or mug</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Main Page Links</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The API docs link on the main page returned a &ldquo;not found&rdquo; error. It now opens the docs</li>
                  <li>The MUD client connection details, and the addresses in the API docs and examples, now show this server&rsquo;s address instead of the old one</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New variable <code className="text-amber-300">ITEMCRAFTEDVALUE</code> reads an item&rsquo;s crafted value, and can be set with <code className="text-amber-300">EQUAL</code>, <code className="text-amber-300">ADD</code> and <code className="text-amber-300">SUB</code> like <code className="text-amber-300">ITEMVAL1</code></li>
                  <li>New variable <code className="text-amber-300">ITEMWORTH</code> gives an item&rsquo;s sale value: its crafted value if it has one, otherwise <code className="text-amber-300">ITEMVAL1</code>. Scripts that buy items, such as the weavers&rsquo; storage cabinet, should check <code className="text-amber-300">ITEMWORTH</code> instead of <code className="text-amber-300">ITEMVAL1</code> so crafted and foraged goods are priced the same as at merchants</li>
                  <li><code className="text-amber-300">NEWITEM</code> and <code className="text-amber-300">NEWPUT</code> accept <code className="text-amber-300">CRAFTEDVALUE=</code> alongside <code className="text-amber-300">VAL1=</code> and the others</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v13.8.0 &mdash; October 12, 2026</h2>
            <p className="text-gray-400 mb-3">Defeated creatures can now leave more than one treasure item behind, as they could in the original game. Foraged herbs and woods are worth real money at merchants instead of a single copper. Training in a region with its own money, such as Kragenholm, is now paid in the local currency. Items stored by script in a room&rsquo;s containers, such as the Weavers Storage Alcove cabinet and cooler, now survive a server restart.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: More Than One Treasure Item</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When a creature drops a treasure item, there is now a chance of a second, and each further item gets the same chance again. A creature that drops an item 60% of the time has about a 1-in-4 chance of a second one</li>
                  <li>Every creature that carries treasure can drop up to 2 items. Creatures with more treasure can drop up to 3 or 4</li>
                  <li>Each item is chosen separately, so one kill can leave, for example, a piece of jewelry and a locked container. The chance of the first item is unchanged</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Foraged Items Sold for 1 Copper</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Everything found with <code className="text-amber-300">FORAGE</code> sold for a single copper. Foraged items now have a value</li>
                  <li>Items that a shop also sells are worth that shop&rsquo;s price, so merchants pay half of it: about 25 gold crowns for mandrake root and nearly 13 for the rare jungle herbs. Items no shop sells are valued by how rare they are</li>
                  <li>Foraged items you&rsquo;re already carrying, and herbs bought from shops, sell at the new value too</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Training Fees in Local Currency</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Trainers in regions with their own money charged gold crowns even though the region&rsquo;s shops take local money. The Kragenholm Weaponmaster&rsquo;s yard now charges kragenmarks, at the usual rate of 12 to the crown</li>
                  <li>The fee itself is unchanged: 5 gold crowns per rank, or the local equivalent, for characters above level 4</li>
                  <li>Where training is paid in crowns, you no longer need gold coins on hand. The fee can be paid from silver and copper, with change made, as in shops</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Stored Items Lost on Restart</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Some room containers, such as the cabinet and cooler in the Weavers Storage Alcove, take your item and store a copy of it by script. Those copies were lost whenever the server restarted, while the rack next to them kept its pelts. They are now saved like anything put in by hand</li>
                  <li>Items stored before this update are still lost at the next restart. Anything stored from now on is kept</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">NEWPUT</code> into a container now stores the item the same way a player&rsquo;s <code className="text-amber-300">PUT</code> does, so a container marked with <code className="text-amber-300">ITEMBIT19</code> keeps it through a restart. <code className="text-amber-300">LOOK IN</code>, <code className="text-amber-300">GET</code> and <code className="text-amber-300">IFIN</code> behave as before</li>
                  <li><code className="text-amber-300">@rdata</code> listed items stored inside a container by script as if they were on the floor, with the container&rsquo;s item number, and showed the container as empty. They now appear in the container&rsquo;s Contents line, and the Items count leaves them out</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v13.7.0 &mdash; October 10, 2026</h2>
            <p className="text-gray-400 mb-3">Game Masters get new tools for running the world. Uploaded scripts can be kept as drafts until they&rsquo;re ready, and switched on or off at any time without a restart. The season can be held or set by hand. A GM can now restart the server from inside the game, with a countdown warning for everyone online. Seasons also change on schedule again. For players: <code className="text-amber-300">PUT &hellip; ON</code> works, balloons can be popped, and a few scripted objects behave better.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Draft Scripts in the GM Panel</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Scripts uploaded in the GM panel can be saved with <b>Save as Draft</b>. A draft is stored and readable by every GM, but it isn&rsquo;t applied to the game and isn&rsquo;t loaded when the server starts. Each script shows a <b>LIVE</b> or <b>DRAFT</b> badge</li>
                  <li><b>Activate</b> puts a draft into the game. <b>Disable</b> turns a live script back into a draft and takes it out of the game straight away, with no restart: the rooms, items, creatures and timed events it changed return to their original versions, and creatures that only it defined are removed</li>
                  <li>Saving changes to a live script now also removes anything the new version no longer contains, and deleting a live script removes it from the game first. Previously both needed a server restart</li>
                  <li>Re-uploading a script no longer makes its timed events run twice as often</li>
                  <li>Scripts that were already uploaded stay live</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Season Control</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@season</code> shows the current season, the game date and roughly how long until the next season change</li>
                  <li><code className="text-amber-300">@season hold</code> freezes the current season, <code className="text-amber-300">@season set autumn</code> (or spring, summer, winter) switches season immediately and holds it, and <code className="text-amber-300">@season release</code> returns to the calendar. A held season survives server restarts. Time of day and dates keep moving while it&rsquo;s held</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Added: Restart From Inside the Game</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@reboot &lt;seconds&gt;</code> (10 to 1800) or <code className="text-amber-300">@reboot now</code> saves every online character, the game clock and global values, then restarts the server, so a GM without access to the host can do it. Everyone online is warned when it&rsquo;s scheduled and again at 5 minutes, 2 minutes, 1 minute, 30 seconds and 10 seconds. <code className="text-amber-300">@reboot cancel</code> stops it</li>
                  <li>It must be typed in full, so an abbreviation can&rsquo;t trigger it by accident. The server only comes back on its own if the host is set to restart it automatically</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Seasons</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The world only changed season while someone had the admin event monitor open, so seasons could go months late. They now change on schedule</li>
                  <li>Rooms a live GM script has replaced keep the script&rsquo;s version when the season changes, instead of being overwritten with the seasonal description</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">PUT &lt;item&gt; ON &lt;thing&gt;</code> now works; before, only <code className="text-amber-300">PUT &hellip; IN</code> was understood</li>
                  <li><code className="text-amber-300">POP</code>, <code className="text-amber-300">RIP</code>, <code className="text-amber-300">LIFT</code> and <code className="text-amber-300">PRY</code> are now commands, so objects that react to them work. Ripping a balloon to pop it had never worked, because <code className="text-amber-300">RIP</code> wasn&rsquo;t a command. <code className="text-amber-300">PRY &lt;thing&gt; WITH &lt;tool&gt;</code> is accepted</li>
                  <li>Looking at a scripted object now shows only its scripted description. Previously the default description came first; for example, the Cafe de la Paix menu said &ldquo;It is nondescript.&rdquo; before &ldquo;You&rsquo;ll have to read that.&rdquo;</li>
                  <li>Items handed to you by a scripted event are saved right away, so a crash or restart can&rsquo;t lose them</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">UNLOCK</code> now runs a room item&rsquo;s <code className="text-amber-300">IFPREVERB UNLOCK</code> script before checking whether the item is lockable, the same way <code className="text-amber-300">OPEN</code> already did</li>
                  <li>An <code className="text-amber-300">IFPREVERB LOOK</code> script that uses <code className="text-amber-300">CLEARVERB</code> and echoes text now replaces the item&rsquo;s default description instead of being added after it</li>
                  <li><code className="text-amber-300">REMOVEITEM -1</code> removes the exact item the script is running on (matching adjectives and values) before falling back to any item of the same type. Popping a special balloon can no longer use up a plain one you&rsquo;re also carrying</li>
                  <li><code className="text-amber-300">NEWITEM -1</code> saves the character immediately</li>
                  <li>A GM script&rsquo;s <code className="text-amber-300">CEVENT</code> replaces an already-loaded one with the same number and room instead of running alongside it</li>
                  <li>Disabling a script does not undo vocabulary, named variables or monster adjectives it added. They&rsquo;re harmless and clear at the next restart. Disabling also replaces the affected rooms, so items dropped in them are lost</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v13.6.0 &mdash; October 8, 2026</h2>
            <p className="text-gray-400 mb-3">Fatigue, mana and psi now all recover at the same, faster rate. Searching for hidden players has been reworked so that darkness and night help the hider and no one is ever impossible (or certain) to find. Walking through a door or into an alley while hidden now gives you away; use <code className="text-amber-300">SNEAK</code> instead. Several ways of getting stuck are gone: you can no longer be left permanently stunned, and <code className="text-amber-300">DEPART</code> and <code className="text-amber-300">REPORT</code> always work. Also: looking through windows and fences shows who&rsquo;s on the other side, and other players now see what happens when you eat or drink something special.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Faster, Even Regeneration</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Each minute, fatigue, mana and psi now recover one tenth of the matching stat, rounded up: Constitution for fatigue, Empathy for mana, Willpower for psi. A stat of 75 recovers 8 points a minute while standing</li>
                  <li>Mana used to recover noticeably slower than fatigue and psi. All three now use the same rate</li>
                  <li>Resting still helps as before: kneeling recovers 1.5 times as fast, sitting twice as fast and lying down three times as fast</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Searching for Hidden Players</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Only the searcher&rsquo;s Perception counts now. Your own Stealth skill no longer helps you find others</li>
                  <li>A search always has at least a 5% chance and never more than a 95% chance of finding someone, the same limits combat uses</li>
                  <li>Hiders get a bonus in a dark room with no light source, and another bonus outdoors between 7pm and 5am. The two add together</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Moving While Hidden</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Using <code className="text-amber-300">GO</code> to walk through a door, gate or alley now reveals you, just as walking in a direction always has. If the way is blocked, you stay hidden</li>
                  <li><code className="text-amber-300">SNEAK</code> now works on alleys and similar places, as in <code className="text-amber-300">SNEAK ALLEY</code>, not just on directions. <code className="text-amber-300">STEAL ALLEY</code> still works too</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Getting Stuck</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Logging out or a server restart while stunned could leave you stunned forever, unable to do almost anything. Stuns no longer survive logging out, and anyone stuck this way is freed the next time they log in</li>
                  <li>Dying now clears any stun</li>
                  <li><code className="text-amber-300">DEPART</code> and <code className="text-amber-300">REPORT</code> now always work, whether you&rsquo;re dead, unconscious, stunned or in round time</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Round Time</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">RETREAT</code>, <code className="text-amber-300">ADVANCE</code> and <code className="text-amber-300">FLEE</code> could be used while still in round time. They now wait, like walking does, and tell you how long is left</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Looking Into Other Rooms</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Looking through a window, fence or peephole into another room only showed that room&rsquo;s description. You now see everything a <code className="text-amber-300">LOOK</code> there would show: the people and creatures present, items, weather and exits. For example, <code className="text-amber-300">LOOK FENCE</code> at the Cafe de la Paix in Fayd shows who&rsquo;s out on the street</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: What Others See</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When you ate or drank something with a special effect, only you saw what happened. Biting into a chocolate and spitting out a gem now shows to everyone in the room</li>
                  <li>The off-hand swing of a two-weapon attack now reads like the main hand, damage included: &ldquo;Trieste backstabs at a bog ooze. Hit! Massive damage.&rdquo;</li>
                  <li>A monster&rsquo;s dropped weapon read &ldquo;An a greatsword clatters to the ground.&rdquo; It now reads &ldquo;A greatsword clatters to the ground.&rdquo;</li>
                  <li>&ldquo;You see a dagger lies among the remains.&rdquo; now reads &ldquo;You see a dagger lying among the remains.&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance: Crescent Isle</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The lower muldragun spawn rate in v13.5.0 never actually took effect, because a second copy of the old values was overriding it. Muldraguns and bhulondags now really do appear less often, about a third as often as originally</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SHOWROOM</code> now shows a full <code className="text-amber-300">LOOK</code> of the target room (occupants, monsters, items, weather, exits), as <code className="text-amber-300">GMSCRIPT.DOC</code> describes, instead of only the name and description. This affects all of its roughly 520 uses in the scripts. Hidden and invisible players stay hidden</li>
                  <li>Monster group 107 is defined in both <code className="text-amber-300">MONSTERS.SCR</code> and <code className="text-amber-300">HAVEN.SCR</code>. <code className="text-amber-300">HAVEN.SCR</code> loads later, so its copy is the one used. Both are now 30/15/5; keep them identical. Before changing any spawn group, check every script file for other copies of it</li>
                  <li><code className="text-amber-300">ECHO OTHERS</code>, <code className="text-amber-300">ECHO ALL</code> and <code className="text-amber-300">GMMSG</code> in an item&rsquo;s <code className="text-amber-300">EAT</code> or <code className="text-amber-300">DRINK</code> script now reach the room and the GMs</li>
                  <li><code className="text-amber-300">SNEAK &lt;item&gt;</code> runs the item&rsquo;s <code className="text-amber-300">IFPREVERB STEAL</code> script, the verb the original alley items use for sneaking in. <code className="text-amber-300">GO</code> through a portal or scripted item un-hides the player before its scripts run, so their <code className="text-amber-300">ECHO OTHERS</code> lines are seen</li>
                  <li>Search tuning: a dark room with no light source gives the hider +20, outdoors from 7pm to 5am gives +10</li>
                  <li>The admin Monsters page showed item adjectives instead of monster adjectives (monster 95 appeared as &ldquo;amazing beetle&rdquo; instead of &ldquo;fire beetle&rdquo;). Fixed</li>
                  <li>The <code className="text-amber-300">*HONK*</code> alert for a queued treasure drop no longer reads &ldquo;got an a &hellip;&rdquo;</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v13.5.0 &mdash; October 6, 2026</h2>
            <p className="text-gray-400 mb-3">When you <code className="text-amber-300">REPORT</code> a problem, the Game Masters can now write back, and you&rsquo;ll see their reply the next time you log in. Hiding now works as it did in the original game: it takes 5 seconds of round time and can&rsquo;t be tried while you&rsquo;re still in round time, and neither can preparing a psionic discipline. Creatures that aren&rsquo;t made of flesh and bone no longer get gory death messages. Also: winter worgs are more vulnerable to fire, snowy caterpillars can be skinned, and Crescent Isle is a little less crowded.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Replies to Your Reports</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Game Masters can now reply to anything you send with <code className="text-amber-300">REPORT</code>. The next time you enter the game, you&rsquo;ll see what you reported and their reply, just after the room description</li>
                  <li>If you&rsquo;re already playing when they reply, it shows up right away</li>
                  <li>Each reply is shown once. If a GM changes a reply, you&rsquo;ll see the new version on your next login</li>
                  <li>Works the same whether you play in the browser or through telnet or SSH</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Hiding Takes Round Time</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">HIDE</code> now costs 5 seconds of round time, whether or not you find a hiding place. Haste from a spell or psionic power halves it</li>
                  <li>You can&rsquo;t try to hide while you&rsquo;re still in round time. You&rsquo;ll see <code className="text-amber-300">[Wait 4 seconds...]</code> instead</li>
                  <li>When you fail to hide, others in the room now see &ldquo;Rhys gropes around, trying to hide.&rdquo; instead of &ldquo;Rhys looks around nervously.&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Psionics During Round Time</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>You could prepare a discipline with <code className="text-amber-300">PSI</code> while still in round time. It now waits until your round time is over and tells you how long is left, like <code className="text-amber-300">[Wait 4 seconds...]</code>. Typing <code className="text-amber-300">PSI</code> by itself still lists your disciplines at any time</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Gory Deaths for Creatures Without Bodies</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Killing blows on slimes, elementals, constructs, and other creatures without a normal humanoid or animal body could describe ruptured organs, a lacerated liver, and similar deaths. These creatures now get the normal damage line instead</li>
                  <li>This applies to weapon kills (including off-hand weapons), elemental weapon criticals, and spell kills</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance: Winter Creatures and Crescent Isle</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Winter worgs now take extra damage from heat and only half damage from cold</li>
                  <li>Snowy caterpillars can now be skinned for a snow-white pelt. Their spine attack also no longer reads &ldquo;flings its spines spines&rdquo;</li>
                  <li>Muldraguns and bhulondags on Crescent Isle appear about half as often as before</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Player reports on the admin Logs page have a new <strong>Reply</strong> button. Under each report you can see the reply and whether the player has seen it yet. <strong>Edit Reply</strong> changes it (and the player sees it again), <strong>Remove</strong> deletes it. Replying doesn&rsquo;t mark the report Done; that&rsquo;s still separate. Replies are signed &ldquo;The Game Masters&rdquo;, so your account name isn&rsquo;t shown to players</li>
                  <li>Replies go to the character with the reporter&rsquo;s full name, and disappear with the report after 90 days if never seen</li>
                  <li><code className="text-amber-300">IMMUNITY 9</code> (susceptibility to death criticals) is now enforced. Any value below the default of 2 turns off the fancy death lines for that creature; most creatures that use it are set to <code className="text-amber-300">IMMUNITY 9 0</code>. The creature&rsquo;s own <code className="text-amber-300">TEXD</code> death text is still shown</li>
                  <li>Winter worg (<code className="text-amber-300">WINMON.SCR</code>, monster 44): added <code className="text-amber-300">IMMUNITY 3 3</code> and <code className="text-amber-300">IMMUNITY 5 1</code>. Snowy caterpillar (monster 92): added <code className="text-amber-300">SKINITEM 509</code> with <code className="text-amber-300">SKINADJ 1108</code></li>
                  <li>Monster group 107 (Crescent Isle) in <code className="text-amber-300">MONSTERS.SCR</code>: 100/50/10 &rarr; 50/25/5</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v13.4.0 &mdash; October 4, 2026</h2>
            <p className="text-gray-400 mb-3">Backstab is now a real skill: you need training in it, a puncture weapon, and a target with a back, and every successful backstab strikes that back. Potions can be poured together again to top them off or gamble on a mix, as in the original game. Locked chests turn up a little more often, a damaged weapon warns you before it breaks, and experienced skinners rarely ruin a corpse. Also: winter spawns in the Dark Keep are back to normal, and you can take out items that were placed in a room&rsquo;s containers.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Backstab Requires Training</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">BACKSTAB</code> used to work for anyone hidden with a dagger or rapier. You now need training in the Backstab skill, and Stealth is required before you can train it</li>
                  <li>You still need to be hidden and holding a puncture weapon. If you fight with two weapons and have Two Weapons training, a dagger or rapier in your off hand works too, and your main weapon follows up with a normal swing</li>
                  <li>Your chance to hit comes from your weapon skill, as with any attack. Every hit lands on the target&rsquo;s back for full damage, and each level of Backstab adds to that damage</li>
                  <li>You close in on the target as part of the strike, so you don&rsquo;t need to <code className="text-amber-300">ADVANCE</code> first</li>
                  <li>Creatures with no back, such as snakes, slimes, mists, and some insects, can&rsquo;t be backstabbed</li>
                  <li>A backstab that can&rsquo;t go ahead (wrong target, no back, still in round time) now leaves you hidden. Before, it revealed you anyway</li>
                  <li>The Weaponmaster&rsquo;s yard in Kragenholm trains both Stealth and Backstab, and you don&rsquo;t have to join a guild to use it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Pouring Potions Together</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">POUR</code> into a container that already holds liquid now mixes the two instead of refusing</li>
                  <li>The same kind of potion combines into more sips, though the mixture changes color. Water or ale simply tops off water or ale</li>
                  <li>Two different potions also combine into more sips, but what you end up with is a gamble: usually one of the two original potions, sometimes a completely different potion, a Body Destruction potion, or a useless liquid. Occasionally the mixture explodes and destroys the container</li>
                  <li>Mixing water or ale into a potion dilutes it, and the magic is lost</li>
                  <li>A container holds 12 sips. Pour in more than that and the extra spills away</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Improved: Damaged Weapon Warning</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Wielding a damaged weapon now warns you: &ldquo;Your steel broadsword is damaged, you risk it being destroyed if you continue using it!&rdquo; Another weapon clash will break it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Improved: Enchanted Item Names</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Enchantment I, II, and III spells now put their word first, so you get &ldquo;an ensorcelled randar broadsword&rdquo; rather than &ldquo;a randar ensorcelled broadsword&rdquo;. Items enchanted before this release keep their current names</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Advancing on Something Already Advancing on You</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>After you <code className="text-amber-300">ADVANCE</code>d on a creature, it could still announce &ldquo;advances towards you&rdquo; a moment later. Once you&rsquo;ve closed in, it now just fights you</li>
                  <li><code className="text-amber-300">ADVANCE</code> on a creature or player that has already closed in on you now tells you &ldquo;You are already engaging&rdquo; them instead of advancing a second time</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Taking Items Out of Room Containers</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Items placed in a room&rsquo;s cabinet, chest, or other container by the room itself showed up when you looked inside, but <code className="text-amber-300">GET</code> claimed &ldquo;You don&rsquo;t see that in there.&rdquo; Now you can take them, one at a time or all at once</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance: Skinning, Treasure, and the Dark Keep</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Expert skinners ruin far fewer corpses. With enough Sagecraft and Wood Lore, a skin now fails about 1 time in 100 rather than 1 in 20. Beginners&rsquo; chances are unchanged</li>
                  <li>When a creature drops an item, a locked chest turns up a little more often (about 1 in 5 item drops instead of about 1 in 7). Armor drops are a little rarer to make room</li>
                  <li>The last release cut the Dark Keep&rsquo;s winter spawns too far, so it was much quieter than in other seasons. Winter now spawns at the same rate as the rest of the year</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New <code className="text-amber-300">ADJCVT &lt;digit&gt; &lt;value&gt;</code> stores an adjective&rsquo;s word in <code className="text-amber-300">%0</code>&ndash;<code className="text-amber-300">%9</code>, where <code className="text-amber-300">STRCVT</code> would store the number. The value can be a number or a variable (<code className="text-amber-300">ITEMADJ3</code>, <code className="text-amber-300">ITEMPARAM1</code>...). It treats any value as an adjective number, so use it only on values that really are adjectives. 0 or an unknown number gives an empty string</li>
                  <li><code className="text-amber-300">%0</code>&ndash;<code className="text-amber-300">%9</code> are one shared set: <code className="text-amber-300">STRCVT</code>, <code className="text-amber-300">ADJCVT</code>, <code className="text-amber-300">STRCPY</code>, and <code className="text-amber-300">STRCAT</code> all write the same ten slots, so reusing a digit replaces what was there. The slots start empty each time a script runs and after a <code className="text-amber-300">PLREVENT</code> delay</li>
                  <li>New read-only variables <code className="text-amber-300">ITEMPARAM1</code>&ndash;<code className="text-amber-300">ITEMPARAM3</code> give the current item&rsquo;s PARAMETER1&ndash;3 values. These belong to the item definition, so <code className="text-amber-300">EQUAL ITEMPARAM1 ...</code> does nothing</li>
                  <li><code className="text-amber-300">NEWPUT</code> now accepts variables for the item number and every <code className="text-amber-300">ADJ</code>/<code className="text-amber-300">VAL</code> value, so a container&rsquo;s PUT script can store a copy of what was put in: <code className="text-amber-300">NEWPUT 0 ARCHNUM ADJ1=ITEMADJ1 ADJ2=ITEMADJ2 ADJ3=ITEMADJ3 VAL1=0</code>. The first number is the container&rsquo;s item tag in the room, not <code className="text-amber-300">-1</code></li>
                  <li><code className="text-amber-300">IFIN &lt;tag&gt; &lt;item # or variable&gt;</code> checks both what players have put in a container and what scripts placed there. It doesn&rsquo;t yet set the &ldquo;current item&rdquo; as GMSCRIPT.DOC describes</li>
                  <li>Backstab (skill 2) now requires Stealth (33) to train. Creatures defined only with <code className="text-amber-300">PART</code> lines need <code className="text-amber-300">PART 2</code> (back) to be backstabbed; <code className="text-amber-300">HUMAN</code>, <code className="text-amber-300">ANIMAL</code>, and <code className="text-amber-300">AVINE</code> creatures always have one</li>
                  <li>Monster group 47 (Dark Keep) in <code className="text-amber-300">WINOUT.SCR</code>: 15/15/11 &rarr; 40/40/30, matching the other three seasons</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v13.3.0 &mdash; September 30, 2026</h2>
            <p className="text-gray-400 mb-3">Ming K&rsquo;Tuk&rsquo;s elkyri door works on every visit now, not just the first: a door the dragon had shut again no longer answers your knock with &ldquo;The door is open, fool!&rdquo; while staying firmly closed. The Dark Keep no longer sends a horde at you as soon as winter arrives, while the undead of the Fayd cemetery rise more often. Walking out of the Golden Chalice saloon no longer claims you can&rsquo;t go that way, and GMs get a friendlier <code className="text-amber-300">@editem</code>.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Ming K&rsquo;Tuk&rsquo;s Door Stuck Shut After Its First Opening</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Once the heavy elkyri door in the Deep Realms had swung shut again at noon or midnight, knocking on it made the dragon face insist &ldquo;The door is open, fool! Stop knocking and go in!&rdquo; &mdash; but the door stayed closed, no riddle was given, and the way was blocked until the server restarted</li>
                  <li>A door that has been shut and locked now counts as closed, so knocking gives you a riddle again and the right answer opens it, however many times it has closed before</li>
                  <li>The same fix applies to any door or container in the world whose script checks whether it&rsquo;s closed, locked, or unlocked. A few that could never respond correctly before now do</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance: The Dark Keep in Winter</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>In winter, every creature type inside the Dark Keep appeared on every spawn check, so a fresh wave arrived before you could finish the last one &mdash; a problem dating back to the original winter data, not something new. Winter spawns in the keep are now in line with the rest of the game</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance: More Undead in the Fayd Cemetery</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>You could walk every row of the cemetery for minutes and meet only a skeleton or two. Skeletons, zombies, ghouls, lesser wights, and phantom caretakers now rise several times as often, in every season. The cemetery holds no more of them at once than before</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: &ldquo;You can&rsquo;t go that way&rdquo; Leaving the Saloon</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Going <code className="text-amber-300">OUT</code> through the swinging doors of the Golden Chalice saloon took you to the bazaar and then also told you &ldquo;You can&rsquo;t go that way.&rdquo; You now simply step out into the bazaar</li>
                  <li>People left in the saloon now see you go out through the swinging doors; before, that message appeared out in the bazaar instead</li>
                  <li>This applies to any exit whose room script moves the whole group through it, including <code className="text-amber-300">ASCEND</code> and <code className="text-amber-300">DESCEND</code></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@editem</code> no longer refuses when several items match. It edits the <strong>last</strong> matching item in inventory (normally the one most recently picked up) and lists every match with a <code className="text-amber-300">*</code> beside the one it changed. If nothing in inventory matches, it uses the last wielded, worn, or container match</li>
                  <li><code className="text-amber-300">@editem</code> and <code className="text-amber-300">@iexamine</code> accept adjectives in any order and by prefix, so <code className="text-amber-300">@edit steel rapier tail polished to a high sheen</code> or <code className="text-amber-300">@iexamine pol rap</code> finds &ldquo;a polished steel rapier&rdquo;</li>
                  <li><code className="text-amber-300">IFITEM &lt;ref&gt; CLOSED</code> is now true for a locked item, and <code className="text-amber-300">IFITEM &lt;ref&gt; UNLOCKED</code> is true for anything that isn&rsquo;t locked, so open/closed and locked/unlocked can be tested independently as the original scripts do (e.g. <code className="text-amber-300">NEWCITY.SCR</code> nests <code className="text-amber-300">CLOSED</code> around <code className="text-amber-300">LOCKED</code>)</li>
                  <li>Script <code className="text-amber-300">CLOSE</code> no longer unlocks an item that&rsquo;s already locked, and script <code className="text-amber-300">UNLOCK</code> leaves the item closed, as the player <code className="text-amber-300">UNLOCK</code> command does. Previously a script-unlocked door could be walked through without being opened</li>
                  <li>A <code className="text-amber-300">MOVEGROUP</code> in an <code className="text-amber-300">IFPREVERB</code> on a direction or <code className="text-amber-300">ASCEND</code>/<code className="text-amber-300">DESCEND</code> now always ends the command, with pre-move echoes sent to the room being left</li>
                  <li>Monster group 47 (Dark Keep) in <code className="text-amber-300">WINOUT.SCR</code>: 400/400/300 &rarr; 15/15/11. Monster group 4 (Fayd cemetery, all five Fayd files): skeleton/zombie 10, ghoul 6, wight 4, caretaker 6</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v13.2.0 &mdash; September 29, 2026</h2>
            <p className="text-gray-400 mb-3">First and most important: the server no longer throws everyone out of the game every minute or so. A crash introduced with the last release took the whole server down whenever a monster wandered, and the server itself now shrugs off that kind of failure instead of disconnecting every player at once. Beyond that, fighting with two weapons finally lands proper critical hits on a stunned or fallen foe, the sharkhors along the Inner Sea turn up more often, and wolf spiders now make their home on the forested hilltop of Nyraine &mdash; which means the spider fangs one of the fold&rsquo;s quests asks for can finally be found.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Everyone Disconnected Every 15 to 60 Seconds</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Shortly after the last update, every player was being dropped from the game at the same moment, over and over. The cause was the new &ldquo;a monster has appeared&rdquo; announcement: under some server setups it could crash the whole game the moment any creature anywhere wandered from one room to another. That can no longer happen</li>
                  <li>More broadly, if something goes wrong while monsters are acting or a timed room event is firing, the server now logs the problem and carries on instead of shutting down and disconnecting everyone</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Off-Hand Attacks Never Scored Critical Hits</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>With two weapons, your off-hand swing always reported a plain &ldquo;Hit!&rdquo; and dealt ordinary damage &mdash; even on a natural 96 or better, and even against a creature your main hand had just knocked off its feet or stunned</li>
                  <li>The off hand now follows the same rule as the main hand: a roll of 96+, or any hit on a stunned or knocked-down target, is an <strong>Excellent Hit</strong> (or <strong>Devastating Critical</strong>) with the bonus damage to match, and onlookers see it too</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Wolf Spiders in Nyraine</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Wolf spiders now hunt the hilltop firs, poplars, and meadow at the edge of the Nyraine forest, in every season</li>
                  <li>They&rsquo;re the only creature whose fangs can be skinned as <strong>spider fangs</strong> &mdash; until now wolf spiders never appeared in the world on their own, so the fold&rsquo;s quest that asks for spider fangs couldn&rsquo;t be completed without a GM&rsquo;s help</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance: More Sharkhors Along the Inner Sea</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Sharkhors and sharkhor priests on the slippery rocks of the Inner Sea were appearing too rarely to be worth the trip. They now turn up about half again as often, in every season</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Nyraine Pond Was Empty in Spring</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The pond in the Nyraine forest had its usual creatures in summer, autumn, and winter, but none at all in spring. It now matches the other seasons</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Items can now listen for speech: an <code className="text-amber-300">IFSAY</code> block on an item a player is wielding, wearing, or carrying fires when they say the phrase, with that item as the script&rsquo;s item (so <code className="text-amber-300">ITEMVAL</code>, <code className="text-amber-300">ITEMBIT</code>, and <code className="text-amber-300">IFITEM -1 WORN</code> all work). Previously only rooms could respond to speech, so original items with spoken triggers never reacted</li>
                  <li>When something a player says or pays for moves them (<code className="text-amber-300">MOVE</code> from an <code className="text-amber-300">IFSAY</code> or <code className="text-amber-300">PAY</code> script), the script&rsquo;s own echoes now go to the right place: lines echoed before the <code className="text-amber-300">MOVE</code> are seen in the room they left, and lines after an <code className="text-amber-300">AFFECT</code> to the destination are seen where they arrive. The generic &ldquo;leaves&rdquo;/&ldquo;arrives&rdquo; lines are used only when the script doesn&rsquo;t supply its own</li>
                  <li><code className="text-amber-300">MOVE</code> now ignores a room number that doesn&rsquo;t exist instead of stranding the player in it &mdash; useful when the destination comes from an item value a GM sets</li>
                  <li>Nyraine&rsquo;s hilltop rooms 1953&ndash;1955 use the new monster group 122 (<code className="text-amber-300">MLIST 122 94 10 3</code>)</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v13.1.0 &mdash; September 26, 2026</h2>
            <p className="text-gray-400 mb-3">This release is about knowing what&rsquo;s in the room with you and getting a fair chance to react. Hostile creatures now wait a moment before closing to melee when you walk in, so a traveler moving at a normal pace can pass through without being pinned down by every creature that happens to be there. Players with <code className="text-amber-300">BATTLEBRIEF</code> on were never told when a monster appeared, wandered in, or wandered off &mdash; that&rsquo;s fixed, and a creature summoned by a script is now announced to everyone, including whoever set it off. Monsters also no longer notice or go after invisible players. And for anyone who has stood at the elkyri door in the Deep Realms giving the right answer to no effect: the door opens now.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Monsters Give You a Moment Before Advancing</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A hostile creature used to advance on you the instant you entered its room &mdash; often before you&rsquo;d even seen the room description or the exits. It now waits 3 seconds after you arrive, long enough to read the room and keep moving</li>
                  <li>The same 3-second wait applies when a creature already in the room first notices you</li>
                  <li>Leaving a room and coming back no longer triggers an instant advance left over from your earlier visit</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Monsters Sometimes Appeared Without Any Message</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>With <code className="text-amber-300">BATTLEBRIEF</code> on, you never saw a monster appear, wander in, or wander off. <code className="text-amber-300">BATTLEBRIEF</code> now does only what the manual describes &mdash; it hides creatures&rsquo; flavor actions and trims combat scroll &mdash; and monsters arriving or leaving are always shown</li>
                  <li>When a room or item script summons a creature, the player whose action caused it now sees it appear too &mdash; before, only everyone else in the room did</li>
                  <li>A creature summoned while the player who triggered it is hidden or invisible is still announced to the whole room</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Monsters Could Go After Invisible Players</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Hostile creatures could notice and advance on a player who was invisible or in Phantom Form. Monsters now never pick a hidden, invisible, or Phantom Form player as a target, and a creature whose target vanishes that way gives up on them</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: The Elkyri Door Riddle</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Answering the draconic door&rsquo;s riddle correctly announced that the doors swing open, but the door stayed shut. It now actually unlocks and opens</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Stray &ldquo;%b&rdquo; in Item Messages</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Putting things into certain items &mdash; the mortar, a few garments, the hole in the clouds &mdash; showed a literal &ldquo;%b&rdquo; where the item&rsquo;s name belonged (&ldquo;You place a dried herb into %b&rdquo;). The name now appears</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM &amp; Scripting Notes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Script text now supports <code className="text-amber-300">%b</code>/<code className="text-amber-300">%B</code>: in an <code className="text-amber-300">IFPREVERB2 PUT</code> block, <code className="text-amber-300">%a</code> is the item being put in and <code className="text-amber-300">%b</code> is the item that owns the script (the container)</li>
                  <li><code className="text-amber-300">IFVAR ITEMFLAG&lt;name&gt;</code> works with any item flag, not just DYE and SKIN &mdash; e.g. <code className="text-amber-300">ITEMFLAGCRAFTABLE</code>, <code className="text-amber-300">ITEMFLAGDYEABLE</code>, <code className="text-amber-300">ITEMFLAGLIGHTABLE</code></li>
                  <li>Newly forged weapons, armor, and shields now store their sell value in <code className="text-amber-300">CraftedValue</code> (shown by <code className="text-amber-300">@iex</code>) instead of Val1, like every other crafted item. Items forged earlier keep their Val1 value and sell for exactly what they did before</li>
                  <li>Script macros no longer drop steps like <code className="text-amber-300">UNLOCK</code> and <code className="text-amber-300">OPEN</code> &mdash; the cause of the stuck elkyri door</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v13.0.0 &mdash; September 24, 2026</h2>
            <p className="text-gray-400 mb-3">A major addition: regional currencies. The original game defined its own money for the far-flung regions &mdash; kragenmarks in Kragenholm and the Deep Realms, shards in Idemmu Ag and Salicae, darktars in Ilzar &mdash; but until now nothing actually used them, so every shop, bank, and healer in those regions charged and paid gold, silver, and copper. Monsters there now carry the local currency, and the local merchants, banks, and physicians deal in it. Alongside that, the Legerdemain skill finally does what it says: appraising items, filching, picking pockets, and shoplifting are all live. Skinning now depends on Sagecraft and Wood Lore the way the manual always described, being stunned actually stops you from doing things, and running out of flight while over open sky now drops you to the ground instead of leaving you stranded in mid-air.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Regional Currencies</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Kragenholm and the Deep Realms use <strong>kragenmarks</strong> (12 to the gold crown), Idemmu Ag and Salicae use <strong>shards</strong> (3 to the crown), and Ilzar uses <strong>darktars</strong> (100 to the crown)</li>
                  <li>Monsters in those regions carry the local money &mdash; always in Ilzar, most of the time in the Deep Realms and Idemmu Ag, exactly as the original region definitions set it. A creature decides once what it&rsquo;s carrying, so its dropped coins, the coins in any chest it leaves, a <code className="text-amber-300">SEARCH</code> of its corpse, and a successful <code className="text-amber-300">ROB</code> all pay in the same currency</li>
                  <li>Shops in those regions sell at their posted local prices and pay local money for anything you <code className="text-amber-300">SELL</code>; <code className="text-amber-300">APPRAISE</code> quotes in it too. Banks there keep a separate account in their own currency (<code className="text-amber-300">DEPOSIT 50</code>, <code className="text-amber-300">WITHDRAW 50</code>, <code className="text-amber-300">BALANCE</code>), and physicians charge in it</li>
                  <li><code className="text-amber-300">GET</code>, <code className="text-amber-300">DROP</code>, <code className="text-amber-300">GIVE</code>, and <code className="text-amber-300">SPLIT</code> all work with regional coins &mdash; e.g. <code className="text-amber-300">GIVE 20 KRAGENMARKS TO ARIS</code> or <code className="text-amber-300">SPLIT 90 SHARDS</code></li>
                  <li><code className="text-amber-300">WEALTH</code> now lists only what you&rsquo;re actually carrying: one line for your crowns, shillings, and pennies (leaving out any you have none of), then one line for each regional currency you hold</li>
                  <li>There&rsquo;s no money changer &mdash; the original game never had one. Money earned in a region is spent in that region</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Legerdemain &mdash; Appraise, Filch, Pickpocket, and Shoplift</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">APPRAISE &lt;item&gt;</code> away from a merchant now gives your own estimate of what a merchant would pay. It&rsquo;s within 40% at level 1, tightening by 10% per level, and exact from level 5. Appraising the same item again gives the same answer</li>
                  <li><code className="text-amber-300">FILCH</code> (or <code className="text-amber-300">STEAL</code>) <code className="text-amber-300">&lt;item&gt;</code> picks something up off the ground without anyone seeing you do it. If the attempt fails you still get the item, but everyone sees you pick it up &mdash; or sees &ldquo;something&rdquo; pick it up, if you&rsquo;re invisible</li>
                  <li><code className="text-amber-300">ROB</code> or <code className="text-amber-300">PICKPOCKET</code> (shortest form <code className="text-amber-300">PICKP</code> &mdash; <code className="text-amber-300">PICK</code> is still lockpicking) <code className="text-amber-300">&lt;player or creature&gt;</code> lifts coins from their purse. A player who notices only feels a tug on their coin purse, never who did it. <code className="text-amber-300">ROB</code> or <code className="text-amber-300">STEAL</code> with no target, in a shop, lifts coins from the till &mdash; up to one gold crown&rsquo;s worth per skill level</li>
                  <li>Your odds improve with Agility, Quickness, and skill, at night, in an unlit dark room, and while invisible; a player target&rsquo;s Perception works against you. Every attempt shows your chance and roll, is capped at 95%, and costs 5 seconds of round time (halved by Haste)</li>
                  <li>Each player, creature, or shop can only be robbed once per game day, and a successful rob earns 50 experience per Legerdemain level</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Skinning Now Uses Sagecraft and Wood Lore</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SKIN</code> never checked any skill at all &mdash; anyone could do it and it never failed. It now requires Sagecraft or Wood Lore, as the manual describes, and can fail; a failed attempt ruins the corpse</li>
                  <li>Both skills raise your odds of success, and higher Sagecraft can salvage a second or even third specimen from the same creature</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Being Stunned Actually Stops You</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A stunned player could still <code className="text-amber-300">ADVANCE</code>, <code className="text-amber-300">RETREAT</code>, <code className="text-amber-300">FLEE</code>, and even walk out of the room. Now no physical action works until the stun wears off &mdash; you can still look around, check your status, talk, and use telepathy</li>
                  <li>The psychic shock from losing a summoned creature is now a real stun rather than just a round-time delay</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance: Bows and Crossbows Hold Up Better in a Weapon Clash</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Light missile weapons were damaged by almost every weapon clash, often before their owners even reached a hunting ground. Bows, crossbows, slings, and blowguns now get a large bonus to clash resistance</li>
                  <li>They get an extra bonus if made from mirmach, oak, rosewood, or uquart, and +10/+20/+30 when enchanted, ensorcelled, or eldritch &mdash; including crafted bows whose enchantment never showed in their name</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Combat Tweaks</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A creature that&rsquo;s already on the ground &mdash; knocked down, asleep, or still getting up &mdash; can&rsquo;t be knocked down again until it&rsquo;s back on its feet; the critical hit stuns it instead. The same goes for players, who must be standing to be knocked down</li>
                  <li><code className="text-amber-300">ADVANCE</code> on a creature that another creature is guarding now runs into the guard, and you advance on the guard instead &mdash; matching how <code className="text-amber-300">ATTACK</code> already worked</li>
                  <li>Earth Wave&rsquo;s knockdown now lasts as long as its stun, instead of the creature being back up within a few seconds</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Stranded in the Sky When Flight Ran Out</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>If a Fly spell ran out &mdash; including while you were logged out &mdash; or you let go of psionic Flight, or had Fly dispelled while over open sky, you were left &ldquo;standing&rdquo; in mid-air, unable to <code className="text-amber-300">DESCEND</code> and with no way down. You now fall to the ground below and take some crushing damage (never enough to kill you)</li>
                  <li>Drakin, who fly on their own wings, no longer get grounded when a Fly spell on them runs out, and anyone who can still fly is put back in the air if they log in over open sky</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Mushroom Wine and Stew at the Drunken Murg</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The tavern in Kragenholm advertised mushroom wine and mushroom stew, but <code className="text-amber-300">BUY MUSHROOM WINE</code> said it wasn&rsquo;t for sale &mdash; the items were stocked under a different name. They now sell as advertised</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: GM Tools for Regional Money</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@set</code> / <code className="text-amber-300">@setp</code> accept any currency name for a player&rsquo;s purse (<code className="text-amber-300">@set kragenmarks 50</code>) and <code className="text-amber-300">bank</code> + the name for their bank account (<code className="text-amber-300">@set bankshards 20</code>), plus the new <code className="text-amber-300">bankgold</code>/<code className="text-amber-300">banksilver</code>/<code className="text-amber-300">bankcopper</code>. <code className="text-amber-300">@peek</code> reads them, and <code className="text-amber-300">@qstat</code>, <code className="text-amber-300">@edpl</code>, and the admin panel show them</li>
                  <li><code className="text-amber-300">@rdata</code> now shows a room&rsquo;s region and which currency it uses</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.14.0 &mdash; September 23, 2026</h2>
            <p className="text-gray-400 mb-3">Today&rsquo;s headline is a real progression bug: several non-combat sources of experience (crafting, lockpicking, first aid) added XP directly without ever checking for a level-up themselves, relying on some later action to notice a level threshold had been crossed. But the two most common such actions &mdash; <code className="text-amber-300">STATUS</code> and <code className="text-amber-300">EXP</code> &mdash; quietly advanced a character&rsquo;s level to match without granting any of the level-up bonus, and once that happened it could never self-correct, leaving Body Points/Fatigue/Mana/Psi stuck at their starting values no matter how many levels followed. A related formula bug meant Mana was also being padded by Willpower on top of Empathy at every level and regen tick; it&rsquo;s now Empathy alone, matching the manual. Also fixed: a stunned player could stay stunned for up to a full minute instead of the intended few seconds, <code className="text-amber-300">Divine Blessing</code> couldn&rsquo;t be cast on a summoned or controlled creature (the same gap <code className="text-amber-300">Haste</code>/<code className="text-amber-300">Strength</code>/<code className="text-amber-300">Agility</code>/<code className="text-amber-300">Mystic Armor</code> had before last release), and turquoise was quietly worthless to sell no matter its quality.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Body Points, Fatigue, Mana, and Psi Could Stop Growing With Level</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Several non-combat experience sources (crafting, lockpicking, healing/first aid) added XP straight to a character&rsquo;s total without ever triggering a level-up check, leaving it to whatever happened next to notice. But checking <code className="text-amber-300">STATUS</code> or <code className="text-amber-300">EXP</code> before your next kill silently synced your level to match your experience with zero stat bonus granted &mdash; and because the next real check saw your level already &ldquo;caught up,&rdquo; the missed bonus could never be recovered on its own. A character who leveled this way could be stuck at their starting Body Points/Fatigue/Mana/Psi indefinitely</li>
                  <li>Fixed at the source: the level-up bonus is now applied for every level actually gained, no matter which code path is the one that notices the change &mdash; including a big multi-level jump from a single large experience award, which now grants every level&rsquo;s worth of bonus instead of just one</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Mana Wrongly Scaled With Willpower</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Both the per-level Mana bonus and passive Mana regeneration were factoring in Willpower alongside Empathy. Willpower governs Psi, not Mana &mdash; Mana growth and regen are now based on Empathy alone</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Player Stuns Could Drag On for Up to a Minute</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A melee crit&rsquo;s stun is only meant to last 3&ndash;6 seconds, and always has for monsters &mdash; but a stunned player&rsquo;s flag was only ever cleared by the once-a-minute background regen tick, so it could visibly pin a player for up to a full minute (averaging around 30 seconds) after it should have worn off. It now clears the instant your next command is processed, as soon as it&rsquo;s actually expired</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Divine Blessing Couldn&rsquo;t Target a Summoned or Controlled Creature</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">Divine Blessing</code> still used old player-only targeting logic, so casting it on your own caretaker or another player&rsquo;s pet failed with &ldquo;you don&rsquo;t see it here&rdquo; &mdash; the same gap <code className="text-amber-300">Haste</code>/<code className="text-amber-300">Strength</code>/<code className="text-amber-300">Agility</code>/<code className="text-amber-300">Mystic Armor</code> had before last release&rsquo;s fix. It now recognizes a summoned/controlled creature by name and grants it the same combat bonus for a minute</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Turquoise Always Sold for 1 Copper</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Turquoise was missing entirely from the gem valuation table, so selling or appraising it to a merchant fell through to a generic near-zero fallback regardless of quality or size. It now has a proper base value like every other gem</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.13.0 &mdash; September 21, 2026</h2>
            <p className="text-gray-400 mb-3">A big batch driven almost entirely by player reports about summoned and controlled creatures. Commanding one to <code className="text-amber-300">ATTACK</code> used to permanently strip its guard/follow duty instead of just pausing it, its kills paid the summoner zero experience, and none of <code className="text-amber-300">Haste</code>, <code className="text-amber-300">Strength</code>, <code className="text-amber-300">Agility</code>, <code className="text-amber-300">Mystic Armor</code>, or the Globe of Protection family actually took effect on it despite the spell reporting success &mdash; all four traced back to the same root cause, a buff being written to a throwaway copy of the creature instead of the real one. Monster pacing got two genuine fixes too: a hostile monster now waits a beat (1&ndash;2 seconds) after first spotting you before it advances, instead of jumping a player who&rsquo;s just passing through a room, and a knocked-down creature now stays down long enough for a follow-up hit to actually land the automatic critical it&rsquo;s supposed to grant, instead of scrambling back up almost instantly. Also fixed: <code className="text-amber-300">RUB</code>/<code className="text-amber-300">TAP</code>/<code className="text-amber-300">CONCENTRATE</code> could target an unworn spare copy of an item instead of the one you&rsquo;re actually wearing, silently no-opping any script gated on it being equipped; <code className="text-amber-300">REPAIR</code> only ever recognized Weaponsmithing at a forge, so a Wood Lore crafter could never repair the bows they themselves made; and a scripting-engine bug was quietly leaking Fayd&rsquo;s &ldquo;Day of Rebellion&rdquo; region&rsquo;s ambient war echoes into unrelated rooms clear across the map. On the lighter side: commands can now be chained on one line with <code className="text-amber-300">;</code> like a MUD client, sheep can be sheared for wool without killing them, and yes &mdash; <code className="text-amber-300">CURSE ME</code> does what you remember.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Summoned &amp; Controlled Creatures &mdash; Guard Duty, Kill XP, and Buffs</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">COMMAND ATTACK</code> deliberately stops a creature from following you while it fights (so a room move can&rsquo;t yank it off a live target), but nothing ever resumed that duty afterward &mdash; a creature commanded to attack even once was permanently detached from guarding and following you. It now automatically resumes guarding/following as soon as its fight ends</li>
                  <li>A kill by your summoned or controlled creature only ever sent you a flavor-text notice (&ldquo;Your skeleton has slain a goblin!&rdquo;) with zero actual reward. It now runs the same experience/loot/treasure/level-up pipeline a normal kill does</li>
                  <li><code className="text-amber-300">Haste</code>, <code className="text-amber-300">Strength I/II/III</code>, <code className="text-amber-300">Agility I/II/III</code>, <code className="text-amber-300">Mystic Armor</code>, and the Globe of Protection/Mass Protection/Spectral Shield/Ride the Lightning family all reported a successful cast on a summoned/controlled creature but never actually applied &mdash; the write was silently landing on a temporary snapshot instead of the creature the game actually simulates. All five now take effect for real</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Monsters Jumped Players Instantly, and Knockdowns Ended Too Fast</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A hostile monster used to lock onto and advance on a player the very first moment it noticed them &mdash; often within a second or two of just walking through a room. It now waits a randomized 1&ndash;2 seconds after first spotting someone before actually closing in, giving players passing through a beat to keep moving</li>
                  <li>A monster guarded by another creature or a player using Combat Maneuvering&rsquo;s <code className="text-amber-300">GUARD</code> already couldn&rsquo;t be approached &mdash; hostile monsters now respect that too, announcing that they tried to advance but were blocked, instead of aggroing the guarded player anyway</li>
                  <li>A knocked-down creature used to recover on its own very next action tick, which could be faster than a player&rsquo;s follow-up swing &mdash; so the &ldquo;any hit against a downed target is an automatic critical&rdquo; bonus (added last release) rarely had a real target to apply to. Knockdown now lasts a proper 3&ndash;6 second window, the same way Stun already does</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: RUB/TAP/CONCENTRATE Could Grab the Wrong Copy of an Item</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>If you were carrying a second, unworn copy of an item (e.g. a spare amulet next to the one you&rsquo;re wearing), <code className="text-amber-300">RUB</code>/<code className="text-amber-300">TAP</code>/<code className="text-amber-300">CONCENTRATE</code> and similar verbs always matched the unworn one first. Since most such effects are scripted to only work while the item is actually equipped, this silently did nothing. Worn and wielded items are now checked before plain inventory</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: REPAIR Excluded Wood Lore Crafters</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">REPAIR</code> only ever checked for a forge and Weaponsmithing skill, so a Wood Lore crafter could never repair a damaged bow or other wooden weapon &mdash; not even one they crafted themselves. It now recognizes Wood Lore at a fletcher&rsquo;s workshop for wood-substance weapons, the same split <code className="text-amber-300">CRAFT</code>/<code className="text-amber-300">WORK</code> already use</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: A Scripting Bug Leaked Ambient Echoes Into the Wrong Rooms</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The script interpreter&rsquo;s <code className="text-amber-300">RANDOM</code> command silently dropped its optional offset argument, which several original scripts rely on to shift a roll into an absolute range (e.g. picking a specific room number). Fayd&rsquo;s &ldquo;Day of Rebellion&rdquo; region script used this to pick one of its own war-torn rooms to echo ambient text into &mdash; with the offset dropped, the roll landed as a tiny 1&ndash;24 value instead, and any unrelated room that happened to share that number (a report traced it to the Foundry) received Fayd&rsquo;s rebellion-era ambient echoes out of nowhere. Fixed at the source, so every script depending on this pattern is corrected</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Chain Commands on One Line with &ldquo;;&rdquo;</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Like most MUD clients, multiple commands can now be stacked in a single line separated by <code className="text-amber-300">;</code> &mdash; <code className="text-amber-300">retreat; go east</code> or just <code className="text-amber-300">ret;e</code>. Quoted speech and <code className="text-amber-300">SAY</code> are exempt, since a semicolon there is just punctuation, not a separator</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Sheep Can Be Sheared Without Killing Them</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">GET</code> on a live sheep attempts to catch and clip it for wool instead of just refusing &mdash; a Dyeing/Weaving skill check against an awake sheep (miss and it dodges, badly miss and it bites back), or a guaranteed clip against one put to sleep with the Slumber spell. A dead sheep&rsquo;s wool is ruined; skin it for a pelt instead</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Also Today</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">CURSE ME</code> is back &mdash; a private &ldquo;Having a bad day?&rdquo; only you ever see</li>
                  <li>Wolflings must unwield any weapon and shield before <code className="text-amber-300">TRANSFORM</code>-ing into wolf form, instead of transforming with them still equipped</li>
                  <li>GM command <code className="text-amber-300">@lwho</code> now shows each online character&rsquo;s account/login name alongside their character name</li>
                  <li>A container script&rsquo;s <code className="text-amber-300">IFIN</code> check now sees items a player has actually put into a room container at runtime, not just a script&rsquo;s own starting contents</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.12.0 &mdash; September 19, 2026</h2>
            <p className="text-gray-400 mb-3">A big one today. The headline is a real combat-mechanics addition: a stunned or knocked-down target &mdash; player or monster &mdash; is now defenseless, and any successful hit against one is an automatic critical, not just a lucky roll. Player stuns and knockdowns are a genuinely new mechanic as part of this; monsters have always been able to stagger you, but nothing ever actually happened when they did. <code className="text-amber-300">FLEE</code> also got a serious overhaul: it never learned about the newer <code className="text-amber-300">ADVANCE</code>/<code className="text-amber-300">RETREAT</code> system, so it could leave other attackers still locked onto you even after a &ldquo;successful&rdquo; escape, and it wrongly refused to work at all unless you&rsquo;d already landed a hit. Three new player conveniences: <code className="text-amber-300">SAYTO</code> for addressing one person publicly, <code className="text-amber-300">WRITE</code>/<code className="text-amber-300">READ</code> for leaving notes on writable items, and <code className="text-amber-300">INVENTORY</code> now accepts a search term. On the bug side: missile ammo bundles are finally tracked as real stacks instead of behaving like a single unit no matter how many you&rsquo;re carrying, a subtle bug could silently drop the message and effects of certain scripted room arrivals, and several item messages had an awkward doubled word like &ldquo;retrieve your some steel.&rdquo;</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Automatic Critical Hits Against Stunned or Knocked-Down Targets</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A stunned or knocked-down opponent can&rsquo;t defend itself, so any successful hit against one now lands as an excellent/critical hit automatically &mdash; not just when the attack roll itself happens to be a natural 96 or better. This applies both ways: players benefit from it against staggered monsters, and monsters benefit from it against a staggered player</li>
                  <li>Player stuns and knockdowns are new: an excellent hit against a healthy, standing player now has a chance to stun them (briefly unable to act) or knock them down (forced to stand back up before doing anything else), mirroring the stagger mechanic monsters have always had. A flying player can only be stunned, never knocked down, since there&rsquo;s no ground to knock them onto</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: FLEE Didn&rsquo;t Know About ADVANCE/RETREAT</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">FLEE</code> predates the <code className="text-amber-300">ADVANCE</code>/<code className="text-amber-300">RETREAT</code> melee system and was never updated for it. If more than one monster had closed in on you, fleeing only broke off the most recent one &mdash; the rest stayed locked on as if you&rsquo;d never left. It now fully disengages from everything, the same way <code className="text-amber-300">RETREAT</code> does</li>
                  <li><code className="text-amber-300">FLEE</code> also refused to work at all (&ldquo;You are not in combat&rdquo;) unless you&rsquo;d already landed an attack &mdash; so a player who&rsquo;d only been advanced on or noticed a monster closing in, but hadn&rsquo;t swung yet, had no way to run. It now works whenever you&rsquo;re actually engaged, attack or not</li>
                  <li>A panicked flight now only ever picks a compass direction (N/S/E/W/NE/NW/SE/SW) out of the room, never up, down, or through a portal</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: SAYTO &mdash; Speak Publicly to One Person</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SAYTO &lt;player&gt; &lt;message&gt;</code> is a public statement addressed to someone specific &mdash; everyone in the room hears it (unlike <code className="text-amber-300">WHISPER</code>, which is private), but it&rsquo;s clear who you&rsquo;re speaking to: others see &ldquo;<em>Name</em> says to <em>Player</em>, &lsquo;message&rsquo;&rdquo; and you see &ldquo;You say to <em>Player</em>, &lsquo;message&rsquo;&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: WRITE and READ &mdash; Leave a Note on an Item</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Items scripted as writeable (like a blank note) can now actually be written on and read back &mdash; <code className="text-amber-300">WRITE &lt;item&gt; WITH &lt;text&gt;</code> followed by <code className="text-amber-300">READ &lt;item&gt;</code>. Previously the writeable flag was silently ignored, <code className="text-amber-300">WRITE</code> was just flavor text with no real effect, and nothing was ever saved to read back</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: INVENTORY Accepts a Search Term</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">INV vial</code> now lists every vial you&rsquo;re carrying &mdash; glass, onyx, crystal, whatever &mdash; instead of making you scroll your whole pack looking for it. Narrow further with an adjective (<code className="text-amber-300">INV glass vial</code>) the same way <code className="text-amber-300">GET</code>/<code className="text-amber-300">DROP</code> already let you target items. Plain <code className="text-amber-300">INVENTORY</code> still lists everything as before</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Ammo Bundles Behaved as a Single Unit</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Loading a bow or crossbow from &ldquo;some arrows&rdquo; consumed the entire stack in one shot, no matter how many were actually in it &mdash; a bundle of 24 behaved exactly like a single arrow. Bundles now track their real count and deplete one unit at a time</li>
                  <li>Bundling machines like the Bowyer &amp; Fletcher&rsquo;s in Faydindria couldn&rsquo;t distinguish between two same-named deposit slots (arrows vs. bolts) &mdash; the first one always won even when it explicitly rejected what you were putting in it. Ordinal targeting (<code className="text-amber-300">PUT bolts IN 2nd slot</code>) now actually reaches the second one</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Some Scripted Room Arrivals Silently Dropped Their Message</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A script that moves a player into a room with its own arrival reaction (a warning, damage, or being sent right back) could compute that reaction correctly but never actually deliver it &mdash; the player was just silently teleported with no explanation. This affected every script using that mechanism, including the Dark Cathedral&rsquo;s inner chancel, whose guardian wards deal a punishing shock and send you straight back out if you&rsquo;re not carrying a properly bonded ritual dagger</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Doubled Article in Item Messages</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Several messages read awkwardly with a repeated word, like &ldquo;You hand over your money and retrieve your some steel&rdquo; when buying raw material from a merchant. Buying, loading a weapon with ammo, repairing a weapon at the forge, and molding/polishing a gem are all corrected</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.11.0 &mdash; September 18, 2026</h2>
            <p className="text-gray-400 mb-3">The headline is a follow-up correction to yesterday&rsquo;s monster-resistance fix: the penalty math had a hidden bug that doubled up a baseline penalty, making most monsters far more resistant to magic than intended, and a resisted cast still announced &ldquo;Success!&rdquo; right before saying the target resisted &mdash; which read exactly like the two-chance bug it was supposed to fix, even though the roll itself really was a single one. Both are corrected, and GMs now properly bypass resistance checks entirely, as their guaranteed casting success was always meant to imply. Also today: weapons damaged in combat are now sheathed automatically instead of staying in your hand where the next clash could destroy them outright, only creatures with legs &mdash; and not the truly massive &mdash; can be knocked off their feet in melee, dyeing an item can no longer erase an existing adjective like a metal&rsquo;s type, <code className="text-amber-300">WORK</code> now accepts a metal&rsquo;s full descriptive name and never drops part of it when matching by a shorter word, and a short, pluralized guess like <code className="text-amber-300">SELL BAS</code> can no longer grab a completely unrelated item. Three smaller content fixes round out the day.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Monster Resistance Penalty Was Miscalibrated, and Falsely Announced &ldquo;Success&rdquo; Before Failing</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Yesterday&rsquo;s fix made resistance a modifier on your single casting roll instead of a second roll, which was the right idea &mdash; but the formula used to size that modifier effectively applied an unconditional extra penalty even when your skill and the monster&rsquo;s resistance were evenly matched, making most monsters resist far more often than intended, sometimes almost always. That baseline is removed: an even matchup now costs no penalty at all, and only a real skill deficit or a genuinely tough monster reduces your odds</li>
                  <li>Separately, a cast that ended up resisted still displayed &ldquo;[Success: X%, Roll Y] Success!&rdquo; before the message explaining the target resisted &mdash; two contradictory lines for what is mechanically one outcome. A resisted cast now correctly reads &ldquo;Failure&rdquo; from the start</li>
                  <li>GMs&rsquo; casting success is hardcoded to 100% so their spells never fail for testing purposes, but a resisted cast could still slip through that guarantee. Resistance checks are now fully bypassed for GMs, matching how their cast-success roll already worked</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Damaged Weapons Are Sheathed Automatically</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A weapon that takes damage in a clash is now put away the instant it happens, with a warning that you sheathed it before it could break completely. Previously it stayed in hand, and a player who didn&rsquo;t notice the damage message could keep swinging until the next clash destroyed the weapon outright</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Melee Knockdown Applied to Every Creature Equally</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>An excellent melee hit had a chance to knock any target off its feet, including creatures with no feet to knock out from under them &mdash; a rattlesnake could be &ldquo;knocked off its feet&rdquo; the same as a troll. Knockdown now checks the creature&rsquo;s actual anatomy (legs or no legs) and size; giants, dragons, and other truly massive creatures are also too big to topple. A creature that can&rsquo;t be knocked down still gets stunned instead on the same roll, so an excellent hit still has some effect on it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Dyeing an Item Could Erase Its Existing Adjectives</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">DYE</code> used to write a dye&rsquo;s color words into fixed slots on the target item, overwriting whatever adjective already happened to live there. Dyeing a piece of elkyri metal, for example, could erase &ldquo;elkyri&rdquo; from its name entirely. Dye colors are now added in front of whatever&rsquo;s already there instead of overwriting it; if there truly isn&rsquo;t room for both, dyeing is refused with a message rather than silently destroying something</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: WORK Could Drop a Metal&rsquo;s Other Adjectives, and Now Accepts Its Full Name</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Working a decorated metal like &ldquo;sparkling green steel&rdquo; by its base name alone (<code className="text-amber-300">WORK STEEL</code>) kept only &ldquo;steel&rdquo; and silently dropped &ldquo;sparkling&rdquo; and &ldquo;green&rdquo; from the finished item &mdash; a weaponsmith crafting a kite shield from that metal ended up with a plain steel shield. All of a metal&rsquo;s adjectives are now preserved no matter which word you worked it by. <code className="text-amber-300">WORK</code> also now accepts a metal&rsquo;s complete descriptive name (<code className="text-amber-300">WORK SPARKLING GREEN STEEL</code>), not just a single word from it &mdash; this also benefits <code className="text-amber-300">REINFORCE</code>, which shares the same lookup</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Short, Pluralized Item Names Could Match the Wrong Item</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Typing a short item name ending in &ldquo;s&rdquo; (treated as a possible plural) could match a completely unrelated item if stripping the &ldquo;s&rdquo; left a very short leftover that happened to prefix another item&rsquo;s name &mdash; <code className="text-amber-300">SELL BAS</code>, intended for a basinet, could instead sell a backpack, since &ldquo;bas&rdquo; minus its &ldquo;s&rdquo; is &ldquo;ba,&rdquo; which prefixes &ldquo;backpack&rdquo; too. This affected every item-targeting command, not just <code className="text-amber-300">SELL</code>. A minimum length now applies to that shortened form, so a coincidental two-letter overlap like this can no longer happen</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Subway Control Panel&rsquo;s Lights Never Updating</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Turning the knob on the panel in the Subway station-master&rsquo;s office correctly cycled its internal state and said the lights changed, but looking at the panel always showed the same description no matter what you&rsquo;d turned it to. Examining a room item now correctly runs the scripts that report on its current state, the same way examining a carried item already did</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Subway Token Machine Taking Your Coins and Giving Nothing</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">PAY</code> at the Subway terminal&rsquo;s token machine deducted your coins immediately but never followed through on the delayed &ldquo;clunk&rdquo; step that actually hands you the token</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Deeplander Battleaxe Not For Sale</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Blacksmith shop&rsquo;s sign advertised a Deeplander Battleaxe for 500 Kragenmarks, but it referenced an item number nothing in the game actually defines, so it could never be bought under any name. It&rsquo;s now a real, purchasable weapon</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.10.0 &mdash; September 17, 2026</h2>
            <p className="text-gray-400 mb-3">A big batch today. Two psionic disciplines that never worked &mdash; <code className="text-amber-300">Strengthen Steel</code> and <code className="text-amber-300">Transform Steel</code> &mdash; are real now, and <code className="text-amber-300">Yshtarin&rsquo;s Confounding Translocation</code> is implemented for the first time. Two new GM commands, <code className="text-amber-300">@freenum</code> and <code className="text-amber-300">@spawning</code>. The headline fix, though, is how monster magic and psionic resistance actually works: monsters were quietly getting two independent chances to shrug off a spell or psionic attack instead of one, which is not how the original game worked &mdash; that&rsquo;s corrected everywhere it applied, across every offensive spell and psionic discipline in the game. Also: <code className="text-amber-300">Earth Wave</code> finally stuns and knocks down its target the way it was always documented to, snared creatures (webbed, tentacled, entangled) can&rsquo;t recover from being knocked down or asleep until the snare itself wears off, and eight smaller bugs are fixed, including a room players could become stuck in forever.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Monster Magic and Psionic Resistance</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Casting a spell or projecting a psionic discipline at a resistant monster used to roll twice: once for your own casting skill, and then &mdash; only if that already succeeded &mdash; a completely separate roll for whether the monster resisted. That gave resistant monsters an unintended second chance to avoid being affected. Resistance now works as a modifier on the single roll you already made, lowering your effective chance to affect that specific target, instead of being a second independent check stacked on top of it. This touches every direct-damage spell, Chain Lightning and Flaming Arrows&rsquo; per-target rolls, Siryx&rsquo;s Terrible Tentacles, Slumber, Web, Sunray, Fear, Charm, Silence, Imprison, and offensive psionic disciplines</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Strengthen Steel Actually Does Something</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Mind over Matter discipline 7 has been a pure flavor no-op since it was added &mdash; activating it printed a message and nothing else happened. While maintained, it now grants a wielded steel weapon +15 to attack rating and +15 to its break-resistance in a weapon clash, matching its documented &ldquo;more sturdy and sharper&rdquo; effect. Both bonuses disappear the instant you deactivate it or stop wielding a steel weapon</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Transform Steel</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Mind over Matter discipline 13 (level 15) permanently transforms a wielded steel weapon into elkyri, randar, or truesteel and imprints a random +3 to +17 magical bonus &mdash; &ldquo;the results are unpredictable,&rdquo; per the discipline&rsquo;s own description. Refuses anything that isn&rsquo;t a wielded steel weapon, and refuses a weapon that&rsquo;s already magically enchanted rather than overwriting it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Yshtarin&rsquo;s Confounding Translocation</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Spell 246 sends up to the first four creatures in your <code className="text-amber-300">TARGET</code> list to a marked room &mdash; the mirror image of Bend Space I: the caster stays put and the targets go instead. A moved creature loses track of what it was attacking. <code className="text-amber-300">CAST</code> at an unmarked or invalid mark number reports the target location as invalid rather than silently failing</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New GM Commands: @freenum and @spawning</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@freenum &lt;item|room|monster|noun|adj&gt; [count]</code> lists unused numbers in a numbering space &mdash; gaps left by deleted content plus a safe unused block above the highest number in use &mdash; for finding a number to practice scripting with, instead of guessing</li>
                  <li><code className="text-amber-300">@spawning room off/on</code> or <code className="text-amber-300">@spawning world off/on</code> toggles natural monster spawning for the room you&rsquo;re standing in, or the entire game, without affecting manually staged <code className="text-amber-300">@spawn</code>/<code className="text-amber-300">@genmon</code> monsters</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Earth Wave Stuns and Knocks Down Its Target</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Earth Wave was a plain damage spell with no secondary effect. A successful hit that doesn&rsquo;t kill its target now also stuns it briefly and knocks it down, matching its documented &ldquo;stuns, knocks down&rdquo; description</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Snared Creatures Stay Down Until the Snare Clears</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A knocked-down or sleeping creature that&rsquo;s also currently webbed, tentacled, or (for a player) entangled in roots no longer recovers on schedule &mdash; it stays down until the snare itself wears off, then recovers normally. Also fixed a related bug where a summoned or controlled creature specifically could scramble back to its feet while still snared, when an ordinary monster in the same situation already correctly couldn&rsquo;t</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: TARGET Command&rsquo;s Nine-Creature Cap</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">TARGET</code> capped out at 6 creatures; it&rsquo;s meant to allow 9 (Chain Lightning, Flaming Arrows, and Siryx&rsquo;s Terrible Tentacles all benefit), with only Yshtarin&rsquo;s Confounding Translocation limited to the first four of whatever&rsquo;s targeted</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Bend Space I Bringing Along a Following Pet</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Bend Space I is documented to teleport only the caster, but it was also dragging along any summoned creature (elemental, familiar, guard) currently set to follow. Bend Space II, which is meant to bring your whole group and their pets, is unaffected</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Bend Space II Leaving Group Members Behind</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A group member who was sitting, laying down, or still in round time got silently dropped from the group by Bend Space II instead of being swept along &mdash; that &ldquo;can&rsquo;t keep up&rdquo; rule belongs to walking through an exit, not to a spell that teleports the whole group magically. Everyone in the group now arrives together regardless of position or round time</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Speed (Psi 42) Surviving Logout</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Deactivating the Speed discipline by logging out instead of typing <code className="text-amber-300">PSI 42</code> again left its round-time-halving effect permanently active on the character, even though <code className="text-amber-300">PSI</code>&rsquo;s own listing correctly showed it as inactive. Logging back in now correctly clears it, the same way Flight already does</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: GM Login/Logout Announcements</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A GM connecting or disconnecting normally &mdash; not hidden, not invisible &mdash; still triggered the global &ldquo;has just entered/left the Realms&rdquo; announcement every player sees. GMs log in and out frequently for admin work; that announcement (and the matching room-arrival line) is suppressed for them now, the same as it already was for a hidden or invisible GM</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Overly Fast Spawning at the City Wall</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Room 1070&rsquo;s spawn probabilities summed to 204% per check &mdash; a spectral lord and a rakshasha alone were each rolling at 94% and 68% &mdash; producing near-constant spawns. Rescaled down to roughly half that, matching how the same over-spawning bug was fixed elsewhere before</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: A Room Players Could Get Stuck in Forever</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The cloud room high above the ground &mdash; meant to toss you around briefly and then drop you back to earth &mdash; never actually triggered its own drop. Two separate script bugs conspired to keep it from ever firing; both are fixed, so the timed fall out of the clouds works again</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: SKIN Command Double Space</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SKIN</code> reported skinning &ldquo;a&nbsp;&nbsp;ghoul&rdquo; with a double space before the creature&rsquo;s name, both to the skinner and to the room</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.9.0 &mdash; September 15, 2026</h2>
            <p className="text-gray-400 mb-3"><code className="text-amber-300">Divine Blessing</code> is a real spell for the first time &mdash; it used to just print a message and do nothing. Also fixed four bugs: <code className="text-amber-300">DESCEND</code> refusing to land you when you&rsquo;re already as low as you can fly, <code className="text-amber-300">SEARCH</code> letting you skip its own round-time delay entirely, Body Restoration claiming to heal someone who was already at full body points, and every bow, instrument, and piece of jewelry or woven cloth crafted outside a forge selling for a single copper no matter how it was made.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Divine Blessing Actually Does Something</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">Divine Blessing</code> (spell 347) has sat in the spellbook as a pure no-op &mdash; casting it printed a flavor message and nothing else happened. The original documentation was mislabeled under a typo (&ldquo;Diving Blessing&rdquo;), which is likely why the effect was lost: it grants +3 ranks of weapon skill for one minute, on yourself or another player. Like True Aim, Haste, and Slow, recasting it doesn&rsquo;t stack &mdash; it just resets the timer back to a full minute</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: DESCEND Refusing to Land at Your Lowest Altitude</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Flying and typing <code className="text-amber-300">DESCEND</code> somewhere with no lower point to drop to gave a flat &ldquo;nowhere to descend&rdquo; error. It now lands you instead, matching the documented behavior</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: SEARCH Ignoring Its Own Round Time</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SEARCH</code> &mdash; scanning a room, searching a corpse, or searching an item &mdash; never actually checked whether you were still in round time before acting, letting it be spammed with no delay at all. It&rsquo;s gated like every other timed action now</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Body Restoration Claiming to Heal Someone Already at Full Health</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Casting Body Restoration I, II, or III on a target already at full body points still reported &ldquo;healing X body points&rdquo; &mdash; the roll happened, it just silently had nowhere to go. It now correctly says the target is already at full health instead of claiming a heal that never occurred</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Crafted Bows, Jewelry, and Woven Goods Selling for a Single Copper</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Anything finished at a fletcher&rsquo;s bench, jeweler&rsquo;s workbench, or loom &mdash; bows, musical instruments, rings, cloth and leather goods &mdash; never had a real sell value set, so it always sold to a merchant for the shop&rsquo;s absolute minimum regardless of how demanding it was to craft. These items are now priced the same way forged weapons and armor already were: scaled by the crafting skill required and capped at half the raw material&rsquo;s own cost</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.8.0 &mdash; September 12, 2026</h2>
            <p className="text-gray-400 mb-3"><code className="text-amber-300">Slow</code> now works as an offensive spell against monsters instead of only the caster, and two script commands that were parsed but never actually executed &mdash; one-time quest experience awards and a monster permanently changing the world on death &mdash; are wired up for the first time. Also fixed six bugs: skinned trophies always selling for a single copper piece regardless of their real value, a whole class of commands silently failing whenever you typed an item&rsquo;s own displayed name back at it, <code className="text-amber-300">READ</code> ignoring the more common form of item script, <code className="text-amber-300">FLY</code> refusing to work in rooms explicitly built around flying, undead still vulnerable to poison and disease, and a long-unreachable dragon-tribute puzzle in the Deep Realms.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Slow Can Target Monsters</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">Slow</code> (spell 211) could previously only be cast on yourself or another player &mdash; aiming it at a monster returned &ldquo;You don&rsquo;t see &lsquo;X&rsquo; here&rdquo; even when it was standing right there. It now works on any monster in the room, doubling its action interval the same way it already doubles a hasted player&rsquo;s cast time</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: AWARD and Monster-Death World-Flag Script Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">AWARD</code>, used in 14 places across 11 script files for one-time quest experience (including 2,500 experience for first crossing the natural bridge deep in the Realms), was parsed but never actually executed. It now grants each reward exactly once per character, no matter how many times the triggering room is revisited</li>
                  <li>A monster dying can now permanently flip a world flag its own script defines &mdash; used by Ming-K&rsquo;Tuk, the great wyrm guarding the Deep Realms&rsquo; treasure hoard, so that killing him instead of appeasing him no longer leaves his lair&rsquo;s script convinced he&rsquo;s still alive forever after</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Dragon Tribute Puzzle in the Deep Realms</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Giving Ming-K&rsquo;Tuk a valuable tribute always accepted it, but his delayed follow-up &mdash; the roared question you&rsquo;re supposed to flatter him about before he&rsquo;ll let you pass &mdash; never actually fired, because handing an item to a monster wasn&rsquo;t scheduling the script&rsquo;s delayed continuation. The full tribute-then-flattery-then-passage sequence works end to end now</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Skinned Trophies Always Selling for a Single Copper</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Skinning a dead monster never carried over the skin&rsquo;s own script-defined value, so every trophy &mdash; a muldragun claw, a dragon scale, anything skinned from anything &mdash; fell back to a near-zero generic price when sold to a merchant, regardless of how valuable the source creature&rsquo;s hide was meant to be</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Commands Failing When You Type an Item&rsquo;s Own Displayed Name</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Many items display with a built-in article &mdash; &ldquo;some water,&rdquo; for instance &mdash; but typing that back verbatim (<code className="text-amber-300">DRINK SOME WATER</code>) failed to match, since leading articles were only ever stripped before matching a monster or summoned creature&rsquo;s name, not a general item&rsquo;s. <code className="text-amber-300">GET</code>, <code className="text-amber-300">DRINK</code>, <code className="text-amber-300">EAT</code>, and every other item-targeting command strip them now too</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: READ Ignoring an Item&rsquo;s Own Script</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">READ</code> only ever checked the less common of an item&rsquo;s two script forms, silently skipping the other &mdash; used by 20 different readable items across 11 script files, including the ragged map in Menelian&rsquo;s Cottage that&rsquo;s supposed to reveal a hidden crevice&rsquo;s location. Both forms fire correctly now, whether the item is still on the ground or already in your pack</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: FLY Blocked in Rooms Explicitly Built Around Flying</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">FLY</code> refused to work in any cave or indoor-tagged room, even ones built entirely around flying &mdash; like a Deep Realms waterfall chamber whose only way down is a pair of exits that can only ever be used while airborne. Rooms that define one of those exits now allow flight regardless of terrain</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Undead Immune to Poison and Disease</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Undead already couldn&rsquo;t bleed from wounds; they now can&rsquo;t be poisoned or diseased either, matching the same &ldquo;no living body to affect&rdquo; logic, whether the source is a monster&rsquo;s bite, weapon venom, or a trap</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.7.0 &mdash; September 10, 2026</h2>
            <p className="text-gray-400 mb-3">New enchantment spell <code className="text-amber-300">Disenchant</code> and an optional reagent for <code className="text-amber-300">Siryx&rsquo;s Terrible Tentacles</code>, plus a throttle on how fast Body Restoration and Body Destruction shift your alignment. Also fixed a bug that could strand a flying player in mid-air unable to descend, an experience exploit in weaponsmithing tin weapons, targeting commands for controlled/summoned creatures that only worked with a full name, and several spells that silently consumed their reagent with no &ldquo;turns to dust&rdquo; message to anyone.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Disenchant</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Level 27 Enchantment spell that undoes whatever Enchantment I, II, or III put on a weapon, armor piece, or shield &mdash; removing the enchanted/ensorcelled/eldritch quality and its magic bonus</li>
                  <li>Requires a spriggan finger as a reagent (skinned from a spriggan), consumed on cast</li>
                  <li>Falls back to checking the item&rsquo;s magic bonus directly on an item enchanted before it had a free adjective slot to record which quality it received</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Optional Worm Scale Reagent for Siryx&rsquo;s Terrible Tentacles</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">PREPARE 134 WITH worm scale</code> is now an optional catalyst (skinned from the giant worm) that grants +25 to the resist-roll rating against every target the tentacles try to grab &mdash; casting without it works exactly as it always has</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance: Alignment Shifts From Healing/Harming Spells Throttled</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Body Restoration I/II/III nudging your alignment toward good was firing on every single cast, letting a caster reach a white aura in a tiny fraction of the effort it took in the original game. Now only a 1-in-100 chance per cast actually shifts it (and shows the &ldquo;you sense the pleasure of the gods&rdquo; message)</li>
                  <li>Body Destruction I/II/III now has the same dark mirror &mdash; a 1-in-100 chance per successful cast to nudge alignment toward evil, with its own &ldquo;you sense the displeasure of the gods&rdquo; message</li>
                  <li>Breath of Life is unaffected &mdash; reviving the dead is rare enough on its own to stay an unconditional +2</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Flying Players Could Get Stranded Mid-Air</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SIT</code>, <code className="text-amber-300">STAND</code>, <code className="text-amber-300">KNEEL</code>, and <code className="text-amber-300">LAY</code> while flying used to silently ground you with no warning &mdash; over open sky, with nothing to actually sit or lie on, leaving you unable to <code className="text-amber-300">DESCEND</code> and no clue why. They now refuse and tell you to <code className="text-amber-300">LAND</code> first</li>
                  <li>Fleeing combat while flying no longer drops you out of the sky either &mdash; every other position still snaps back to standing on a successful flee, same as before</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Tin Weapons Paying Wildly Inflated Experience</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Tin had no entry of its own in the weaponsmithing quality table, so it fell through to the tier meant for rare exotic metals like randar and elkyri &mdash; a tin cutlass could out-earn one forged from steel or even truesteel. Tin now sits appropriately below copper, both for experience reward and for how easy it is to work (it&rsquo;s a very soft, low-melting-point metal, just a poor choice for an actual weapon)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: COMMAND GUARD/FOLLOW/ATTACK Needing a Full Name</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Directing a controlled or summoned creature with <code className="text-amber-300">COMMAND GUARD</code>, <code className="text-amber-300">FOLLOW</code>, or <code className="text-amber-300">ATTACK</code> required typing a player&rsquo;s entire name &mdash; every other targeting command in the game accepts an abbreviation. All three now do too</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Spell Reagents Vanishing With No Message</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Casting a spell that consumes a physical reagent (Enchantment I/II/III, Disenchant, Charge Wand, the elemental summons, Breath of Life, Summon Spectral Warrior) removed the item with no acknowledgment at all in several cases, and even where a message existed for the caster, it never reached anyone else in the room. Both the caster and onlookers now see the reagent &ldquo;turn to dust&rdquo; as it&rsquo;s absorbed into the spell, matching the original game&rsquo;s wording</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.6.0 &mdash; September 9, 2026</h2>
            <p className="text-gray-400 mb-3">The <code className="text-amber-300">HELP</code> command works like it originally did: typing <code className="text-amber-300">HELP</code> alone shows the real introductory text new players saw in the 1990s, and <code className="text-amber-300">HELP &lt;topic&gt;</code> now actually answers for all eight of the topics it always claimed to cover.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: HELP &lt;topic&gt; Actually Works</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">HELP</code> with no argument now shows the original 1996 introduction &mdash; how to talk to the world, how to speak out loud with <code className="text-amber-300">&apos;</code>, the handful of commands every new player should know, and the list of deeper help topics &mdash; recovered from an actual session capture rather than a generic modern summary</li>
                  <li><code className="text-amber-300">HELP &lt;topic&gt;</code> now dispatches to one of eight topics &mdash; <code className="text-amber-300">combat</code>, <code className="text-amber-300">commanding</code>, <code className="text-amber-300">death</code>, <code className="text-amber-300">movement</code>, <code className="text-amber-300">psionics</code>, <code className="text-amber-300">spells</code>, <code className="text-amber-300">training</code>, <code className="text-amber-300">verbs</code> &mdash; each listing the commands that actually apply, instead of the topic name going nowhere</li>
                  <li><code className="text-amber-300">SHAREDXP</code> is listed under <code className="text-amber-300">HELP commanding</code> alongside the rest of the group commands, so it&rsquo;s discoverable without already knowing it exists</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.5.0 &mdash; September 9, 2026</h2>
            <p className="text-gray-400 mb-3">New: <code className="text-amber-300">SHAREDXP</code>, a group leader&rsquo;s toggle that splits combat experience across the whole party instead of handing it all to whoever landed the kill. Also fixed several scripted-item bugs that silently dropped a script&rsquo;s logic in favor of generic default behavior &mdash; an openable item with its own reaction to being opened (or closed), a container with its own &ldquo;look in&rdquo; description, and an item that rolls a value before checking it &mdash; plus a crafting XP bug that could pay out thousands of experience for a low-skill craft.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: SHAREDXP &mdash; Group Experience Sharing</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Only a group&rsquo;s leader can toggle it, with <code className="text-amber-300">SHAREDXP</code>, and the whole group is told when it&rsquo;s switched on or off</li>
                  <li>While active, any kill by a group member splits that monster&rsquo;s experience across everyone in the group who&rsquo;s online, alive, and in the room when it dies &mdash; instead of the killer taking it all</li>
                  <li>Grouping up grows the total pool of experience rather than just slicing the same amount thinner: each additional member adds 25% more (a 3-person group creates a 150% pool), so a party that kills faster together also earns more together</li>
                  <li>Shares aren&rsquo;t flat &mdash; each member&rsquo;s cut is nudged up or down based on their level relative to the group&rsquo;s average, modestly and within a cap, so a much lower-level member&rsquo;s share is reduced but never negligible, and a much higher-level member&rsquo;s is boosted but never doubled</li>
                  <li>An extreme level gap across the group (say, a level 50 alongside a level 2) shrinks the pool itself substantially, to blunt power-leveling through grouping without making the low-level member&rsquo;s own cut worthless</li>
                  <li>A monster that dies from bleeding out (or any other damage-over-time death with no single decisive blow) now shares the same way, credited to whoever landed the last hit and their group &mdash; if <code className="text-amber-300">SHAREDXP</code> is off, that last hit alone gets full credit, same as before</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: OPEN and CLOSE Ignoring a Container&rsquo;s Own Script</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>An item that&rsquo;s both a normal openable container <em>and</em> has its own scripted reaction to being opened &mdash; like the Grimoire of Chaos, which is supposed to flip to a random page and trigger one of thirteen different effects &mdash; always fell through to the plain &ldquo;you open it&rdquo; message instead, because the mechanical container logic took over before the script ever got a chance to run. Fixed for both <code className="text-amber-300">OPEN</code> and <code className="text-amber-300">CLOSE</code></li>
                  <li>Scripts that pause partway through (like the grimoire&rsquo;s &ldquo;the pages stop turning&rdquo; beat before the effect resolves) weren&rsquo;t being scheduled to actually finish, so the pause never resolved into anything</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: LOOK IN Ignoring a Container&rsquo;s Custom Description</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A room item flagged as a container that also has its own custom &ldquo;look in&rdquo; text &mdash; a well with murky water below, a chest long since plundered down to a few centipedes &mdash; always showed the generic &ldquo;it is empty&rdquo; message instead of that text</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Item Scripts Silently Dropping Setup Actions</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>An item script that rolls or sets a value before checking it further down (like a pair of dice, which roll two values before <code className="text-amber-300">ROLL</code> reports them) had that setup step silently discarded during parsing on any item, so the check downstream always saw the value at zero. <code className="text-amber-300">ROLL DICE</code> now actually reports what came up</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Crafting Experience Reward Reading the Wrong Item Field</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Crafting a sling (a skill-2 Wood Lore item) was paying out 8,660 experience &mdash; the reward formula was reading a missile weapon&rsquo;s ammunition-item reference as if it were a difficulty rating. It now uses the same skill-level field the game already uses to decide whether you&rsquo;re allowed to craft the item in the first place, so the reward actually matches the difficulty</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.4.0 &mdash; September 7, 2026</h2>
            <p className="text-gray-400 mb-3">A first real alignment system: life-affirming spells nudge your alignment, <code className="text-amber-300">Aura Sense</code> reveals anyone&rsquo;s as a color, and GMs can view and set it directly. Mass Protection now shares its defense bonus with your whole group instead of just the caster. Also fixed a cluster of Island pool/volcano-vent bugs (a broken cave exit, an unreliable breath-holding mechanic, a ritual that echoed its message three times, and a crank mistaken for a book), the Cult of Dahkahn&rsquo;s temple pointing at the wrong building, and a gem-molding bug that could destroy a flawless gem&rsquo;s quality instead of just polishing it.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Alignment System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Casting Body Restoration I, II, or III on a living target now nudges your alignment toward good, with the flavor line &ldquo;You sense the pleasure of the gods as you call upon the forces of life.&rdquo; Breath of Life does the same at double strength, since pulling someone back from death is the greater act</li>
                  <li><code className="text-amber-300">Aura Sense</code> (spell 404), previously a complete no-op, now reveals a target&rsquo;s (or your own) alignment as a color, using the original scale: 50+ White, 10&ndash;49 Soft Yellow, 1&ndash;9 Green, -5&ndash;0 Blue, -99&ndash;-6 Deep Purple, -100 Pure Darkness</li>
                  <li>GMs can now see a player&rsquo;s alignment via <code className="text-amber-300">@edpl</code> and change it directly with <code className="text-amber-300">@set align &lt;value&gt;</code></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Mass Protection Now Protects the Whole Group</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Mass Protection&rsquo;s +25 defense used to apply only to the caster &mdash; it now extends to every other member of the caster&rsquo;s group, leader or follower, whoever happens to be holding the spell</li>
                  <li>It never stacks: if two group members each have their own copy active, the group still only gets +25 total</li>
                  <li>The bonus is tracked live rather than copied onto each member, so leaving the group (either the beneficiary&rsquo;s or the original caster&rsquo;s) drops it immediately</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Island Pool and Volcano Vent Scripts</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">GO SURFACE</code> always failed in the underwater pools &mdash; the surfacing script was checking a hidden placeholder item instead of the actual &ldquo;surface&rdquo; the command resolves to</li>
                  <li>The &ldquo;you can&rsquo;t hold your breath&rdquo; auto-surface only ever worked if you happened to say something out loud &mdash; it now fires reliably from any action that raises your held-breath count, regardless of whether you speak</li>
                  <li>Speaking the volcano vent&rsquo;s sacrifice phrase printed &ldquo;You feel a rumbling.&rdquo; three times instead of once, since the room script defines several near-duplicate triggers (for punctuation and a misspelling) that our engine was firing all at once</li>
                  <li>Turning the volcano vent&rsquo;s crank got swallowed as &ldquo;You carefully turn the page&rdquo; once the sacrifice ritual had touched it &mdash; the engine was mistaking the crank&rsquo;s internal state value for a book&rsquo;s page count</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Cult of Dahkahn&rsquo;s Temple Pointed at the Wrong Room</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Two conflicting registrations meant the org&rsquo;s temple was either a nonexistent room or literally Shin-jah&rsquo;s altar &mdash; training worked there but never counted toward Cult of Dahkahn rank. It now points at the Dark Cathedral chancel, where the training list and altar actually are</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: MOLD Could Destroy a Flawless Gem&rsquo;s Quality</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Molding a flawless or perfect gem overwrote that adjective with &ldquo;polished&rdquo; instead of adding polish alongside it &mdash; only an actual flaw (chipped or cracked) should ever get replaced</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.3.0 &mdash; September 6, 2026</h2>
            <p className="text-gray-400 mb-3">A big batch of fixes to verbs that silently failed against scripted items &mdash; BREAK, WIELD, and GO all now actually reach the item scripts written for them, fixing a breakable window, a huggable doll, and a bedroll/coffin you could get stuck inside with no way out. Also: GMs get two new broadcast tools (<code className="text-amber-300">@monitor</code>, <code className="text-amber-300">@sndroom</code>), <code className="text-amber-300">@snd</code> finally reaches the room instead of just the GM, and the admin Logs page can mark a player report as done.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: BREAK, WIELD, and GO Ignoring Scripted Items</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">BREAK</code> was entirely stubbed out (&ldquo;Object destruction coming soon&rdquo;) and never checked an item&rsquo;s own script &mdash; a wasteland window that was supposed to shatter open under a solid hit now actually breaks</li>
                  <li><code className="text-amber-300">WIELD</code> only ever ran a weapon&rsquo;s or shield&rsquo;s normal equip logic &mdash; a decorative item with its own scripted reaction to being wielded (like a child&rsquo;s doll you can only brandish &ldquo;like a shield&rdquo;) now gets a chance to show that reaction instead of a flat &ldquo;you can&rsquo;t wield that&rdquo;</li>
                  <li><code className="text-amber-300">GO</code> never checked your inventory at all &mdash; only the room floor &mdash; so a portable bedroll or coffin you carry and crawl inside of had no way to trigger its own &ldquo;go&rdquo; script. Fixed, along with a deeper parsing gap that made a script nested inside an item-state check (&ldquo;while the bedroll is open, going in does X&rdquo;) unreachable no matter what</li>
                  <li>The bedroll and coffin scripts themselves also had a copy-pasted ordering bug: they recorded which room to return to <em>after</em> already moving you into the pocket room, so &ldquo;go opening&rdquo; from inside just sent you right back into the same tiny room. Both now save your original room first</li>
                  <li>The <code className="text-amber-300">APPEAR</code> script command (used by items to change how you look to others, e.g. pants pulled down or a face stained with jelly) was broadcasting its text as a one-time room announcement instead of actually setting your appearance line &mdash; it now sets the persistent line, visible to anyone who examines you until it&rsquo;s set again</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: @monitor &mdash; Relay a Room&rsquo;s Activity to a GM</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@monitor &lt;room#&gt;</code> or <code className="text-amber-300">@monitor &lt;player&gt;</code> silently relays everything happening in that room back to the GM as <code className="text-amber-300">**</code>-prefixed lines, the same way a familiar&rsquo;s <code className="text-amber-300">COMMAND WATCH WILL</code> already does &mdash; <code className="text-amber-300">@monitor off</code> stops it, and <code className="text-amber-300">@monitor</code> alone shows what you&rsquo;re currently watching</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed/New: @snd, @sndroom, and @announce</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@snd &lt;text&gt;</code> used to only show the message to the GM who typed it &mdash; it now actually echoes to everyone else in the room too</li>
                  <li>New <code className="text-amber-300">@sndroom &lt;room#&gt; &lt;text&gt;</code> echoes a line to every player in a room by number, even when the GM isn&rsquo;t standing there</li>
                  <li><code className="text-amber-300">@announce 1 &lt;msg&gt;</code> no longer prefixes the message with &ldquo;[Global Announcement]&rdquo; &mdash; it sends the plain text as-is; mode 2 (mindlink) was also fixed to match its own documented usage, since the code had been checking for mode 0 instead</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Treasure Queue Drop Rate, Plus a GM Heads-Up</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The chance a GM-staged <code className="text-amber-300">@queue</code> item drops from a dying monster is now 10% (down from 20%), and every online GM now gets a <code className="text-amber-300">*HONK*</code> notice naming the player, the monster, and the item whenever one actually drops</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Admin Logs &mdash; Mark a Player Report Done</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The admin panel&rsquo;s Logs page can now mark a Player Report as done, so resolved reports drop out of the default view instead of piling up next to ones that still need attention &mdash; a filter switches between Unresolved (default), Resolved, and All</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Necromancy Backfire Hurt Living Casters</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fumbling Turn Undead I/II or Destroy Undead I/II/III used to backfire and damage the caster even though these spells are only supposed to affect the undead in the first place &mdash; a living caster&rsquo;s own fumble now just fizzles harmlessly, the same way the spell already fizzles against a living target</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Disguised GMs Outed by Their Own Teleports</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@go</code>, <code className="text-amber-300">@goplr</code>, and <code className="text-amber-300">@answer</code> used to announce a GM&rsquo;s real name arriving/vanishing even while disguised &mdash; they now show the disguise (or wolf/mist/slime form) like every other movement in the game already does</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Smelting and Mining Small Bugs</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SMELT</code> only ever matched ore by its bare name &mdash; <code className="text-amber-300">smelt tin ore</code> or <code className="text-amber-300">smelt 2 ore</code> failed unless you dropped every adjective and ordinal and just typed <code className="text-amber-300">smelt ore</code>; adjectives and ordinals now work like they do everywhere else</li>
                  <li>Mining kept letting you swing away at zero fatigue instead of telling you to rest</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.2.0 &mdash; September 4, 2026</h2>
            <p className="text-gray-400 mb-3">GMs can now stage specific items to drop from monster kills. <code className="text-amber-300">@queue</code> and <code className="text-amber-300">@unqueue</code>, previously no-ops, now manage a real FIFO of items that can drop from any dying monster, and <code className="text-amber-300">@give</code> can target a monster in the room instead of only a player, silently loading it up to drop when it dies.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: @queue / @unqueue &mdash; a Real Treasure Drop Queue</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@queue</code> by itself lists the treasure drop queue top to bottom; <code className="text-amber-300">@queue &lt;item&gt;</code> (with ordinal/adjective matching) pulls an item from the GM&rsquo;s inventory, or failing that the ground, onto the bottom of the queue &mdash; <code className="text-amber-300">@queue top &lt;item&gt;</code> puts it on top instead</li>
                  <li>Any monster that dies now has a chance to drop the item at the front of the queue, independent of its own treasure level &mdash; on a hit, that item is removed from the queue and appears among its remains</li>
                  <li><code className="text-amber-300">@unqueue &lt;position&gt;</code> pulls a specific queued item back into the GM&rsquo;s inventory by the position shown in <code className="text-amber-300">@queue</code>&rsquo;s listing; <code className="text-amber-300">@unqueue all</code> empties the whole queue back into the GM&rsquo;s inventory</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: @give Can Target a Monster</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@give &lt;item&gt; to &lt;monster&gt;</code> (e.g. <code className="text-amber-300">@give steel dagger to goblin</code>) silently loads an item from the GM&rsquo;s inventory into a monster in the room, instead of only working on players &mdash; the item drops onto the ground when that monster dies</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.1.0 &mdash; September 3, 2026</h2>
            <p className="text-gray-400 mb-3">Weaponsmiths can now size up a weapon just by looking at it: EXAMINE reveals its non-magical crafting bonus, magical enchantment bonus, and Weapon Clash hardness rating to anyone with Weaponsmithing skill. Also fixed: the Keep&rsquo;s Skull House was spawning monsters far too quickly.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Weaponsmiths Can Appraise a Weapon&rsquo;s True Bonuses</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Any character with Weaponsmithing skill now sees extra detail when they <code className="text-amber-300">EXAMINE</code> a weapon &mdash; its non-magical bonus, magical bonus, and hardness rating (the same figures that decide how well it fights and how likely it is to break in a Weapon Clash) &mdash; previously invisible to inspection no matter how skilled the smith</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Skull House Spawning Monsters Too Quickly</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The lords, rakshashas, and inseviax haunting the Keep&rsquo;s Skull House had a combined spawn chance of 110% per check &mdash; on average, more than one new monster was arriving every time the area was checked for spawns. Rescaled to a combined 44%, bringing its pace in line with the rest of the Keep grounds</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v12.0.0 &mdash; September 1, 2026</h2>
            <p className="text-gray-400 mb-3">A major addition: craftable shields and armor. Five shield shapes in wood or metal, a full head-to-toe armor progression across four slots in metal, leather, and cloth, and a new <code className="text-amber-300">REINFORCE</code> command that lets a weaponsmith add metal plating to a shield a Wood Lore crafter already built &mdash; two different players can each do their part on the same item. Combat damage reduction now depends on which body part your armor actually covers, instead of any armor you wore reducing all damage everywhere. A real bug in crafting difficulty that affected every piece of armor in the game, not just the new ones, is fixed along the way.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Shields (5 Shapes, Wood or Metal)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Buckler, round, large round, kite, and tower shields, each craftable as a wood shield through Wood Lore at a fletcher&rsquo;s workshop, or as a full-metal shield through Weaponsmithing at a forge &mdash; the same <code className="text-amber-300">CRAFT</code> then <code className="text-amber-300">WORK &lt;metal&gt;</code> (heat, hammer, quench, buff, finish) cycle every other forged item already uses, not a shortcut</li>
                  <li>A new off-hand parrying weapon, the main-gauche, doubles as both a real weapon and a shield &mdash; its defense bonus scales with your Two-Weapon Style skill</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Command: REINFORCE &mdash; Two-Crafter Shields</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">REINFORCE &lt;shield&gt; WITH &lt;metal&gt;</code>, usable at a forge with Weaponsmithing skill, adds metal plating to an existing wood shield &mdash; upgrading it in place rather than replacing it, so a Wood Lore crafter and a Weaponsmith can each contribute to the same shield</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Armor (Head, Torso, Hands, and Feet)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A full metal armor progression: great helm, basinet, barbute, kettle hat, skull cap, diadem, and circlet for the head; full plate, brigandine, scale mail, and chain mail for the torso; matching gauntlets and boots for each, all craftable through Weaponsmithing</li>
                  <li>A parallel leather and cloth progression &mdash; leather helmet and cap, boiled leather, layered hide, cloth gambeson, supple leather, and matching gloves and boots &mdash; craftable through Dyeing/Weaving instead</li>
                  <li>Thigh guards, a new leg armor piece alongside the game&rsquo;s existing shoulder guards</li>
                  <li>All four armor slots can be worn together, and alongside a shield, stacking their protection</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Changed: Damage Reduction Now Depends on Where You&rsquo;re Hit</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Previously, any armor you wore reduced damage from a hit anywhere on your body &mdash; a helmet was quietly reducing damage to your legs too. Now only armor that actually covers the body part struck reduces that hit: a helmet protects your head, gauntlets protect your hands, and your torso piece (which covers the body, back, arms, and legs as one combined piece, per how it&rsquo;s actually built) protects everywhere else, with boots and thigh guards adding extra protection to your legs and shoulder guards adding extra protection to your back</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Crafting Skill Requirements for Armor</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The skill level needed to craft any piece of armor was being calculated from the item&rsquo;s weight, which was never actually correct &mdash; every armor item in the game, including ones that existed long before this update, has always carried its real required skill level in a separate field with no relationship to weight. Crafting requirements for armor across the game now use the correct value instead of a guess</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.37.0 &mdash; August 29, 2026</h2>
            <p className="text-gray-400 mb-3">Gem sale prices have been reconstructed from real 1996 session data and are now locked in per gem with a bit of natural variation, instead of being recalculated from scratch every time. Also: Highlanders can mold any ungraded gem now (not just chipped/cracked ones), a botched mold properly devalues the gem, DYE recognizes adjectives and ordinals like every other item command, and a stealthed player reconnecting no longer announces their return.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Gem Sale Values Reconstructed &amp; Locked In</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Per-gem sale prices are rebuilt from roughly 50 actual &ldquo;sell &lt;gem&gt;&rdquo; transactions found across several 1996 session captures, where a plain diamond sold for 156 gold. The placeholder prices in place before this were squeezed into a narrow 40&ndash;800 copper range that badly undervalued precious stones &mdash; diamond and emerald in particular are now roughly 30&ndash;85 times their old value, with common stones like agate and citrine adjusted more modestly</li>
                  <li>A gem&rsquo;s sale value is now rolled once, when it&rsquo;s created, and locked in from then on, instead of being recalculated fresh every time it&rsquo;s appraised or sold &mdash; a diamond found today will still be worth the same amount whenever you eventually sell it</li>
                  <li>Two gems of the same type, quality, and size no longer sell for identical amounts &mdash; each gem&rsquo;s price now includes its own small random variance, matching how the same plain gem sold for visibly different prices from one sale to the next in the original captures</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: MOLD Limited to Chipped/Cracked Gems, and Not Devaluing a Botched Gem</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Highlanders using <code className="text-amber-300">MOLD</code> can now work any gem that isn&rsquo;t already polished or damaged &mdash; plain gems and ones already flawless or perfect can be worked now too, not just chipped or cracked ones as before</li>
                  <li>A botched mold attempt that leaves a gem &ldquo;damaged&rdquo; now actually halves its sale value as intended &mdash; previously the gem was marked damaged but kept selling for its full, undamaged price</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: DYE Couldn&rsquo;t Match Adjectives or Ordinals</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">DYE &lt;item&gt; WITH &lt;dye&gt;</code> only ever matched a bare noun, so a foraged dye reagent like &ldquo;a wart stem&rdquo; couldn&rsquo;t be referenced by its adjective &mdash; <code className="text-amber-300">dye cotton with wart stem</code> failed, and only <code className="text-amber-300">dye cotton with stem</code> worked. Both the item being dyed and the dye reagent now support adjectives and ordinals (&ldquo;second&rdquo;, &ldquo;2&rdquo;, etc.), matching how every other item-targeting command in the game already works</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Hidden/Invisible Players Announcing Their Return on Reconnect</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A player who logs back in while Hidden, under the Invisibility or Phantom Form spells, or GM-invisible no longer broadcasts &ldquo;X arrives.&rdquo; to the room or &ldquo;** X has just entered the Realms&rdquo; globally &mdash; reconnecting only checked the GM invisibility/hidden flags before, not stealth or those spells</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.36.0 &mdash; August 28, 2026</h2>
            <p className="text-gray-400 mb-3">A new invasive spell, Truename, is implemented for the first time. Also two real fixes: a melee critical hit that&rsquo;s supposed to stun or knock down a monster wasn&rsquo;t actually disabling it, and group-following now handles separation and incapacitated followers consistently across every way the group can travel.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Spell: Truename</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Every player now has a hidden, made-up truename &mdash; never their real first/last name &mdash; randomly rolled and guaranteed unique the first time anything actually needs it: casting <code className="text-amber-300">CAST TRUENAME</code> on them, or them summoning/controlling a creature or inscribing a sigil/glyph</li>
                  <li>Cast on a summoned or controlled creature, Truename reveals its summoner&rsquo;s truename; cast on an item you inscribed with a sigil/glyph spell (Imprison Rune, the three elemental Glyphs, Death Scythe), it reveals whoever inscribed it &mdash; neither can put up any resistance</li>
                  <li>Cast on another player it&rsquo;s an aggressive act: their normal mental defenses apply and can make the spell fail, unless they&rsquo;ve <code className="text-amber-300">SUBMIT</code>ted first, which drops those defenses to almost nothing</li>
                  <li>Casting with no target given (or explicitly on <code className="text-amber-300">me</code>/<code className="text-amber-300">self</code>) reveals your own truename, the same default-to-self behavior every other targeted spell already has</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Stun/Knockdown From a Critical Hit Not Actually Applying</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>An &ldquo;Excellent Hit&rdquo; that rolls to stun or knock a monster down showed &ldquo;It is stunned!&rdquo; correctly, but wrote the flag onto a disposable copy of the monster instead of the real one tracked by the world &mdash; so the monster was free to attack again on its very next turn as if nothing had happened, sometimes less than a second later</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Group Following on Separation and Incapacitated Members</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Walking away from your leader through a door, gate, or other portal now breaks your membership in the group the same way walking through a plain compass exit already did &mdash; previously only directional movement cleared the link, so a portal could leave you still &ldquo;following&rdquo; someone you&rsquo;d actually left behind</li>
                  <li>When a group leader moves, a follower who&rsquo;s in round time, sitting, laying down, or stunned is no longer silently dragged along with the rest of the group &mdash; they&rsquo;re left behind and dropped from the group instead. If that was the leader&rsquo;s last follower, the leader stops being a group leader entirely</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.35.1 &mdash; August 27, 2026</h2>
            <p className="text-gray-400 mb-3">Three bug fixes: repeatable lockpicking on the second+ matching lock in a room, the Teeth of Shartan stream-jump only working once per direction, and several precious gems selling for a single copper instead of their real value.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Lockpicking a Second Matching Lock</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">PICK &lt;ordinal&gt; &lt;item&gt; WITH LOCKPICK</code> (e.g. <code className="text-amber-300">pick 2 door</code> or <code className="text-amber-300">pick second door</code>) now actually disambiguates when a room has more than one item with the same name &mdash; it previously ignored the ordinal entirely and reported &ldquo;You don&rsquo;t see anything locked here,&rdquo; matching how <code className="text-amber-300">OPEN</code>/<code className="text-amber-300">CLOSE</code>/<code className="text-amber-300">UNLOCK</code> already number matching items in the room</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: &ldquo;Jump Boulder&rdquo; Only Working Once Per Direction</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The stream-crossing boulders at the Teeth of Shartan (all four seasonal variants) let you jump across once each way, then refused with &ldquo;You can&rsquo;t do that&rdquo; on a repeat attempt &mdash; a one-line flag reset in the room&rsquo;s own script was being silently dropped by the script loader instead of running before every jump attempt, so the flag set by a successful jump never cleared. Bare reset lines like this one, sitting outside any <code className="text-amber-300">IF</code> block in a room&rsquo;s script, are now loaded and re-run on every interaction the way the original scripts intended</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Several Gems Selling for 1 Copper</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Sapphire, diamond, garnet, sardonyx, agate, coral, and topaz previously sold to shops for a single copper regardless of quality, since the code used to price gems only recognized ones flagged as spell reagents &mdash; and several genuine gem types were never flagged that way in the original data. Gem pricing is now keyed to the same item-number range (99&ndash;121) the Wrecked Ship&rsquo;s offering bowl already uses to recognize a valid gem, so every gem type &mdash; including quartz/crystal stones, which were also underpriced &mdash; now sells for its proper value</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.35.0 &mdash; August 25, 2026</h2>
            <p className="text-gray-400 mb-3">A pass focused on summoned and controlled creatures: buff spells like Strength, Haste, and Globe of Protection can now actually be cast on a familiar, elemental, or dominated undead instead of failing outright, and two real bugs affecting controlled undead are fixed along the way.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Feature: Buff Spells on Summoned &amp; Controlled Creatures</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Strength I/II/III, Agility I/II/III, Haste, Mystic Armor, and the whole Globe of Protection family (Globe of Protection I/II, Mass Protection, Spectral Shield, Ride the Lightning) previously only ever looked for a named player as a target, so casting one on a familiar, elemental, animated skeleton, or dominated undead failed with &ldquo;You don&rsquo;t see &lsquo;X&rsquo; here.&rdquo; Any caster &mdash; not just the pet&rsquo;s own summoner &mdash; can now target it by name</li>
                  <li>These aren&rsquo;t cosmetic: Strength and Agility scale a creature&rsquo;s effective attack and defense rating the same way they scale a player&rsquo;s, Mystic Armor and the Globe of Protection spells add real stacking defense, and Haste actually halves the creature&rsquo;s action-tick interval so a hasted pet acts and attacks twice as often &mdash; mirroring how Haste halves a player&rsquo;s round time</li>
                  <li>Buffing someone else&rsquo;s pet now sends them a heads-up (&ldquo;X casts Strength on your skeleton&rdquo;), the same way <code className="text-amber-300">COMMAND GUARD</code> already notifies a guarded player</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Controlled Undead Defending Hostile Monsters Instead of Fighting Them</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Undead dominated with Control Undead I/II kept their species&rsquo; original wild instinct to guard other monster types it&rsquo;s scripted to protect &mdash; a phantom caretaker, for example, guards zombies and zovembies in the wild. Bound to a player, it kept doing that instead of obeying its new master: bringing a controlled caretaker near a hostile zovembie made it &ldquo;guard&rdquo; the zovembie and intercept attacks meant for it, instead of fighting alongside its controller. A summoned or controlled creature no longer acts as an independent guardian of its own kind</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Item-Cast Reconstruction Healing the Living</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Reconstruction (337) correctly fizzles when <code className="text-amber-300">CAST</code> on a living target &mdash; it&rsquo;s an undead-only heal &mdash; but an item imprinted with it (like a rub-activated idol) used a separate item-triggered spell path that never had the same check, so the idol healed any player who rubbed it. Body Restoration I/II/III had the matching gap in the other direction: cast from an item on an undead target, it healed them instead of searing their undead flesh as damage. Both now match how the spells behave when cast normally</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.34.0 &mdash; August 14, 2026</h2>
            <p className="text-gray-400 mb-3">A security hardening pass to protect from bots &mdash; account registration is now guarded by a CAPTCHA challenge and a much tighter rate limit. Also, a mistyped or missing spell target no longer wastes the spell.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New: Account Registration Security</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Creating an account now requires solving a CAPTCHA challenge first &mdash; invisible to almost everyone, only escalating to an interactive checkbox or puzzle when the traffic pattern looks automated, so real players notice nothing while scripted mass-account creation gets blocked outright</li>
                  <li>The registration rate limit dropped from 5 attempts/minute to 3/hour per IP address &mdash; the old limit still allowed hundreds of accounts (and hundreds of verification emails) to be created in well under an hour from a single source</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Spells No Longer Wasted on a Bad Target</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Casting a spell at a target that doesn&rsquo;t exist &mdash; a typo, or nothing specified at all &mdash; used to permanently consume the spell&rsquo;s mana and clear it from being <code className="text-amber-300">PREPARE</code>d, forcing a full re-prepare even though nothing was ever actually cast. Every spell that resolves a named target (damage spells, buffs, item-enchantment spells, summon/command spells, and more) now leaves the prepared spell and its mana untouched when the target can&rsquo;t be found &mdash; a spell that genuinely gets cast but fails for some other reason (resisted, already in effect, wrong creature type) still costs the attempt as before</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.33.0 &mdash; August 12, 2026</h2>
            <p className="text-gray-400 mb-3">The big one: room containers like a player&rsquo;s home chest can now be marked persistent, so their contents actually survive a server restart instead of resetting every time. Also a new GM registry command, and a wide sweep of fixes to summoned creatures, item commands, and combat/social text.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Feature: Persistent Containers (Home Chests)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Room containers are normally rebuilt from scratch every restart, along with the rest of the world &mdash; anything a player <code className="text-amber-300">PUT</code> in a chest, bin, or other container was always gone by the next reboot. A specific room-item instance can now be flagged durable with <code className="text-amber-300">ITEMBIT19=1</code> on its <code className="text-amber-300">ITEM</code> line (or <code className="text-amber-300">EQUAL ITEMBIT19 1</code> from a script with that item in context), and its contents are written through to the database on every <code className="text-amber-300">PUT</code>/<code className="text-amber-300">GET</code> and restored on boot</li>
                  <li><code className="text-amber-300">@rdata</code> now shows a room item&rsquo;s <code className="text-amber-300">ItemBits</code> and, for containers, their current contents &mdash; neither was visible anywhere before, unlike <code className="text-amber-300">@iexamine</code> for inventory items</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New GM Command: @intnum3</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>INTNUM3 is a per-player identifier scripts lean on constantly &mdash; theft prevention, guildmaster/packleader checks in WOLFHOME.SCR, item ownership stamps &mdash; that GM staff used to track by hand on an external document. <code className="text-amber-300">@intnum3</code> alone lists every assignment, <code className="text-amber-300">@intnum3 &lt;plr&gt;</code> checks one player&rsquo;s value, and <code className="text-amber-300">@intnum3 &lt;plr&gt; &lt;val&gt;</code> assigns one, refusing if another player already has it (the shared GM sentinel value of 1 is exempt)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Summoned Creatures</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">COMMAND GUARD ME</code> was silently cancelling the creature&rsquo;s follow order the moment guard mode turned on, so it got left behind the next time you moved. Guarding is now purely additive &mdash; a creature can guard several people at once &mdash; and never touches who it&rsquo;s following; only <code className="text-amber-300">COMMAND FOLLOW</code> changes that</li>
                  <li>Bend Space I and II teleported the caster (and group) but left any summoned or guarding creature stranded in the room they left, since neither spell went through the normal movement code that brings summons along</li>
                  <li>Bend Space I and II also broke Hidden and Invisibility on cast &mdash; per the original session logs, a hidden or invisible caster stays unseen straight through the teleport</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed: Item Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">PUT</code> could never find a wielded weapon, so any scripted interaction that requires one to be actively held (like a weaponsmith&rsquo;s whetstone) always failed with &ldquo;You aren&rsquo;t carrying that,&rdquo; even right after wielding it</li>
                  <li><code className="text-amber-300">LEARN</code> counted scrolls differently than <code className="text-amber-300">EXAMINE</code> does, so <code className="text-amber-300">learn 12 scroll</code> could target a different scroll than <code className="text-amber-300">exam 12 scroll</code> just showed, or fail outright if anything non-scroll shared the name</li>
                  <li><code className="text-amber-300">@give</code> and <code className="text-amber-300">@take</code> silently deleted the item entirely when the target player wasn&rsquo;t currently online, instead of failing &mdash; both now refuse with a clear &ldquo;not online&rdquo; error</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">WHISTLE</code> always said &ldquo;You whistle innocently,&rdquo; whether you meant it that way or not, and had no way to whistle at someone &mdash; it&rsquo;s now a plain &ldquo;You whistle,&rdquo; with target support (<code className="text-amber-300">whistle mortif</code>)</li>
                  <li><code className="text-amber-300">PULL</code> now supports targeting another player (<code className="text-amber-300">pull mortif</code>) the same way other physical emotes do, respecting <code className="text-amber-300">AVOID</code></li>
                  <li>Invisibility told the caster &ldquo;You fade from sight&rdquo; &mdash; which they obviously can&rsquo;t see happen to themselves &mdash; instead of &ldquo;You feel a tingling sensation,&rdquo; per the original session logs</li>
                  <li><code className="text-amber-300">LOOK</code>/<code className="text-amber-300">EXAMINE</code> on a player listed health and injuries before worn equipment; the original always lists equipment (and any active magical effects) first</li>
                  <li>The <code className="text-amber-300">H&gt;</code> prompt indicator only ever showed for a manual <code className="text-amber-300">HIDE</code>, not for Invisibility or Phantom Form, even though both make you just as hard to see</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.32.0 &mdash; August 11, 2026</h2>
            <p className="text-gray-400 mb-3">Wizard&rsquo;s Armor, Spell Shield, and Cloak Mind were all secretly the same generic physical defense buff instead of what MAGIC.TXT actually describes them as &mdash; fixing Cloak Mind meant building an entirely new monster psionic attack system from scratch, since nothing existed for &ldquo;psi resistance&rdquo; to defend against. Also: a working Charge Wand, five new &ldquo;sigil&rdquo; item-warding trap spells, and two small player-command fixes.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Feature: Monster Psionic Attacks</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Monster psi disciplines (<code className="text-amber-300">DISCIPLINE</code>/<code className="text-amber-300">PSIUSE</code>/<code className="text-amber-300">PSISKILL</code>/<code className="text-amber-300">PSI</code> in the script data) were parsed and stored but only ever consumed for a monster&rsquo;s own passive defense bonus &mdash; no monster had ever actually attacked a player with one. Monsters with an offensive discipline (Kinetic Thrust, Pyrokinetics, Cryokinetics, Electrify, Psychic Blast/Crush/Terror/Pain) now windup and strike with it, mirroring the existing monster-spellcasting system (windup announcement, then a hit-flavor line and damage, dodgeable, and disruptable by taking a hit mid-charge, same as an interrupted spell)</li>
                  <li>Per GMSCRIPT.DOC (&ldquo;powerful psionic creatures should have well over 100 PSISKILL so as to defeat a player&rsquo;s natural resistance to psionics&rdquo;), every player now has a baseline psi-resistance rating even without Cloak Mind &mdash; a weak-to-moderate psionic monster can be shrugged off some of the time; a strong one usually still connects</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixed Spells: Wizard&rsquo;s Armor, Spell Shield, Cloak Mind</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Wizard&rsquo;s Armor (229), Spell Shield (234), and Cloak Mind (235) were all routed through the same generic timed-defense-buff spell handler as Mystic Armor or Globe of Protection, quietly granting flat physical <code className="text-amber-300">+N defense</code> &mdash; none of which matches what MAGIC.TXT documents for any of the three</li>
                  <li>Wizard&rsquo;s Armor now does what it&rsquo;s actually supposed to: &ldquo;no spell disruption&rdquo; &mdash; while active, taking a hit no longer breaks a prepared spell. Casting it surrounds the target in &ldquo;a yellow curtain of light&rdquo; instead of granting any defense bonus</li>
                  <li>Spell Shield now grants &ldquo;+25 magic resistance&rdquo; &mdash; a real, live mechanic: a 25% chance to deflect a spell a monster casts at the target outright, on top of the monster&rsquo;s own cast-chance and the target&rsquo;s dodge. Casting it wraps the target in &ldquo;an antimagical field&rdquo;</li>
                  <li>Cloak Mind now grants &ldquo;+25 psi resistance&rdquo; against the new monster psionic attacks above, and deliberately shows no line at all in a <code className="text-amber-300">LOOK</code>&rsquo;s active-effects list &mdash; the point of this one is that the target doesn&rsquo;t look warded. Casting it on someone else just says &ldquo;X seems changed.&rdquo;</li>
                  <li>All three still stack duration the same way every other timed defense spell does &mdash; 20 minutes per cast, recasting before it expires extends it, capped at 4 hours</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Spell: Charge Wand</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Charge Wand (243, &ldquo;Recharge Wand&rdquo; per MAGIC.TXT) requires mandrake root to prepare, then <code className="text-amber-300">CAST &lt;item&gt;</code> tops up the charges on a wand, rod, or trinket you&rsquo;re holding or wearing that already has a spell imprinted on it &mdash; it can&rsquo;t create a new magic item from scratch. Drains every point of your remaining mana and converts it into charges (remaining mana &divide; the imprinted spell&rsquo;s own mana cost, rounded up), added on top of whatever charges are already there</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Spells: Sigil Traps</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Imprison Rune (227), Thunder Glyph (125), Inferno Glyph (124), Ice Glyph (126), and Death Scythe (322) all share the same mechanic per MAGIC.TXT: &ldquo;cast upon an item, and attuned to the next person who touches them.&rdquo; Cast on an item you&rsquo;re holding, wearing, or one lying on the ground &mdash; including a door or gate. The first person to <code className="text-amber-300">TOUCH</code> it (or try to <code className="text-amber-300">OPEN</code> it while closed or locked) silently claims it and can go on handling it freely; anyone else springs the trap once and it disarms</li>
                  <li>Imprison Rune traps the intruder in a 5-minute force bubble (spell 231). Thunder/Inferno/Ice Glyph hit them with their own damage type at double the roll. Death Scythe conjures a Spectral Sword (345) at 5&times; damage</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SIT</code> from a laying position said &ldquo;You sit down.&rdquo; like sitting from standing; it now says &ldquo;You sit up.&rdquo;</li>
                  <li><code className="text-amber-300">ACT</code> always used your real name even while in Slime Form, Mist Form, or a Wolfling&rsquo;s wolf form &mdash; <code className="text-amber-300">ACT sloshes around</code> in Slime Form now shows &ldquo;A slime sloshes around&rdquo; instead of your name, matching how every other identity-masking system in the game already works</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.31.0 &mdash; August 10, 2026</h2>
            <p className="text-gray-400 mb-3">Two new spells &mdash; a stealthy Paranoia curse and a wild-card Dispel Lesser Magic &mdash; a spellcraft rebalance to help new casters actually land their first spells, and fixes to potion drinking, herb-based spell effects, and a room-routing bug that sent departure messages to the wrong room when climbing or slipping through a portal.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Spells: Paranoia and Dispel Lesser Magic</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Paranoia (226) settles a 20-minute creeping unease on its target: each real minute there&rsquo;s a 50% chance of one of thirteen unsettling echoes (&ldquo;Something taps you on the shoulder.&rdquo;, &ldquo;You hear a scream behind you!&rdquo;, and eleven others). Unlike every other spell, casting it at someone else produces no message at all to the caster, the target, or the room &mdash; the target has no way of knowing they&rsquo;ve been cursed &mdash; and it doesn&rsquo;t reveal a Hidden or Invisible caster the way casting normally does</li>
                  <li>Dispel Lesser Magic (401) strips one random active timed magical effect from its target &mdash; a buff, debuff, entangle, or defense spell &mdash; regardless of how much duration it had left. &ldquo;A deep red light twinkles around&rdquo; the target is visible to everyone in the room, but which effect actually faded, if any, is only reported privately to the target</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance: Easier Early Spellcasting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The base spellcraft success chance for casting any spell rose from 25% to 50% (still Empathy/10 + spellcraft skill&times;5% on top, capped at 95%) &mdash; a fresh level-1 caster with one rank of Spellcraft was landing spells far less often than a level-1 weapon user landed hits, since casters needed a favorable roll just to get the spell off at all, on top of a second resist roll most offensive spells still require against the target</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Drinking a bound potion showed backwards, over-verbose messages (&ldquo;You drink the potion from a reeking bottle engraved with the writing, &lsquo;Night Vision&rsquo;.&rdquo;) &mdash; now reads &ldquo;You drink the reeking potion from a bottle.&rdquo;, naming the potion itself rather than misapplying its color to the container, and no longer spoils which spell is bound to it</li>
                  <li><code className="text-amber-300">EAT</code> on a spell-bearing herb or mushroom only worked for a couple of hardcoded cases (Cure Poison, Body Restoration I) &mdash; anything else printed &ldquo;[Spell #318 effect coming soon.]&rdquo; even though the spell was fully implemented, e.g. a riyong mushroom&rsquo;s Body Restoration III. <code className="text-amber-300">EAT</code> now falls back to the same general spell-effect handling <code className="text-amber-300">DRINK</code> already used for potions</li>
                  <li><code className="text-amber-300">CLIMB</code> (e.g. the ladder in room 615) and slipping through a scripted portal via <code className="text-amber-300">STEAL</code> were sending the &ldquo;X leaves.&rdquo; departure message to the destination room instead of the room being left, because the room being left was read after the room-changing script had already moved the player. Both now capture the departing room first, matching how ordinary <code className="text-amber-300">GO</code> movement already handled it</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.30.0 &mdash; August 7, 2026</h2>
            <p className="text-gray-400 mb-3">Guild rank now advances automatically as you train, matching the original game&rsquo;s formula, and Menelian&rsquo;s traveling cottage in Grymwood no longer leaves a stray duplicate of itself behind as it moves.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Feature: Automatic Guild Rank Advancement</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Training a skill at your guild&rsquo;s own trainer now raises your rank in that guild by the build points spent &mdash; reconstructed from the original documented formula (&ldquo;ORGRANK = build points spent on training within guild&rdquo;), so rank reflects how much you&rsquo;ve actually trained there since joining, not your overall character level or experience</li>
                  <li>Automatic advancement caps at rank 199 (just below High Master/High Priest) &mdash; crossing into the 200+ tier still requires a GM&rsquo;s <code className="text-amber-300">@rank</code></li>
                  <li>Training now prints &ldquo;You are now rank X in the guild.&rdquo; whenever your displayed rank ticks up, matching the original flavor text</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Menelian&rsquo;s Cottage (Grymwood, room 128) periodically appeared with an extra duplicate of itself and a phantom door, and could leave the cottage stranded behind with its door missing after moving on &mdash; caused by the cottage&rsquo;s placement script reusing an item-ref slot the room already used for its own ground-snow decoration. Placing an item at a ref that&rsquo;s already occupied now replaces what was there instead of stacking a duplicate, which also protects any other script that reuses a room&rsquo;s item refs the same way</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.29.0 &mdash; August 6, 2026</h2>
            <p className="text-gray-400 mb-3">A fully working Scry spell &mdash; remote room visions and a two-step eye-of-scrying ritual &mdash; a brand new guild area, the Order of the Skull, and a wide sweep of commands that were leaking a disguised player&rsquo;s real name instead of their persona.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Spell: Scry</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Scry (215) has two uses. <code className="text-amber-300">CAST &lt;mark#&gt;</code> shows a brief vision of a marked room &mdash; full occupants, items, and exits, respecting <code className="text-amber-300">BRIEF</code> &mdash; without moving you there or revealing who&rsquo;s watching. Anyone actually standing in the scried room gets &ldquo;You have a brief yet distinct feeling that you are being watched.&rdquo;</li>
                  <li>The second use targets a carried eye (termite eye, sharkhor eye, newt eye, werewolf eye, etc.): prepare and cast Rite of Preparation (412, a newly added spell &mdash; previously mislabeled &ldquo;Bloodsight&rdquo; in the spell list and otherwise unimplemented) at the eye to turn it cloudy, then Scry at the cloudy eye to make it translucent. <code className="text-amber-300">LOOK IN</code> a translucent eye reveals the room where the last player death occurred, with a 1-in-10 chance per look that the eye crumbles to dust and is destroyed</li>
                  <li>Fixed a message-ordering bug shared with Bend Space (213/222): the success-roll line was being inserted before &ldquo;You gesture into the air.&rdquo; instead of after it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Guild: Order of the Skull</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A new necromancy-focused organization (28) with a six-room tower reachable via a climbable path from the cemetery trail near Fayd. Entry to the tower is restricted to Order members; inside, a Great Hall connects to a reagent shop (Anatomicatory), a skill-training room (Chamber of Necrology), and a hidden passage behind the throne &mdash; concentrate, pull, tap, or push the onyx skull revealed by looking behind the throne &mdash; leading up to the Skull Lord&rsquo;s private chamber</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Disguise Command</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">DISGUISE</code> with no field value now always lists the basic personas (trader, merchant, lawkeeper, priest, commoner, beggar) available regardless of skill rank, instead of only mentioning them below rank 10</li>
                  <li><code className="text-amber-300">DISGUISE LIST &lt;#&gt;</code> now shows Hairstyle and Haircolor as separate lines instead of blending them into one &ldquo;Hair&rdquo; entry</li>
                  <li>New <code className="text-amber-300">DISGUISE CLEAR &lt;#&gt;</code> command resets a save slot back to empty</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes: Disguise Identity Leaks</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A disguised player&rsquo;s real name was leaking through instead of their persona in a large number of places: tending wounds (self, another player, or a monster/corpse); wielding or unwielding a weapon or shield, wearing or removing an item; eating, drinking, picking up, and dropping items (including coins and <code className="text-amber-300">GET ALL</code> / <code className="text-amber-300">GET ALL FROM</code> a container); following, holding, leaving, and disbanding a group, including the equivalent messages when a group leader or member disconnects; picking a lock; opening, closing, locking, and unlocking a door, gate, or chest; giving an item or money to another player; every step of crafting (mining, smelting/forging, weaving, dyeing, foraging, alchemy, jewelcraft, engraving); buying from a shop; dumping a container; and logging out (&ldquo;X fades from the Realms&rdquo;)</li>
                  <li>Leveling up no longer announces a disguised player&rsquo;s advancement to the room at all, rather than exposing their real name</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.28.0 &mdash; August 5, 2026</h2>
            <p className="text-gray-400 mb-3">Nine new Enchantment spells &mdash; temporary creature domination and a full suite of concealment/transformation magic &mdash; plus a rebuilt <code className="text-amber-300">HEALTH</code> command, a new <code className="text-amber-300">FATIGUE</code> command, an optional reagent bonus reconstructed from a 1990s session log, and a handful of smaller fixes.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Spells: Temporary Domination</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Command (205), Domination I (206), and Domination II (214) let a caster temporarily seize control of a living (non-undead) creature &mdash; the same <code className="text-amber-300">COMMAND</code>-verb control (<code className="text-amber-300">FOLLOW</code>, <code className="text-amber-300">STAY</code>, <code className="text-amber-300">GUARD</code>, <code className="text-amber-300">ATTACK</code>, <code className="text-amber-300">LOOK</code>, <code className="text-amber-300">SAY</code>, <code className="text-amber-300">BEGONE</code>) already granted by a summoned elemental, but only for the duration, and only against a creature at or below a body-point ceiling based on its <em>current</em> body points, not its max: Command 50 BP for 2 minutes, Domination I 100 BP for 20 minutes, Domination II 200 BP for 20 minutes. Recasting on the same creature resets the duration instead of stacking it</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Spells: Concealment &amp; Transformation</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Invisibility (225), Mass Invisibility (212), and Phantom Form (248) have no duration &mdash; the target stays concealed until they smile, cast a spell (preparing doesn&rsquo;t count, only the actual cast), or attack. All three can be cast on yourself or a named player in the room</li>
                  <li>See Hidden (405) reveals every hidden, invisible, or phantom-formed player in the room: a hidden player shows as &ldquo;You see something.&rdquo;, an invisible one shows their real effective name (accounting for wolf form, disguise, mist, or slime), and Phantom Form always shows as &ldquo;You see a shimmering grey form.&rdquo; no matter who it actually is</li>
                  <li>Mist Form (232) and Slime Form (245) &mdash; self-only transforms lasting until <code className="text-amber-300">TRANSFORM</code> reverts them (15-second roundtime, &ldquo;You congeal back into your body.&rdquo;). Both block attacking, casting, wearing/removing items, all speech, and every emote (even a smile), and lock your inventory entirely (<code className="text-amber-300">INVENTORY</code>, <code className="text-amber-300">GET</code>, <code className="text-amber-300">DROP</code>, <code className="text-amber-300">PUT</code>, <code className="text-amber-300">WIELD</code>, <code className="text-amber-300">UNWIELD</code>, <code className="text-amber-300">GIVE</code>) so there&rsquo;s no way to fall back on a magic item instead. Mist Form grants full immunity to physical and magical damage &mdash; including bleeding, poison, and disease ticks &mdash; plus flight/ascend/descend and passing through closed doors and gates unless they&rsquo;re flagged <code className="text-amber-300">SEALED</code>; Slime Form only reduces damage taken to 10% (also skipping DOT ticks entirely), with none of the mobility perks. Successfully casting either immediately breaks Plant Snare and Imprison. Both appear in room listings and <code className="text-amber-300">EXAMINE</code> as &ldquo;some mist&rdquo; / &ldquo;a slime&rdquo; instead of your real name</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">HEALTH</code> rewritten to match the original session-capture format (&ldquo;You have 256/276 body points.&rdquo;) and now shows your current bleeding/poison/disease drain rate per minute when any are active, in place of the old vague &ldquo;You are moderately wounded.&rdquo; descriptor</li>
                  <li>New <code className="text-amber-300">FATIGUE</code> command (abbreviates to <code className="text-amber-300">FAT</code>) &mdash; shows current/max Mana, Psi, and Fatigue, split out of <code className="text-amber-300">HEALTH</code> into its own command</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Items &amp; Reagents</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A moonstone can now be used as an optional <code className="text-amber-300">PREPARE</code> reagent for any spell that doesn&rsquo;t already require one of its own &mdash; <code className="text-amber-300">PREPARE &lt;spell&gt; WITH &lt;moonstone&gt;</code> consumes it for a +25% bonus to that cast&rsquo;s success chance, reconstructed from a 1990s player session log where a moonstone was used exactly this way alongside Freezing Sphere</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A room&rsquo;s bare-verb <code className="text-amber-300">SMELL</code>/<code className="text-amber-300">LISTEN</code>/<code className="text-amber-300">SNIFF</code> script (no item targeted) was silently dropping everything after a <code className="text-amber-300">PLREVENT</code>/<code className="text-amber-300">CONTPLREVENT</code> pause &mdash; e.g. the wolfling cave&rsquo;s cleansing-smoke effect on <code className="text-amber-300">SMELL</code> never actually applied its second half</li>
                  <li><code className="text-amber-300">OPEN</code> on a container with something inside now says &ldquo;You open the chest, revealing a rusty key and 12 gold.&rdquo; instead of stopping at &ldquo;You open the chest.&rdquo;</li>
                  <li>Call Storm (501) now has its own flavor text &mdash; &ldquo;Energy crackles between &lt;caster&gt;&rsquo;s fingertips and then lances skyward.&rdquo; &mdash; instead of a generic &ldquo;gestures and casts&rdquo; line</li>
                  <li>New kill-flavor line for heat/fire deaths: &ldquo;Internal organs stew in their own juices. Throw another on the barbe&rsquo;, mate.&rdquo;</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.27.1 &mdash; August 4, 2026</h2>
            <p className="text-gray-400 mb-3">Three long-dormant Enchantment spells brought to life &mdash; Silence, Imprison, and Identify previously did nothing when cast &mdash; plus a couple of message-ordering fixes.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Enchantment Spells</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Silence (219) now silences its target for a full minute &mdash; unable to <code className="text-amber-300">SAY</code>/<code className="text-amber-300">'</code>/<code className="text-amber-300">YELL</code>/<code className="text-amber-300">SING</code>/<code className="text-amber-300">RECITE</code>, and since casting requires speech, unable to cast any spell either. Recasting resets the duration back to a full minute rather than stacking. A monster flagged <code className="text-amber-300">SILENCEIGNORE</code> (one that casts via hand movements or symbols instead of speech, per GMSCRIPT.DOC) keeps casting right through it</li>
                  <li>Imprison (231) now traps its target in a blue force bubble for 5 minutes &mdash; they can&rsquo;t attack anyone or cast any spell, including on themselves, so they can&rsquo;t even attempt to dispel it. The bubble works both ways: nobody else can land a physical or spell attack on the trapped target either. An imprisoned monster now shows &ldquo;(imprisoned)&rdquo; in room listings</li>
                  <li>Identify (228) now names the exact spell bound to an item and how many charges remain, the precise counterpart to Detect Magic&rsquo;s vaguer &ldquo;glows a soft blue&rdquo; hint</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed a handful of spells whose cast messages named the target (Call Meteor, Chain Lightning, Siryx&rsquo;s Terrible Tentacles) showing the success roll before the opening gesture line instead of after it, unlike every other targeted spell</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.27.0 &mdash; August 3, 2026</h2>
            <p className="text-gray-400 mb-3">A full Disguise skill &mdash; compose and wear a persona that blends seamlessly into the world&rsquo;s common NPCs or a custom identity of your own, with matching movement, speech, and appearance across every system that shows a player&rsquo;s identity &mdash; a merged room-look format matching the original game&rsquo;s style, and a sweep of related bugs including a Rakes guild password that echoed but never actually let anyone in.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Feature: Disguise Skill</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">DISGUISE &lt;slot&gt; &lt;field&gt; &lt;value&gt;</code> composes a saved persona &mdash; each Disguise rank unlocks a new field to change (1 name, 2 gender, 3 hair color/style, 4 skin/eye color, 5 age, 6 apparent strength, 7 height, 8 weight, 9 race, 10 a custom name of your own instead of a generic one), and grants a save slot every 2 ranks, up to 5</li>
                  <li><code className="text-amber-300">DISGUISE APPLY &lt;slot&gt;</code> puts one on (<code className="text-amber-300">[Round: 30 sec]</code>), <code className="text-amber-300">DISGUISE REMOVE</code> takes it off (<code className="text-amber-300">[Round: 15 sec]</code>), and <code className="text-amber-300">DISGUISE LIST</code> / <code className="text-amber-300">DISGUISE LIST &lt;slot&gt;</code> review what you&rsquo;ve composed. Bare <code className="text-amber-300">DISGUISE</code> shows instructions tailored to your current rank</li>
                  <li>Below rank 10, your name is restricted to one of the game&rsquo;s generic town NPC types &mdash; commoner, trader, merchant, lawkeeper, beggar &mdash; and disguised as one of those, you&rsquo;re indistinguishable from the real thing: your name gets the same article (&ldquo;a commoner&rdquo;), you wander and arrive the way those NPCs do (&ldquo;A commoner wanders south.&rdquo; / &ldquo;has arrived.&rdquo; instead of &ldquo;goes/arrives&rdquo;), and <code className="text-amber-300">EXAMINE</code> skips straight to the description with no &ldquo;You look at X.&rdquo; opener, exactly like looking at a genuine NPC of that type</li>
                  <li>At rank 10+, a custom persona can have a full first and last name; room lists and broadcasts still show only the first name (matching how real players are always shown), with the full name reserved for <code className="text-amber-300">EXAMINE</code></li>
                  <li>Your disguised identity now carries through everywhere another player would see or address you &mdash; <code className="text-amber-300">LOOK</code>, <code className="text-amber-300">WHISPER</code>, <code className="text-amber-300">CONTACT</code>, a summoned creature&rsquo;s <code className="text-amber-300">COMMAND FOLLOW/GUARD/ATTACK</code>, and the broadcast text for combat, movement, spellcasting, and emotes all resolve and display your disguise instead of your real name while one is worn</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Room Look Overhaul</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Players and monsters/NPCs are now listed together in one sentence (&ldquo;You see Rion, a lawkeeper and a commoner.&rdquo;) instead of two separate ones, and players are shown by first name only &mdash; matching the original 1990s format &mdash; instead of full name plus race</li>
                  <li>Items now get their own sentence (&ldquo;A table is here.&rdquo;, &ldquo;A glass and some wine are here.&rdquo;), matching the original session-capture wording, instead of being folded into a &ldquo;You see&hellip;&rdquo; sentence</li>
                  <li>The five generic town NPC types (commoner, trader, merchant, lawkeeper, beggar) now get a full randomly-rolled appearance on <code className="text-amber-300">LOOK</code> &mdash; race, gender, age, build, eyes, skin, hair &mdash; generated once per spawn and cached so looking twice shows the same person, instead of a flat &ldquo;You see a trader.&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A script using <code className="text-amber-300">MOVEGROUP</code> from an <code className="text-amber-300">IFSAY</code> block &mdash; like the Rakes guild hall&rsquo;s &ldquo;admit&rdquo; password at Geoffrey the wine cellar doorman &mdash; played out its flavor text but never actually relocated anyone, since <code className="text-amber-300">IFSAY</code> scripts only ever handled the single-player <code className="text-amber-300">MOVE</code> action, not <code className="text-amber-300">MOVEGROUP</code></li>
                  <li>Items placed inside a container via <code className="text-amber-300">PUT</code>/<code className="text-amber-300">NEWPUT</code> (e.g. wine poured into a glass) were showing up as loose items lying on the floor in addition to being in the container &mdash; room <code className="text-amber-300">LOOK</code> now correctly hides anything marked as being inside another item</li>
                  <li>An <code className="text-amber-300">@invis</code> GM moving through a portal (door, arch, etc.) leaked their real name in the &ldquo;X goes through Y.&rdquo;/&ldquo;X arrives.&rdquo; messages, even though speech already correctly anonymized them as &ldquo;Something says&hellip;&rdquo; &mdash; portal movement is now silent for concealed players, matching ordinary directional movement</li>
                  <li><code className="text-amber-300">@editem</code> couldn&rsquo;t set any multi-word field except <code className="text-amber-300">tail</code> &mdash; added <code className="text-amber-300">examinedesc</code> (sets an item archetype&rsquo;s <code className="text-amber-300">EXAMINE</code> text) and generalized the multi-word-value parsing instead of hardcoding it to one field</li>
                  <li><code className="text-amber-300">EXAMINE</code> on an item with a custom examine description showed a redundant &ldquo;You look at your X.&rdquo; line before the description; it now prints just the description, matching the original game</li>
                  <li><code className="text-amber-300">APPEARANCE</code> with no argument now clears your custom appearance line instead of just redisplaying it &mdash; there was previously no other way to reset it</li>
                  <li><code className="text-amber-300">@speech &lt;name&gt;</code> with no verb phrase now resets that player&rsquo;s speech pattern to default, instead of failing with a usage error</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.26.0 &mdash; August 2, 2026</h2>
            <p className="text-gray-400 mb-3">A new Highlander gem-molding ability, casting a spell now actually breaks stealth and invisibility the way preparing one doesn&rsquo;t, monsters that flee combat properly release everyone who was fighting them, and a wide sweep of command-abbreviation and script-hijack bugs uncovered while chasing down a single quirky item.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Highlander Ability</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">MOLD &lt;gem&gt;</code> &mdash; Highlanders can now work a chipped or cracked gem into a polished one (e.g. <code className="text-amber-300">MOLD chipped diamond</code> or <code className="text-amber-300">MOLD 3 diamond</code>), raising its resale value. There&rsquo;s always some risk of botching it: a fresh Highlander has a 20% chance to ruin the gem instead (leaving it permanently damaged and un-moldable), dropping 1% per level to a permanent floor of 1%. A successful mold raises the gem&rsquo;s value by 25% at level 1, up to a 5%-per-level bonus capped at a 100% increase. A gem already polished, or already ruined from a prior botch, can&rsquo;t be molded again</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Spellcasting &amp; Stealth</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Casting a spell (not preparing one) now reveals a hidden or invisible caster &mdash; the spoken words and hand gestures give away your position the moment you actually cast, even on a failed or fumbled attempt. <code className="text-amber-300">PREPARE</code> stays silent by comparison: onlookers just see &ldquo;Something prepares a spell.&rdquo; while you remain concealed right up until the cast itself</li>
                  <li>Invisibility (225) now actually breaks when you cast any other spell, on top of already breaking when you attack</li>
                  <li>An invisible player who <code className="text-amber-300">SMILE</code>s now fades back into view &mdash; the expression gives away your position even when the rest of you shouldn&rsquo;t be seen. Psionic powers still don&rsquo;t reveal you, since they&rsquo;re worked by thought alone</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When a monster flees combat, everyone who was fighting it is now automatically taken out of combat, the same way it already worked on a kill &mdash; previously only the monster&rsquo;s own target reference was cleared, leaving players stuck thinking they were still fighting a monster that had already left the room</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Command &amp; Script Engine Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed a latent bug in command-abbreviation resolution: nine verbs (<code className="text-amber-300">TOUCH</code>, <code className="text-amber-300">THINK</code>, <code className="text-amber-300">TAP</code>, <code className="text-amber-300">RUB</code>, <code className="text-amber-300">RECITE</code>, <code className="text-amber-300">PROMPT</code>, <code className="text-amber-300">FULL</code>, <code className="text-amber-300">DEPART</code>, <code className="text-amber-300">BRIEF</code>) were accidentally listed twice in the verb registry, which made the ambiguity checker think a verb collided with itself and refuse to resolve any abbreviation of it at all</li>
                  <li><code className="text-amber-300">APPRAISE</code> was missing from the verb registry entirely, so no abbreviation of it could ever resolve (only the fully-typed word worked, by coincidence)</li>
                  <li>Several genuinely ambiguous short abbreviations now resolve to their more commonly used meaning instead of failing outright: <code className="text-amber-300">mas&rarr;MASSAGE</code>, <code className="text-amber-300">pro&rarr;PROJECT</code>, <code className="text-amber-300">sel&rarr;SELL</code>, <code className="text-amber-300">fli&rarr;FLIP</code>, <code className="text-amber-300">poi&rarr;POINT</code>, <code className="text-amber-300">sla&rarr;SLAP</code>, <code className="text-amber-300">hea&rarr;HEADSHAKE</code>, <code className="text-amber-300">lea&rarr;LEAN</code>, <code className="text-amber-300">sni&rarr;SNIFF</code>, <code className="text-amber-300">cur&rarr;CURSE</code>, and <code className="text-amber-300">dro&rarr;DROP</code> &mdash; each runner-up verb (e.g. MASTER, POISON, SLAY, HEALTH) stays reachable with one more letter or the full word</li>
                  <li><code className="text-amber-300">WEAR</code>, <code className="text-amber-300">OPEN</code>, <code className="text-amber-300">CLOSE</code>, <code className="text-amber-300">LATCH</code>, <code className="text-amber-300">SELL</code>, <code className="text-amber-300">APPRAISE</code>, and <code className="text-amber-300">PROJECT</code> all shared the same bug: each rejected a target as mechanically ineligible (not wearable, not a container, no shop nearby, no psi discipline prepared, etc.) before ever giving that item&rsquo;s own scripted reaction a chance to run &mdash; so an item designed to hijack one of these verbs unconditionally (regardless of its own type or the caster&rsquo;s state) could never actually do so. All seven now check for that scripted reaction first</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.25.0 &mdash; July 31, 2026</h2>
            <p className="text-gray-400 mb-3">Wolfling wolf-form transformation is now a real disguise &mdash; a generated animal description, growled/snarled speech, wolf-only emotes, and an anonymized &ldquo;a wolf&rdquo; everywhere a transformed wolf acts &mdash; plus prepared spells can now actually be interrupted by taking a hit (with Wizard&rsquo;s Armor as the ward against it), and Nyraine&rsquo;s long-isolated coastal farmlands are finally reachable.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Wolf Form (Wolfling)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">LOOK</code> at a transformed Wolfling now generates a real wolf description (age, gender, eye color, and fur color mirroring hair color, or black if bald in human form), followed by health and any wounds &mdash; described with paw/foreleg/hind-leg wording &mdash; instead of showing their real name, race, build, or any GM-set <code className="text-amber-300">@line1-3</code> text. Worn gear and a custom <code className="text-amber-300">APPEARANCE</code> line are hidden too, all reverting to the normal human description (custom or generated) the moment they transform back</li>
                  <li>Speech becomes growls (<code className="text-amber-300">SAY</code>) and snarls (<code className="text-amber-300">EXCLAIM</code>) while transformed &mdash; asking a question still reads as &ldquo;asks&rdquo;. A custom speech adverb is ignored while in wolf form</li>
                  <li>A transformed wolf&rsquo;s identity is now hidden as &ldquo;a wolf&rdquo; everywhere they act, not just when looked at or spoken to &mdash; <code className="text-amber-300">SAY</code>/<code className="text-amber-300">WHISPER</code>/<code className="text-amber-300">YELL</code>, every emote, combat round messages, arriving/leaving a room (including logging in already transformed), <code className="text-amber-300">SIT</code>/<code className="text-amber-300">STAND</code>/<code className="text-amber-300">KNEEL</code>/<code className="text-amber-300">LAY</code>, and <code className="text-amber-300">%N</code> in room/item scripts. <code className="text-amber-300">THINK</code> and <code className="text-amber-300">CONTACT</code> still use the real name, since telepathy isn&rsquo;t something anyone could physically observe</li>
                  <li>New wolf-only emotes: <code className="text-amber-300">WAG</code> (wags tail, overriding the human finger-wag), <code className="text-amber-300">SNIFF</code>, <code className="text-amber-300">LICK</code> (a sloppy lick, replacing the human kiss/lick-all-over-body variants), <code className="text-amber-300">SHAKE</code>, and <code className="text-amber-300">POUNCE</code> (around, or on a target)</li>
                  <li><code className="text-amber-300">LOOK WOLF</code>, and ordinals like <code className="text-amber-300">LOOK 2 WOLF</code>/<code className="text-amber-300">LOOK 3 WOLF</code>, now correctly disambiguate multiple wolves sharing a room &mdash; which also surfaced and fixed a pre-existing bug where the online-player list was built by ranging over a Go map (randomized order on every call), making any &ldquo;2nd/3rd match&rdquo; targeting unstable from one command to the next</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Spellcasting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A fumbled spell cast (backfire) now lands on a random body part with a real recorded wound, same as any other hit, instead of just subtracting body points with nothing to show for it</li>
                  <li>Prepared spells can now actually be interrupted &mdash; taking a hit while mid-cast (from a monster&rsquo;s attack, special attack, spell, or an item trap) breaks the prepared spell, mirroring the <code className="text-amber-300">NONDISRUPTABLE</code> flag already documented for disrupting a monster&rsquo;s own casting. Wizard&rsquo;s Armor (229) is the ward against it &mdash; while active, taking a hit no longer breaks a prepared spell</li>
                  <li>Added a missing electrical kill-flavor line: &ldquo;Spectacular charge electrolyzes water in body.&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">World Connections</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed a duplicate room-numbering bug in Nyraine (all four seasonal script variants) where three separate content passes had silently overwritten each other&rsquo;s room definitions, leaving the Farmlands area &mdash; and a Rocky Trail/Outcropping/Troll Caves connection &mdash; completely unreachable, with several nearby exits pointing at the wrong rooms. Renumbered the orphaned Farmlands rooms onto free room numbers and reconnected them via City Gates and the coastal Lower Rocky Trail, so the route from the Inner Sea dock through Nyraine to its farmlands finally works end to end</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@set</code> can now edit a player&rsquo;s <code className="text-amber-300">EYECOLOR</code>, <code className="text-amber-300">HAIRCOLOR</code>, <code className="text-amber-300">HAIRSTYLE</code>, and <code className="text-amber-300">SKINCOLOR</code> &mdash; previously any string value was rejected before the command even checked which field you&rsquo;d named, so only numeric fields could be set at all. Values are validated against the same fixed choice lists used at character creation, and <code className="text-amber-300">@edpl</code>&rsquo;s summary now also shows age/height/weight/eyes/skin/hair</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.24.0 &mdash; July 30, 2026</h2>
            <p className="text-gray-400 mb-3">WEAR and REMOVE now actually run item scripts, three previously-inert Conjuration spells imbue weapons with a temporary elemental crit, and Thunder Call gets its own flavor text plus a missing electrical kill message.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Script Engine</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">WEAR</code> and <code className="text-amber-300">REMOVE</code> never ran any item scripts at all &mdash; unlike <code className="text-amber-300">GET</code>, <code className="text-amber-300">EAT</code>, <code className="text-amber-300">GO</code>, and <code className="text-amber-300">TOUCH</code>, which already did. Every <code className="text-amber-300">IFPREVERB WEAR/REMOVE</code> and <code className="text-amber-300">IFVERB WEAR/REMOVE</code> block in the world was silently dead code &mdash; cursed items that should resist removal, a heartstone that should graft onto your chest, and a stairway in Idemmu Ag that checks whether you&rsquo;re wearing boots all did nothing. Both commands now run the same script hooks the rest of the verb set already does</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Spells</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Storm Blade, Inferno Blade, and Winter Blade (135/136/137) previously did nothing at all when cast. They now imbue your wielded weapon with a temporary elemental crit &mdash; 20% chance per hit for 1&ndash;20 bonus damage, lasting 20 minutes (recasting extends the timer, 4-hour cap) &mdash; the same crit mechanic already used by ore-forged elemental weapons. A weapon that already carries a crit of its own (forged-in element or a slayer bonus) can&rsquo;t accept the spell</li>
                  <li>If the weapon has a free adjective slot, it&rsquo;s marked fiery/icy/electric for the duration and reverts automatically when the spell fades; the imbue lives on the weapon itself, so wielding, unwielding, or giving it to someone else carries the effect along for whatever time is left</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat &amp; Spell Messages</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Thunder Call (116) had no unique flavor text of its own; it now beckons a bolt of lightning down from the storm clouds and deals burn damage, matching the original session-capture wording</li>
                  <li>Added a missing kill-flavor line for deaths by electrical damage (both a direct spell hit and a weapon elemental crit), and fixed the same gap for fire-crit kills</li>
                  <li>Damage spells were broadcasting the exact damage number, wound severity, and body part to everyone in the room, not just the caster &mdash; bystanders now see the same vague damage tier (e.g. &ldquo;Awesome damage.&rdquo;) melee combat already shows them</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.23.0 &mdash; July 29, 2026</h2>
            <p className="text-gray-400 mb-3">Karhad&rsquo;s mountain trail now connects both directions, and the long-isolated coastal city of Nyraine is reachable for the first time &mdash; a new sailing ship ferries passengers across the Inner Sea between the two.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">World Connections</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The Teeth of Shartan trail up to Karhad previously only worked in one direction (down to the Inner Sea region, at the dam) &mdash; a matching climbable trail back up now exists on the Inner Sea side, so the route works both ways</li>
                  <li>Nyraine, a fully-built coastal city that had no connection at all to the rest of the world, is now reachable by sea &mdash; Captain Aldous Kestrel and the crew of the <em>Windrunner</em> run passage between the Inner Sea docks and Nyraine&rsquo;s own dock for two silver each way. <code className="text-amber-300">PAY</code> the captain, then board via the gangplank (<code className="text-amber-300">GO</code>) &mdash; the ship makes way, cuts across open water, and arrives on the far shore over the course of the crossing</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.22.0 &mdash; July 28, 2026</h2>
            <p className="text-gray-400 mb-3">A wide sweep of container bugs (carried and worn alike, coins included), a crafting-economy fix so forged items are actually worth something, several scripted verbs that were silently ignoring an item&rsquo;s own response, and two revived Druidic spells.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Containers</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">GET &lt;coins&gt; FROM &lt;container&gt;</code> never recognized a coin pile sitting inside a container (it&rsquo;s stored differently than a normal item) and reported &ldquo;You don&rsquo;t see that in there.&rdquo; even when <code className="text-amber-300">LOOK IN</code> showed coins present; <code className="text-amber-300">GET ALL FROM</code> was worse &mdash; it silently destroyed any coins in the container instead of adding them to your purse. Both fixed</li>
                  <li>Worn containers (backpack, waistpack, etc.) were invisible to <code className="text-amber-300">OPEN</code>, <code className="text-amber-300">CLOSE</code>, <code className="text-amber-300">PUT &hellip; IN</code>, <code className="text-amber-300">GET &hellip; FROM</code>, and <code className="text-amber-300">GET ALL FROM</code> &mdash; only a container held in your hands or lying on the ground worked. All five now check worn items too, with the same priority a carried container already had</li>
                  <li>Fixed container capacity to match the documented meaning of the two fields: <code className="text-amber-300">INTERIOR</code> caps the total <code className="text-amber-300">VOLUME</code> of everything held inside (it was being used as a raw item-count limit), and a container&rsquo;s own <code className="text-amber-300">VOLUME</code> governs whether a single item is too bulky to fit through the opening at all (it was being used as the total capacity) &mdash; a backpack meant to hold 40 volume of gear was actually being capped by its own small carried-bulk value</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting &amp; Treasure Economy</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A weapon or piece of armor forged via Weaponsmithing never had a resale value set at all &mdash; it sold for about a copper no matter what metal it was made from. Now scales with the skill level required to craft it, capped at half of whatever the raw metal actually cost to buy, so cheap material can&rsquo;t be laundered into profit by forging and reselling it</li>
                  <li>Monster-dropped jewelry, spell scrolls, and potions found in treasure containers had the identical problem &mdash; no value was ever set on them at all (only gems were handled correctly). All three now scale with treasure level and, for jewelry and potions, the power of any bound spell</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">REPAIR</code> always checked the first inventory item matching the name and gave up immediately if that particular one wasn&rsquo;t damaged &mdash; carrying two items sharing a name (one damaged, one not) meant the damaged one could never be reached and repaired. It now keeps looking until it finds an actually damaged match</li>
                  <li>Weapon Clash now factors in Agility (+1 resistance per 5 points) alongside the weapon&rsquo;s own weight/adjective-based hardness, giving more agile characters better odds of keeping their own weapon undamaged</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Spells</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Sunray (Druidic 519) was dealing heat damage; it&rsquo;s supposed to stun instead &mdash; it now blinds and stuns the target for 4&ndash;6 seconds (two 1&ndash;2 rolls plus 2)</li>
                  <li>Claw Growth (Druidic 518) previously had no effect at all when cast. It now grows natural claws usable whenever you aren&rsquo;t wielding a weapon &mdash; damage and Natural Weapons skill bonus matching a real claw weapon &mdash; lasting 20 minutes (re-casting while active adds another 20 minutes rather than resetting the timer), castable on yourself only, and immune to weapon-clash damage since there&rsquo;s no physical weapon to break</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Script Engine &amp; Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">%A</code> (the capitalized item name/article, e.g. &ldquo;The happy fun ball&rdquo;) was never expanded in scripts and printed literally &mdash; only lowercase <code className="text-amber-300">%a</code> worked</li>
                  <li><code className="text-amber-300">DRINK</code> and <code className="text-amber-300">EAT</code> only ever considered items typed FOOD/LIQUID/LIQCONTAINER, so an item with its own scripted response to one of these verbs but no matching type could never trigger it. Both now fall back to the same generic script dispatch <code className="text-amber-300">PUSH</code>/<code className="text-amber-300">PUNCH</code>/<code className="text-amber-300">TURN</code> already use</li>
                  <li><code className="text-amber-300">FLIP</code> only ever checked items lying in the room, never anything you were carrying</li>
                  <li><code className="text-amber-300">ACTBRIEF</code> now reflects each viewer&rsquo;s own preference &mdash; previously the <em>actor&rsquo;s</em> own ACTBRIEF setting controlled whether everyone else in the room saw parentheses around their <code className="text-amber-300">ACT</code> message, instead of each player&rsquo;s own toggle</li>
                  <li>Fixed the &ldquo;Experience Points until next Build Point&rdquo; counter reading roughly 1000 XP higher than it should for most of a level, due to a mismatched starting-build-point baseline in the calculation</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New GM Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@stat &lt;name&gt;</code> and <code className="text-amber-300">@skill &lt;name&gt;</code> &mdash; show a GM the exact same <code className="text-amber-300">STATUS</code> page or <code className="text-amber-300">SKILLS</code> list a player would see themselves, for any player by name (online or offline)</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.21.0 &mdash; July 27, 2026</h2>
            <p className="text-gray-400 mb-3">Two core script-interpreter bugs fixed that silently no-op&rsquo;d across dozens of scripts game-wide, a magic/psi resistance overhaul affecting roughly half the bestiary, several dyeing and weaving fixes, and spell fumbles now actually do something instead of just fizzling.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Script Interpreter</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">IFVAR X == N</code> (double equals) always evaluated false &mdash; only single <code className="text-amber-300">=</code> was recognized as equality. Silently broke every script using the typo&rsquo;d double-equals form, including a Keep gate password puzzle and an orb-tap stairway reveal that could never trigger no matter how correctly you performed the sequence</li>
                  <li><code className="text-amber-300">EQUAL</code>/<code className="text-amber-300">ADD</code>/<code className="text-amber-300">SUB ITEMADJ1-3</code> were a total no-op &mdash; the interpreter had no write case for that variable prefix at all (reads worked, writes silently did nothing). Affects roughly 300 script lines across the world; discovered via a sap reagent that was supposed to change state when lit but never did</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Magic &amp; Psionics</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Monster <code className="text-amber-300">RESIST</code>/<code className="text-amber-300">PSIRESIST</code> values (a rating stat, same family as Attack/Defense, ranging into the thousands) were being compared directly against a 0&ndash;99 roll &mdash; any monster with a resist rating of 100 or higher (roughly 48% of the bestiary) auto-resisted every spell and psi attack, unconditionally, regardless of caster skill</li>
                  <li>Resistance now scales against the caster&rsquo;s own rating (Spellcraft skill + Empathy for spells, Psionics/school skill + Willpower for psi), using the same rating-vs-rating formula melee ToHit already uses &mdash; no monster is unhittable, no resist is a sure thing</li>
                  <li>A fumbled spell cast (roll of 100) previously just printed &ldquo;the spell backfires&rdquo; and did nothing at all. It now actually backfires: damage spells hurt the caster instead of the intended monster, and heal/defense/buff spells land on the caster instead of whoever else they were aimed at</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Dyeing &amp; Weaving</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">DYE</code> only ever searched your own inventory for the material &mdash; cloth left soaking in a dye cauldron (the normal, intended way to dye raw material) couldn&rsquo;t be found at all. Now checks inventory, then the floor, then any container in the room</li>
                  <li><code className="text-amber-300">DYE</code> now requires an actual cauldron present in the room, not just a room flagged as a loom &mdash; most loom rooms (player housing, guild halls) never had one, so dyeing was usable in places it originally shouldn&rsquo;t have been</li>
                  <li>Fixed the dye-color field mapping &mdash; a two-word color like &ldquo;inky black&rdquo; was showing the wrong first word (e.g. &ldquo;amazing black&rdquo; instead of &ldquo;inky black&rdquo;) because the modifier adjective was being read from the wrong item field</li>
                  <li>Crafting a garment from cloth dyed with a two-word color (e.g. &ldquo;olive green cotton&rdquo;) dropped the second word &mdash; the crafted item now keeps both</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat &amp; Items</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A monster knocked down while simultaneously fighting a summoned creature or acting as a guardian never announced getting back up &mdash; it silently recovered with no message, unlike a knockdown during ordinary player combat</li>
                  <li><code className="text-amber-300">GET ALL</code> could scoop up items that are scripted to be un-gettable (e.g. a shop&rsquo;s price-list manuscript that&rsquo;s meant to always refuse <code className="text-amber-300">GET</code>) &mdash; it never ran an item&rsquo;s <code className="text-amber-300">GET</code> script at all, only the single-item <code className="text-amber-300">GET</code> command did. <code className="text-amber-300">GET ALL</code> now respects the same scripted protections</li>
                  <li>Doubled the coin yield from the random lootable containers (chests, strongboxes) monsters drop</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">World Time</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>&ldquo;It is dawn&rdquo; used to cover a 3-hour window, but scripted dawn events (like a fountain&rsquo;s once-a-day effect) trigger on one exact hour in the middle of it &mdash; so two-thirds of the time you saw &ldquo;dawn&rdquo; displayed, the actual triggering hour hadn&rsquo;t arrived yet. Narrowed &ldquo;dawn&rdquo; to the exact hour scripts check</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.20.0 &mdash; July 26, 2026</h2>
            <p className="text-gray-400 mb-3">New room-aware <code className="text-amber-300">ADVICE</code> subcommands for newcomers and crafters, HELP/ADVICE pointed out right at character creation, and two real bugs fixed &mdash; a parser bug mangling every flush-left price sign in the game, and an enchantment spell that was erasing a store-bought item&rsquo;s material adjective.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">ADVICE Command</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">ADVICE HINTS</code> &mdash; 21 newcomer tips covering guild locations, the Test Tunnels, banking, healing-by-resting, death penalties, and where to find player-made maps (Facebook group and PDF)</li>
                  <li><code className="text-amber-300">ADVICE CRAFTING</code> is now room-aware &mdash; away from a workshop it lists the Foundry, Crafter&rsquo;s Guild, Bowyer &amp; Fletcher, and New Havarth Mining Company (room 394); standing in one of them, a master crafter steps up with trade-specific tips (smelting/forging/repair at the forge, pelt/hide prep and dyeing at the loom, Wood Lore and carving at the fletcher&rsquo;s bench, tool/purity tips at the mining shop), including a reminder that a forge or loom doubles as a jeweler&rsquo;s bench for <code className="text-amber-300">ENCRUST</code>, <code className="text-amber-300">INLAY</code>, <code className="text-amber-300">INSET</code>, and <code className="text-amber-300">ENGRAVE</code></li>
                  <li>New characters are now told &ldquo;Type HELP for a full list of commands, or ADVICE to get some tips for getting started.&rdquo; right after character creation, on the web client, telnet, and SSH alike</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed a script-parser bug where a flush-left price list or sign (no leading whitespace or blank lines to mark it as a table) was joined into a single unreadable run-on line instead of keeping its columns &mdash; affects every sign of this style across the world, discovered via the hat shop&rsquo;s price sign in Fayd</li>
                  <li>Enchantment I/II/III (202/203/204) were destroying a store-bought item&rsquo;s material adjective (e.g. casting Enchantment I on leather armor produced &ldquo;enchanted armor&rdquo;, losing &ldquo;leather&rdquo;) &mdash; the spell now fills the first empty adjective slot instead of shifting all three, which was clobbering the variety adjective that purchased items carry in the third slot</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.19.0 &mdash; July 24, 2026</h2>
            <p className="text-gray-400 mb-3">Five long-dormant Druidic spells brought to life &mdash; Camouflage, Call Storm, Disperse Storm, Plant Snare, and Freedom either did nothing or worked incorrectly before today &mdash; plus a full <code className="text-amber-300">SNEAK</code> rework and a new hurricane knockdown mechanic.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Stealth</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Camouflage (Druidic 521) now works &mdash; grants +10 effective Stealth skill for 20 minutes, castable on yourself or another player; additional casts extend the duration instead of stacking the bonus, same as other timed buffs</li>
                  <li><code className="text-amber-300">SNEAK</code> rebuilt: ordinary movement now always reveals a hidden player &mdash; <code className="text-amber-300">SNEAK</code> is required to attempt staying hidden while moving. The roll is now Stealth + Agility/10 + Quickness/10, made harder by the highest Perception/5 among any players already in the room you&rsquo;re moving into, and now takes a 2-second round (1 second under Haste) instead of being instant</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Weather &amp; Storms</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Call Storm (Druidic 501) and Disperse Storm (502) previously had no effect at all when cast; Call Storm now intensifies your region&rsquo;s weather one step toward Hurricane, Disperse Storm calms it one step toward Sunny &mdash; both require being outdoors</li>
                  <li>Call Lightning (503) now requires being outdoors in at least Heavy Rain to cast, matching the original spell notes, instead of striking regardless of weather</li>
                  <li>New Hurricane knockdown &mdash; standing, sitting, or kneeling players caught outdoors in Hurricane-force winds now have a chance each minute to be knocked to the ground; heavier and more agile characters are safer</li>
                  <li>Resist Weather (506) now actually does something &mdash; a 20-minute buff (castable on yourself or another player) that cancels both the new Hurricane knockdown and the weather-based to-hit penalty from severe weather</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Movement-Restricting Spells</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Plant Snare (500) previously had no effect when cast; now entangles another player in grasping roots and vines outdoors, blocking their movement until it wears off or is removed</li>
                  <li>Freedom (505) previously didn&rsquo;t work &mdash; the potion/scroll version cleared an unrelated flag, and the spell itself had no live effect at all when cast; it now removes one active movement-restricting spell (e.g. Plant Snare) from the target, chosen at random if more than one is active</li>
                  <li>New Repel Plants (509) and Repel Plants and Webs (510) &mdash; 20-minute immunity buffs, extending on recast like other timed buffs; the first blocks Plant Snare, the second blocks Plant Snare and Web alike</li>
                  <li>Carapace (511) could previously be cast on other players or creatures like every other defense spell; fixed to caster-only, matching the original spell notes</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.18.0 &mdash; July 23, 2026</h2>
            <p className="text-gray-400 mb-3">Monsters can now actually cast their scripted spells for the first time, special attacks got several real bug fixes (target selection, missing flavor text, damage over-reduction, duplicated messages), and container commands now check what&rsquo;s in your hands before what&rsquo;s on the ground.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Monster Spellcasting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Monsters configured with a spell (<code className="text-amber-300">SPELLUSE</code>/<code className="text-amber-300">SPELL</code>/<code className="text-amber-300">MANA</code>) can now actually cast it &mdash; this was fully parsed but never once invoked, so no monster in the game had ever cast a spell despite plenty being configured to</li>
                  <li>Full prepare-then-cast sequence: a windup announcement, then the spell&rsquo;s own cast time (matching how player spellcasting works), then a gesture line and the spell&rsquo;s normal hit-flavor text and damage &mdash; landing a hit on the monster while it&rsquo;s mid-cast disrupts the spell (unless the monster is flagged unable to be disrupted), and its mana is spent regardless</li>
                  <li>Spell damage to a player now uses the same dice, damage type, and mitigations (armor, elemental vulnerability/resistance, shields) as when a player casts that same spell at a monster &mdash; it no longer also stacks the melee hit-location reduction (20&ndash;40% for a limb or hand) on top, which was driving it far below what the spell should do</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Monster Special Attacks</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>A monster&rsquo;s special attack (and spell cast) now targets a random player currently fighting it, or a random player in the room if nobody currently is &mdash; instead of being limited to whichever single player it happened to be locked onto in melee</li>
                  <li>A monster&rsquo;s limited number of special-attack uses is now actually enforced &mdash; previously unlimited regardless of how the monster was configured</li>
                  <li>Fixed a parser bug where a special attack&rsquo;s own scripted flavor text was never loaded due to a stray typo&rsquo;d token, so every special attack fell back to a generic &ldquo;uses a special attack&rdquo; line instead of things like &ldquo;turns one head to face you and looses a gout of flame!&rdquo;</li>
                  <li>Onlookers in the room now see a simplified outcome (e.g. &ldquo;&hellip; Minor damage.&rdquo;) when a special attack or spell lands &mdash; previously only the target&rsquo;s own private message showed that anything happened at all</li>
                  <li>The player actually hit no longer sees their own special attack or spell hit described twice &mdash; once in private detail, once again in the public room recap &mdash; the room broadcast now leaves out whoever already got the private version</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Container Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">OPEN</code>/<code className="text-amber-300">CLOSE</code>/<code className="text-amber-300">LOCK</code>/<code className="text-amber-300">UNLOCK</code>/lockpicking now check what you&rsquo;re holding before checking the room &mdash; previously all of these checked room items first, so holding a locked chest with an identical one lying nearby meant these commands would act on the one on the ground instead of the one in your hands (use <code className="text-amber-300">my &lt;item&gt;</code> to force your own inventory explicitly, same as before)</li>
                  <li><code className="text-amber-300">LOCK</code>/<code className="text-amber-300">UNLOCK</code> previously couldn&rsquo;t affect anything in your inventory at all, only room items &mdash; a keyed chest you were holding could never be locked or unlocked without first setting it down</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.17.0 &mdash; July 22, 2026</h2>
            <p className="text-gray-400 mb-3">Doors and gates now stay in sync from both sides of the doorway, a fully rebuilt ITEMBIT flag system that was silently broken since launch, two revived-from-the-dead spells, and a new GM item-duplication command.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Doors &amp; Locks</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">LOCK</code>/<code className="text-amber-300">UNLOCK</code> now number room items the same way <code className="text-amber-300">OPEN</code>/<code className="text-amber-300">CLOSE</code>/<code className="text-amber-300">TAP</code> already did &mdash; previously they only counted the <em>lockable</em> items in a room when resolving an ordinal, so in a room with two doors, &ldquo;<code className="text-amber-300">lock 2 door</code>&rdquo; could silently miss the door you meant</li>
                  <li>Locking, unlocking, opening, or closing a door or gate now mirrors the same change onto its paired door in the room on the other side, and echoes an ambient message there (&ldquo;You see a door open.&rdquo;, &ldquo;You hear a door lock.&rdquo;, etc.) &mdash; previously the two sides could fall out of sync (unlock from one side, walk through, lock from the other &mdash; the first side stayed unlocked)</li>
                  <li><code className="text-amber-300">LOCK</code>/<code className="text-amber-300">UNLOCK</code>/<code className="text-amber-300">OPEN</code>/<code className="text-amber-300">CLOSE</code> now also announce to your own room (&ldquo;Chandra locks a door.&rdquo;) &mdash; previously these actions were completely silent to anyone standing right there</li>
                  <li><code className="text-amber-300">LOCK</code> now refuses to lock an open door (&ldquo;You must close &lt;door&gt; first.&rdquo;) instead of silently forcing it closed for you</li>
                  <li><code className="text-amber-300">@rdata</code> now shows full per-item detail (adjectives, VAL1&ndash;5, state, flags) for every item in a room instead of just its name &mdash; the only way to actually verify a door and its key share the same lock code (VAL3)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">ITEMBIT System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>ITEMBIT0&ndash;19, the per-item boolean flag system documented in the GM Manual, was never actually wired up &mdash; reading a flag collided with VAL4 (which has its own unrelated meaning), and writing one (<code className="text-amber-300">EQUAL ITEMBIT#</code>) was a silent no-op everywhere. Both now work correctly, backed by a real dedicated field</li>
                  <li>This fixes any script that was quietly relying on an ITEMBIT check and getting nothing &mdash; including the Crimson Band ring&rsquo;s War Room access check at the tapestry in the Hallway of Warriors</li>
                  <li><code className="text-amber-300">@editem</code> can now set <code className="text-amber-300">itembit0</code> through <code className="text-amber-300">itembit19</code> on an item</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Spells</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Pyrotechnics (Conjuration 141) was incorrectly dealing damage; it&rsquo;s now the harmless fireworks display it always should have been &mdash; casting it launches a volley that, over the following minute, treats every outdoor player in your region to one of 12 random firework displays roughly every 15 seconds</li>
                  <li>Mindlink (403) didn&rsquo;t do anything when cast; it now grants <code className="text-amber-300">THINK</code> (telepathic speech) for an hour, the same effect as eating a thesnia leaf or drinking a thesnia potion &mdash; castable on yourself or another player in the room</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New GM Command</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@dupe [#] &lt;item&gt;</code> &mdash; duplicates an item you&rsquo;re wielding, wearing, or carrying and places the copy on the ground, including its adjectives, VAL1&ndash;5, sharpness, hardness modifier, item bits, and (for an open container) its contents</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">IFCARRY</code> now also checks worn items, not just loose inventory &mdash; scripts gating on a worn ring, amulet, etc. were failing even when you had the item on</li>
                  <li>Fixed a data bug across five Fayd script files (the base room plus all four seasonal variants) where a value edit (<code className="text-amber-300">VAL3=1234</code>) glued directly against a trailing comment with no space was silently dropped by the parser &mdash; also removed a stray duplicate, unedited copy of the same door item left over in the spring script</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.16.0 &mdash; July 21, 2026</h2>
            <p className="text-gray-400 mb-3">Unconsciousness replaces instant death at 0 body points, a real monster stun/knockdown system, a game-wide fix for delayed scripted sequences silently dropping, and a new reroll charm for legacy characters.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Death &amp; Unconsciousness</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Dropping to exactly 0 body points from a weapon hit or spell now knocks you unconscious (laying down, out cold, same presentation as being put to sleep) instead of killing you outright &mdash; only a hit that would drive you below 0 is lethal</li>
                  <li>Bleeding, poison, and disease never kill outright on the tick that first drops you to 0 &mdash; you&rsquo;re knocked unconscious instead, giving someone else a chance to <code className="text-amber-300">TEND</code> you or cast Body Restoration/Cure Poison/Cure Disease. If the same condition is still active and you&rsquo;re still unconscious at 0 when it ticks again, that tick is lethal</li>
                  <li>Unconscious players are locked out of every command except <code className="text-amber-300">LOOK</code>/<code className="text-amber-300">WHO</code>/<code className="text-amber-300">QUIT</code>/<code className="text-amber-300">STATUS</code>/<code className="text-amber-300">HEALTH</code>/<code className="text-amber-300">HELP</code> &mdash; no speech, no actions &mdash; until healed or natural regeneration brings them back above 0</li>
                  <li>Room listings and <code className="text-amber-300">LOOK AT</code> now correctly show &ldquo;(unconscious)&rdquo;/&ldquo;is unconscious&rdquo; instead of lumping it in with ordinary &ldquo;lying down&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Monster Combat AI</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Stun from an excellent hit is now a real timed status (3&ndash;6 seconds) that actually blocks a monster from attacking, moving, or fleeing for its whole duration &mdash; previously it only skipped exactly one action before immediately resuming as normal</li>
                  <li>New Knocked Down status &mdash; an alternative outcome to stun on an excellent hit (50/50 split) &mdash; costs a monster one full turn getting back on its feet before it can act again, the same way a monster already had to stand up after being put to sleep</li>
                  <li>A monster that bleeds to death (or dies to Siryx&rsquo;s Terrible Tentacles) now correctly awards kill experience to whoever landed the last hit, split evenly among their group if they&rsquo;re grouped with others who aren&rsquo;t hidden or invisible &mdash; previously a bleed-out death awarded no experience to anyone at all</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed a game-wide bug where a scripted item&rsquo;s delayed continuation (<code className="text-amber-300">PLREVENT</code>/<code className="text-amber-300">CONTPLREVENT</code>) was silently dropped after the first pause in <code className="text-amber-300">RUB</code>/<code className="text-amber-300">TAP</code>/<code className="text-amber-300">TOUCH</code>/<code className="text-amber-300">PULL</code>/<code className="text-amber-300">PUSH</code>/<code className="text-amber-300">TURN</code>/<code className="text-amber-300">SEARCH</code>/<code className="text-amber-300">DIG</code>, <code className="text-amber-300">WORK</code>, <code className="text-amber-300">EAT</code>, <code className="text-amber-300">DRINK</code>, <code className="text-amber-300">FLIP</code>, <code className="text-amber-300">READ</code>, <code className="text-amber-300">GET</code>, <code className="text-amber-300">LOOK</code>/<code className="text-amber-300">EXAMINE</code>, <code className="text-amber-300">GO</code>, <code className="text-amber-300">STEAL</code>, and <code className="text-amber-300">CLIMB</code> &mdash; any multi-stage scripted sequence using a delay (e.g. a fountain&rsquo;s dawn-triggered dance) would just stop after its first line</li>
                  <li>Fixed a related bug where putting an item into a scripted container/device (e.g. a garment-finishing contraption) discarded the item&rsquo;s own adjectives/values before its script ran, breaking material checks, and where the device&rsquo;s success branch never actually ran because it wasn&rsquo;t recognized as having &ldquo;handled&rdquo; the action</li>
                  <li>Weather no longer shows Snow Flurries through Blizzard during Summer while reporting a warm temperature &mdash; the weather-type simulation previously had no concept of season at all</li>
                  <li>Keys no longer falsely open a lock that was never assigned a code &mdash; both sides defaulting to an unset value no longer counts as a match</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Drakin</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Drakin now have natural scale armor that strengthens with level (since they can&rsquo;t wear armor at all), and take 25% additional damage from heat and cold &mdash; both documented racial traits that were never actually implemented</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Item</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Reroll charm &mdash; a GM-distributed item for characters created before stat rerolling existed at character creation. <code className="text-amber-300">RUB</code> it to preview a fresh set of stats as many times as you like, then <code className="text-amber-300">CONCENTRATE</code> on it to lock them in; it crumbles to dust once used</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@set</code> can now edit a player&rsquo;s <code className="text-amber-300">AGE</code>, <code className="text-amber-300">HEIGHT</code>, and <code className="text-amber-300">WEIGHT</code>, and can now write any named script variable (e.g. quest flags) the same way <code className="text-amber-300">@peek</code> could already read them</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Characters</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Starting gold raised from 5 to 20</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.15.0 &mdash; July 20, 2026</h2>
            <p className="text-gray-400 mb-3">Character creation overhaul &mdash; age, eye/hair/skin appearance, and a reroll-until-you&rsquo;re-happy stat system, plus <code className="text-amber-300">STAT</code> and <code className="text-amber-300">EXAMINE</code> rebuilt to match the original game&rsquo;s output, and a scripting bug fix.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Character Creation</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New characters now roll Age, and choose Eye Color, Skin Color, Hair Style and Hair Color from wide fantasy-appropriate lists (12 hair styles including a Bald option that skips hair color entirely) &mdash; available on the web client, telnet, and SSH</li>
                  <li>Stats (Strength/Agility/Quickness/Constitution/Perception/Willpower/Empathy) plus Height/Weight/Age can now be rerolled as many times as you like before locking them in, matching the original game&rsquo;s &ldquo;reroll until you like what you see&rdquo; character creation &mdash; still respects each race&rsquo;s stat ranges</li>
                  <li>Fixed a telnet/SSH bug where choosing &ldquo;1) Male&rdquo; at character creation actually created a Female character internally, and choosing &ldquo;2) Female&rdquo; was rejected outright</li>
                  <li>Existing characters created before this update are seamlessly backfilled with a rolled Age and appearance the next time they log in</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">STAT &amp; EXAMINE</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">STAT</code> reformatted to match the original layout, verified against a 1996 session capture &mdash; guild rank/title shown first (e.g. &ldquo;You are a high master of the Crimson Band.&rdquo;), followed by Name/Race/Gender, Level, build points, stats grouped Quickness/Constitution/Strength/Agility and Willpower/Perception/Empathy, an Age/Height/Weight/Load line, and (previously missing entirely) Body Points/Mana/Psi/Fatigue</li>
                  <li><code className="text-amber-300">EXAMINE</code> (on yourself or another player) now builds a real physical description from your stats and appearance choices, e.g. &ldquo;You see Shirla Rennay, a young female aelfen. She is tall, light weight and robust. She has blue eyes, fair skin and long, flowing golden blond hair.&rdquo; &mdash; height/weight/build descriptors are derived from your actual stats rather than being random</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed item scripts with a verb-gated block nested inside a value-setting <code className="text-amber-300">IFVAR</code> tree (like the lens of worlds&rsquo; <code className="text-amber-300">SHOWROOM</code> preview) firing on <em>any</em> interaction instead of only the intended verb &mdash; e.g. <code className="text-amber-300">POINT</code>ing at the lens no longer shows the hidden room it&rsquo;s only supposed to reveal on <code className="text-amber-300">EXAMINE</code></li>
                  <li>Other players now see &ldquo;&lt;name&gt; incants a spell.&rdquo; when someone prepares a spell, instead of &ldquo;begins preparing a spell&rdquo;</li>
                  <li>Rorin&rsquo;s Fire now has its own cast flavor text (a wave of red and orange flame that hisses and constricts &ldquo;like a snake&rdquo;) instead of the generic fire-bolt message</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.14.0 &mdash; July 19, 2026</h2>
            <p className="text-gray-400 mb-3">Combat hit messages rebuilt with proper single-word severity descriptors and special elemental death flavor text, plus a batch of crash and quest-blocking fixes and a new weapon hardness modifier for GMs.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat Messages</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Hit messages now show a proper single capitalized severity word (e.g. &ldquo;Minor burn to right leg. [17 Damage]&rdquo;) instead of the multi-word, lowercase persistent-wound vocabulary meant for the <code className="text-amber-300">HEALTH</code> command (e.g. &ldquo;slightly lacerated slash to right arm&rdquo;)</li>
                  <li>Severity is now correctly based on damage as a percentage of the target&rsquo;s max body points, matching original session-log evidence &mdash; the same raw damage number can be &ldquo;Minor&rdquo; against a tough monster and &ldquo;Ghastly&rdquo; against a weak one</li>
                  <li>A killing blow from a cold or heat spell (or a weapon&rsquo;s elemental crit) now shows a special description of the death itself &mdash; e.g. &ldquo;Chilly body barrage solidifies muscle tissue.&rdquo; or &ldquo;Dazzling explosive display carbonizes bones and flesh.&rdquo; &mdash; in place of the normal severity/damage line, matching original wording</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@additem &lt;archetype#&gt; [val1=N] &hellip; [adj1=N] &hellip;</code> now accepts value/adjective modifiers when spawning an item, so quest items that depend on a specific starting value (e.g. the lens of worlds) can actually be set up correctly for testing</li>
                  <li>Weapons now have a GM-editable hardness modifier &mdash; <code className="text-amber-300">@editem &lt;weapon&gt; hardnessmod &lt;N&gt;</code> adjusts Weapon Clash break-resistance on top of the weapon&rsquo;s normal weight/adjective-based value, visible via <code className="text-amber-300">@iexamine</code>, and survives being dropped and picked back up</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed a crash-causing bug where a portal script using <code className="text-amber-300">MOVEGROUP</code> (rather than <code className="text-amber-300">MOVE</code>) &mdash; like the hidden hole on Island &mdash; never actually moved anyone through, and could misroute its departure message to the wrong room</li>
                  <li>Fixed a server crash when stepping through a secret passage revealed by <code className="text-amber-300">KNOCK</code>ing (e.g. the Matriarch Tree basement) &mdash; the passage script removing itself from the room after use could invalidate the room&rsquo;s item list out from under the very next line of code</li>
                  <li>Invisible GMs no longer leak a script&rsquo;s room broadcast (e.g. a portal&rsquo;s custom &ldquo;goes through&rdquo; text) to other players when triggering it &mdash; matching the silence already applied to ordinary movement</li>
                  <li>Fixed <code className="text-amber-300">GET</code> on an item with a non-blocking script (e.g. the lens of worlds&rsquo; first-touch binding ceremony, or a cursed item&rsquo;s magical backlash) never actually completing the pickup, and fixed a related crash when such a script destroys the item itself as a side effect (e.g. &ldquo;crumbles into dust&rdquo;)</li>
                  <li><code className="text-amber-300">FLIP</code> now checks an item&rsquo;s own script before requiring it be physically flippable &mdash; fixes puzzle items like a combination-lock knob that only responds to a room-defined <code className="text-amber-300">FLIP</code> script</li>
                  <li>When a monster dies, every player who was fighting it is now taken out of combat automatically &mdash; previously only the player who landed the killing blow was disengaged, leaving groupmates (or anyone who died to bleed-out rather than a direct hit) stuck needing to manually <code className="text-amber-300">RETREAT</code></li>
                  <li>Wounds on undead players and monsters no longer bleed &mdash; they have no blood to lose</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.13.0 &mdash; July 17, 2026</h2>
            <p className="text-gray-400 mb-3">New weapon specialization system, and a full hit-location damage &amp; wound-tracking overhaul &mdash; real bleeding, per-wound severity descriptions, and TEND reworked to heal wound-by-wound.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SPECIALIZE &lt;weapon&gt;</code> &mdash; spend build points to specialize in the weapon you&rsquo;re wielding (Crushing, Edged, Drakin, Polearms, or Thrown Weapons only; requires 10+ skill in that weapon&rsquo;s category). Each of the 5 ranks reduces the fatigue cost of attacking with that weapon by 1 (never below 1) and shifts 5% of your hit-location odds toward the head and body. <code className="text-amber-300">SPECIALIZE</code> alone lists your current specializations, and they now appear in the <code className="text-amber-300">SKILLS</code> table</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat &amp; Wounds</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Hits now land on a specific body part with real consequences &mdash; strikes to the head, body, or back deal full damage; arms and legs take 40%; hands, paws, and tails take 20% &mdash; derived from an original session-log analysis</li>
                  <li>Wounds are now individually tracked on both players and monsters, each described with vocabulary matching the weapon that caused it &mdash; slash (nicked &rarr; cut &rarr; lacerated &rarr; gashed), puncture (pricked &rarr; stabbed &rarr; punctured &rarr; gored), crush (scuffed &rarr; bruised &rarr; battered &rarr; crushed &rarr; ruptured), and burn (singed &rarr; scorched &rarr; burned &rarr; charred) for heat/cold/electric damage &mdash; 12 severity levels each</li>
                  <li>Slash and puncture wounds beyond the mildest two levels now cause real bleeding &mdash; body points drain away once a minute until the wound is treated, and can kill if ignored long enough, for both players and monsters</li>
                  <li><code className="text-amber-300">HEALTH</code> and <code className="text-amber-300">EXAMINE</code> now describe accumulated wounds by location, e.g. &ldquo;You have a nicked head, a nicked body, a nicked and slightly punctured back&hellip;&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Healing</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">TEND</code> no longer restores a flat chunk of body points &mdash; it removes one wound at a time, always the least severe first, healing exactly as many body points as that wound&rsquo;s severity level (same-race targets still get the existing +50% bonus)</li>
                  <li>Higher Healing skill is required to treat more severe wounds &mdash; skill 20 can treat any severity, and a healer who isn&rsquo;t skilled enough for the least severe wound present is turned away rather than skipping ahead to an easier one</li>
                  <li>The target being tended must now be sitting or lying down, but no longer needs to be alive &mdash; <code className="text-amber-300">TEND</code> now also works on a fresh corpse, player or monster</li>
                  <li>Tending a wound now awards the healer experience scaled to its severity</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New <code className="text-amber-300">@specialize &lt;player&gt; [&lt;weapon&gt; &lt;level&gt;]</code> &mdash; list or directly set a player&rsquo;s weapon specialization rank (0&ndash;5), spending or refunding build points as the level changes, the same way <code className="text-amber-300">@mastery</code> already works for spells</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Psionic Teleportation (<code className="text-amber-300">PROJECT &lt;mark&gt;</code>) always sent you to mark 1 no matter which mark number you specified &mdash; it now correctly honors marks 1&ndash;10, matching Bend Space I</li>
                  <li>Thrown weapons (javelins, spears, throwing daggers, etc.) were training your Missile Weapons skill instead of Thrown Weapons for to-hit purposes &mdash; fixed to use the correct skill, matching the original game&rsquo;s distinct bow vs. thrown-weapon skills</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.12.0 &mdash; July 16, 2026</h2>
            <p className="text-gray-400 mb-3">New WEATHER command and live temperature system, matching GM weather override, a weapon-value economy fix, and original-style spell messages for the defense buffs.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">WEATHER</code> shows the current conditions and temperature for your region &mdash; the condition name plus a descriptive line (e.g. &ldquo;A light rain falls steadily, pattering softly on the ground.&rdquo;) when outdoors, or just an ambient temperature reading when indoors</li>
                  <li>Temperature is now a live value derived from season, time of day, and the region&rsquo;s current weather state, rather than a fixed or absent reading</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New <code className="text-amber-300">@weather [value]</code> &mdash; shows the numeric weather state and temperature for your region with no argument, or sets the region&rsquo;s weather (0&ndash;14) and broadcasts the transition to outdoor players there, same as a natural weather change</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed a long-standing bug where the <code className="text-amber-300">WEA</code> script variable (used by <code className="text-amber-300">IFVAR WEA</code> checks in world scripts) always read region 0&rsquo;s weather no matter where a script was actually running &mdash; weather-gated content in every other region (e.g. rain-triggered foraging on Island) could never correctly detect rain</li>
                  <li>The non-magical sharpness bonus a forged weapon gets from Weaponsmithing was being stored in the same field read as the item&rsquo;s copper sell value &mdash; freshly forged weapons were selling for only a few coppers instead of a real price; sharpness now has its own dedicated field, and existing forged weapons in the database were corrected with a one-time migration</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SKILLS</code> (abbr. <code className="text-amber-300">SKILL</code>) now renders as a fixed-width table (<code className="text-amber-300">#</code>, Skill, Level columns) matching the original game&rsquo;s output, instead of a simple bulleted list</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Spellcasting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">PREPARE</code> now shows &ldquo;You prepare the &lt;spell&gt; spell.&rdquo;, matching original wording</li>
                  <li>Mystic Armor, Globe of Protection, Mass Protection, and Spectral Shield now show original-style self-cast messages &mdash; &ldquo;You gesture.&rdquo; &rarr; the success roll &rarr; a spell-specific flavor line (e.g. &ldquo;A prismatic globe encircles you.&rdquo;) &mdash; instead of one generic combined line</li>
                  <li>Examining another player now shows a spell-specific line for these four buffs (e.g. &ldquo;She is outlined in glowing armor.&rdquo;) instead of the same generic &ldquo;shimmering magical aura&rdquo; line used for every defense spell</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.11.0 &mdash; July 15, 2026</h2>
            <p className="text-gray-400 mb-3">Script engine execution-order rework, monster dialogue scripting, and the full &ldquo;Enter the Fold&rdquo; lens-of-worlds quest chain fixed end-to-end.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Script Engine</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Rebuilt how conditional script blocks execute &mdash; actions and nested <code className="text-amber-300">IFVAR</code> checks now run in their original source order instead of every flat action always running before any nested block, fixing scripts that pick a new value and then reference it later in the same block</li>
                  <li><code className="text-amber-300">ELSE</code> branches now correctly support <code className="text-amber-300">PLREVENT</code>/<code className="text-amber-300">SETEVENT</code> delayed continuations &mdash; previously anything after a delay inside an ELSE branch ran immediately instead of waiting</li>
                  <li><code className="text-amber-300">IFSAY</code> blocks nested inside a room&rsquo;s <code className="text-amber-300">IFVAR</code> tree (multi-stage conversations gated on quest flags) are now reachable &mdash; previously only top-level <code className="text-amber-300">IFSAY</code> blocks could ever match</li>
                  <li><code className="text-amber-300">KNEEL</code>/<code className="text-amber-300">SIT</code>/<code className="text-amber-300">STAND</code>/<code className="text-amber-300">LAY</code> and spoken commands (<code className="text-amber-300">SAY</code>/<code className="text-amber-300">&apos;</code>) now correctly schedule delayed script continuations (<code className="text-amber-300">PLREVENT</code>/<code className="text-amber-300">CONTPLREVENT</code>) instead of silently dropping everything after the delay</li>
                  <li>Fixed a parser bug where a <code className="text-amber-300">CEVENT</code> (cyclic world event) immediately followed by a <code className="text-amber-300">MACRO</code> definition would swallow the entire macro into its own body and fire it on a timer, unconditionally, with no acting player</li>
                  <li>Added support for <code className="text-amber-300">CALL N</code> as an inline, mid-script subroutine call (e.g. resolving a quest item&rsquo;s name for display on demand) &mdash; previously only the static room/item-level <code className="text-amber-300">CALL</code> attachment worked</li>
                  <li>Monsters can now have their own <code className="text-amber-300">EXAMINE</code>/<code className="text-amber-300">GIVE</code>/etc. scripts attached via <code className="text-amber-300">SCRIPTMACRO</code> &mdash; this directive was silently ignored before, so no monster dialogue script ever ran</li>
                  <li><code className="text-amber-300">GIVE &lt;item&gt; TO &lt;monster&gt;</code> now actually works &mdash; previously GIVE only ever considered player targets</li>
                  <li><code className="text-amber-300">IFCARRY</code> now resolves variable arguments (not just literal numbers) and checks all three adjective slots instead of only the first &mdash; fixes quest checks for store-bought items, whose adjective is stored in the third slot</li>
                  <li>Text set via <code className="text-amber-300">STRCPY</code> now converts underscores to spaces (e.g. &ldquo;some_meteoric_dust&rdquo; &rarr; &ldquo;some meteoric dust&rdquo;), matching how <code className="text-amber-300">IFSAY</code> patterns already worked</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Ming-K&rsquo;Tuk &amp; The Fold</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>The riddle trial in the Phosphorescent Catacombs (speaking the pass phrases, then kneeling at the altar) now actually teleports you onward instead of just running a normal kneel</li>
                  <li>Ming-K&rsquo;Tuk will now accept tribute, ask his questions, and grant passage through his lair when properly flattered &mdash; the entire conversation and tribute sequence was previously unreachable</li>
                  <li>The &ldquo;Enter the Fold&rdquo; lens-of-worlds scavenger hunt (Cellar &rarr; Beyond the Breach &rarr; The Void) now works start to finish &mdash; turning in a quest component is correctly detected, the hint for the next component names it correctly, and the finished lens is awarded after the full trial</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New <code className="text-amber-300">@give [#] &lt;item&gt; to &lt;player&gt;</code> and <code className="text-amber-300">@take [#] &lt;item&gt; from &lt;player&gt;</code> &mdash; silently move an item between a GM&rsquo;s inventory and a player&rsquo;s, with ordinal and adjective matching</li>
                  <li>Fixed <code className="text-amber-300">@whisper</code> &mdash; it reported the message as sent but never actually delivered it to the target</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Weapons and jewelry crafted from oiled/oily metal now correctly show both the iridescent and oiled adjectives (needed to avoid round-time in certain caves) instead of losing the oiled adjective entirely</li>
                  <li>Mortar (used in alchemy) was incorrectly classified as an instantly-created Weaponsmithing item &mdash; it&rsquo;s now properly a Jeweler craft using the same <code className="text-amber-300">CRAFT</code> &rarr; <code className="text-amber-300">WORK</code> sequence as its pestle counterpart</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SNEAK</code> could never actually keep you hidden while moving, win or lose &mdash; fixed</li>
                  <li>Enchantment spells no longer overwrite an item&rsquo;s existing adjective when all three adjective slots are already full &mdash; the magical bonus is still applied, the item&rsquo;s look is just left alone</li>
                  <li><code className="text-amber-300">OPEN</code>/<code className="text-amber-300">CLOSE</code> on an already-open or already-closed item now says so instead of silently repeating the action</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">World</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Sharkhor spawn rate along the Inner Sea shore increased slightly (10% &rarr; 15% per check)</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.10.0 &mdash; July 14, 2026</h2>
            <p className="text-gray-400 mb-3">Alchemy &amp; potion brewing rebuilt from the ground up, plus fixes to spell targeting, item script dispatch, and Wood Lore crafting.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Alchemy &amp; Brewing</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Reagent recognition rebuilt &mdash; <code className="text-amber-300">BREW</code> now identifies every catalyst and reagent by its actual name (e.g. mandrake root, babich root, muur crystal), matching the original &ldquo;Art of Alchemy&rdquo; reference notes, instead of a per-instance field almost no real ingredient in the world ever had set</li>
                  <li>Brewing order no longer matters &mdash; the catalyst and two reagents can be added in any order, as documented</li>
                  <li>Fixed reagent/container name matching so <code className="text-amber-300">BREW MANDRAKE ROOT IN FLASK</code> and similar actually find the named items</li>
                  <li>Potion sip count now matches the container&rsquo;s real capacity (Vial 2, Flask 5, Flagon 6, Bottle 10, Ewer 6) instead of a random 2&ndash;5 regardless of vessel</li>
                  <li>Brewed potions now get a random liquid-appearance adjective like any other potion (e.g. &ldquo;a fuming potion&rdquo;) instead of showing as plain &ldquo;some liquid&rdquo; when examined</li>
                  <li>Removed the reference &ldquo;Bottle Color&rdquo; column from the recipe list and completion messages &mdash; that was only the original compiling player&rsquo;s personal notes, not a game mechanic</li>
                  <li>Each <code className="text-amber-300">BREW</code> step now takes a 15-second round (7 sec under Haste), matching other crafting skills</li>
                  <li>Successfully brewing a potion now awards experience scaled to its recipe level (level &times; 20), the same formula used for jewelry/wood/weaving crafts</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Spellcasting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">CAST</code> now supports ordinal targeting for item-targeted spells like Enchantment &mdash; <code className="text-amber-300">CAST 2 RAPIER</code> correctly enchants the second rapier instead of failing</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Item Scripts</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">LIGHT</code> and <code className="text-amber-300">EXTINGUISH</code> now check a named item&rsquo;s own script before falling back to standard lighting logic</li>
                  <li><code className="text-amber-300">PLAY</code> now runs a named instrument&rsquo;s own script instead of always printing generic flavor text &mdash; fixes instruments like the teak flute that have distinct wielded/not-wielded text</li>
                  <li>Script engine now supports <code className="text-amber-300">IFITEM -1 WIELDED</code> checks (previously only WORN was recognized), and wielded/off-hand items are now correctly tagged when their scripts run</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Wood Lore &amp; Crafting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed a parser bug where FLETCHER-tagged rooms (bowyer/fletcher shops) were never recognized as valid crafting workshops, blocking Wood Lore <code className="text-amber-300">CRAFT</code> entirely</li>
                  <li>Fixed several Wood Lore items (musical instruments, staves, and other non-launcher items) awarding zero experience on completion due to missing source data &mdash; they now fall back to a sensible difficulty-based reward</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.9.0 &mdash; July 13, 2026</h2>
            <p className="text-gray-400 mb-3">New potions system &mdash; random potion drops, containers, alchemy analysis, and pouring &mdash; plus several spell-duration fixes and a new APPEARANCE command.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Potions</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Potion containers (bottle, flask, vial) now drop as loot from monster kills or turn up inside chests, filled with 2&ndash;10 sips of a random spell scaled to the monster&rsquo;s treasure level</li>
                  <li>Flask and vial get a random material adjective (glass, jade, obsidian, crystal, etc.); every container reveals a random liquid appearance (crimson, cloudy, fizzing, reeking, etc.) once opened</li>
                  <li><code className="text-amber-300">SIP</code>/<code className="text-amber-300">DRINK</code> now actually casts the potion&rsquo;s spell instead of printing &ldquo;[Spell effect coming soon.]&rdquo;</li>
                  <li><code className="text-amber-300">LOOK IN</code> and plain <code className="text-amber-300">EXAMINE</code> on a potion container report fullness (full, 3/4 full, half full, 1/4 full, almost empty) and describe the liquid inside</li>
                  <li>New <code className="text-amber-300">POUR &lt;container&gt; INTO &lt;container&gt;</code> command to transfer liquid between containers</li>
                  <li><code className="text-amber-300">ANALYZE</code> can now identify a potion&rsquo;s magical properties for players with Alchemy skill</li>
                  <li>Potions (and items generally) sitting inside an open container can now be targeted directly by <code className="text-amber-300">SIP</code>, <code className="text-amber-300">EXAMINE</code>, <code className="text-amber-300">ANALYZE</code>, <code className="text-amber-300">@iexamine</code>, and <code className="text-amber-300">@editem</code> &mdash; including by the potion&rsquo;s own color rather than the vessel holding it (e.g. <code className="text-amber-300">SIP CRIMSON POTION</code>)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Spell Duration Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fly (224) and the new Heat Shield/Cold Shield (507/508) are now proper 20-minute timed buffs like other spells, extending on recast instead of lasting forever or doing nothing at all</li>
                  <li>Heat Shield and Cold Shield now actually reduce heat and cold damage taken by 50% while active</li>
                  <li>Potion/scroll/wand-triggered Strength, Agility, Mystic Armor, and defense-spell buffs are now temporary (20 minutes, extending on recast) instead of permanent stacking increases</li>
                  <li>Psionic Flight (Mind over Matter 10) no longer persists across logout, and players no longer get stuck &ldquo;hovering in the air&rdquo; after landing</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">APPEARANCE</code> (abbr. <code className="text-amber-300">APPEAR</code>) lets you set a custom line shown when others examine you, appended after your worn equipment</li>
                  <li><code className="text-amber-300">COMMAND LOOK</code> lets a summoned creature look around its room and report back</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.8.0 &mdash; July 11, 2026</h2>
            <p className="text-gray-400 mb-3">New TARGET command for multi-target spellcasting; Chain Lightning, Flaming Arrows, and Siryx&rsquo;s Terrible Tentacles rebuilt to hit every creature you&rsquo;ve targeted.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">TARGET Command</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">TARGET &lt;creature&gt;</code> (or <code className="text-amber-300">TAR</code>) builds a list of up to 6 creatures in the room for multi-target spells &mdash; supports ordinal disambiguation (<code className="text-amber-300">TARGET 2 werewolf</code>) just like ATTACK</li>
                  <li>Targeting the same creature twice is rejected (&ldquo;That is already being targeted.&rdquo;), and the list reports when it&rsquo;s full (6/6)</li>
                  <li>Targets are automatically dropped from the list if they die, flee, or otherwise leave the room, freeing a slot for a new target</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Chain Lightning (Conjuration 132)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>With an active TARGET list, the bolt now arcs from you to the named target and then chains through every other targeted creature in turn, each taking its own independently-rolled damage</li>
                  <li>Falls back to a single bolt at one target if no TARGET list has been built, same as before</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Flaming Arrows (Conjuration 131)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Now fires one flaming arrow at every creature in your TARGET list, each independently rolled for damage</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Siryx&rsquo;s Terrible Tentacles (Conjuration 134)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New immobilize spell &mdash; black tentacles burst from the ground and grab hold of every creature in your TARGET list (or a single named target), with no body-point size limit on what it can restrain</li>
                  <li>Entangled creatures can&rsquo;t attack or flee, and take crushing damage once every minute until they die, break free, or the spell expires</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.7.0 &mdash; July 10, 2026</h2>
            <p className="text-gray-400 mb-3">Necromancy overhaul &mdash; undead-only Turn/Destroy Undead, Control/Animate Undead, Reconstruction, Regeneration, Speak with Dead, Summon Spectral Warrior; SAY command and &ldquo;.&rdquo; repeat-last-command.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Undead-Only Spells</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Turn Undead I/II (301/302) and Destroy Undead I/II/III (339&ndash;341) now only affect actual undead creatures (RACE 22, e.g. skeletons and zombies) &mdash; casting on a living creature now fizzles with no effect instead of dealing damage</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Control Undead I/II (Necromancy 308/309)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Dominate an existing undead creature in the room &mdash; <code className="text-amber-300">CAST control undead i &lt;creature&gt;</code> &mdash; and command it with the same <code className="text-amber-300">COMMAND FOLLOW/GUARD/ATTACK/BEGONE</code> verbs used on summoned elementals</li>
                  <li>Control Undead I only works on undead with 100 or fewer body points; Control Undead II raises the cap to 200</li>
                  <li>Control lasts 40 minutes &mdash; afterward the undead breaks free of its bonds and turns hostile again</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Animate Skeleton / Animate Zombie (Necromancy 306/307)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Summon a fresh skeleton or zombie fully under your control, permanent until dismissed &mdash; same command set as a summoned elemental</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Summon Spectral Warrior (Necromancy 353)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Summons a spectral warrior under your command &mdash; requires some ghoul dust as a reagent, consumed at <code className="text-amber-300">PREPARE</code></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Undead Healing &amp; Harm</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Body Restoration I/II/III (316&ndash;318) now sear an undead target with holy energy as damage instead of healing them</li>
                  <li>Reconstruction (337) now only heals undead targets &mdash; casting it on a living creature fizzles with no effect</li>
                  <li>Regeneration (343) is now a heal-over-time spell: heals once immediately on cast, then heals the same amount again once per minute for 5 more minutes</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Speak with Dead (Necromancy 311)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Cast on a dead player&rsquo;s body to grant them the power of speech again, even though they remain otherwise incapacitated until DEPART or resurrection</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">SAY &lt;message&gt;</code> now works as an alias for <code className="text-amber-300">'&lt;message&gt;</code> / <code className="text-amber-300">"&lt;message&gt;</code>, including automatic ask/exclaim detection and speech-manner overrides</li>
                  <li>Entering <code className="text-amber-300">.</code> by itself now repeats your last entered command (e.g. <code className="text-amber-300">attack fire giant</code> then <code className="text-amber-300">.</code> attacks again)</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.6.8 &mdash; July 8, 2026</h2>
            <p className="text-gray-400 mb-3">INLAY and INSET jeweler commands, spell reagent fixes, and a new Breath of Life resurrection spell.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Jeweler Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Added <code className="text-amber-300">INLAY &lt;item&gt; WITH &lt;gem&gt;</code> and <code className="text-amber-300">INSET &lt;item&gt; WITH &lt;gem&gt;</code> alongside <code className="text-amber-300">ENCRUST</code> &mdash; same requirements (Jeweler 3, forge/workshop, 2 free adjective slots), different resulting adjective (e.g. an emerald inlaid ring, a sapphire inset amulet)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Spell Reagents</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed Enchantment II and Enchantment III incorrectly demanding a spider eye/imp toe at cast time even when the spell was chanted from a scroll instead of self-prepared &mdash; reagents are now only required when a player prepares and casts the spell themselves</li>
                  <li>Closed a loophole where casting a reagent-requiring spell in one step (<code className="text-amber-300">CAST &lt;spell&gt; &lt;target&gt;</code> without a prior <code className="text-amber-300">PREPARE</code>) skipped the reagent check entirely &mdash; it now directs you to <code className="text-amber-300">PREPARE ... WITH ...</code> instead</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Breath of Life (Necromancy 305)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New resurrection spell &mdash; requires some mandrake root as a reagent (consumed at <code className="text-amber-300">PREPARE</code>), then <code className="text-amber-300">CAST &lt;dead player&gt;</code> to raise them where they fell, restoring 1-10 body points</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.6.7 &mdash; July 5, 2026</h2>
            <p className="text-gray-400 mb-3">Guard-redirected combat message routing, Crescent muldragun lair over-spawning, GM ordinal targeting for lock commands.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed guard-redirected monster attacks not sending the defender their own <code className="text-amber-300">[ToHit: X, Roll: Y]</code> detail &mdash; when a player guards another and an attack is redirected to them, the guard now sees their private combat roll instead of only the room&rsquo;s simplified broadcast line</li>
                  <li>Guard-redirected combat now saves the correct player&rsquo;s health and status afterward &mdash; was previously saving the original target instead of the guard who actually took the hit</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Monster Spawning</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed the Crescent muldragun/bhulondag lair spawning far too many monsters at once &mdash; duplicate <code className="text-amber-300">MLIST</code> spawn entries defined in both MONSTERS.SCR and HAVEN.SCR were being loaded twice, doubling every spawn roll for that group</li>
                  <li>Monster groups no longer fill to their full population cap in a single check &mdash; each check now adds at most one monster per spawn entry, so numbers build up gradually instead of bursting in all at once</li>
                  <li>Periodic respawn checks slowed roughly 3.5&times; (about every 30 seconds &rarr; about every 105 seconds)</li>
                  <li>Added a 20-second per-room spawn cooldown &mdash; a group of players arriving together, or rapidly leaving and re-entering, no longer triggers a separate spawn roll for every single arrival</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@unlock</code>/<code className="text-amber-300">@lock</code>/<code className="text-amber-300">@open</code>/<code className="text-amber-300">@close</code> now support ordinal targeting (e.g., <code className="text-amber-300">@unlock 2 door</code>) to disambiguate when multiple matching items are in the room</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.6.6 &mdash; July 3, 2026</h2>
            <p className="text-gray-400 mb-3">Spell cast message overhaul &mdash; original per-spell flavor text, caster/onlooker perspective split, and shared damage lines.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Spell Flavor Text</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Damage spells with no custom text now correctly fall back to generic per-damage-type flavor (bolt of energy, ball of flame, freezing sphere, bolt of lightning, force blast) &mdash; and the caster now sees a second-person line (&ldquo;You form a freezing sphere&hellip;&rdquo;) while onlookers see the third-person version (&ldquo;Chandra forms a freezing sphere&hellip;&rdquo;)</li>
                  <li>Call Meteor (112) restored to its original two-part effect &mdash; hammers the target with independently-rolled heat and crushing damage, each shown as its own damage line (&ldquo;&hellip;burn to &hellip;&rdquo; / &ldquo;&hellip;blow to &hellip;&rdquo;)</li>
                  <li>Frost Ray (120), Lightning Bolt (103), Spectral Sword (345), and Earth Spike (523) now use their original spell-specific cast text instead of the generic elemental fallback</li>
                  <li>Web spell now shows &ldquo;&lt;target&gt; is covered with strands of sticky webbing!&rdquo; to both caster and room, replacing the old generic entangle text</li>
                  <li>Onlookers in the room now see the same damage line as the caster (e.g. &ldquo;Minor blast to body. [20 Damage]&rdquo;) for every damage spell, instead of only the caster seeing the result</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.6.5 &mdash; July 2, 2026</h2>
            <p className="text-gray-400 mb-3">Foraging overhaul (terrain tables, Wood Lore gating, skill-scaled rarity), crafting material search fix, free player-taught training.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Foraging</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed a script-loading bug that silently dropped almost every real <code className="text-amber-300">FORAGEDEF</code> entry &mdash; seasonal terrain tables (forest/mountain/plain/swamp) and the jungle table were never being loaded, so <code className="text-amber-300">FORAGE</code> fell back to generic bare-noun items with no adjectives</li>
                  <li>Foraged items now correctly carry their proper adjective (e.g. &ldquo;yulman leaf&rdquo; instead of just &ldquo;leaf&rdquo;)</li>
                  <li><code className="text-amber-300">FORAGE</code> now requires Wood Lore skill (18) &mdash; &ldquo;You have no training in Wood Lore.&rdquo; if untrained</li>
                  <li>Success chance now scales with Wood Lore skill and Perception (base 30%, capped 90%), with a 10-second round time</li>
                  <li>Higher Wood Lore skill biases the odds toward rarer finds (e.g. mandrake root) instead of only ever turning up common plants</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">WORK &lt;material&gt;</code> now keeps searching your inventory when it finds a matching-but-unsuitable item instead of giving up immediately &mdash; e.g. a finished &ldquo;cotton jacket&rdquo; no longer blocks raw cotton later in your pack from being found</li>
                  <li>Material matching now recognizes fully-qualified names (e.g. <code className="text-amber-300">WORK BROWN SNAKE SKIN</code>) to disambiguate between multiple similarly-named materials, in addition to a bare noun like <code className="text-amber-300">WORK SKIN</code></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Training</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">TRAIN</code> no longer charges gold for ranks made available by a fellow player&rsquo;s <code className="text-amber-300">TEACH</code> &mdash; only ranks within an organization&rsquo;s own posted training cap are charged</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.6.4 &mdash; June 30, 2026</h2>
            <p className="text-gray-400 mb-3">Jewelry, weaving, and wood lore multi-step crafting; ENCRUST and ENGRAVE commands for Jewelers.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Jewelry, dyeing/weaving, and wood lore now use the same multi-step <code className="text-amber-300">CRAFT &rarr; WORK</code> cycle as weaponsmithing &mdash; <code className="text-amber-300">CRAFT &lt;item&gt;</code> begins planning, then <code className="text-amber-300">WORK &lt;material&gt;</code> each step to complete it</li>
                  <li>Each craft type has its own step flavor: jewelry (shape &rarr; refine &rarr; polish), weaving (mount &rarr; cut &amp; stitch &rarr; hem), wood lore (carve &rarr; sand &rarr; oil)</li>
                  <li>Material is matched by noun name &mdash; if an item matches the noun but isn&rsquo;t a valid crafting material, you receive a &ldquo;not suitable&rdquo; message instead of a confusing error</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">ENCRUST Command (Jeweler 3)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">ENCRUST &lt;item&gt; WITH &lt;gem&gt;</code> &mdash; set a gem stone into an encrustable item</li>
                  <li>Item must have the ENCRUSTABLE flag and at least 2 free adjective slots; gem is consumed</li>
                  <li>Result: gem name and &ldquo;encrusted&rdquo; are applied as adjectives (e.g. a gold ring becomes &ldquo;an emerald encrusted gold ring&rdquo;)</li>
                  <li>Requires a forge or jeweler&rsquo;s workshop; 30-second round time (15 sec under Haste)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">ENGRAVE Command (Jeweler 3)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">ENGRAVE &lt;item&gt; WITH &lt;inscription&gt;</code> &mdash; engrave a custom inscription onto an item</li>
                  <li>Works on any ENCRUSTABLE item or any item made of hard metal</li>
                  <li>Inscription is set verbatim as the item tail &mdash; <code className="text-amber-300">ENGRAVE mug WITH etched with a howling wolf</code> produces &ldquo;a mug etched with a howling wolf&rdquo;</li>
                  <li>Requires a forge or jeweler&rsquo;s workshop; 30-second round time (15 sec under Haste)</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.6.3 &mdash; June 29, 2026</h2>
            <p className="text-gray-400 mb-3">Summoning system overhaul: elemental guard combat, immunities, reagent timing, and creature lifetime management.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Summoned Creature Guard</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">COMMAND GUARD ME</code> now actually intercepts melee attacks &mdash; monsters targeting you hit the elemental instead</li>
                  <li>Ranged attacks (bows, guns, thrown weapons) bypass the guard and land on you normally</li>
                  <li>Guard combat uses the same <code className="text-amber-300">[ToHit: X, Roll: Y] Hit! / Miss!</code> format seen in normal combat</li>
                  <li>Elementals with <code className="text-amber-300">MAGICWEAPON</code> requirements are immune to non-magical attacks &mdash; the TEXI flavor text is shown on hits that do no damage (e.g. &ldquo;The attack serves only to scatter a little water about.&rdquo;), while misses show a normal miss line</li>
                  <li>When the elemental is destroyed while guarding, its TEXD death text is shown and the summoner receives a psychic shock stun (2&ndash;5 seconds)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">COMMAND Improvements</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">COMMAND FOLLOW ME</code> is now a toggle &mdash; issuing it again stops the creature from following (&ldquo;The water elemental stops following you.&rdquo;)</li>
                  <li>All COMMAND actions (FOLLOW, GUARD, ATTACK, BEGONE) now broadcast a confirmation message to the room</li>
                  <li>Summoned creatures follow their summoner through named portals and GO exits, not just cardinal directions</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Reagent Timing</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Elemental summoning reagents (garnet, opal, aquamarine, tourmaline, diamond) are now consumed at PREPARE time, not on CAST</li>
                  <li>Message shown on prepare: &ldquo;The [gem] turns to dust as it is consumed by the spell.&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Creature Lifetime</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Summoned creatures are automatically dismissed if the summoner dies or disconnects</li>
                  <li>Summoned elementals no longer auto-aggro nearby players or wander between rooms</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.6.2 &mdash; June 28, 2026</h2>
            <p className="text-gray-400 mb-3">Physicians&rsquo; Guild healer rooms and full Bank of Fayd banking services.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Healer Rooms</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Rooms tagged as <code className="text-amber-300">HEALER</code> (e.g. Physicians&rsquo; Guild, room 312 in Fayd) now provide medical treatment when you SIT or LAY down</li>
                  <li>Physicians heal all wounds instantly &mdash; charged 1 copper penny per body point restored</li>
                  <li>If you have no money at all you are turned away; if you have some but not enough you are charged everything you have and still fully healed</li>
                  <li>Cure poison: 10 gold crowns &mdash; removes all poison and poison severity</li>
                  <li>Cure disease: 10 gold crowns &mdash; removes all disease and disease severity</li>
                  <li>Poison and disease are treated independently before wounds; each checks your current purse after any prior charge</li>
                  <li>If you are already in perfect health and have no conditions, the physician tells you so</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Banking</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Rooms tagged as <code className="text-amber-300">BANK</code> (e.g. Bank of Fayd, room 355) now offer full banking services</li>
                  <li><code className="text-amber-300">DEPOSIT &lt;amount&gt;</code> &mdash; deposit copper pennies; suffix with GOLD or SILVER to use those denominations (e.g. <code className="text-amber-300">DEPOSIT 5 GOLD</code>)</li>
                  <li><code className="text-amber-300">WITHDRAW &lt;amount&gt;</code> &mdash; withdraw from your account, same denomination suffix supported; coins returned as carried currency</li>
                  <li>No fee to deposit or withdraw money</li>
                  <li><code className="text-amber-300">DEPOSIT &lt;item name&gt;</code> &mdash; place an item into your safety deposit box for 1 gold crown; item matched by name and adjectives (e.g. <code className="text-amber-300">DEPOSIT steel longsword</code>)</li>
                  <li><code className="text-amber-300">WITHDRAW &lt;item name&gt;</code> &mdash; retrieve an item from your safety deposit box, no charge</li>
                  <li>Safety deposit box holds up to 20 items; you must afford the 1 gold fee to deposit an item</li>
                  <li><code className="text-amber-300">BALANCE</code> &mdash; shows your cash balance and lists all items stored in your safety deposit box (X/20 slots used)</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.6.1 &mdash; June 26, 2026</h2>
            <p className="text-gray-400 mb-3">Spell mastery system, 46 missing spells, poison/disease severity levels, herb fixes, Cure Poison and Cure Disease spells, wave emote.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Spell Mastery</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Spell mastery system implemented &mdash; when your school skill reaches double a spell&rsquo;s level, you achieve first mastery rank; each additional rank requires one more spell level of skill</li>
                  <li>Each mastery rank reduces mana cost by 2, floored at half the base cost (minimum 1)</li>
                  <li>SPELLS command now shows a School column and mastery stars: <code className="text-amber-300">(*)</code>, <code className="text-amber-300">(**)</code>, <code className="text-amber-300">(***)</code>, etc.</li>
                  <li>SPELLS list is sorted by school, then level, then spell ID</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Spells</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>46 spells added to the registry across all five schools (Conjuration, Enchantment, Necromancy, General, Druidic) that were present in the original spell list but missing from the engine &mdash; they now appear when learned and are castable</li>
                  <li>Cure Poison (spell 303, Necromancy level 11) &mdash; removes poison and all poison levels from self or a target in the room</li>
                  <li>Cure Disease (spell 319, Necromancy level 12) &mdash; removes disease and all disease levels from self or a target in the room</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Poison &amp; Disease Severity</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Poison and disease now have severity levels (1&ndash;5) &mdash; each level deals 1 BP damage per regen tick</li>
                  <li>Trap severity: minor traps (types 1, 2) = level 1; moderate (types 5, 12) = level 2; major (type 7) = level 3; lethal black needle (type 13) = level 5</li>
                  <li>Monster hits that poison or disease default to level 1 and never downgrade an existing higher level</li>
                  <li>Regen tick message shows damage amount and current BP: <code className="text-amber-300">The poison courses through your veins! [-2 BP, 45/80]</code></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Herbs &amp; Consumables</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Rowik berry now reliably cures poison and clears poison level, even when the item script has no ITEMADJ3 block</li>
                  <li>Babich root and piece of babich root now correctly heal 5&ndash;15 BP (Body Restoration I)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Emotes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>WAVE with no target now emotes &ldquo;You wave.&rdquo; / &ldquo;[Name] waves.&rdquo; instead of returning &ldquo;Wave what?&rdquo;</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.18 &mdash; June 25, 2026</h2>
            <p className="text-gray-400 mb-3">Vertical passage movement fix, magical item charge detection, timed defense spells target other players.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Movement &amp; Script Engine</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed infinite wait loop in vertical passages (Devil&rsquo;s Chimney, deep crevices) &mdash; <code className="text-amber-300">EQUAL ROUNDTIME</code> in an <code className="text-amber-300">IFPREVERB</code> block without <code className="text-amber-300">CLEARVERB</code> now applies roundtime as a post-move penalty, not a pre-move block</li>
                  <li>Roundtime check now happens before room scripts fire on directional movement, matching original engine behavior</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Magical Items &amp; Detect Magic</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Detect Magic (spell 400) now correctly reads charges from Val2 (was incorrectly checking Val4)</li>
                  <li>Detect Magic now reports remaining charges in its output: e.g. <code className="text-amber-300">glows a soft blue (3 charges remaining)</code></li>
                  <li>Items with a stored spell but no charges remaining now show &ldquo;a faint magical residue &mdash; completely drained of power&rdquo; instead of glowing</li>
                  <li>Magical item treasure drops now correctly store charges in Val2 (was Val4)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Defense Spells</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>All timed defense spells (Globe of Protection, Globe of Protection II, Spectral Shield, and others) can now be cast on yourself or on another player in the room, matching Mystic Armor behavior</li>
                  <li>Casting on another player shows distinct messages to caster, target, and room</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.17 &mdash; June 24, 2026</h2>
            <p className="text-gray-400 mb-3">Flying movement overhaul, script MOVEGROUP fixes, geyser ROOMCOPY, round time display.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Flying &amp; Movement</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>ASCEND and DESCEND now work correctly for players who used the FLY command &mdash; previously only worked for Drakin or players with psionic flight</li>
                  <li>EXIT ABOVE and EXIT BELOW no longer appear in the exits list &mdash; they are fly-only passages, accessible only via ASCEND/DESCEND</li>
                  <li>IFPREVERB ASCEND/DESCEND scripts now fire before movement &mdash; rooms can block or redirect ascent/descent with a message</li>
                  <li>ASCEND/DESCEND abbreviations (e.g. <code className="text-amber-300">asc</code>) now resolve correctly</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Script Engine</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>MOVEGROUP in IFVERB blocks now fires correctly &mdash; was only being checked in IFPREVERB results</li>
                  <li>PLREVENT and CONTPLREVENT (player-timed events) are now implemented &mdash; enables deferred room entry sequences such as river currents pulling players downstream</li>
                  <li>ROOMCOPY script command implemented &mdash; copies exits and description from a template room into the current room; powers the geyser system that periodically opens new exits</li>
                  <li>ECHO OTHGROUP now implemented &mdash; sends a message to room occupants who are not in the player&rsquo;s group</li>
                  <li>EQUAL ROUNDTIME now shows a <code className="text-amber-300">[Round: X sec]</code> message to the player, matching original engine behavior</li>
                  <li>MOVEGROUP in CLIMB scripts now fires correctly and shows round time; success and failure echoes no longer both display after a successful group move</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.16 &mdash; June 23, 2026</h2>
            <p className="text-gray-400 mb-3">Weaponsmith XP scaling, cyclic world events, smelting round time and XP, gold and silver ore.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Weaponsmith XP now scales correctly: 25 XP per skill level required by the weapon, plus a metal quality bonus (up to +150 for truesteel) and a blade sharpness bonus (up to +100)</li>
                  <li>Smelting now applies a 5-second round time (2 seconds if Hasted) before the smith can act again</li>
                  <li>Smelting now awards XP on success: 5 for copper/tin, scaling up to 50 for truesteel and 100 for exotic metals</li>
                  <li>Gold and silver ore can now be found when mining &mdash; grade A mines yield silver (8%) and gold (4%), grade B mines yield silver (5%) and gold (1%); grade C mines do not produce precious metals</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">World Events</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed a parser bug where all 51 cyclic world events (CEVENT) were silently discarded at server startup &mdash; timed events such as Menelian&rsquo;s wandering cottage now fire correctly</li>
                  <li>Menelian&rsquo;s cottage cycles through rooms 128, 156, and 944 every ~12.5 minutes, appearing as a door that players can enter</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.15 &mdash; June 22, 2026</h2>
            <p className="text-gray-400 mb-3">Herb effects, elevator mechanics, script engine AFFECT fixes.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Herbs &amp; Consumables</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Stat-boosting herbs (yarrow lichen, quillim fruit, malatrin leaf, shay-ahm blossoms, zarus stem, coriam seed, kurkan pollen) now correctly limited to one dose each</li>
                  <li>Stat boost range corrected to 1&ndash;4 (was 2&ndash;4)</li>
                  <li>Rowik berry now cures poison</li>
                  <li>Disease-curing herb now implemented</li>
                  <li>Thesnia leaf (mindlink) now refreshes on every bite, not just the first</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Script Engine</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>FLIP switch now correctly fires IFVERB scripts after the state change &mdash; fixes power-on scripts in Technologists Hall</li>
                  <li>Room-level IFTOUCH blocks now execute during IFPREVERB handling &mdash; fixes the Technologists Hall identity scanner</li>
                  <li>IFSAY pattern matching now strips trailing punctuation &mdash; &ldquo;computer, identify&rdquo; matches whether or not the player adds a period</li>
                  <li>PLRSINROOM and MONINROOM now count players/monsters in the AFFECTed room rather than always the player&rsquo;s room &mdash; fixes the Technologists Hall elevator auto-return</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.14 &mdash; June 21, 2026</h2>
            <p className="text-gray-400 mb-3">Group disconnect handling, GUARD command overhaul, improved guard messages, STATUS build point fix.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Group System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>When a group leader disconnects or logs off, the entire group is disbanded and all members are notified</li>
                  <li>When a group member disconnects or logs off, they are removed from the leader&rsquo;s group and the leader is notified</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GUARD Command Overhaul</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>GUARD now requires Combat Maneuvering skill at level 2 or higher to guard a player</li>
                  <li>Combat Maneuvering level 3 unlocks portal guard &mdash; anyone trying to pass a guarded gate or doorway must make a skill check</li>
                  <li>Any Combat Maneuvering level can guard an item on the ground &mdash; others must make a skill check to pick it up</li>
                  <li>You can now guard multiple targets simultaneously &mdash; GUARD &lt;target&gt; toggles each guard on or off independently</li>
                  <li>Cannot guard a player who is already themselves on guard duty</li>
                  <li>Hidden or invisible bypassers are announced as &ldquo;something&rdquo; rather than by name in all guard messages</li>
                  <li>Skill check formula: roll d100 + CM&times;5 + (AGI&minus;50)/10 + (QUI&minus;50)/10 vs 50 + guard&rsquo;s CM&times;5</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Improved Guard Messages</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Skill roll results now shown on both success and failure: <code className="text-amber-300">[Roll: 73 vs 60]</code></li>
                  <li>Successful bypass now shows &ldquo;You slip past X&rsquo;s guard&rdquo; before the pickup or movement confirmation</li>
                  <li>Guard sees their own success/failure with the roll result</li>
                  <li>Room bystanders see appropriate success/failure echoes for portal and item guard attempts</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>STATUS command now shows correct &ldquo;Build Points to date&rdquo; and &ldquo;Unspent Build Points&rdquo; values &mdash; was previously double-subtracting spent points</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.13 &mdash; June 20, 2026</h2>
            <p className="text-gray-400 mb-3">Weapon repair fixes, damaged adjective, oily metal crafting correction.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Weapons damaged in a clash now show a &ldquo;damaged&rdquo; adjective &mdash; a damaged longsword appears as &ldquo;a damaged longsword&rdquo;</li>
                  <li>Successfully repairing a weapon removes the damaged adjective</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Oily and oiled metals no longer produce weapons with icy elemental crit damage &mdash; they were incorrectly inheriting cold-damage properties</li>
                  <li>Weapons and jewelry crafted from oily or oiled metal now show as iridescent instead</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>REPAIR now matches weapons by adjective &mdash; &ldquo;repair damaged longsword&rdquo; correctly finds the item</li>
                  <li>REPAIR no longer says &ldquo;doesn&rsquo;t need repair&rdquo; when the weapon isn&rsquo;t in your inventory &mdash; now says &ldquo;you aren&rsquo;t carrying that&rdquo;</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.12 &mdash; June 19, 2026</h2>
            <p className="text-gray-400 mb-3">Weapon clash metal bonuses, off-hand inventory fix, crafted weapon sharpness system.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Weapon clashes now account for metal type &mdash; harder metals resist damage: steel +25, truesteel +40, elkyri +55, albescent +65, randar +75</li>
                  <li>Soft metals (copper, silver, gold, tin) provide no clash bonus and are more likely to be damaged or broken</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Crafted weapons now receive a non-magical to-hit bonus (Val1) based on the ore&rsquo;s hidden color quality</li>
                  <li>Ore color (purple / indigo / blue) determines the sharpness ceiling &mdash; blue is the best currently mineable</li>
                  <li>Smith&rsquo;s Weaponsmithing skill level shifts the bonus range &mdash; higher skill yields sharper weapons</li>
                  <li>Weapon completion message now reports blade quality and bonus (e.g., &ldquo;The blade is very sharp. (+7 non-magical bonus)&rdquo;)</li>
                  <li>ANALYZE ore at Mining 5+ now also reveals the metal&rsquo;s color quality alongside purity</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Off-hand weapon (Two Weapons skill) now appears at the top of the INVENTORY list alongside wielded and worn items, labeled &ldquo;(off-hand weapon)&rdquo;</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.11 &mdash; April 29, 2026</h2>
            <p className="text-gray-400 mb-3">Crafting pipeline fix, LOOK IN containers, CRAFT recipe list, manuscript protection.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Smelting now preserves ore type &mdash; iron ore smelts to iron metal, not generic metal</li>
                  <li>WORK command matches instance adjectives &mdash; &ldquo;work steel&rdquo; finds steel metal in inventory</li>
                  <li>CRAFT with no args lists all available recipes</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>LOOK IN now works for containers in rooms and inventory (chest, sack, coffer, etc.)</li>
                  <li>Manuscripts and FIXED items can no longer be picked up</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.10 &mdash; April 28, 2026</h2>
            <p className="text-gray-400 mb-3">Players no longer look dead, date/time on login, mining tools from inventory, ambient text reduced.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Critical Fix</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Players no longer appear dead when examined &mdash; fixed divide-by-zero when MaxBodyPoints was 0</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Features</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Date, time, and weather shown when entering the game world</li>
                  <li>Mining tools work from inventory (not just wielded)</li>
                  <li>Mining accepts &ldquo;pick-axe&rdquo; (hyphenated) in addition to &ldquo;pickaxe&rdquo;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Ambient NPC text frequency reduced (15% &rarr; 8%) for less screen clutter</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.9 &mdash; April 28, 2026</h2>
            <p className="text-gray-400 mb-3">Build point fix, level-up mana/psi, open-ended crits, typed mining ore, GM idle exempt.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Critical Fix</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Build Points no longer reset when viewing EXP/STATUS &mdash; spent BP are now properly tracked</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Open-ended critical hits (96-100): bonus damage roll, with double-open-ended for devastating crits</li>
                  <li>Level-up now increases MaxMana and MaxPsi (based on Willpower/Empathy)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Mining now produces typed ore (iron, copper, bronze, tin, steel) based on mine grade</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>GMs exempt from 30-minute idle timeout</li>
                  <li>SET accepts TRUE/FALSE/YES/NO in addition to ON/OFF</li>
                  <li>LOOK IN container shows contents (or &ldquo;empty&rdquo;)</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.8 &mdash; April 28, 2026</h2>
            <p className="text-gray-400 mb-3">Ethereal Projection persistence, Flight cancel, Manipulate Lock, LOOK direction items.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Psionics</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Ethereal Projection now persists through movement (psi-maintained hiding)</li>
                  <li>SEARCH no longer reveals players using Ethereal Projection</li>
                  <li>Canceling Flight/Levitate properly resets position and CanFly</li>
                  <li>Manipulate Lock (PSI 8) now works &mdash; psionically unlocks locked items</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>LOOK direction now shows room items in addition to players and monsters</li>
                  <li>Bot login/logout messages suppressed</li>
                  <li>@vis/@invis now reports if already in that state</li>
                  <li>@set FATIGUE always sets both current and max</li>
                  <li>TEND self says &ldquo;You don&rsquo;t need healing&rdquo; instead of &ldquo;yourself doesn&rsquo;t need healing&rdquo;</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.7 &mdash; April 25, 2026</h2>
            <p className="text-gray-400 mb-3">PSI Flight fix, GM invisibility, Ethereal Projection, emotes on dead monsters.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Psionics</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>PSI Flight (10) now properly sets CanFly &mdash; flying players can go UP/ASCEND</li>
                  <li>Ethereal Projection (PSI 15) is now a maintained buff that makes you hidden</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Invisibility</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Invisible/hidden GMs no longer broadcast login/logout messages</li>
                  <li>Prompt &lsquo;H&rsquo; indicator now shows when GM is invisible (persists across sessions)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Emotes now work on dead monsters (kick that dead rat!)</li>
                  <li>Prompt &lsquo;P&rsquo; indicator now uppercase for Poisoned (per original manual)</li>
                  <li>&lsquo;C&rsquo; indicator used for combat-joined (was conflicting with P for Poisoned)</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.6 &mdash; April 23, 2026</h2>
            <p className="text-gray-400 mb-3">Flight movement, PSI persistence, INITIATE, per-IP limit, NPC pacing, ordinals.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Psionics</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Prepared psionic power now persists after projection &mdash; no need to re-prepare each time</li>
                  <li>Flying players can now move normally (PSI Flight no longer blocks movement)</li>
                  <li>Added Ethereal Projection (PSI 15) discipline</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>INITIATE &lt;player&gt; &lt;org#&gt; &mdash; GM command to set player organization</li>
                  <li>&ldquo;GO COUNTER 2&rdquo; now works (trailing numbers parsed as ordinals)</li>
                  <li>&ldquo;WORK METAL&rdquo; now prompts for specific metal type instead of confusing error</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>@set BP/FAT/MANA/PSI now sets both current and max values</li>
                  <li>Use BODYPOINTS/MAXBODYPOINTS for fine-grained control</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Balance &amp; Polish</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>NPC ambient wander rate halved (less screen clutter)</li>
                  <li>Per-IP connection limit raised from 5 to 8</li>
                  <li>Chrome desktop: additional focus retention fix</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.5 &mdash; April 23, 2026</h2>
            <p className="text-gray-400 mb-3">PSI teleportation, partial item names, @echoplr fix, emote articles, custom descriptions.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Psionics</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>PSI Teleportation (ID 12) now works &mdash; teleports to your marked location</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@echoplr</code> now works with any capitalization of player name</li>
                  <li>DROP/GET now match partial item names (e.g., &ldquo;drop tooth&rdquo; matches &ldquo;rat tooth&rdquo;)</li>
                  <li>Emotes with monsters now include articles (&ldquo;You sniff a lost mutt&rdquo; not &ldquo;You sniff lost mutt&rdquo;)</li>
                  <li>Custom @line descriptions now replace the auto-generated race/gender line in LOOK</li>
                  <li>VER command now shows correct version number</li>
                  <li>Character names must be at least 3 characters (prevents single-letter names)</li>
                  <li>Chrome desktop: improved input focus retention after command output</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.4 &mdash; April 23, 2026</h2>
            <p className="text-gray-400 mb-3">GM edit target, shields, skinning, position checks, CANT, @answer, STOMP.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@edpl &lt;player&gt;</code> now sets an edit target &mdash; subsequent <code className="text-amber-300">@set</code> commands modify that player</li>
                  <li><code className="text-amber-300">@edpl</code> (no args) clears the edit target</li>
                  <li><code className="text-amber-300">@answer</code> &mdash; teleports GM to the last player who used ASSIST</li>
                  <li>@yank offline message clarified</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Shields now have a default worn slot &mdash; WIELD/WEAR shield works correctly</li>
                  <li>Can no longer skin the same corpse multiple times</li>
                  <li>Can no longer SIT/STAND/KNEEL/LAY if already in that position</li>
                  <li>Mark list no longer shows room numbers to non-GM players</li>
                  <li>THUMP and script-interactive verbs now fire IFVERB scripts with emote fallback</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Features</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>CANT (thieves&rsquo; cant) now requires Stealth or Legerdemain skill &mdash; only skilled players can hear it</li>
                  <li>STOMP emote added</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.3 &mdash; April 23, 2026</h2>
            <p className="text-gray-400 mb-3">Stun, immobilize, healing cooldown, multi-attacker defense, NPC flight restrictions.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Stun now works: stunned monsters skip their next attack and are easier to hit (+20 to-hit)</li>
                  <li>Multi-attacker defense penalty: -5 per 2 additional monsters attacking you</li>
                  <li>Polearm fatigue reduced (capped at 3 per swing instead of scaling with weight)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Psionics</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>PSI Immobilize now implemented &mdash; freezes target in place (monsters and players)</li>
                  <li>PSI damage disciplines now give a clear message when targeting players</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Skills</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>TEND/HEAL now has a 5-second round timer and cannot be used in combat</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">World</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>NPCs can no longer wander through ABOVE/UP exits into sky rooms</li>
                  <li>THUMP and similar verbs now trigger room scripts before falling back to emotes</li>
                  <li>Immobilized players cannot move</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">UI</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Mobile keyboard now auto-capitalizes after periods</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.2 &mdash; April 23, 2026</h2>
            <p className="text-gray-400 mb-3">Seasonal rooms, martial arts, healing, whisper, idle timeout, and more fixes.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Seasonal World</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Seasonal room overrides now load at startup and on season change &mdash; fixes missing rooms like Grymwood</li>
                  <li>Rooms defined in spring/summer/autumn/winter scripts now apply their descriptions, exits, and items</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat &amp; Skills</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Martial Arts now boosts unarmed damage: +1 per rank + expanded damage range</li>
                  <li>Monsters lose their target when the player hides (no more attacking hidden players)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Whisper target no longer sees both the whisper content and 3rd-person room message</li>
                  <li>HEAL another player now saves the target&rsquo;s updated health</li>
                  <li>WIELD shield now properly routes to WEAR for any shield or wearable item</li>
                  <li>Fixed &ldquo;You look looks sickly&rdquo; double-verb in self-examine when poisoned/diseased</li>
                  <li>Fixed double space in skin command output (&ldquo;skin a  giant rat&rdquo;)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@setp &lt;player&gt; &lt;var&gt; &lt;value&gt;</code> &mdash; set variables on another player (fixes @set after @edpl)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Server</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>30-minute idle timeout &mdash; inactive players are now disconnected automatically</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5.1 &mdash; April 23, 2026</h2>
            <p className="text-gray-400 mb-3">Second round of player-reported fixes: scripts, groups, combat, GM tools.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Scripts &amp; World</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Scripts can now charge gold &mdash; <code className="text-amber-300">SUB WEALTH</code> / <code className="text-amber-300">SET WEALTH</code> in scripts now works (fixes herb shops, vendors)</li>
                  <li><code className="text-amber-300">MOVEGROUP</code> script command implemented &mdash; moves all players in a room to a destination</li>
                  <li>Monsters no longer spawn in sky/ABOVE rooms</li>
                  <li>Death telepathy &mdash; psionic characters now sense when another player dies</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Group &amp; Follow</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Group members now follow through portals, gates, and doorways</li>
                  <li>Stale &ldquo;J&rdquo; prompt indicator cleared when leader goes offline</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat &amp; Abilities</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>BERSERK stance now available to all races (not just Murg)</li>
                  <li>Psionic Levitate now grants flight (fixes FLY command for non-Drakin psionics)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Dyeing now preserves material adjective &mdash; color goes to second adjective slot instead of overwriting the material name</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@gop</code> no longer reveals invisible GMs (ExitEcho/EntryEcho suppressed when @invis)</li>
                  <li><code className="text-amber-300">@yank</code> now shows the yanked player their new location</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.5 &mdash; April 23, 2026</h2>
            <p className="text-gray-400 mb-3">Feedback pipeline, 16 bug fixes from player reports, email deliverability.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Feedback Pipeline</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>REPORT command now forwards player feedback to VibeCtl for triage and issue tracking</li>
                  <li>Reports include player name, room location, and full message text</li>
                  <li>Backfilled 205 existing reports from game logs</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Features</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">APPRAISE &lt;item&gt;</code> &mdash; see what a merchant will pay before selling</li>
                  <li><code className="text-amber-300">SEARCH</code> (no target) &mdash; scan the area to reveal hidden players (perception vs stealth check)</li>
                  <li><code className="text-amber-300">HEAL &lt;player&gt;</code> &mdash; now routes to TEND for healing instead of showing health stats</li>
                  <li><code className="text-amber-300">TEACH</code> now accepts skill names in addition to skill numbers</li>
                  <li>WHO list is now sorted alphabetically</li>
                  <li>Merchant payments now show proper coin names: gold crowns, silver shillings, copper pennies</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat &amp; Movement</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Wolfling wolf form now uses claw attacks with higher damage (3-10 + STR/10) instead of fist damage</li>
                  <li>Wolf form shows &ldquo;claws&rdquo; instead of &ldquo;fists&rdquo; in combat messages</li>
                  <li>Can no longer climb ladders, go through portals, or use GO while lying down, sitting, or kneeling</li>
                  <li>CONTACT now requires psionic abilities (Psionics or psionic school skill)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Group &amp; Follow</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Following now breaks when you manually move away from your leader</li>
                  <li>Two players can no longer follow each other (circular follow prevented)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Items &amp; Containers</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Shields can now be equipped via WIELD (auto-routes to WEAR)</li>
                  <li>Containers in your inventory can now be opened and closed</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@echoplr</code> now sends the message to the target player (was GM-only echo)</li>
                  <li><code className="text-amber-300">@set ORG &lt;value&gt;</code> &mdash; set a player&rsquo;s organization for script conditionals</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Other Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed invisible player bug &mdash; reconnecting no longer creates duplicate sessions</li>
                  <li>Capture recording button now resets properly on reconnect</li>
                  <li>Fixed input losing focus after pressing Enter on Windows and Android Chrome</li>
                  <li>SPF, DKIM, and DMARC DNS records configured for email deliverability</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.4 &mdash; April 12, 2026</h2>
            <p className="text-gray-400 mb-3">GM Script Editor &mdash; hot-load scripts without server restart.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Script Editor</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New <strong>GM</strong> nav button (visible when playing a GM character)</li>
                  <li>Upload, edit, and manage <code className="text-amber-300">.scr</code> scripts via a web-based text editor</li>
                  <li>Scripts are parsed, validated, and hot-loaded into the running engine &mdash; no restart needed</li>
                  <li>Scripts stored in MongoDB with priority ordering (higher priority loads first)</li>
                  <li>Version history: last 10 versions preserved with one-click restore</li>
                  <li>Shared GM filespace &mdash; all GMs see and can edit all uploaded scripts</li>
                  <li>Audit trail: who uploaded what, when</li>
                  <li>Upload <code className="text-amber-300">.scr</code> files from disk or type directly in the editor</li>
                  <li>Script size limit: 262 KB</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.3 &mdash; April 11, 2026</h2>
            <p className="text-gray-400 mb-3">Mobile improvements, GM server banner, announcement fixes, weather descriptions.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Mobile UI</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Responsive layout throughout — status bar, nav, admin panel, character creation all adapt to small screens</li>
                  <li>Send button (↵) visible on touch devices</li>
                  <li>Keyboard dismissed after each command so the screen zooms back out on iOS</li>
                  <li>Predictive text / QuickType bar suppressed — no more autocorrect mangling game commands</li>
                  <li>Input font-size set to 16px on mobile, preventing iOS auto-zoom on focus</li>
                  <li>Mobile browser chrome accounted for with <code className="text-amber-300">dvh</code> viewport units</li>
                  <li>Login/logout messages now off by default for new characters</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Server Banner</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@banner &lt;text&gt;</code> — broadcast a notice to all online players and set a login banner</li>
                  <li><code className="text-amber-300">@banner</code> (no args) — clear the banner</li>
                  <li>Banner displays on the web login screen and in the telnet/SSH login menu</li>
                  <li>Stored in-memory with MongoDB backup across restarts</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li><code className="text-amber-300">@announce</code> now broadcasts to all online players (was only echoing to the sender)</li>
                  <li>Weather room descriptions now show prose instead of "The weather is Heavy Snow"</li>
                  <li>Rare Weapons Exchange parlor door now works with GO as well as PUSH</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.2.2 &mdash; April 9, 2026</h2>
            <p className="text-gray-400 mb-3">Game-time calendar, passive regeneration, seasonal world.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Game Calendar &amp; Seasons</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>In-game time now runs at 6:1 ratio (4 real hours = 1 game day)</li>
                  <li>Full calendar: 12 months, 28 days each, with named months</li>
                  <li>Seasons follow the game calendar: Spring, Summer, Autumn, Winter</li>
                  <li>Season changes trigger world-wide broadcasts and hot-swap monster spawns</li>
                  <li>Game time persists to MongoDB &mdash; calendar survives server restarts</li>
                  <li>TIME command shows date, season, and moon phases</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Passive Regeneration</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fatigue, Mana, PSI, and Body Points now regenerate passively over time</li>
                  <li>Regeneration rate based on character stats (Constitution, Willpower, Empathy)</li>
                  <li>Position affects regen speed: laying (3x) &gt; sitting (2x) &gt; kneeling (1.5x) &gt; standing (1x)</li>
                  <li>Ticks every real minute for all online players</li>
                </ul>
              </div>
            </div>
          </section>

          <section>
            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.2.1 &mdash; April 8, 2026</h2>
            <p className="text-gray-400 mb-3">Player manual, SET command, weather, monster spawning fix, combat fixes.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Player Manual</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Full original Player Manual (V3.1, 1994) available as in-game reference</li>
                  <li>Opens as a modal overlay &mdash; read it while playing or creating a character</li>
                  <li>Sticky table of contents with 29 sections</li>
                  <li>Accessible from top navigation bar and footer</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">SET Command</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>SET &mdash; view and toggle all display settings</li>
                  <li>Full/Brief room descriptions, Prompt mode</li>
                  <li>Filter logon, logoff, disconnect messages</li>
                  <li>RPbrief, Battlebrief, Actionbrief, Actbrief filters</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">World</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Dynamic weather system with regional transitions</li>
                  <li>Sunrise and sunset broadcasts to outdoor rooms</li>
                  <li>PSI command: list disciplines, activate by number, toggle maintained powers</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Critical: Monster spawning fixed (MLIST group IDs were not matching rooms)</li>
                  <li>Fixed multi-machine desync (scaled to single machine)</li>
                  <li>Height/weight now set on character creation with race-specific ranges</li>
                  <li>Existing characters backfilled with height/weight on login</li>
                  <li>Attack command now strips articles (&ldquo;attack a skeleton&rdquo; works)</li>
                  <li>Player state saved after monster combat (death, poison persists)</li>
                  <li>Clearer message when attempting PvP (&ldquo;Player combat is not allowed here&rdquo;)</li>
                  <li>Monster room listing condensed to single line</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.2.0 &mdash; April 8, 2026</h2>
            <p className="text-gray-400 mb-3">Authentic gameplay restoration from original 1990s session captures. Major new systems.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Output Authenticity</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>3rd-person combat now shows simplified format (Hit! Awesome damage) matching original</li>
                  <li>Spell casting: Spectacular success (roll 1), Extreme failure (roll 100)</li>
                  <li>Weapon elemental procs show severity + body part damage lines</li>
                  <li>Merchant flavor text: &ldquo;The merchant inspects...&rdquo; for sell, &ldquo;You hand over your money...&rdquo; for buy</li>
                  <li>Search output corrected with round timer</li>
                  <li>Prompt flags: P for combat, J for group, moved before &gt;</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>PRAY &mdash; temple interaction, triggers deity scripts</li>
                  <li>CONTACT &mdash; targeted psionic telepathy</li>
                  <li>GUARD &mdash; protect another player, redirects attacks</li>
                  <li>CHANT &mdash; activate scrolls</li>
                  <li>TEACH &mdash; share skills with other players</li>
                  <li>FILL &mdash; fill glasses from kegs, barrels, fountains</li>
                  <li>DISARM &mdash; disarm traps with Trap &amp; Poison Lore skill</li>
                  <li>SING &mdash; dedicated song verb with message text</li>
                  <li>PLAY &mdash; instrument-specific music when wielding an instrument</li>
                  <li>TURN PAGE &mdash; multi-page book support</li>
                  <li>Whisper to those close &mdash; proximity whisper</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Group System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>FOLLOW/JOIN &mdash; follow another player</li>
                  <li>HOLD &mdash; leader adds member to group</li>
                  <li>DISBAND/LEAVE &mdash; dissolve or leave groups</li>
                  <li>Group movement: followers travel with leader automatically</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting &amp; Weaponsmithing</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Full CRAFT &rarr; WORK forging cycle: heat, hammer, quench, buff, sharpen</li>
                  <li>Material difficulty system: copper (easiest) through exotic metals</li>
                  <li>Enchantment I spell (#202): +10 edge on non-magical weapons</li>
                  <li>REPAIR command for damaged weapons at forges</li>
                  <li>Crafting awards XP based on material difficulty</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Roleplay Features</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Wolfling TRANSFORM: assume wolf form and back</li>
                  <li>Player titles (Lord, Baroness, etc.) shown in LOOK, set via @title</li>
                  <li>TAP staff for light in dark rooms</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Security</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Per-IP rate limiting on all auth endpoints</li>
                  <li>Fixed IP spoofing via X-Forwarded-For (uses Fly-Client-IP)</li>
                  <li>WebSocket origin check hardened to exact match</li>
                  <li>JWT secret validation at startup</li>
                  <li>Case-insensitive character name uniqueness</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.1.0 &mdash; April 8, 2026</h2>
            <p className="text-gray-400 mb-3">MUD client protocol support, mobile fixes, rich prompts.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">MUD Client Protocols</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>GMCP support: Char.Vitals, Char.Status, Char.Stats, Room.Info (powers Mudlet automapper)</li>
                  <li>MCCP2 compression for reduced bandwidth</li>
                  <li>MSSP game metadata for MUD directory listings</li>
                  <li>MSDP variable reporting for TinTin++ compatibility</li>
                  <li>MXP clickable exits and items in supported clients</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Interface</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Rich status prompt in telnet/SSH: color-coded BP, Mana, Psi, Fatigue</li>
                  <li>Simple prompt when GMCP is active (client renders gauges)</li>
                  <li>Fixed character creation screen on mobile/small screens</li>
                  <li>Added Privacy Policy and Terms of Service links</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v11.0.0 &mdash; April 8, 2026</h2>
            <p className="text-gray-400 mb-3">Telnet &amp; SSH access, email/password authentication, account management.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">MUD Client Access</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Connect via telnet: <span className="text-green-400">lofp.metavert.io</span> port <span className="text-green-400">4000</span></li>
                  <li>Connect via SSH: <span className="text-green-400">ssh -p 4022 lofp.metavert.io</span></li>
                  <li>Works with Mudlet, TinTin++, and any standard MUD client</li>
                  <li>Full ANSI color support, character creation and selection via text menus</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Email/Password Authentication</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Create an account with email and password (in addition to Google login)</li>
                  <li>Link Google login to an existing email/password account (and vice versa)</li>
                  <li>Email verification for new accounts</li>
                  <li>Forgot password / password reset via email</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Account Management</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Account settings modal (click your name in the top-right corner)</li>
                  <li>Change display name, change password, resend verification email</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v10.0.5 &mdash; April 6, 2026</h2>
            <p className="text-gray-400 mb-3">GM tools, combat polish, and multiplayer fixes.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>@zap actually destroys monsters now (was a stub)</li>
                  <li>@trace toggles script execution debug output</li>
                  <li>@verb lists every game command with parameters</li>
                  <li>@go/@goplr broadcast entry/exit echoes (uses custom @entry/@exit text)</li>
                  <li>@invis GMs now move completely silently (no echoes at all)</li>
                  <li>GM flags (@invis, @hide, @gm) persist across reconnections</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat &amp; Movement</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>ADVANCE &lt;target&gt; engages a monster or player in combat</li>
                  <li>RETREAT disengages without fleeing the room</li>
                  <li>YELL is now heard in adjacent rooms through exits</li>
                  <li>DEPART sends to City Gate (safe area) instead of tutorial room</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>USE is now an item interaction verb (not an alias for WIELD)</li>
                  <li>ACT preserves original text case</li>
                  <li>THINK preserves full text including punctuation</li>
                  <li>GIVE no longer shows duplicate messages to recipient</li>
                  <li>QUIT no longer broadcasts departure twice</li>
                  <li>Directional LOOK shows players and monsters in adjacent rooms</li>
                  <li>Fixed double-space in SEARCH output</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v10.0.4 &mdash; April 6, 2026</h2>
            <p className="text-gray-400 mb-3">Multiplayer polish, THINK fix, RECITE poetry, and room presence.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Multiplayer</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Players in a room see when someone logs in (&ldquo;X arrives.&rdquo;) or out (&ldquo;X fades from the Realms.&rdquo;)</li>
                  <li>GIVE items and money no longer shows duplicate messages to recipient</li>
                  <li>QUIT no longer broadcasts &ldquo;left the Realms&rdquo; twice</li>
                  <li>@heal and other GM commands now affect the live session player immediately</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>THINK preserves original text case and punctuation (was dropping first word)</li>
                  <li>RECITE supports backslash (\) for line breaks in poetry and songs</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v10.0.3 &mdash; April 4, 2026</h2>
            <p className="text-gray-400 mb-3">Bot API, money giving, and currency system.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Bot API</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Control characters programmatically via WebSocket API keys</li>
                  <li>Generate API keys from the character menu (shown once, SHA-256 hashed)</li>
                  <li>Bots can&rsquo;t do anything a human player can&rsquo;t &mdash; same rules, same rate limits</li>
                  <li>Bots appear as [Bot] on the WHO list</li>
                  <li>GM bots can be scoped to prevent GM command use</li>
                  <li>Python, Node.js, and TypeScript SDK examples in /bots</li>
                  <li><em>Bots are a new feature &mdash; not part of the original game &mdash; added to help repopulate the world!</em></li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Currency &amp; Trading</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>GIVE money to other players: gold crowns, silver shillings, copper pennies</li>
                  <li>Regional currencies: kragenmark, danir, shard, darktar, dollar</li>
                  <li>Accepts plural forms and full names (e.g., &ldquo;give 5 gold crowns to Taliesin&rdquo;)</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v10.0.2 &mdash; April 4, 2026</h2>
            <p className="text-gray-400 mb-3">Script engine improvements, portal fixes, and quality of life.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Script Engine</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>ELSE branches now work in script conditionals (IFVAR, IFITEM, etc.)</li>
                  <li>Case-insensitive file loading for DOS-era script filenames</li>
                  <li>PORTAL_CLIMBUP and PORTAL_CLIMBDOWN types now recognized by parser</li>
                  <li>New script variables: WARRANT, GFLAG1-4, NUMPLRS, ARENADEATH, position states</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">GM Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>@line1/2/3 &mdash; set persistent description lines on any character</li>
                  <li>@entry/@exit &mdash; custom room entry and exit messages</li>
                  <li>@speech &mdash; set custom speech patterns (e.g., &ldquo;says grimly&rdquo;, &ldquo;squawks&rdquo;)</li>
                  <li>REPORT command &mdash; players can file reports (broadcast to GMs, logged)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Room 225 stairway (GO STAIR) now works correctly</li>
                  <li>Temple of Amilor (rooms 591-592) doorway and water blessing work</li>
                  <li>AMILOR.SCR now loads correctly on Linux (was lowercase in git)</li>
                  <li>SKILLS command now shows your actual trained skills</li>
                  <li>Fixed grammar in weapon drops and combat messages</li>
                  <li>Natural weapons (claws, teeth, fists) no longer drop as loot</li>
                  <li>Dead players restricted to essential commands (DEPART, LOOK, etc.)</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v10.0.1 &mdash; April 4, 2026</h2>
            <p className="text-gray-400 mb-3">Character management, script variables, admin tools, and bug fixes.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Character Management</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Delete characters from main menu (soft-delete with confirmation modal)</li>
                  <li>Unique first names enforced on character creation</li>
                  <li>Admin: browse deleted characters, recover with optional rename</li>
                  <li>Name validation split: exact match for monsters, substring for slurs only</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Script Engine</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>New variables: WARRANT, GFLAG1-4, NUMPLRS, ARENADEATH</li>
                  <li>Position variables: SITTING, LAYING, STANDING, KNEELING</li>
                  <li>WIELDED, WEALTH, REGION variables added</li>
                  <li>Warrant field on player for law/crime system</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fixed login blocked by reserved-word check (&ldquo;Pendragon&rdquo; contains &ldquo;dragon&rdquo;)</li>
                  <li>Name validation moved to character creation only, not login</li>
                  <li>Version notes accessible via /version-notes deeplink</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v10.0.0 &mdash; April 4, 2026</h2>
            <p className="text-gray-400 mb-3">Major milestone: complete combat, magic, psionics, crafting, alchemy, and full skill system.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Crafting System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>MINE ore from MINEA/B/C rooms (grade determines purity)</li>
                  <li>SMELT ore into refined metal at FORGE rooms</li>
                  <li>CRAFT weapons/armor at FORGE, clothing at LOOM, wood items at FLETCHER</li>
                  <li>FORAGE terrain-based materials (wood, plants, reagents, dyes)</li>
                  <li>DYE materials at LOOM rooms with natural and crafted dyes</li>
                  <li>ANALYZE ore purity and reagent properties</li>
                  <li>BREW potions via alchemy &mdash; 32 recipes from original game data</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Skill System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>36 skills with build point costs from original documentation</li>
                  <li>Skill prerequisites enforced (magic needs Spellcraft, etc.)</li>
                  <li>Weapon skills: +5 attack per rank &middot; Dodge: +5 defense per rank</li>
                  <li>Martial Arts: +5 attack/+2 defense unarmed, 10+ hits magic monsters</li>
                  <li>Combat Maneuvering: -1s roundtime, 2%/rank dodge special attacks</li>
                  <li>Endurance: +4 BP per rank, 1%/rank elemental damage reduction</li>
                  <li>ANOINT weapons with poison (Trap &amp; Poison Lore)</li>
                  <li>TEND wounds with Healing skill (+50% same-race bonus)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Treasure &amp; Loot</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Treasure table system based on monster TREASURE level</li>
                  <li>Coin drops, weapon/armor drops, spell scrolls, locked chests</li>
                  <li>Magic weapon bonuses and premium materials (elkyri, adamantine)</li>
                  <li>Trapped chests with 13 trap types and spell glyphs</li>
                  <li>Monster weapon drops on death &middot; SEARCH corpses for loot</li>
                  <li>MONEY items auto-convert to currency on pickup</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat Fidelity</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Fatigue drain on melee attacks, fatigue ToHit penalties</li>
                  <li>Weapon clash on roll &lt; 3 &mdash; weapons can be damaged or broken</li>
                  <li>Backstab requires puncture weapon (daggers, rapiers)</li>
                  <li>Death = 90% XP penalty toward current build point</li>
                  <li>Spellcraft formula: 25% + EMP/10 + skill*5, fumble on 98+</li>
                  <li>Mana cost = spell level &middot; NOCK/LOAD ranged weapons with ammo</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Monster System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Demand-based spawning: monsters appear when players enter rooms</li>
                  <li>Monsters unload after 3 minutes with no players (ETERNAL exempt)</li>
                  <li>Psi defense auto-activation on spawn (Wall of Force, Psychic Shield, etc.)</li>
                  <li>Hidden/Invisible distinction &mdash; Invisibility spell not broken by movement</li>
                  <li>Corpse decay after 60 seconds &middot; Dead monsters show as &ldquo;(dead)&rdquo;</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v0.97 &mdash; April 4, 2026</h2>
            <p className="text-gray-400 mb-3">Combat, spells, psionics, and GM Manual fidelity &mdash; fight monsters, cast spells, project disciplines.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Combat System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>ATTACK/KILL &lt;monster&gt; &mdash; original format: [ToHit: X, Roll: Y] Hit!/Miss./Excellent Hit!</li>
                  <li>Damage severity tiers: Puny, Grazing, Minor, Passable, Good, Masterful, Grisly, Severe, Ghastly</li>
                  <li>Attack verbs by weapon type: swings (slash), thrusts (pierce/pole), slashes (claw)</li>
                  <li>Body part targeting: head, body, arms, legs, back, tail</li>
                  <li>Weapon elemental crits (VAL3): 10-50% chance heat/cold/electric bonus damage</li>
                  <li>Racial slayer weapons (VAL3 21-32): bonus damage vs specific monster races</li>
                  <li>Weapon poison (VAL4): delivers poison on hit</li>
                  <li>MAGICWEAPON gating: some monsters require enchanted weapons to hit</li>
                  <li>Monster guard behavior: guards intercept attacks on their charge</li>
                  <li>Cry for law: attacking lawful NPCs alerts nearby guards</li>
                  <li>Monster poison, disease, and fatigue attacks on hit</li>
                  <li>EXTRABODY: monsters have extra HP not counted toward XP</li>
                  <li>Weather combat modifiers: rain/snow/storms reduce attack accuracy</li>
                  <li>Arena rooms prevent lethal damage</li>
                  <li>Alignment shifts on monster kills</li>
                  <li>Hostile monsters (strategy 301+) auto-attack on room entry</li>
                  <li>Monster flee AI based on strategy type and HP percentage</li>
                  <li>Combat stances: OFFENSIVE, DEFENSIVE, BERSERK (Murg), WARY, NORMAL</li>
                  <li>FLEE to escape combat, [Round: X sec] roundtime</li>
                  <li>Death &rarr; Eternity, Inc. &rarr; DEPART to respawn</li>
                  <li>Real XP/build-point table from original GM Manual (100 levels)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Magic System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>PREPARE &lt;spell&gt; then CAST [target] two-step casting</li>
                  <li>60+ spells across 5 schools: Conjuration, Enchantment, Necromancy, General, Druidic</li>
                  <li>Offensive spells: Flame Bolt, Lightning Bolt, Freezing Sphere, Call Meteor, and more</li>
                  <li>Healing: Body Restoration I/II/III, Invigoration, Reconstruction, Regeneration</li>
                  <li>Defense: Mystic Armor (+20), Globe of Protection (+50/+100), Spectral Shield</li>
                  <li>Buffs: Strength I/II/III, Agility I/II/III, Fly, Invisibility, Haste</li>
                  <li>Mana costs, spellcraft skill checks, magic resistance</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Psionic System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>PSI &lt;discipline&gt; then PROJECT [target] two-step projection</li>
                  <li>Mind over Matter: Kinetic Thrust, Pyrokinetics, Cryokinetics, Electrify, Wall of Force, Flight</li>
                  <li>Mind over Mind: Psychic Blast, Psychic Crush, Terror, Pain, Psychic Screen/Shield/Barrier/Fortress</li>
                  <li>Psi point costs, psionic skill checks, psi resistance</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">World Systems</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>SKIN dead monsters for components (weighted random drops from SkinItem definitions)</li>
                  <li>Container traps: 13 types (needles, gas, acid, blades, explosives, glyph spells)</li>
                  <li>Highlander BLEND in mountain/cave terrain</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Race-Specific Emotes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Drakin: flick tongue, bare teeth, spread/fold wings, swish tail</li>
                  <li>Aelfen: rub ears &middot; Highlander: pull beard &middot; Wolfling: bare fangs, chase tail, scent air</li>
                  <li>23 new self-emotes: fume, squint, hum, sneeze, crack knuckles, bat eyelashes, and more</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v0.96 &mdash; April 4, 2026</h2>
            <p className="text-gray-400 mb-3">Living world &mdash; monster spawning, ambient text, wandering, 30+ new emotes, and submit system.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Monster System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Monsters spawn from original script data and appear in room descriptions</li>
                  <li>TEX1-4 random ambient text &mdash; monsters emit flavor text on a timer</li>
                  <li>Non-hostile monsters wander between rooms via exits</li>
                  <li>TEXG/TEXE/TEXM text overrides for spawn, entry, and movement</li>
                  <li>Examine monsters to see their descriptions</li>
                  <li>Target monsters with emotes (point skeleton, kick rat, etc.)</li>
                  <li>GM @spawn and @genmon commands actually create monsters</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Emotes (30+)</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>lick, nibble, bark, claw, curse, duck, hiss, hold, hula, jig, moan, massage, and more</li>
                  <li>Self-targeting overrides: spit me, lick me, laugh me, kick me, thump me</li>
                  <li>KISS with body part qualifiers (head, nose, lips, etc.)</li>
                  <li>Submit-gated interactions (kiss lips/navel/feet require target to submit)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Submit System</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>SUBMIT/UNSUBMIT &mdash; accept intimate emotes from other players</li>
                  <li>LICK behavior changes based on submit state</li>
                  <li>Moving to a new room automatically clears submit</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>CEVENT script ECHO messages now delivered to players in the room</li>
                  <li>Monster article handling: &ldquo;an orc&rdquo; vs &ldquo;a skeleton&rdquo;</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v0.95 &mdash; April 3, 2026</h2>
            <p className="text-gray-400 mb-3">LEGENDS.DOC fidelity pass &mdash; lock/unlock, ordinal targeting, Mechanoid emote, and verb aliases.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Lock &amp; Unlock</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>LOCK/UNLOCK commands match KEY items via Val3</li>
                  <li>Proper messages for missing keys, wrong keys, already locked/unlocked</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Ordinal Targeting</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>&ldquo;2 gate&rdquo;, &ldquo;other gate&rdquo;, &ldquo;second gate&rdquo; target the Nth matching item</li>
                  <li>Works across all 19 item-matching functions (get, drop, look, open, close, etc.)</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Mechanoid Emote</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>EMOTE/UNEMOTE is now a Mechanoid racial ability (toggle emotional state)</li>
                  <li>ACT remains the general-purpose roleplaying command</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Verb Aliases &amp; Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>ORDER as BUY synonym, UNLIGHT/IGNITE/QUAFF/SHOUT/PLACE aliases</li>
                  <li>RECALL with no args runs room-level IFVERB RECALL scripts</li>
                  <li>ACTBRIEF/RPBRIEF toggle commands</li>
                  <li>POUR verb stub</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v0.94 &mdash; April 3, 2026</h2>
            <p className="text-gray-400 mb-3">Deep script engine, named variables, CEVENT system, food mechanics, and original fidelity.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Script Engine</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>226 named global variables synchronized across servers</li>
                  <li>CEVENT cyclic event system &mdash; timed world events every 3 seconds</li>
                  <li>Arithmetic (MUL/DIV/MOD), monster spawning (GENMON/ZAPMON), persistent PVALs</li>
                  <li>Implicit ENDIF handling matches original engine behavior</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Food, Drink &amp; Spells</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Food tracks bites, drinks track sips &mdash; items consumed over multiple uses</li>
                  <li>Mindlink spell (#403) &mdash; eat a thesnia leaf to gain telepathy for one hour</li>
                  <li>THINK command broadcasts to telepathy-enabled players</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Original Fidelity</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Messages match the original: &ldquo;has just entered the Realms&rdquo;, WHO grid format</li>
                  <li>Body Points (not HP), proper articles (&ldquo;an axe&rdquo;)</li>
                  <li>SIT/LAY/KNEEL trigger room scripts, direction abbreviations resolve for IFPREVERB</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v0.93 &mdash; April 3, 2026</h2>
            <p className="text-gray-400 mb-3">Stealth, flight, combat stubs, session capture, and 70+ new verbs.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Stealth &amp; Flight</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>HIDE to conceal yourself, SNEAK to move while hidden</li>
                  <li>FLY/ASCEND/DESCEND/LAND &mdash; Drakin can always fly, others need spells</li>
                  <li>MARK to set teleport anchors for future spell use</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Session Capture</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Record your gameplay sessions from the Capture button</li>
                  <li>View and download previous captures as .txt files</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Admin Tools</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Real-time Event Monitor for script execution, time cycles, and world state</li>
                  <li>Backend health monitoring with /healthz endpoint</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">Fixes</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Proper articles: &ldquo;an axe&rdquo; instead of &ldquo;a axe&rdquo;</li>
                  <li>GO command works for non-portal items with scripts (stairways, etc.)</li>
                  <li>Text is now selectable/copyable in the terminal</li>
                  <li>HP renamed to BP (Body Points) throughout</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v0.91 &mdash; April 3, 2026</h2>
            <p className="text-gray-400 mb-3">Major systems expansion &mdash; script engine, world systems, and player features.</p>

            <div className="space-y-4 mb-8">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Script Engine</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>80+ script variables for conditions (stats, resources, room info, time, weather, flags)</li>
                  <li>IFSAY blocks &mdash; NPCs and objects respond to what you say</li>
                  <li>AFFECT for multi-room script effects</li>
                  <li>Environmental damage, random events, forced positioning</li>
                  <li>Full string substitution: pronouns, item names, newlines, converted numbers</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">World Systems</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>In-game clock and calendar with day/night cycle</li>
                  <li>Monsters spawn in rooms and appear in descriptions</li>
                  <li>Weather system with 15 states shown in outdoor rooms</li>
                  <li>Dark rooms require light sources to see</li>
                </ul>
              </div>
              <div>
                <h3 className="text-green-400 font-bold mb-1">New Commands</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Drink, light/extinguish, flip, latch/unlatch</li>
                  <li>Banking (deposit/withdraw in bank rooms)</li>
                  <li>Skill training with 36 named skills</li>
                  <li>150+ spells registered across 5 schools (casting coming soon)</li>
                  <li>Mining, foraging, and crafting commands (stubs for now)</li>
                </ul>
              </div>
            </div>

            <h2 className="text-amber-400 text-lg font-bold mb-1">v0.9 &mdash; April 3, 2026</h2>
            <p className="text-gray-400 mb-3">First public release of Legends of Future Past, resurrected from the original 1990s script files.</p>

            <div className="space-y-4">
              <div>
                <h3 className="text-green-400 font-bold mb-1">Explore the World</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Over 2,200 rooms to explore across the Shattered Realms</li>
                  <li>Nearly 2,000 items and 300 monsters parsed from the original game scripts</li>
                  <li>Move in all compass directions, climb portals, go through gates and doors</li>
                  <li>Look directionally to see what lies ahead before moving</li>
                  <li>Rich room descriptions with original formatted text preserved (poems, maps, ASCII art)</li>
                  <li>Examine items in rooms with scripted descriptions</li>
                  <li>Read signs, plaques, manuscripts, and scrolls</li>
                </ul>
              </div>

              <div>
                <h3 className="text-green-400 font-bold mb-1">Interact with Everything</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Pull, push, turn, rub, tap, touch, search, and dig</li>
                  <li>Buy weapons, armor, and supplies from shops (1,400+ items for sale)</li>
                  <li>Sell items at appropriate merchants</li>
                  <li>Open, close, lock and unlock doors and containers</li>
                  <li>Look inside, on top of, under, and behind objects</li>
                  <li>Recall lore about items based on your knowledge skill</li>
                  <li>Script-driven puzzles and interactions throughout the world</li>
                </ul>
              </div>

              <div>
                <h3 className="text-green-400 font-bold mb-1">Roleplaying & Communication</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>60+ social emotes: smile, bow, kick, hug, dance, and many more</li>
                  <li>Targeted emotes show second-person messages to the target</li>
                  <li>Say, whisper, yell, recite, and custom emote commands</li>
                  <li>See other players in rooms with position descriptions</li>
                  <li>WHO list shows all online players</li>
                </ul>
              </div>

              <div>
                <h3 className="text-green-400 font-bold mb-1">Characters</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>8 races: Human, Aelfen, Highlander, Wolfling, Murg, Drakin, Mechanoid, Ephemeral</li>
                  <li>Stat rolling based on racial ranges</li>
                  <li>Starting gear and newbie guidance at the City Gate</li>
                  <li>Persistent inventory, equipment, skills, and internal variables</li>
                  <li>Multiple characters per account</li>
                </ul>
              </div>

              <div>
                <h3 className="text-green-400 font-bold mb-1">Multiplayer</h3>
                <ul className="text-gray-300 space-y-1 ml-4 list-disc">
                  <li>Real-time WebSocket gameplay</li>
                  <li>Cross-server coordination &mdash; all players share the same world</li>
                  <li>Automatic reconnection if connection is lost</li>
                  <li>Google sign-in with 30-day session persistence</li>
                </ul>
              </div>

              <div>
                <h3 className="text-yellow-400 font-bold mb-1">Coming Soon</h3>
                <ul className="text-gray-400 space-y-1 ml-4 list-disc">
                  <li>Combat system</li>
                  <li>Magic and psionics (spells, casting, concentration)</li>
                  <li>NPC/monster AI and spawning</li>
                  <li>Crafting, mining, and foraging</li>
                  <li>Tutorial room sequence</li>
                  <li>Seasonal world variations</li>
                  <li>Level progression and experience</li>
                </ul>
              </div>
            </div>
          </section>
        </div>

        <div className="mt-8 pt-4 border-t border-[#333] text-gray-600 text-xs text-center">
          Legends of Future Past &mdash; Originally created in the 1990s, resurrected from original script files.
        </div>
      </div>
    </div>
  )
}
