package engine

type KeyType int

const (
	KeyRune KeyType = iota
	KeyEsc
	KeyCtrlQ
	KeyBackspace
	KeyEnter
	KeyLeft
	KeyRight
	KeyUp
	KeyDown
)

type KeyEvent struct {
	Type KeyType
	Rune rune
}
