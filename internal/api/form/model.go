package form

import "time"

type Form struct {
	ID          string    `bson:"_id,omitempty" json:"_id,omitempty"`
	FormType    string    `bson:"formtype" json:"formType"`
	UserID      string    `bson:"userid" json:"userId"`
	Name        string    `bson:"name" json:"name"`
	Responses   any       `bson:"responses" json:"responses"`
	SubmittedAt time.Time `bson:"submittedat" json:"submittedAt"`
	UpdatedAt   time.Time `bson:"updatedat" json:"updatedAt"`
}
