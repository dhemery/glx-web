package entity

import "github.com/genealogix/glx/go-glx"

type ResearchLog struct {
	*glx.ResearchLog
	id string

	// The Subject of the research, resolved to an Entity.
	Subject Entity
}

func newResearchLog(id string, inner *glx.ResearchLog) *ResearchLog {
	return &ResearchLog{
		ResearchLog: inner,
		id:          id,
	}
}

func (l *ResearchLog) EntityType() glx.EntityType {
	return glx.EntityTypeResearchLogs
}

func (l *ResearchLog) ID() string {
	return l.id
}

func (l *ResearchLog) String() string {
	return l.Title
}

func (l *ResearchLog) compile(ctx *context) {
	// lctx := ctx.ForEntity(l)

	inner := l.ResearchLog
	s := inner.Subject
	switch {
	case s.Person != "":
		l.Subject = ctx.Catalog.PersonsByID[s.Person]
	case s.Event != "":
		l.Subject = ctx.Catalog.EventsByID[s.Event]
	case s.Relationship != "":
		l.Subject = ctx.Catalog.RelationshipsByID[s.Relationship]
	case s.Place != "":
		l.Subject = ctx.Catalog.PlacesByID[s.Place]
	}

	if s, ok := l.Subject.(subject); ok {
		s.addResearchLog(l)
	}
}

type ResearchLogList []*ResearchLog

func (l ResearchLogList) EntityType() glx.EntityType {
	return glx.EntityTypeResearchLogs
}

// Sort returns the resesarch logs sorted by String value.
func (l ResearchLogList) Sort() ResearchLogList {
	return sortedByString(l)
}
