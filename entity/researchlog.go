package entity

import "github.com/genealogix/glx/go-glx"

type ResearchLog struct {
	*glx.ResearchLog
	id string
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

func (l *ResearchLog) compile(c *context) {
}

type ResearchLogList []*ResearchLog

func (l ResearchLogList) EntityType() glx.EntityType {
	return glx.EntityTypeResearchLogs
}

// Sort returns the resesarch logs sorted by String value.
func (l ResearchLogList) Sort() ResearchLogList {
	return sortedByString(l)
}
