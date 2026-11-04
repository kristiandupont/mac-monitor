package tray

// exports.go must have a minimal preamble — //export and import "C" preambles
// cannot coexist in the same file per CGo rules.

import "C"

// menuClickCh receives item IDs from Objective-C menu callbacks.
var menuClickCh = make(chan int, 4)

const (
	menuItemOpen          = 1
	menuItemQuit          = 2
	menuItemAnimateIcon   = 3
	menuItemLaunchAtLogin = 4
	menuItemWeb           = 5
	menuItemRemote        = 6
	menuItemPassword      = 7
	menuItemAlerts        = 8
)

// menuWillOpen is set by Tray.Run. It refreshes items whose state can also
// change elsewhere (alerts can be switched off from the dashboard).
var menuWillOpen func()

// Called on the main thread just before the menu is shown.
//
//export onMenuWillOpen
func onMenuWillOpen() {
	if menuWillOpen != nil {
		menuWillOpen()
	}
}

//export onMenuItemClicked
func onMenuItemClicked(itemID C.int) {
	select {
	case menuClickCh <- int(itemID):
	default:
	}
}
