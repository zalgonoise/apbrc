package input

import "github.com/zalgonoise/apbrc/processor/modifiers"

// SprintLock creates a new input sprint Modifier, which will change the
// sprinting behavior.
//
// Setting `alwaysSprint` to true inverts the behavior of the Sprint key, so you hold it to stop sprinting, and sets to
// always sprint when released. Setting `alwaysSprint` to false applies the default configuration.
func SprintLock(alwaysSprint bool) modifiers.Attribute {
	return BindingModifier{
		Mode: Enabled,
		Name: "Sprint",
		Update: func(b *Binding) {
			if alwaysSprint {
				b.SetCommand("InputStopSprinting", "OnRelease InputSprinting")
				return
			}

			b.SetCommand("InputSprinting", "OnRelease InputStopSprinting")
		},
	}
}
