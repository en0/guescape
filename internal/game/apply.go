package game

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

var errEffectObjectNotFound = errors.New("effect references an unknown object")
var errEffectObjectStateNotFound = errors.New("effect references an unknown object state")
var errEffectModeNotFound = errors.New("effect references an unknown mode")
var errEffectStateNotFound = errors.New("effect references an unknown state")

// Apply returns a new WorldState with ef applied to ws, leaving ws unchanged.
// SayEffect and EndGameEffect are no-ops. On error, discard the returned state.
func Apply(ws WorldState, ef Effect) (WorldState, error){
	var err error
	switch e := ef.(type) {
	case CurrentZoneEffect:
		ws.currentZoneId = e.ZoneId
	case AddFlagEffect:
		ws = applyAddFlagEffect(ws, e)
	case RemoveFlagEffect:
		ws = applyRemoveFlagEffect(ws, e)
	case SetObjectStateEffect:
		ws, err = applyObjectStateEffect(ws, e)
	case SetObjectEffect:
		ws, err = applySetObjectEffect(ws, e)
	case ObjectVisibleEffect:
		ws, err = applyObjectVisibleEffect(ws, e)
	case ObjectTargetableEffect:
		ws, err = applyObjectTargetableEffect(ws, e)
	case ObjectCarriableEffect:
		ws, err = applyObjectCarriableEffect(ws, e)
	case ObjectLocationEffect:
		ws, err = applyObjectLocationEffect(ws, e)
	case ActivateModeEffect:
		ws.currentModeId = e.ModeId
	case ClearModeEffect:
		ws.currentModeId = Identity{}
	case SetModeStateEffect:
		ws, err = applySetModeStateEffect(ws, e)
	case SetModePromptEffect:
		ws, err = applySetModePromptEffect(ws, e)
	case SetModeEffect:
		ws, err = applySetModeEffect(ws, e)
	}
	if err != nil {return WorldState{}, err}
	return ws, nil
}

func applyAddFlagEffect(ws WorldState, e AddFlagEffect) WorldState {
	if !ws.HasFlag(e.Flag) {
		ws.flags = append(ws.flags, e.Flag)
	}
	return ws
}

func applyRemoveFlagEffect(ws WorldState, e RemoveFlagEffect) WorldState {
	ws.flags = slices.DeleteFunc(slices.Clone(ws.flags), func(f Identity) bool {
		return f == e.Flag
	})
	return ws
}

func applyObjectStateEffect(ws WorldState, e SetObjectStateEffect) (WorldState, error) {
	i := slices.IndexFunc(ws.objects, func(o Object) bool {return o.id == e.ObjectId})
	if i > -1 {
		objects := slices.Clone(ws.objects)
		if objects[i].hasState(e.StateId) {
			objects[i].states = maps.Clone(objects[i].states)
			objects[i].states[e.StateId] = e.Value
			ws.objects = objects
			return ws, nil
		}
		return WorldState{}, fmt.Errorf("%w: %v", errEffectObjectStateNotFound, e.StateId)
	}
	return WorldState{}, fmt.Errorf("%w: %v", errEffectObjectNotFound, e.ObjectId)
}

func applySetObjectEffect(ws WorldState, e SetObjectEffect) (WorldState, error) {
	if updateObject(&ws, e.ObjectId, func(o *Object) {
		if e.Carriable != nil {
			o.carriable = *e.Carriable
		}
		if e.Targetable != nil {
			o.targetable = *e.Targetable
		}
		if e.Visible != nil {
			o.visible = *e.Visible
		}
		if e.ZoneId != nil {
			o.zoneId = *e.ZoneId
		}
	}) {
		return ws, nil
	}
	return WorldState{}, fmt.Errorf("%w: %v", errEffectObjectNotFound, e.ObjectId)
}

func applyObjectVisibleEffect(ws WorldState, e ObjectVisibleEffect) (WorldState, error) {
	if updateObject(&ws, e.ObjectId, func(o *Object) {
		o.visible = e.Visible
	}) {
		return ws, nil
	}
	return WorldState{}, fmt.Errorf("%w: %v", errEffectObjectNotFound, e.ObjectId)
}

func applyObjectTargetableEffect(ws WorldState, e ObjectTargetableEffect) (WorldState, error) {
	if updateObject(&ws, e.ObjectId, func(o *Object) {
		o.targetable = e.Targetable
	}) {
		return ws, nil
	}
	return WorldState{}, fmt.Errorf("%w: %v", errEffectObjectNotFound, e.ObjectId)
}

func applyObjectCarriableEffect(ws WorldState, e ObjectCarriableEffect) (WorldState, error) {
	if updateObject(&ws, e.ObjectId, func(o *Object) {
		o.carriable = e.Carriable
	}) {
		return ws, nil
	}
	return WorldState{}, fmt.Errorf("%w: %v", errEffectObjectNotFound, e.ObjectId)
}

func applyObjectLocationEffect(ws WorldState, e ObjectLocationEffect) (WorldState, error) {
	if updateObject(&ws, e.ObjectId, func(o *Object) {
		o.zoneId = e.ZoneId
	}) {
		return ws, nil
	}
	return WorldState{}, fmt.Errorf("%w: %v", errEffectObjectNotFound, e.ObjectId)
}

// Updates an object using a clone-on-write strategy to avoid mutating the WorldState.
func updateObject(ws *WorldState, id Identity, edit func(*Object)) bool {
	i := slices.IndexFunc(ws.objects, func(o Object) bool {return o.id == id})
	if i < 0 { return false }
	ws.objects = slices.Clone(ws.objects)
	edit(&ws.objects[i])
	return true
}

func applySetModeStateEffect(ws WorldState, e SetModeStateEffect) (WorldState, error) {
	i := slices.IndexFunc(ws.modes, func(m Mode) bool {return m.id == e.ModeId})
	if i > -1 {
		modes := slices.Clone(ws.modes)
		if modes[i].hasState(e.State) {
			modes[i].states = maps.Clone(modes[i].states)
			modes[i].states[e.State] = e.Value
			ws.modes = modes
			return ws, nil
		}
		return WorldState{}, fmt.Errorf("%w: %v", errEffectStateNotFound, e.State.String())
	}
	return WorldState{}, fmt.Errorf("%w: %v", errEffectModeNotFound, e.ModeId)
}

func applySetModePromptEffect(ws WorldState, e SetModePromptEffect) (WorldState, error) {
	i := slices.IndexFunc(ws.modes, func(m Mode) bool {return m.id == e.ModeId})
	if i > -1 {
		modes := slices.Clone(ws.modes)
		modes[i].prompt = e.Value
		ws.modes = modes
		return ws, nil
	}
	return WorldState{}, fmt.Errorf("%w, %v", errEffectModeNotFound, e.ModeId)
}

func applySetModeEffect(ws WorldState, e SetModeEffect) (WorldState, error) {
	i := slices.IndexFunc(ws.modes, func(m Mode) bool {return m.id == e.ModeId})
	if i > -1 {
		modes := slices.Clone(ws.modes)
		if e.Prompt != nil {
			modes[i].prompt = *e.Prompt
		}
		ws.modes = modes
		return ws, nil
	}
	return WorldState{}, fmt.Errorf("%w, %v", errEffectModeNotFound, e.ModeId)
}
