package form

import "time"

type Form struct {
	ID          string    `json:"id"`
	FormType    string    `json:"formType"`
	UserID      string    `json:"userId"`
	Responses   any       `json:"responses"`
	SubmittedAt time.Time `json:"submittedAt"`
}
