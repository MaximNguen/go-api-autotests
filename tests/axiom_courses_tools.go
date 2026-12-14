package tests

import "github.com/Nikita-Filonov/axiom"

type axiomCourseTools struct {
	cfg *axiom.Config

	Client *axiomCourseClient

	Environment string
	Service     string
	Operation   string
}

func (t *axiomCourseTools) CourseData() axiomCourseData {
	return axiom.GetFixture[axiomCourseData](t.cfg, "course-data")
}

func (t *axiomCourseTools) UnpublishedCourse() *axiomCourse {
	return axiom.GetFixture[*axiomCourse](t.cfg, "unpublished-course")
}

var courseToolset = axiom.NewToolset("courses.tools", func(cfg *axiom.Config) *axiomCourseTools {
	return &axiomCourseTools{
		cfg:         cfg,
		Client:      axiom.MustResource[*axiomCourseClient](cfg.Runner, "course-client"),
		Environment: axiom.MustContextValue[string](&cfg.Context, "environment"),
		Service:     axiom.MustContextValue[string](&cfg.Context, "service"),
		Operation:   axiom.MustContextValue[string](&cfg.Context, "operation"),
	}
})
