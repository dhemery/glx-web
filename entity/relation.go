package entity

import "slices"

// A Relation is a connection to a Participant via a Relationship.
type Relation struct {
	Participant  *Participant
	Relationship *Relationship
}

func (c *Relation) HasRole(roles ...string) bool {
	return slices.Contains(roles, string(c.Participant.Role))
}

func (c *Relation) HasType(types ...string) bool {
	return slices.Contains(types, string(c.Relationship.Type))
}

type RelationList []*Relation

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
func (l RelationList) WithRoles(roles ...string) RelationList {
	return collectFunc(l, func(r *Relation) bool { return r.HasRole(roles...) })
}

// RelatedBy returns the relations in l whose relationship Type is present in types.
func (l RelationList) RelatedBy(types ...string) RelationList {
	return collectFunc(l, func(r *Relation) bool { return r.HasType(types...) })
}
