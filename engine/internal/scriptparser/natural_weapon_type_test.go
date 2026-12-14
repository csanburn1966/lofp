package scriptparser

import "testing"

// Fists (FIST_WEAPON) and charges (CHARGE_WEAPON) must keep their item type, or
// the engine's natural-weapon check can't stop monsters dropping them as loot.
func TestNaturalWeaponTypesParsed(t *testing.T) {
	src := "INUMBER 544\nNAME 479\nFIST_WEAPON\nWEIGHT 1\n;\nINUMBER 9001\nNAME 1\nCHARGE_WEAPON\nWEIGHT 1\n"
	res, err := ParseScriptContent(src, "test.scr")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{544: "FIST_WEAPON", 9001: "CHARGE_WEAPON"}
	for _, it := range res.Items {
		if w, ok := want[it.Number]; ok {
			if it.Type != w {
				t.Errorf("item %d: type %q, want %q", it.Number, it.Type, w)
			}
			delete(want, it.Number)
		}
	}
	for n := range want {
		t.Errorf("item %d not parsed", n)
	}
}
