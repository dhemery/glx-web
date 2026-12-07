package entity

import (
	"slices"
	"strings"

	"github.com/genealogix/glx/go-glx"
)

type Relationship struct {
	*glx.Relationship
	id string

	EndEvent     *Event
	Participants ParticipantList
	Properties   PropertySet
	StartEvent   *Event
	Type         RelationshipType

	// Assertions about this relationship.
	Assertions   AssertionList
	ResearchLogs ResearchLogList
}

// EntityType returns [glx.EntityTypeRelationships].
func (r *Relationship) EntityType() glx.EntityType {
	return glx.EntityTypeRelationships
}

// HasType reports whether the relationship's Type is present in types.
func (r *Relationship) HasType(types ...string) bool {
	return slices.Contains(types, r.Type.Value())
}

// ID returns the relationship's ID.
func (r *Relationship) ID() string {
	return r.id
}

// String returns a string representation of the relationship.
// The string is composed by concatenating
// the string values of all participants,
// separated by commas and conjunctions as appropriate.
func (r *Relationship) String() string {
	var parts []string

	// TODO(feature): Include only principals?
	for _, p := range r.Participants {
		parts = append(parts, p.String())
	}
	switch len(parts) {
	case 0:
		return r.Type.Label() + r.ID()
	case 1:
		return r.Type.Label() + " of " + parts[0]
	case 2:
		return strings.Join(parts, " and ")
	default:
		parts[len(parts)-1] = "and " + parts[len(parts)-1]
		return strings.Join(parts, ", ")
	}
}

func (r *Relationship) coparticipantsOf(pt *Participant) RelationshipMap {
	var cop = make(RelationshipMap)
	for _, candidate := range r.Participants {
		if candidate != pt {
			cop[candidate] = r
		}
	}
	return cop
}

type RelationshipList []*Relationship

func (l RelationshipList) EntityType() glx.EntityType {
	return glx.EntityTypeRelationships
}

func (l RelationshipList) Participants() ParticipantList {
	var participants ParticipantList
	for _, r := range l {
		participants = slices.Concat(participants, r.Participants)
	}
	return participants
}

// Sort returns the relationships sorted by String value.
func (l RelationshipList) Sort() RelationshipList {
	return sortedByString(l)
}

// WithTypes returns the relationships in l whose Type is present in types.
func (l RelationshipList) WithTypes(types ...string) RelationshipList {
	var matches RelationshipList
	for _, r := range l {
		if r.HasType(types...) {
			matches = append(matches, r)
		}
	}
	return matches
}

func newRelationship(id string, inner *glx.Relationship) *Relationship {
	return &Relationship{
		Relationship: inner,
		id:           id,
	}
}

func (r *Relationship) compile(ctx *context) {
	rctx := ctx.ForEntity(r)

	inner := r.Relationship
	r.EndEvent = rctx.Catalog.EventsByID[inner.EndEvent]
	r.Participants = parseParticipants(rctx, inner.Participants, rctx.GLX.RelationshipProperties)
	r.Properties = parseProperties(rctx, inner.Properties, rctx.GLX.RelationshipProperties)
	r.StartEvent = rctx.Catalog.EventsByID[inner.StartEvent]
	r.Type = RelationshipType(inner.Type)

	for _, pt := range r.Participants {
		pt.Person.addRelationship(pt, r)
	}
	if r.StartEvent != nil {
		r.StartEvent.addRelationship(r)
	}
	if r.EndEvent != nil {
		r.EndEvent.addRelationship(r)
	}
}

func (r *Relationship) addAssertion(a *Assertion) resolver {
	r.Assertions = append(r.Assertions, a)

	return resolverForProperty(glx.PropEventProperties, a.Assertion.Property)
}

func (r *Relationship) addResearchLog(l *ResearchLog) {
	r.ResearchLogs = append(r.ResearchLogs, l)
}
