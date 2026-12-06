package game

// Effect is a change to apply to the world state.
type Effect interface {
	isEffect()
}

// SayEffect displays text to the player.
type SayEffect struct {
	// Text is the message to display.
	Text string
}
func (SayEffect) isEffect() {}

// CurrentZoneEffect moves the player to a zone.
type CurrentZoneEffect struct {
	// ZoneId is the destination zone.
	ZoneId Identity
}
func (CurrentZoneEffect) isEffect() {}

// AddFlagEffect sets a world flag.
type AddFlagEffect struct {
	// Flag is the flag to set.
	Flag Identity
}
func (AddFlagEffect) isEffect() {}

// RemoveFlagEffect clears a world flag.
type RemoveFlagEffect struct {
	// Flag is the flag to clear.
	Flag Identity
}
func (RemoveFlagEffect) isEffect() {}

// SetObjectStateEffect sets a state on an object.
type SetObjectStateEffect struct {
	// ObjectId is the target object.
	ObjectId 	Identity
	// StateId is the state to set.
	StateId 	Identity
	// Value is the value to set.
	Value 		string
}
func (SetObjectStateEffect) isEffect() {}

// Set object properties
type SetObjectEffect struct {
	// ObjectId is the object to affect.
	ObjectId 	Identity
	// Optional: Visible is the visibility to set.
	Visible		*bool
	// Optional: Targetable is the targetability to set.
	Targetable	*bool
	// Optional: Carriable is the carriability to set.
	Carriable	*bool
	// Optional: ZoneId is the destination zone. Can be InventoryZone
	ZoneId	*Identity
}
func (SetObjectEffect) isEffect() {}

// EndGameEffect ends the game.
type EndGameEffect struct {
	// IsWin reports whether the game was won.
    IsWin 	bool
	// Text is the message to display.
    Text 	string
}
func (EndGameEffect) isEffect() {}

// Set an active mode.
type ActivateModeEffect struct {
	/// ModeId is the mode to set.
	ModeId Identity
}
func (ActivateModeEffect) isEffect() {}

// Clears the active mode.
type ClearModeEffect struct { }
func (ClearModeEffect) isEffect() {}

// Set a state value on the current mode
type SetModeStateEffect struct {
	// The mode to set state on.
	ModeId Identity
	// The state on the mode to set.
	State Identity
	// The desired value
	Value string
}
func (SetModeStateEffect) isEffect() {}

// Set mode properties
type SetModeEffect struct {
	// The mode to set
	ModeId Identity
	// Optional: A new value for Prompt.
	Prompt *string
}
func (SetModeEffect) isEffect() {}
