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
