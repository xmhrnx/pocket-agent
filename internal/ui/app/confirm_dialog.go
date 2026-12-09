package app

// confirmState is a yes/no question.
type confirmState struct {
	title, message, action string
	danger                 bool
	onYes                  func()
	// onNo runs once if the question closes without a yes.
	onNo func()
}

// ask shows a confirmation; onYes runs if the user agrees.
func (a *App) ask(title, message, action string, danger bool, onYes func()) {
	a.askOr(title, message, action, danger, onYes, nil)
}

// askOr is ask with onNo, run when the question is cancelled or
// dismissed instead.
func (a *App) askOr(title, message, action string, danger bool, onYes, onNo func()) {
	if c := a.confirm; c != nil && c.onNo != nil {
		c.onNo() // a question replaced unanswered is a no
	}
	a.confirm = &confirmState{title: title, message: message, action: action, danger: danger, onYes: onYes, onNo: onNo}
	a.confirmOpen = true
}
