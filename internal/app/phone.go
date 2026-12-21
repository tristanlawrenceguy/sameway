package app

import "strings"

// Phone says Sameway itself runs on a phone or tablet (Options.Phone).
func (a *App) Phone() bool { return a.opts.Phone }

// Here says words written for a computer as they are true where Sameway
// runs: on a phone, "this computer" is "this phone". It is for what the
// program itself says (Help, the card that connects a model), never for
// what a person wrote.
func (a *App) Here(words string) string {
	if !a.opts.Phone {
		return words
	}
	return onPhone.Replace(words)
}

var onPhone = strings.NewReplacer(
	"this computer", "this phone",
	"This computer", "This phone",
	"this kind of computer", "this kind of phone",
)
