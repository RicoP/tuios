package app

import (
	"time"
)

// A user action that crosses a peer's tree op on the wire.
//
// These came from the review of the tree op. Each one lets a peer's tree op
// land first and then makes a change on this client that was built before the
// client heard of the op. The change has to survive.
//
// NEGATIVE CONTROLS, measured on the first version of the op:
//   - TestMinimizeWhilePeerResizesStands and TestMoveWhilePeerResizesStands
//     failed. A peer's tree op counted as a mutation the push had missed, and
//     the reconcile took Minimized and Workspace back from the daemon.
//   - TestDragAfterPeerOpStands failed with the user at 0.371 and the screen
//     at 0.554. The daemon refused every step of the drag as built on an older
//     tree, because each step carried the same old base.

func settleCrossing(ex *exchange) {
	ex.settle(400, 300*time.Millisecond)
	time.Sleep(300 * time.Millisecond)
	ex.settle(400, 300*time.Millisecond)
}
