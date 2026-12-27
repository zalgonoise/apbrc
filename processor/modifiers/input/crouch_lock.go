package input

import "github.com/zalgonoise/apbrc/processor/modifiers"

// CrouchLock creates a new input crouch Modifier, which will change the
// crouching behavior.
//
// Setting `holdCrouch` to true inverts the behavior of the Crouch key, so it no longer acts like an on/off toggle,
// allowing a press-and-hold type of crouch action. Setting `holdCrouch` to false applies the default configuration.
func CrouchLock(holdCrouch bool) modifiers.Attribute {
	return BindingModifier{
		Mode: Enabled,
		Name: "Duck",
		Update: func(b *Binding) {
			if holdCrouch {
				b.SetCommand("Button m_bDuckButton", "InputToggleDuck", "OnRelease InputToggleDuck")
				return
			}

			b.SetCommand("Button m_bDuckButton", "InputToggleDuck")
		},
	}
}
