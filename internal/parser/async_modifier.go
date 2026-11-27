// Port of async_modifier.dart.

package parser

type AsyncModifier int

const (
	AsyncModifierSync AsyncModifier = iota
	AsyncModifierSyncStar
	AsyncModifierAsync
	AsyncModifierAsyncStar
)

var asyncModifierNames = [...]string{"Sync", "SyncStar", "Async", "AsyncStar"}

var AsyncModifierValues = []AsyncModifier{AsyncModifierSync, AsyncModifierSyncStar, AsyncModifierAsync, AsyncModifierAsyncStar}

func (this AsyncModifier) Name() string { return asyncModifierNames[this] }

func (this AsyncModifier) Index() int { return int(this) }

func (this AsyncModifier) String() string { return "AsyncModifier." + asyncModifierNames[this] }
