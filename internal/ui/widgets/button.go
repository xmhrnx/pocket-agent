package widgets

// ButtonKind styles buttons.
type ButtonKind int

// The button kinds: filled in the accent color, outlined, plain text,
// and destructive.
const (
	BtnPrimary ButtonKind = iota
	BtnSecondary
	BtnGhost
	BtnDanger
)
