package tests

import (
	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

type createCourseParams struct {
	Title string
}

func (s *AxiomSuite) TestCourseCanBeCreatedWithDifferentTitles() {
	testCases := []axiom.Case{
		axiom.NewCase(
			axiom.WithCaseName("course can be created with title 'Go API Autotests'"),
			axiom.WithCaseParams(createCourseParams{
				Title: "Go API Autotests",
			}),
			axiom.WithCaseContext(
				axiom.WithContextRaw(s.T().Context()),
				axiom.WithContextData("operation", "create-course"),
			),
		),
		axiom.NewCase(
			axiom.WithCaseName("course can be created with title 'Go API Autotests'"),
			axiom.WithCaseParams(createCourseParams{
				Title: "gRPC API Testing",
			}),
			axiom.WithCaseContext(
				axiom.WithContextRaw(s.T().Context()),
				axiom.WithContextData("operation", "create-course"),
			),
		),
		axiom.NewCase(
			axiom.WithCaseName("course can be created with title 'Axiom Framework'"),
			axiom.WithCaseParams(createCourseParams{
				Title: "Axiom Framework",
			}),
			axiom.WithCaseContext(
				axiom.WithContextRaw(s.T().Context()),
				axiom.WithContextData("operation", "create-course"),
			),
		),
	}

	for _, testCase := range testCases {
		s.RunCase(testCase, courseToolset.Action(func(cfg *axiom.Config, tools *axiomCourseTools) {
			params := axiom.GetParams[createCourseParams](cfg)

			var course *axiomCourse

			cfg.Step("create course", func() {
				course = tools.Client.Create(axiomCourseData{
					Title: params.Title,
				})
			})

			cfg.Step("check created user", func() {
				assert.Equal(cfg.T(), params.Title, course.Title)
			})

			cfg.Teardown("delete user", func() {
				tools.Client.Delete(course)
			})
		}))
	}
}
