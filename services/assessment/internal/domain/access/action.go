package access

type Action string

const (
	CreateTemplate   Action = "create_template"
	ManageTemplate   Action = "manage_template"
	ViewRevision     Action = "view_revision"
	ViewTemplate     Action = "view_template"
	AssignAssessment Action = "assign_assessment"
	ExecuteSession   Action = "execute_session"
	ViewSession      Action = "view_session"
	ReviewSession    Action = "review_session"
	EvaluateSession  Action = "evaluate_session"
	ViewReport       Action = "view_report"
	JoinLiveCoding   Action = "join_live_coding"
)
