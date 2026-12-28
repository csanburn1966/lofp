package engine

import "testing"

// TestTreasureContainerPick: monsters can drop a trunk (item 96), every portable
// treasure container comes up about equally often, and fixed ones never do.
func TestTreasureContainerPick(t *testing.T) {
	b := newBatchEnv(t)
	want := []int{87, 88, 93, 96, 97, 98} // chest, chest, coffer, trunk, casket, strongbox
	const draws = 6000
	got := map[int]int{}
	for i := 0; i < draws; i++ {
		ri := b.e.randomChestDrop(10)
		if ri == nil {
			t.Fatal("no container")
		}
		got[ri.Archetype]++
	}
	even := draws / len(want)
	for _, arch := range want {
		if n := got[arch]; n < even*3/4 || n > even*5/4 {
			t.Errorf("item %d dropped %d times in %d, want about %d", arch, n, draws, even)
		}
		delete(got, arch)
	}
	if len(got) > 0 {
		t.Errorf("unexpected containers dropped: %v", got)
	}
}
