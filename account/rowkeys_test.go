package account_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/account"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
)

func TestSessionFocusFollowsItsRow(t *testing.T) {
	ss := ui.NewSignalFunc([]account.Session{{ID: "l", Device: "Laptop", Seen: uitest.Start}, {ID: "p", Device: "Phone", Seen: uitest.Start}, {ID: "t", Device: "Tablet", Seen: uitest.Start}}, nil)
	gone := ""
	tt := view(t, 600, 400, uitest.Options{}, func() {
		account.SessionList("Sessions", ss, func(id string) { gone = id }, account.SessionListOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	// The laptop leaves; the focus stays on the phone's button.
	uitest.Set(tt, ss, ss.Peek()[1:])
	tt.Key(0, ui.KeyEnter)
	if gone != "p" {
		t.Fatalf("Enter after the laptop left signed out %q", gone)
	}
	defer func() {
		if r := fmt.Sprint(recover()); !strings.HasPrefix(r, "account: SessionList") {
			t.Fatalf("two phones gave %q", r)
		}
	}()
	twins := []account.Session{{Device: "Phone"}, {Device: "Phone"}}
	view(t, 600, 400, uitest.Options{}, func() { account.SessionList("S", twins, func(string) {}, account.SessionListOptions{}) })
}
