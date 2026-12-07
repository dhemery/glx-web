package entity

import (
	"errors"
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

type RelationshipParticipantList []*RelationshipParticipant

// WithRoles returns the relations in l whose participant Role is present in roles.
//
//	parentRoles := []string{
//		"parent",
//		"adoptive_parent",
//		"foster_parent",
//		"stepparent",
//	}
//	childRoles := []string{
//		"child",
//		"adopted_child",
//		"foster_child",
//		"stepchild",
//	}
//
//	parents := relations.WithRoles(parentRoles)
//	spouses := relations.WithRoles("spouse")
//	children := relations.WithRoles(childRoles)
func (l RelationshipParticipantList) WithRoles(roles ...string) RelationshipParticipantList {
	return filterSlice(l, func(r *RelationshipParticipant) bool { return r.HasRole(roles...) })
}

func (l RelationshipParticipantList) WithoutRoles(roles ...string) RelationshipParticipantList {
	return filterSlice(l, func(r *RelationshipParticipant) bool { return !r.HasRole(roles...) })
}

// RelatedBy returns the relations in l whose relationship Type is present in types.
func (l RelationshipParticipantList) RelatedBy(types ...string) RelationshipParticipantList {
	return filterSlice(l, func(r *RelationshipParticipant) bool { return r.HasType(types...) })
}

func (l RelationshipParticipantList) coparticipants() RelationshipParticipantList {
	var cop RelationshipParticipantList
	for _, rp := range l {
		skip := rp.Participant
		for _, pt := range rp.Relationship.Participants {
			if pt != skip {
				cop = append(cop, &RelationshipParticipant{pt, rp.Relationship})

			}
		}
	}
	return cop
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
