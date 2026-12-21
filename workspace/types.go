package workspace

type Goals struct {
	SubscriberGoal IntGoal               `json:"subscriber_goal" jsonschema:"Total subscribers by the end of year"`
	ViewsGoal      IntGoal               `json:"views_goal" jsonschema:"Total views on a single video released in year by the end of the year"`
	CustomGoals    map[string]CustomGoal `json:"custom_goals" jsonschema:"Custom goals to complete by the end of the year"`
}

type IntGoal struct {
	GoalValue   int  `json:"value" jsonschema:"Value of the goal"`
	GoalReached bool `json:"goal_reached" jsonschema:"If the goal was reached"`
}

type CustomGoal struct {
	GoalDescription string `json:"description" jsonschema:"The description, requirements, and other relevent data to reach goal"`
	GoalReached     bool   `json:"goal_reached" jsonschema:"If the goal was reached"`
}

type VideoPlan struct {
	VideoTitle  string   `json:"video_title" jsonschema:"The title of the video"`
	Description string   `json:"description" jsonschema:"The description of the video"`
	Notes       []string `json:"notes" jsonschema:"Notes for the video plan"`
}

type VideoPlansByYear struct {
	Year   int      `json:"year" jsonschema:"The year the video plans belong to"`
	Count  int      `json:"count" jsonschema:"The number of video plans for the year"`
	Videos []string `json:"videos" jsonschema:"The names of the video plans for the year"`
}
