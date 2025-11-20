package model

import "gopkg.in/mgo.v2/bson"

// Node is struct each client model
type Node struct {
	ID                 bson.ObjectId `json:"id,omitempty"`
	GatewayNumber      string        `json:"gatewayNumber" bson:"gatewayNumber"`
	Address            int8          `json:"address" bson:"address"`
	PH                 float32       `json:"pH" bson:"pH"`
	ORP                float32       `json:"orp" bson:"orp"`
	FlowMeter          float32       `json:"flowmeter" bson:"flowmeter"`
	Light              float32       `json:"light" bson:"light"`
	Conductivity       float32       `json:"conductivity" bson:"conductivity"`
	Oxygon             float32       `json:"oxygon" bson:"oxygon"`
	TemperatureWater   float32       `json:"temperatureWater" bson:"temperatureWater"`
	SwitchWaterPump    bool          `json:"switchWaterPump" bson:"switchWaterPump"`
	SwitchElectroValve bool          `json:"switchElectroValve" bson:"switchElectroValve"`
	SwitchOxygenPump   bool          `json:"switchOxygenPump" bson:"switchOxygenPump"`
	SwitchLight        bool          `json:"switchLight" bson:"switchLight"`
	CreatedAt          int64         `json:"createdAt" bson:"createdAt" description:"Created date"`
	UpdatedAt          int64         `json:"updatedAt" bson:"updatedAt" description:"Updated date. This field will be updated when any update operation will be occured"`
}
