package tests

import (
	"os"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

var coursesRunner = testRunner.Join(
	axiom.NewRunner(
		axiom.WithRunnerMeta(
			axiom.WithMetaFeature("Courses"),
			axiom.WithMetaSuite("Course management"),
			axiom.WithMetaSubSuite("Lifecycle"),
			axiom.WithMetaTag("courses"),
			axiom.WithMetaLabel("owner", "courses-team"),
			axiom.WithMetaLabel("component", "courses-service"),
		),
		axiom.WithRunnerContext(
			axiom.WithContextData("service", "courses-service"),
		),
		axiom.WithRunnerRetry(axiom.WithRetryTimes(3), axiom.WithRetryDelay(200*time.Millisecond)),
		axiom.WithRunnerSkip(
			axiom.WithSkipEnabled(os.Getenv("SKIP_COURSES_TESTS") == "true"),
			axiom.WithSkipReason("course tests are disabled by SKIP_COURSES_TESTS"),
		),
		axiom.WithRunnerHooks(axiom.WithBeforeTest(courseToolset.Bind)),
		axiom.WithRunnerResource("course-client", courseClientResourse),
		axiom.WithRunnerFixture("course-data", courseDataFixture),
		axiom.WithRunnerFixture("unpublished-course", unpublishedCourseFixture),
	),
)

func (s *AxiomSuite) TestCourseCanBeCreated() {
	testCase := axiom.NewCase(
		axiom.WithCaseName("course can be created"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory("Create course"),
			axiom.WithMetaSeverity(axiom.SeverityCritical),
			axiom.WithMetaTags("create", "smoke"),
			axiom.WithMetaIssue("AXIOM-201"),
			axiom.WithMetaTestCase("COURSES-001"),
		),
		axiom.WithCaseContext(
			axiom.WithContextRaw(s.T().Context()),
			axiom.WithContextData("operation", "create-course"),
		),
		axiom.WithCaseRetry(axiom.WithRetryTimes(1)),
	)

	s.RunCase(testCase, courseToolset.Action(func(cfg *axiom.Config, tools *axiomCourseTools) {
		data := tools.CourseData()
		var course *axiomCourse

		cfg.Step("check test context", func() {
			assert.Equal(cfg.T(), "local", tools.Environment)
			assert.Equal(cfg.T(), "courses-service", tools.Service)
			assert.Equal(cfg.T(), "create-course", tools.Operation)
		})

		cfg.Step("check test metadata", func() {
			assert.Equal(cfg.T(), "Learning platform", cfg.Meta.Epic)
			assert.Equal(cfg.T(), "Courses", cfg.Meta.Feature)
			assert.Equal(cfg.T(), "Create course", cfg.Meta.Story)
			assert.Equal(cfg.T(), axiom.SeverityCritical, cfg.Meta.Severity)
			assert.Equal(
				cfg.T(),
				[]string{"axiom", "courses", "create", "smoke"},
				cfg.Meta.Tags,
			)
			assert.Equal(cfg.T(), []string{"AXIOM-201"}, cfg.Meta.Issues)
			assert.Equal(cfg.T(), []string{"COURSES-001"}, cfg.Meta.TestCases)

			expectedLabels := map[string]string{
				"owner":     "courses-team",
				"component": "courses-service",
			}

			assert.Equal(cfg.T(), expectedLabels, cfg.Meta.Labels)
		})

		cfg.Step("create course", func() {
			course = tools.Client.Create(data)
		})

		cfg.Step("check created course", func() {
			assert.Equal(cfg.T(), "Go API Autotests", course.Title)
			assert.False(cfg.T(), course.Published)
		})
	}))
}

func (s *AxiomSuite) TestCourseCanBePublished() {
	testCase := axiom.NewCase(
		axiom.WithCaseName("course can be published"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory("Publish course"),
			axiom.WithMetaTags("publish", "regression"),
			axiom.WithMetaIssue("AXIOM-202"),
			axiom.WithMetaTestCase("COURSES-002"),
		),
		axiom.WithCaseContext(
			axiom.WithContextRaw(s.T().Context()),
			axiom.WithContextData("operation", "publish-course"),
		),
		axiom.WithCaseRetry(axiom.WithRetryTimes(3), axiom.WithRetryDelay(200*time.Millisecond)),
	)

	s.RunCase(testCase, courseToolset.Action(func(cfg *axiom.Config, tools *axiomCourseTools) {
		course := tools.UnpublishedCourse()

		cfg.Step("check test context", func() {
			assert.Equal(cfg.T(), "local", tools.Environment)
			assert.Equal(cfg.T(), "courses-service", tools.Service)
			assert.Equal(cfg.T(), "publish-course", tools.Operation)
		})

		cfg.Step("check test metadata", func() {
			assert.Equal(cfg.T(), "Learning platform", cfg.Meta.Epic)
			assert.Equal(cfg.T(), "Courses", cfg.Meta.Feature)
			assert.Equal(cfg.T(), "Publish course", cfg.Meta.Story)
			assert.Equal(cfg.T(), axiom.SeverityNormal, cfg.Meta.Severity)
			assert.Equal(
				cfg.T(),
				[]string{"axiom", "courses", "publish", "regression"},
				cfg.Meta.Tags,
			)
			assert.Equal(cfg.T(), []string{"AXIOM-202"}, cfg.Meta.Issues)
			assert.Equal(cfg.T(), []string{"COURSES-002"}, cfg.Meta.TestCases)

			expectedLabels := map[string]string{
				"owner":     "courses-team",
				"component": "courses-service",
			}

			assert.Equal(cfg.T(), expectedLabels, cfg.Meta.Labels)
		})

		cfg.Step("publish course", func() {
			tools.Client.Publish(course)
		})

		cfg.Step("check published course", func() {
			assert.Equal(cfg.T(), "Go API Autotests", course.Title)
			assert.True(cfg.T(), course.Published)
		})
	}))
}
