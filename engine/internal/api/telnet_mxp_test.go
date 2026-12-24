package api

import (
	"strings"
	"testing"
)

// TestMXPEscapesGameText: with MXP on, "<" and ">" in game text reach the client as
// entities, so a player can't put live MXP tags in front of others; the engine's own
// <send> exit links still work. Without MXP the text goes out as it is.
func TestMXPEscapesGameText(t *testing.T) {
	msgs := []string{"Usage: BUY <item>", `Cypress says, "<color red>hi</color> & bye"`, "Obvious exits: north, <send href=x>x</send>."}

	mxp := &telnetConn{mxpEnabled: true}
	var got []string
	for _, m := range msgs {
		got = append(got, mxp.colorizeMessage(mxp.mxpText(m)))
	}
	all := strings.Join(got, "\n")
	for _, want := range []string{"BUY &lt;item&gt;", "&lt;color red&gt;hi&lt;/color&gt; &amp; bye", `<send href="north">north</send>`, "&lt;send href=x&gt;"} {
		if !strings.Contains(all, want) {
			t.Errorf("MXP output lacks %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "<color") || strings.Contains(all, "<send href=x>") {
		t.Errorf("a player's tag got through:\n%s", all)
	}

	plain := &telnetConn{}
	if got := plain.mxpText(msgs[0]); got != "Usage: BUY <item>" {
		t.Errorf("plain telnet got %q", got)
	}
}
