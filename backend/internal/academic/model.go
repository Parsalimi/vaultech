package academic

type University struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country"`
	City    string `json:"city"`
	Active  bool   `json:"active"`
}

type Department struct {
	ID           int64  `json:"id"`
	UniversityID int64  `json:"university_id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	Active       bool   `json:"active"`
}

type DegreeLevel struct {
	ID     int64  `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type Major struct {
	ID            int64  `json:"id"`
	DepartmentID  int64  `json:"department_id"`
	DegreeLevelID int64  `json:"degree_level_id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	Active        bool   `json:"active"`
}

type Cohort struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	EntryYear int    `json:"entry_year"`
	Active    bool   `json:"active"`
}
