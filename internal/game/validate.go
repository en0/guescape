package game

import (
	"errors"
)

var errObjectZoneNotFound = errors.New("object references an unknown zone")
var errCurrentZoneEffectZoneNotFound = errors.New("current zone effect references an unknown zone")
var errObjectLocationEffectZoneNotFound = errors.New("object location effect references an unknown zone")
var errObjectLocationEffectObjectNotFound = errors.New("object location effect references an unknown object")
var errObjectTargetableEffectObjectNotFound = errors.New("object targetable effect references an unknown object")
var errObjectVisibleEffectObjectNotFound = errors.New("object visible effect references an unknown object")
var errObjectCarriableEffectObjectNotFound = errors.New("object carriable effect references an unknown object")
var errObjectEffectObjectNotFound = errors.New("object effect references an unknown object")
var errObjectEffectZoneNotFound = errors.New("object effect references an unknown zone")
var errObjectStateEffectObjectNotFound = errors.New("object state effect references an unknown object")
var errObjectStateEffectStateNotFound = errors.New("object state effect references an unknown object state")
var errObjectStateConditionStateNotFound = errors.New("object state condition references an unknown object state")
var errUseWithConditionObjectNotFound = errors.New("use with condition references an unknown object")
var errExitZoneNotFound = errors.New("zone exit references an unknown zone")
var errStartZoneNotFound = errors.New("start zone references an unknown zone")
var errActivateModeEffectModeNotFound = errors.New("mode effect references an unknown mode")
var errModeStateEffectModeNotFound = errors.New("mode state effect references an unknown mode")
var errModeStateEffectStateNotFound = errors.New("mode state effect references an unknown state")
var errModePromptEffectModeNotFound = errors.New("mode prompt effect references an unknown mode")
var errModeEffectModeNotFound = errors.New("mode effect references an unknown mode")

func validateWorldState(ws WorldState) error {
	var errs []error
	if !ws.hasZone(ws.currentZoneId) {
		errs = append(errs, ReferenceError{
			kind: errStartZoneNotFound,
			Referent: ws.currentZoneId,
		})
	}
	errs = append(errs, validateExits(ws)...)
	errs = append(errs, validateObjects(ws)...)
	errs = append(errs, validateEffects(ws)...)
	errs = append(errs, validateConditionGroups(ws)...)
	return errors.Join(errs...)
}

func validateObjects(ws WorldState) []error {
	var errs []error
	for _, obj := range ws.objects {
		if !obj.inInventory() && !ws.hasZone(obj.zoneId) {
			errs = append(errs, ReferenceError{
				kind: errObjectZoneNotFound,
				Referrer: obj.id,
				Referent: obj.zoneId,
			})
		}
	}
	return errs
}

func validateEffects(ws WorldState) []error {
	/*
	 * TODO: Validate new script engine elements
	 * - current mode id exists if set
	 */
	var errs []error
	for _, o := range ws.objects {
		for _, a := range o.actions {
			for _, r := range a {
				for _, e := range r.effects {
					switch e := e.(type) {
					case CurrentZoneEffect:
						if !ws.hasZone(e.ZoneId) {
							errs = append(errs, ReferenceError{
								kind: errCurrentZoneEffectZoneNotFound,
								Referrer: o.id,
								Referent: e.ZoneId,
							})
						}
					case ObjectLocationEffect:
						// TODO: Remove
						if e.ZoneId != InventoryZoneId && !ws.hasZone(e.ZoneId) {
							errs = append(errs, ReferenceError{
								kind: errObjectLocationEffectZoneNotFound,
								Referrer: o.id,
								Referent: e.ZoneId,
							})
						}
						if !ws.hasObject(e.ObjectId) {
							errs = append(errs, ReferenceError{
								kind: errObjectLocationEffectObjectNotFound,
								Referrer: o.id,
								Referent: e.ObjectId,
							})
						}
					case ObjectTargetableEffect:
						// TODO: Remove
						if !ws.hasObject(e.ObjectId) {
							errs = append(errs, ReferenceError{
								kind: errObjectTargetableEffectObjectNotFound,
								Referrer: o.id,
								Referent: e.ObjectId,
							})
						}
					case ObjectVisibleEffect:
						// TODO: Remove
						if !ws.hasObject(e.ObjectId) {
							errs = append(errs, ReferenceError{
								kind: errObjectVisibleEffectObjectNotFound,
								Referrer: o.id,
								Referent: e.ObjectId,
							})
						}
					case ObjectCarriableEffect:
						// TODO: Remove
						if !ws.hasObject(e.ObjectId) {
							errs = append(errs, ReferenceError{
								kind: errObjectCarriableEffectObjectNotFound,
								Referrer: o.id,
								Referent: e.ObjectId,
							})
						}
					case SetObjectEffect:
						if !ws.hasObject(e.ObjectId) {
							errs = append(errs, ReferenceError{
								kind: errObjectEffectObjectNotFound,
								Referrer: o.id,
								Referent: e.ObjectId,
							})
						}
						if e.ZoneId != nil && *e.ZoneId != InventoryZoneId && !ws.hasZone(*e.ZoneId) {
							errs = append(errs, ReferenceError{
								kind: errObjectEffectZoneNotFound,
								Referrer: o.id,
								Referent: *e.ZoneId,
							})
						}
					case SetObjectStateEffect:
						obj, found := ws.object(e.ObjectId)
						if !found {
							errs = append(errs, ReferenceError{
								kind: errObjectStateEffectObjectNotFound,
								Referrer: o.id,
								Referent: e.ObjectId,
							})
						} else if !obj.hasState(e.StateId) {
							errs = append(errs, ReferenceError{
								kind: errObjectStateEffectStateNotFound,
								Referrer: o.id,
								Scope: e.ObjectId,
								Referent: e.StateId,
							})
						}
					case ActivateModeEffect:
						if !ws.hasMode(e.ModeId) {
							errs = append(errs, ReferenceError{
								kind: errActivateModeEffectModeNotFound,
								Referrer: o.id,
								Referent: e.ModeId,
							})
						}
					case SetModeStateEffect:
						mode, found := ws.mode(e.ModeId)
						if !found {
							errs = append(errs, ReferenceError{
								kind: errModeStateEffectModeNotFound,
								Referrer: o.id,
								Referent: e.ModeId,
							})
						} else if !mode.hasState(e.State) {
							errs = append(errs, ReferenceError{
								kind: errModeStateEffectStateNotFound,
								Referrer: o.id,
								Scope: e.ModeId,
								Referent: e.State,
							})
						}
					case SetModePromptEffect:
						// TODO: Remove
						if !ws.hasMode(e.ModeId) {
							errs = append(errs, ReferenceError{
								kind: errModePromptEffectModeNotFound,
								Referrer: o.id,
								Referent: e.ModeId,
							})
						}
					case SetModeEffect:
						if !ws.hasMode(e.ModeId) {
							errs = append(errs, ReferenceError{
								kind: errModeEffectModeNotFound,
								Referrer: o.id,
								Referent: e.ModeId,
							})
						}
					}
				}
			}
		}
	}
	return errs
}

func validateConditionGroups(ws WorldState) []error {
	var errs []error
	for _, o := range ws.objects {
		for _, a := range o.actions {
			for _, r := range a {
				for _, c := range r.conditionGroups {
					if c.useWith != (Identity{}) && !ws.hasObject(c.useWith) {
						errs = append(errs, ReferenceError{
							kind: errUseWithConditionObjectNotFound,
							Referrer: o.id,
							Referent: c.useWith,
						})
					}
					for _, p := range c.states {
						if !o.hasState(p.id) {
							errs = append(errs, ReferenceError{
								kind: errObjectStateConditionStateNotFound,
								Referrer: o.id,
								Referent: p.id,
							})
						}
					}
				}
			}
		}
	}
	return errs
}

func validateExits(ws WorldState) []error {
	var errs []error
	for _, z := range ws.zones {
		for _, e := range z.exits {
			if !ws.hasZone(e.zoneId) {
				errs = append(errs, ReferenceError{
					kind: errExitZoneNotFound,
					Referrer: z.id,
					Referent: e.zoneId,
				})
			}
		}
	}
	return errs
}
