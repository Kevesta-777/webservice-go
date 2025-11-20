package model

import "gopkg.in/mgo.v2/bson"

// Gateway ...
type Gateway struct {
	ID        bson.ObjectId `json:"id,omitempty"`
	Number    string        `json:"number"`
	Name      string        `json:"name"`
	Nodes     []*PublicNode `json:"nodes"`
	Connected bool          `json:"connected"`
	CreatedAt int64         `json:"createdAt" bson:"createdAt" description:"Created date"`
	UpdatedAt int64         `json:"updatedAt" bson:"updatedAt" description:"Updated date. This field will be updated when any update operation will be occured"`
}

// PublicNode ...
type PublicNode struct {
	Address   int8  `json:"address"`
	Connected bool  `json:"connected"`
	UpdatedAt int64 `json:"updatedAt" bson:"updatedAt" description:"Updated date. This field will be updated when any update operation will be occured"`
}
