package garmin

type ActivityType struct {
	Name  string            `json:"name"`
	Group ActivityTypeGroup `json:"group"`
}

type ActivityTypeGroup struct {
	Name  string         `json:"name"`
	Types []ActivityType `json:"types"`
}

type Activity struct {
	ID              int64        `json:"activityId"`
	Name            string       `json:"activityName"`
	StartTimeLocal  string       `json:"startTimeLocal"`
	Type            ActivityType `json:"activityType"`
	DistanceMeters  float64      `json:"distance"`
	DurationSeconds float64      `json:"duration"`
	AverageHR       float64      `json:"averageHR"`
}
