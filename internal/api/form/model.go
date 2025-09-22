package form

import "time"

type Form struct {
	ID          string    `bson:"_id" json:"id"`
	FormType    string    `bson:"formtype" json:"formType"`
	UserID      string    `bson:"userid" json:"userId"`
	Responses   any       `bson:"responses" json:"responses"`
	SubmittedAt time.Time `bson:"submittedat" json:"submittedAt"`
}
