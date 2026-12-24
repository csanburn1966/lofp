package engine

// booths.go — player-owned market booths.
//
// A room with the BOOTH flag in its script is one booth. It works like the merchant
// shops in the Crafter Hall (walk up to it, look over the wares, BUY), except that a
// player owns it: they claim it, name it, stock it from their own inventory and set
// the prices. Sales go into the booth's till until the owner collects them, so
// the owner can be offline.
//
// The record belongs to the owner, not the room (boothDoc.ID is the player's ID). A
// booth that is packed up, or taken over after boothIdleDays without its owner, keeps
// its goods and money, and they come back when the owner claims any free booth.

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/jonradoff/lofp/internal/gameworld"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	boothModifier   = "BOOTH"
	boothCollection = "booths"
	boothMaxWares   = 20      // the same as a safety deposit box
	boothMaxPrice   = 5000000 // copper: 50,000 gold crowns
	boothMaxName    = 50
	boothMaxDesc    = 400
	boothMaxSales   = 20 // sales remembered for the owner
	boothIdleDays   = 30 // days untended before someone else may take the spot
)

type boothWare struct {
	Item  InventoryItem `bson:"item"`
	Price int           `bson:"price"` // copper
}

type boothDoc struct {
	ID         string      `bson:"_id"` // owner's player ID
	OwnerName  string      `bson:"ownerName"`
	Room       int         `bson:"room"` // 0 = packed up
	Name       string      `bson:"name,omitempty"`
	Desc       string      `bson:"desc,omitempty"`
	Wares      []boothWare `bson:"wares"`
	Till       int         `bson:"till"` // copper
	Sales      []string    `bson:"sales,omitempty"`
	Notes      []boothNote `bson:"notes,omitempty"` // booth_notes.go
	LastTended time.Time   `bson:"lastTended"`
}

func (b *boothDoc) title() string {
	if b.Name != "" {
		return b.Name
	}
	return b.OwnerName + "'s Booth"
}

// LoadBooths reads every booth at startup.
func (e *GameEngine) LoadBooths() {
	if e.db == nil {
		return
	}
	ctx := context.Background()
	cursor, err := e.db.Collection(boothCollection).Find(ctx, bson.M{})
	if err != nil {
		log.Printf("Failed to load booths: %v", err)
		return
	}
	var docs []*boothDoc
	if err := cursor.All(ctx, &docs); err != nil {
		log.Printf("Failed to load booths: %v", err)
		return
	}
	e.boothMu.Lock()
	defer e.boothMu.Unlock()
	e.booths = make(map[string]*boothDoc, len(docs))
	for _, b := range docs {
		e.booths[b.ID] = b
	}
	log.Printf("Loaded %d booth(s)", len(docs))
}

// saveBooth stores next and, only if that worked, makes it the live booth. Goods and
// money change hands after this returns true, so a failed save leaves both sides alone.
func (e *GameEngine) saveBooth(ctx context.Context, next *boothDoc) bool {
	if e.db != nil {
		_, err := e.db.Collection(boothCollection).ReplaceOne(ctx,
			bson.M{"_id": next.ID}, next, options.Replace().SetUpsert(true))
		if err != nil {
			log.Printf("Failed to save booth of %s: %v", next.OwnerName, err)
			return false
		}
	}
	if e.booths == nil {
		e.booths = make(map[string]*boothDoc)
	}
	e.booths[next.ID] = next
	return true
}

// copyBooth returns a copy that can be changed without touching the live booth.
func copyBooth(b *boothDoc) *boothDoc {
	c := *b
	c.Wares = append([]boothWare{}, b.Wares...)
	c.Sales = append([]string{}, b.Sales...)
	c.Notes = append([]boothNote{}, b.Notes...)
	return &c
}

func boothOwnerID(p *Player) string {
	if p.ID.IsZero() {
		return strings.ToLower(p.FirstName) // no database (tests)
	}
	return p.ID.Hex()
}

func isBoothRoom(room *gameworld.Room) bool {
	return room != nil && containsModifier(room.Modifiers, boothModifier)
}

// boothIn returns the booth set up in roomNum, or nil. Caller holds boothMu.
func (e *GameEngine) boothIn(roomNum int) *boothDoc {
	for _, b := range e.booths {
		if b.Room == roomNum {
			return b
		}
	}
	return nil
}

var boothSaveFailed = []string{"Something went wrong with the booth's ledger, so nothing has changed. Please try again."}

func boothMsg(format string, args ...any) *CommandResult {
	return &CommandResult{Messages: []string{fmt.Sprintf(format, args...)}}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// boothRoomText returns the name and description LOOK shows for room: a booth shows
// its owner's sign and description, and a room with booths off it lists the open ones.
func (e *GameEngine) boothRoomText(room *gameworld.Room) (name, desc string) {
	name, desc = room.Name, room.Description
	e.boothMu.Lock()
	defer e.boothMu.Unlock()
	if !isBoothRoom(room) {
		var open []string
		for _, l := range e.boothsOff(room) {
			if l.booth != nil {
				open = append(open, fmt.Sprintf("%s (%s)", l.booth.title(), l.item))
			}
		}
		if len(open) > 0 {
			desc = strings.TrimRight(desc, " ") + " Open for business: " + strings.Join(open, ", ") + "."
		}
		return name, desc
	}
	b := e.boothIn(room.Number)
	if b == nil {
		return name, strings.TrimRight(desc, " ") + " The booth is empty, and nobody has claimed it."
	}
	desc = strings.TrimRight(desc, " ")
	if b.Desc != "" {
		desc += " " + b.Desc
	}
	if len(b.Wares) == 0 {
		desc += " Nothing is out for sale just now."
	} else {
		desc += fmt.Sprintf(" %s out for sale.", capitalize(plural(len(b.Wares), "piece is", "pieces are")))
	}
	if len(b.Notes) > 0 {
		desc += fmt.Sprintf(" %s tucked under the edge of the counter.", capitalize(plural(len(b.Notes), "folded note is", "folded notes are")))
	}
	return b.title(), desc
}

type boothListing struct {
	item  string // what to GO to
	booth *boothDoc
}

// boothsOff lists the booths room's items lead to. Caller holds boothMu.
func (e *GameEngine) boothsOff(room *gameworld.Room) []boothListing {
	var out []boothListing
	for i := range room.Items {
		ri := &room.Items[i]
		def := e.items[ri.Archetype]
		if def == nil || ri.Val2 <= 0 || !isPortal(def.Type) || !isBoothRoom(e.rooms[ri.Val2]) {
			continue
		}
		out = append(out, boothListing{e.formatItemNameNoArticle(def, ri.Adj1, ri.Adj2, ri.Adj3, ri.Extend), e.boothIn(ri.Val2)})
	}
	return out
}

func (e *GameEngine) wareName(w *boothWare) string {
	def := e.items[w.Item.Archetype]
	if def == nil {
		return "something unrecognizable"
	}
	return e.formatItemName(def, w.Item.Adj1, w.Item.Adj2, w.Item.Adj3, w.Item.Tail)
}

// findWare picks a ware by its number in the BROWSE list or by name. -1 if none.
func (e *GameEngine) findWare(b *boothDoc, target string) int {
	target = strings.ToLower(strings.TrimSpace(target))
	if n, err := strconv.Atoi(strings.TrimPrefix(target, "#")); err == nil {
		if n >= 1 && n <= len(b.Wares) {
			return n - 1
		}
		return -1
	}
	target, skip := parseOrdinal(target)
	for i := range b.Wares {
		it := &b.Wares[i].Item
		def := e.items[it.Archetype]
		if def == nil || !matchesTarget(e.getItemNounName(def), target, e.getAdjName(it.Adj1), e.getAdjName(it.Adj2), e.getAdjName(it.Adj3)) {
			continue
		}
		if skip > 0 {
			skip--
			continue
		}
		return i
	}
	return -1
}

// parseBoothPrice reads "5 gold 3 silver", "1 crown", "40 copper" into copper.
func parseBoothPrice(s string) (int, bool) {
	s = strings.NewReplacer(",", " ", " and ", " ").Replace(strings.ToLower(s))
	f := strings.Fields(s)
	total, amount, seen := 0, -1, false
	for _, w := range f {
		if n, err := strconv.Atoi(w); err == nil {
			if amount >= 0 || n < 0 || n > boothMaxPrice {
				return 0, false
			}
			amount = n
			continue
		}
		unit := 0
		switch w {
		case "gold", "crown", "crowns":
			unit = 100
		case "silver", "shilling", "shillings":
			unit = 10
		case "copper", "coppers", "penny", "pennies":
			unit = 1
		default:
			return 0, false
		}
		if amount < 0 {
			// The second word of "5 gold crowns" repeats the unit.
			if !seen {
				return 0, false
			}
			continue
		}
		total += amount * unit
		amount, seen = -1, true
	}
	return total, seen && amount < 0
}

const boothPriceHelp = "Give the price in gold, silver or copper, such as 5 gold 3 silver."

// doBrowse is BROWSE: the wares in a booth, one ware up close, or the booths off a market.
func (e *GameEngine) doBrowse(player *Player, args []string) *CommandResult {
	room := e.rooms[player.RoomNumber]
	if room == nil {
		return boothMsg("There is nothing to browse here.")
	}
	if e.tooDarkToSee(player) {
		return boothMsg("It is too dark to see anything.")
	}
	e.boothMu.Lock()
	defer e.boothMu.Unlock()
	if !isBoothRoom(room) {
		list := e.boothsOff(room)
		if len(list) == 0 {
			return boothMsg("There is nothing to browse here.")
		}
		msgs := []string{"You look over the booths:"}
		for _, l := range list {
			if l.booth == nil {
				msgs = append(msgs, fmt.Sprintf("  %s: empty", capitalize(l.item)))
				continue
			}
			msgs = append(msgs, fmt.Sprintf("  %s: %s, kept by %s (%s for sale)", capitalize(l.item), l.booth.title(), l.booth.OwnerName, plural(len(l.booth.Wares), "piece", "pieces")))
		}
		return &CommandResult{Messages: append(msgs, "GO to a booth to see what it sells.")}
	}
	b := e.boothIn(room.Number)
	if b == nil {
		return boothMsg("Nobody has claimed this booth. BOOTH CLAIM makes it yours.")
	}
	if len(args) > 0 {
		i := e.findWare(b, strings.Join(args, " "))
		if i < 0 {
			return boothMsg("You don't see that for sale here.")
		}
		return &CommandResult{Messages: e.describeWare(player, &b.Wares[i])}
	}
	if len(b.Wares) == 0 {
		return boothMsg("%s has nothing out for sale just now.", b.title())
	}
	msgs := []string{fmt.Sprintf("For sale at %s:", b.title())}
	for i := range b.Wares {
		msgs = append(msgs, fmt.Sprintf("  %d. %s - %s", i+1, e.wareName(&b.Wares[i]), formatPrice(b.Wares[i].Price)))
	}
	return &CommandResult{Messages: append(msgs, "BROWSE a number for a closer look, or BUY it.")}
}

// describeWare is what a shopper can tell about a ware before buying it.
func (e *GameEngine) describeWare(player *Player, w *boothWare) []string {
	it := &w.Item
	def := e.items[it.Archetype]
	if def == nil {
		return []string{"You can't make out what it is."}
	}
	msgs := []string{fmt.Sprintf("%s, for %s.", capitalize(e.wareName(w)), formatPrice(w.Price))}
	if it.ExamineText != "" {
		msgs = append(msgs, descriptionToMessages(it.ExamineText)...)
	} else if def.ExamineDesc != "" {
		msgs = append(msgs, descriptionToMessages(def.ExamineDesc)...)
	}
	msgs = append(msgs, e.weaponsmithAppraisalLines(player, def, it.Sharpness, it.Val2, it.Adj1, it.Adj2, it.Adj3, it.HardnessMod+temperingHardness(it.Tempered, it.TemperedUntil))...)
	if line := makersMarkLine(def, it.Maker, it.MakersMark); line != "" {
		msgs = append(msgs, line)
	}
	if isContainerDef(def) {
		switch {
		case it.State == "LOCKED" && it.Val3 == 0:
			// No key fits it, so LOCK can't have locked it again: it was never opened.
			msgs = append(msgs, "It is locked, and it has not been opened since it was found. What's inside is anyone's guess.")
		case it.State == "LOCKED":
			msgs = append(msgs, "It is locked, but it has a key, so someone may have opened it before.")
		case !containerIsOpen(def, it.State):
			msgs = append(msgs, "It is closed but not locked. Someone may have been into it.")
		case len(it.Contents) == 0:
			msgs = append(msgs, "It is empty.")
		default:
			var in []string
			for i := range it.Contents {
				in = append(in, e.wareName(&boothWare{Item: it.Contents[i]}))
			}
			msgs = append(msgs, "Inside: "+strings.Join(in, ", ")+".")
		}
	}
	return msgs
}

// boothBuy is BUY in a booth.
func (e *GameEngine) boothBuy(ctx context.Context, player *Player, room *gameworld.Room, target string) *CommandResult {
	result, owner, sale := e.boothSale(ctx, player, room, target)
	if sale != "" && e.sendToPlayer != nil {
		e.sendToPlayer(owner, []string{"[Booth] " + sale})
	}
	return result
}

// boothSale does the buying. If something sold, it also returns whom to tell and what.
func (e *GameEngine) boothSale(ctx context.Context, player *Player, room *gameworld.Room, target string) (result *CommandResult, owner, sale string) {
	e.boothMu.Lock()
	defer e.boothMu.Unlock()
	b := e.boothIn(room.Number)
	if b == nil {
		return boothMsg("There is nothing for sale here."), "", ""
	}
	i := e.findWare(b, target)
	if i < 0 {
		return boothMsg("You don't see that for sale here. BROWSE shows what is."), "", ""
	}
	if b.ID == boothOwnerID(player) {
		return boothMsg("It's already yours. BOOTH REMOVE takes it back off the table."), "", ""
	}
	w := b.Wares[i]
	name := e.wareName(&w)
	if msg := ephemeralTooHeavy(player, e.inventoryItemWeight(&w.Item)); msg != "" {
		return boothMsg("%s", msg), "", ""
	}
	if playerFunds(player, nil) < w.Price {
		return boothMsg("You can't afford that. The price of %s is %s.", name, formatPrice(w.Price)), "", ""
	}
	next := copyBooth(b)
	next.Wares = append(next.Wares[:i], next.Wares[i+1:]...)
	next.Till += w.Price
	next.Sales = append(next.Sales, fmt.Sprintf("%s bought %s for %s.", player.FirstName, name, formatPrice(w.Price)))
	if len(next.Sales) > boothMaxSales {
		next.Sales = next.Sales[len(next.Sales)-boothMaxSales:]
	}
	if !e.saveBooth(ctx, next) {
		return &CommandResult{Messages: boothSaveFailed}, "", ""
	}
	e.spendFunds(player, nil, w.Price)
	player.Inventory = append(player.Inventory, w.Item)
	e.SavePlayer(ctx, player)
	return &CommandResult{
		Messages:      []string{fmt.Sprintf("You leave %s in the till and take %s.", formatPrice(w.Price), name)},
		RoomBroadcast: []string{fmt.Sprintf("%s buys %s.", player.DisplayNameCap(), name)},
	}, b.OwnerName, next.Sales[len(next.Sales)-1]
}

var boothHelp = []string{
	"Shopping at a booth:",
	"  BROWSE                        - See what's for sale (or which booths are open)",
	"  BROWSE <item or number>       - Take a closer look",
	"  BUY <item or number>          - Buy it",
	"  BOOTH NOTE <text>             - Leave the owner a note, such as a custom order",
	"  BOOTH NOTES                   - Read your notes here, and any answers",
	"  BOOTH DISCARD <number>        - Take back one of your notes",
	"Running your own (one booth each):",
	"  BOOTH CLAIM                   - Claim the empty booth you're standing in",
	"  BOOTH NAME <name>             - Put a name on your sign",
	"  BOOTH DESCRIBE <text>         - Describe your booth",
	"  BOOTH STOCK <item> FOR <price> - Put something out for sale",
	"  BOOTH PRICE <item> <price>    - Change a price",
	"  BOOTH REMOVE <item>           - Take something back",
	"  BOOTH COLLECT                 - Empty the till",
	"  BOOTH NOTES                   - Read the notes people have left you",
	"  BOOTH ANSWER <number> <text>  - Answer one",
	"  BOOTH DISCARD <number>        - Throw one away (or ALL)",
	"  BOOTH STATUS                  - See your sales, till and goods, from anywhere",
	"  BOOTH PACK                    - Give up the spot. Your goods are kept for your next booth",
}

// doBooth is the owner's side: BOOTH <subcommand>. rawInput keeps the player's capitals.
func (e *GameEngine) doBooth(ctx context.Context, player *Player, args []string, rawInput string) *CommandResult {
	if len(args) == 0 {
		return &CommandResult{Messages: boothHelp}
	}
	sub := strings.ToUpper(args[0])
	rest := strings.ToLower(strings.TrimSpace(strings.Join(args[1:], " ")))
	raw := ""
	if f := strings.SplitN(strings.Join(strings.Fields(rawInput), " "), " ", 3); len(f) == 3 {
		raw = sanitizeItemText(f[2])
	}
	switch sub {
	case "NOTE", "NOTES", "ANSWER", "DISCARD":
		return e.doBoothNotes(ctx, player, sub, raw)
	}

	e.boothMu.Lock()
	defer e.boothMu.Unlock()
	room := e.rooms[player.RoomNumber]
	mine := e.booths[boothOwnerID(player)]

	switch sub {
	case "HELP":
		return &CommandResult{Messages: boothHelp}
	case "CLAIM":
		return e.boothClaim(ctx, player, room, mine)
	case "STATUS":
		return e.boothStatus(mine)
	case "EVICT":
		if !player.IsGM {
			return &CommandResult{Messages: boothHelp}
		}
		b := e.boothIn(player.RoomNumber)
		if b == nil {
			return boothMsg("Nobody has claimed this booth.")
		}
		next := copyBooth(b)
		next.Room = 0
		if !e.saveBooth(ctx, next) {
			return &CommandResult{Messages: boothSaveFailed}
		}
		return boothMsg("You close %s. %s's goods and money are kept until they claim another booth.", b.title(), b.OwnerName)
	case "NAME", "DESCRIBE", "STOCK", "PRICE", "REMOVE", "COLLECT", "PACK":
	default:
		return &CommandResult{Messages: boothHelp}
	}

	if mine == nil || mine.Room == 0 {
		return boothMsg("You don't have a booth. Find an empty one and BOOTH CLAIM it.")
	}
	if mine.Room != player.RoomNumber {
		return boothMsg("You need to be at your booth to do that.")
	}
	next := copyBooth(mine)
	next.OwnerName = player.FirstName
	next.LastTended = time.Now()

	switch sub {
	case "NAME", "DESCRIBE":
		limit, field := boothMaxName, &next.Name
		if sub == "DESCRIBE" {
			limit, field = boothMaxDesc, &next.Desc
		}
		if raw == "" {
			return boothMsg("Usage: BOOTH %s <text>", sub)
		}
		if len(raw) > limit {
			return boothMsg("That is too long (maximum %d characters).", limit)
		}
		*field = raw
		if !e.saveBooth(ctx, next) {
			return &CommandResult{Messages: boothSaveFailed}
		}
		if sub == "NAME" {
			return &CommandResult{Messages: []string{fmt.Sprintf("Your sign now reads: %s", raw)},
				RoomBroadcast: []string{fmt.Sprintf("%s hangs up a sign: %s", player.DisplayNameCap(), raw)}}
		}
		return boothMsg("You arrange your booth. LOOK to see how it reads.")

	case "STOCK":
		at := strings.LastIndex(rest, " for ")
		if at < 0 {
			return boothMsg("Usage: BOOTH STOCK <item> FOR <price>. %s", boothPriceHelp)
		}
		price, ok := parseBoothPrice(rest[at+5:])
		if !ok {
			return boothMsg("%s", boothPriceHelp)
		}
		if price < 1 || price > boothMaxPrice {
			return boothMsg("The price can be anything from 1 copper penny to %s.", formatPrice(boothMaxPrice))
		}
		if len(next.Wares) >= boothMaxWares {
			return boothMsg("Your booth is full (%d pieces).", boothMaxWares)
		}
		i := e.findCarriedForBooth(player, rest[:at])
		if i < 0 {
			return boothMsg("You aren't carrying that. (Take off or put away anything you're wearing or wielding first.)")
		}
		w := boothWare{Item: player.Inventory[i], Price: price}
		name := e.wareName(&w)
		if w.Item.NoSell {
			return noSellRefusal(name)
		}
		if w.Item.CraftedValue < 0 {
			return boothMsg("The Crafters Guild paid for %s, so it isn't yours to sell. What you make from it is.", name)
		}
		next.Wares = append(next.Wares, w)
		if !e.saveBooth(ctx, next) {
			return &CommandResult{Messages: boothSaveFailed}
		}
		player.Inventory = append(player.Inventory[:i], player.Inventory[i+1:]...)
		e.SavePlayer(ctx, player)
		return &CommandResult{
			Messages:      []string{fmt.Sprintf("You put out %s for %s.", name, formatPrice(price))},
			RoomBroadcast: []string{fmt.Sprintf("%s puts out %s for sale.", player.DisplayNameCap(), name)},
		}

	case "PRICE":
		// "PRICE ring 5 gold" or "PRICE 2 to 5 gold": the longest price at the end wins.
		words := strings.Fields(rest)
		for n := 1; n < len(words); n++ {
			price, ok := parseBoothPrice(strings.Join(words[n:], " "))
			if !ok {
				continue
			}
			target := strings.Join(words[:n], " ")
			target = strings.TrimSuffix(strings.TrimSuffix(target, " to"), " for")
			i := e.findWare(next, target)
			if i < 0 {
				return boothMsg("You don't have that out for sale.")
			}
			if price < 1 || price > boothMaxPrice {
				return boothMsg("The price can be anything from 1 copper penny to %s.", formatPrice(boothMaxPrice))
			}
			next.Wares[i].Price = price
			if !e.saveBooth(ctx, next) {
				return &CommandResult{Messages: boothSaveFailed}
			}
			return boothMsg("The price of %s is now %s.", e.wareName(&next.Wares[i]), formatPrice(price))
		}
		return boothMsg("Usage: BOOTH PRICE <item> <price>. %s", boothPriceHelp)

	case "REMOVE":
		if rest == "" {
			return boothMsg("Usage: BOOTH REMOVE <item or number>")
		}
		i := e.findWare(next, rest)
		if i < 0 {
			return boothMsg("You don't have that out for sale.")
		}
		w := next.Wares[i]
		if msg := ephemeralTooHeavy(player, e.inventoryItemWeight(&w.Item)); msg != "" {
			return boothMsg("%s", msg)
		}
		next.Wares = append(next.Wares[:i], next.Wares[i+1:]...)
		if !e.saveBooth(ctx, next) {
			return &CommandResult{Messages: boothSaveFailed}
		}
		player.Inventory = append(player.Inventory, w.Item)
		e.SavePlayer(ctx, player)
		return boothMsg("You take back %s.", e.wareName(&w))

	case "COLLECT":
		if next.Till == 0 {
			return boothMsg("The till is empty.")
		}
		amount, sales := next.Till, next.Sales
		next.Till, next.Sales = 0, nil
		if !e.saveBooth(ctx, next) {
			return &CommandResult{Messages: boothSaveFailed}
		}
		addFunds(player, nil, amount)
		e.SavePlayer(ctx, player)
		return &CommandResult{Messages: append(append([]string{}, sales...), fmt.Sprintf("You collect %s from the till.", formatPrice(amount)))}

	default: // PACK
		next.Room = 0
		if !e.saveBooth(ctx, next) {
			return &CommandResult{Messages: boothSaveFailed}
		}
		msg := "You pack up your booth."
		if len(next.Wares) > 0 || next.Till > 0 {
			msg += " Your goods and money will be there when you claim your next one."
		}
		return &CommandResult{Messages: []string{msg}, RoomBroadcast: []string{fmt.Sprintf("%s packs up the booth.", player.DisplayNameCap())}}
	}
}

func (e *GameEngine) boothClaim(ctx context.Context, player *Player, room *gameworld.Room, mine *boothDoc) *CommandResult {
	if !isBoothRoom(room) {
		return boothMsg("There is no booth here to claim.")
	}
	if mine != nil && mine.Room == room.Number {
		return boothMsg("This booth is already yours.")
	}
	// A booth whose room is gone from the scripts doesn't hold its owner to it.
	if mine != nil && mine.Room != 0 && isBoothRoom(e.rooms[mine.Room]) {
		return boothMsg("You already have a booth. BOOTH PACK it up first, and your goods will move with you.")
	}
	if b := e.boothIn(room.Number); b != nil {
		if time.Since(b.LastTended) < boothIdleDays*24*time.Hour {
			return boothMsg("This booth belongs to %s.", b.OwnerName)
		}
		old := copyBooth(b)
		old.Room = 0
		if !e.saveBooth(ctx, old) {
			return &CommandResult{Messages: boothSaveFailed}
		}
	}
	next := &boothDoc{ID: boothOwnerID(player)}
	if mine != nil {
		next = copyBooth(mine)
	}
	next.OwnerName, next.Room, next.LastTended = player.FirstName, room.Number, time.Now()
	if !e.saveBooth(ctx, next) {
		return &CommandResult{Messages: boothSaveFailed}
	}
	msgs := []string{"The booth is yours! BOOTH NAME hangs up a sign, and BOOTH STOCK <item> FOR <price> puts something out for sale. BOOTH lists the rest."}
	if len(next.Wares) > 0 || next.Till > 0 {
		msgs = append(msgs, fmt.Sprintf("You unpack what you had stored: %s and %s in the till.", plural(len(next.Wares), "piece", "pieces"), formatPrice(next.Till)))
	}
	return &CommandResult{Messages: msgs, RoomBroadcast: []string{fmt.Sprintf("%s claims the booth and starts setting up.", player.DisplayNameCap())}}
}

func (e *GameEngine) boothStatus(b *boothDoc) *CommandResult {
	if b == nil {
		return boothMsg("You don't have a booth. Find an empty one and BOOTH CLAIM it.")
	}
	msgs := []string{b.title()}
	if b.Room == 0 {
		msgs[0] += " (packed up: claim an empty booth to unpack)"
	}
	msgs = append(msgs, fmt.Sprintf("In the till: %s", formatPrice(b.Till)))
	for _, s := range b.Sales {
		msgs = append(msgs, "  "+s)
	}
	if len(b.Notes) > 0 {
		msgs = append(msgs, fmt.Sprintf("Notes: %d (%d not answered yet)", len(b.Notes), b.unanswered()))
	}
	msgs = append(msgs, fmt.Sprintf("For sale: %d of %d", len(b.Wares), boothMaxWares))
	for i := range b.Wares {
		msgs = append(msgs, fmt.Sprintf("  %d. %s - %s", i+1, e.wareName(&b.Wares[i]), formatPrice(b.Wares[i].Price)))
	}
	return &CommandResult{Messages: msgs}
}

// findCarriedForBooth finds target loose in the player's inventory. -1 if none.
func (e *GameEngine) findCarriedForBooth(player *Player, target string) int {
	target, _ = stripMyPrefix(strings.TrimSpace(target))
	target, skip := parseOrdinal(target)
	for i := range player.Inventory {
		ii := &player.Inventory[i]
		def := e.items[ii.Archetype]
		if def == nil || !matchesTarget(e.getItemNounName(def), target, e.getAdjName(ii.Adj1), e.getAdjName(ii.Adj2), e.getAdjName(ii.Adj3)) {
			continue
		}
		if skip > 0 {
			skip--
			continue
		}
		return i
	}
	return -1
}
