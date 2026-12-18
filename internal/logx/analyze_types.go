package logx

// LogRecord is a parsed slog text record. Only safe, rendered log fields are
// retained; analysis never needs raw portal responses or credentials.
type LogRecord struct {
	Time      string            `json:"time,omitempty"`
	Level     string            `json:"level,omitempty"`
	Message   string            `json:"msg,omitempty"`
	Component string            `json:"component,omitempty"`
	Phase     string            `json:"phase,omitempty"`
	ErrorCode string            `json:"error_code,omitempty"`
	Reason    string            `json:"reason,omitempty"`
	State     string            `json:"state,omitempty"`
	CycleID   string            `json:"cycle_id,omitempty"`
	Attrs     map[string]string `json:"attrs,omitempty"`
	Line      string            `json:"line,omitempty"`
}

// Finding localizes one problem in a log file.
type Finding struct {
	Time      string `json:"time,omitempty"`
	Level     string `json:"level,omitempty"`
	Component string `json:"component,omitempty"`
	Phase     string `json:"phase,omitempty"`
	CycleID   string `json:"cycle_id,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
	Reason    string `json:"reason,omitempty"`
	State     string `json:"state,omitempty"`
	Message   string `json:"msg,omitempty"`
	// Lines is how many log lines of the same check describe this problem.
	Lines          int    `json:"lines"`
	Recommendation string `json:"recommendation,omitempty"`
}

// Frequency counts repeated values.
type Frequency struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// Analysis summarizes a log file for humans and agents.
type Analysis struct {
	Lines           int            `json:"lines"`
	Parsed          int            `json:"parsed"`
	Skipped         int            `json:"skipped"`
	FirstTime       string         `json:"first_time,omitempty"`
	LastTime        string         `json:"last_time,omitempty"`
	Levels          map[string]int `json:"levels"`
	Components      map[string]int `json:"components"`
	Phases          map[string]int `json:"phases"`
	ErrorCodes      map[string]int `json:"error_codes"`
	Reasons         map[string]int `json:"reasons"`
	States          map[string]int `json:"states"`
	Messages        map[string]int `json:"messages"`
	Outages         []Outage       `json:"outages"`
	RecentErrors    []LogRecord    `json:"recent_errors"`
	Findings        []Finding      `json:"findings"`
	Frequent        []Frequency    `json:"frequent"`
	Recommendations []string       `json:"recommendations"`
}
