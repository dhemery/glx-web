package entity

import (
	"errors"
	"maps"
	"slices"

	"github.com/genealogix/glx/go-glx"
)

type Participant struct {
	*glx.Participant
	Person     *Person
	Properties map[string]*Property
	Role       ParticipantRole
}

// HasRole reports whether p's Role is present in roles.
func (p *Participant) HasRole(roles ...string) bool {
	return slices.Contains(roles, p.Role.Value())
}

// String returns a description of p
// composed by concatenating
// the string values
// of its role and person,
// separated by a space.
func (p *Participant) String() string {
	return p.Role.Label() + " " + p.Person.String()
}

type ParticipantList []*Participant

// Persons returns the persons of the participants in l.
func (l ParticipantList) Persons() PersonList {
	var persons PersonList
	for _, p := range l {
		persons = append(persons, p.Person)
	}
	return persons
}

// Sort returns the participants sorted by String value.
func (l ParticipantList) Sort() ParticipantList {
	return sortedByString(l)
}

func (l ParticipantList) SortByBirthDate() ParticipantList {
	var sorted = slices.Clone(l)
	byBirthDate := func(a, b *Participant) int {
		return CompareDateStrings(a.Person.BirthDate(), b.Person.BirthDate())
	}
	slices.SortStableFunc(sorted, byBirthDate)
	return sorted
}

// WithRoles returns the participants in l whose Role is present in roles.
func (l ParticipantList) WithRoles(roles ...string) ParticipantList {
	var matches ParticipantList
	for _, p := range l {
		if p.HasRole(roles...) {
			matches = append(matches, p)
		}
	}
	return matches
}

// A RelationshipParticipant pairs a participant with its associated
// relationship. This allows navigating from the participant to the
// relationship.
type RelationshipParticipant struct {
	*Participant
	Relationship *Relationship
}

func (c *RelationshipParticipant) HasRole(roles ...string) bool {
	return slices.Contains(roles, string(c.Role))
}

func (c *RelationshipParticipant) HasType(types ...string) bool {
	return slices.Contains(types, string(c.Relationship.Type))
}

type RelationshipMap map[*Participant]*Relationship

func (m RelationshipMap) Participants() ParticipantList {
	return slices.Collect(maps.Keys(m))
}

func (m RelationshipMap) WithRoles(roles ...string) RelationshipMap {
	return filterMap(m, func(pt *Participant, r *Relationship) bool { return pt.HasRole(roles...) })
}

func (m RelationshipMap) WithoutRoles(roles ...string) RelationshipMap {
	return filterMap(m, func(pt *Participant, r *Relationship) bool { return !pt.HasRole(roles...) })
}

func (m RelationshipMap) coparticipants() RelationshipMap {
	var cop = make(RelationshipMap)
	for pt, r := range m {
		maps.Insert(cop, maps.All(r.coparticipantsOf(pt)))
	}
	return cop
}

type EventParticipant struct {
	*Participant
	Event *Event
}

func (c *EventParticipant) HasRole(roles ...string) bool {
	return slices.Contains(roles, string(c.Role))
}

func (c *EventParticipant) HasType(types ...string) bool {
	return slices.Contains(types, string(c.Event.Type))
}

type EventMap map[*Participant]*Event

func (m EventMap) Participants() ParticipantList {
	return slices.Collect(maps.Keys(m))
}

func (m EventMap) Events() EventList {
	return slices.Collect(maps.Values(m))
}

func (m EventMap) WithRoles(roles ...string) EventMap {
	return filterMap(m, func(pt *Participant, _ *Event) bool { return pt.HasRole(roles...) })
}

func (m EventMap) WithTypes(types ...string) EventMap {
	return filterMap(m, func(_ *Participant, e *Event) bool { return e.HasType(types...) })
}

func parseParticipants(ctx *context, inner []glx.Participant, propertyDefs map[string]*glx.PropertyDefinition) ParticipantList {
	ppctx := ctx.Sub("Participants")

	participants := ParticipantList{}

	for i, p := range inner {
		pctx := ppctx.Subi(i)
		participant, err := parseParticipant(pctx, &p, propertyDefs)
		if err != nil {
			pctx.Warnf("discarding participant: %s", err)
			continue
		}
		participants = append(participants, participant)
	}

	return participants
}

func parseParticipant(ctx *context, inner *glx.Participant, propertyDefs map[string]*glx.PropertyDefinition) (*Participant, error) {
	if inner == nil {
		// Assertion can pass nil *Participant.
		return nil, nil
	}

	if inner.Person == "" {
		// Spec requires Person, but GLX validation allows empty.
		return nil, errors.New("person must not be empty")
	}

	return &Participant{
		Participant: inner,
		Person:      ctx.Catalog.PersonsByID[inner.Person],
		Properties:  parseProperties(ctx, inner.Properties, propertyDefs),
		Role:        ParticipantRole(inner.Role),
	}, nil
}
