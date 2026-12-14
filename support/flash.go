package support

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Toast is a short message the next page shows in the corner of the screen.
type Toast struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// Success flashes a success toast for the next page.
func Success(r *web.Request, message string) {
	inertia.Flash(r, "toast", Toast{Type: "success", Message: message})
}

// Failure flashes an error toast for the next page.
func Failure(r *web.Request, message string) {
	inertia.Flash(r, "toast", Toast{Type: "error", Message: message})
}

// Validation rules with Indonesian messages. The built-in messages are in
// English, so forms use these shortcuts instead.
var (
	Required  = rule.Required.Message(":Attribute wajib diisi.")
	Email     = rule.Email.Message(":Attribute harus berupa alamat email yang valid.")
	Confirmed = rule.Confirmed.Message("Konfirmasi :attribute tidak cocok.")
	Distinct  = rule.Distinct.Message(":Attribute memiliki isi yang sama.")
)

// MaxChars limits the length of a text field.
func MaxChars(n int) rule.Check {
	return rule.Max(n).Message(":Attribute maksimal :max karakter.")
}

// MinChars sets the least length of a text field.
func MinChars(n int) rule.Check {
	return rule.Min(n).Message(":Attribute minimal :min karakter.")
}

// MaxItems limits how many entries a list may hold.
func MaxItems(n int) rule.Check {
	return rule.Max(n).Message(":Attribute maksimal :max item.")
}

// OneOf limits a field to the listed values.
func OneOf[T rule.Scalar](values ...T) rule.Check {
	return rule.In(values...).Message(":Attribute tidak valid.")
}
