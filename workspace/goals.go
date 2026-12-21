package workspace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

var GoalFile = "goals.json"

func GetGoal(year string) (Goals, error) {
	dir, err := GetYearDir(year)
	if err != nil {
		return Goals{}, err
	}

	goalFile := filepath.Join(dir, GoalFile)

	//Does not exist - create a new empty one
	if _, err := os.Stat(goalFile); os.IsNotExist(err) {
		defaultGoal := Goals{
			CustomGoals: map[string]CustomGoal{},
		}

		bytes, _ := json.MarshalIndent(defaultGoal, "", "  ")

		err := os.WriteFile(goalFile, bytes, 0644)
		if err != nil {
			return Goals{}, fmt.Errorf("Error making goal file for %s: %v", year, err)
		}

		return defaultGoal, nil
	}

	//Read file
	file, err := os.ReadFile(goalFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: Could not read %s goals file: %v\n", year, err)
		os.Exit(1)
	}

	var goal Goals
	if err := json.Unmarshal(file, &goal); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: Invalid JSON in %s goals file: %v\n", year, err)
		os.Exit(1)
	}

	// JSON schema requires an object, never null
	if goal.CustomGoals == nil {
		goal.CustomGoals = map[string]CustomGoal{}
	}

	return goal, nil
}

func SetGoal(year string, goals Goals) error {
	dir, err := GetYearDir(year)
	if err != nil {
		return err
	}

	goalFile := filepath.Join(dir, GoalFile)

	bytes, _ := json.MarshalIndent(goals, "", "  ")

	err = os.WriteFile(goalFile, bytes, 0644)
	if err != nil {
		return fmt.Errorf("Error saving goal file for %s: %v", year, err)
	}

	return nil
}
