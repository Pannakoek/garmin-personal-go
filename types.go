package garmin

// ActivityType is the nested "activityType" object inside each activity.
type ActivityType struct {
	TypeKey string `json:"typeKey"`
}

// Activity holds the most useful fields of an activity. Other JSON fields are
// ignored. Distance is in metres and duration in seconds.
type Activity struct {
	ID              int64        `json:"activityId"`
	Name            string       `json:"activityName"`
	StartTimeLocal  string       `json:"startTimeLocal"`
	Type            ActivityType `json:"activityType"`
	DistanceMeters  float64      `json:"distance"`
	DurationSeconds float64      `json:"duration"`
	AverageHR       float64      `json:"averageHR"`
}

// Workout is one workout attached to an activity.
type Workout struct {
	Index        int           `json:"index"`
	WorkoutName  string        `json:"workoutName"`
	TimeCreated  string        `json:"timeCreated"` // no time zone in the data, so kept as text
	Sport        string        `json:"sport"`
	Manufacturer string        `json:"manufacturer"`
	Steps        []WorkoutStep `json:"steps"`
}

// WorkoutStep is one step inside a workout. Pointer fields are nil when
// Garmin sends null, like Optional[...] in Python.
type WorkoutStep struct {
	StepIndex           int      `json:"stepIndex"`
	Name                *string  `json:"name"`
	Intensity           string   `json:"intensity"`
	DurationType        string   `json:"durationType"`
	DurationValue       *float64 `json:"durationValue"`
	TargetType          string   `json:"targetType"`
	TargetValue         *float64 `json:"targetValue"`
	Notes               *string  `json:"notes"`
	ExerciseCategory    string   `json:"exerciseCategory"`
	ExerciseName        *string  `json:"exerciseName"`
	ExerciseWeightValue *float64 `json:"exerciseWeightValue"`
	WeightDisplayUnit   string   `json:"weightDisplayUnit"`
}
