package contracts

type WorkContext struct {
	MissionID   string
	Description string
	Metadata    map[string]string
}

type WorkUpdate struct {
	MissionID string
	Status    string
	Progress  float64
	Metadata  map[string]string
}
