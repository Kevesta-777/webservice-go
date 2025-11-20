package gatewayService

import (
	"webservice/db"
	"webservice/model"
	"webservice/util/timeHelper"

	mgo "gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
)

func gatewayCollection() (*mgo.Collection, *mgo.Session) {
	mgoDB, session := db.MongoDB()
	return mgoDB.C("gateway"), session
}

// CreateGateway create or update gateway
func CreateGateway(gateway *model.Gateway) error {
	gatewayCollection, session := gatewayCollection()
	defer session.Close()

	gateway.ID = bson.NewObjectId()
	gateway.Nodes = []*model.PublicNode{
		{0, false, timeHelper.GetCurrentTime()},
		{1, false, timeHelper.GetCurrentTime()},
		{2, false, timeHelper.GetCurrentTime()},
	}
	gateway.CreatedAt = timeHelper.GetCurrentTime()
	gateway.UpdatedAt = timeHelper.GetCurrentTime()

	// Insert Data
	err := gatewayCollection.Insert(gateway)
	return err
}

// UpdateGateway create or updates gateway with number
func UpdateGateway(gateway *model.Gateway) error {
	gatewayCollection, session := gatewayCollection()
	defer session.Close()

	// Insert Data
	err := gatewayCollection.Update(bson.M{"number": gateway.Number}, bson.M{
		"$set": bson.M{
			"name": gateway.Name,
		},
	})
	return err
}

// UpdateGatewayStatus update status
func UpdateGatewayStatus(gatewayNumber string, address int8) error {
	gatewayCollection, session := gatewayCollection()
	defer session.Close()

	if c, _ := gatewayCollection.Find(bson.M{"number": gatewayNumber}).Count(); c == 0 {
		if err := CreateGateway(&model.Gateway{Number: gatewayNumber, Connected: true}); err != nil {
			return err
		}
	}

	err := gatewayCollection.Update(bson.M{
		"number": gatewayNumber, "nodes.address": address,
	}, bson.M{"$set": bson.M{
		"nodes.$.connected": true,
		"nodes.$.updatedAt": timeHelper.GetCurrentTime(),
		"connected":         true,
		"updatedAt":         timeHelper.GetCurrentTime(),
	}})

	return err
}

// ReadGateways reads gateways
func ReadGateways(gatewayNumbers []string) ([]*model.Gateway, error) {
	gatewayCollection, session := gatewayCollection()
	defer session.Close()

	gateways := []*model.Gateway{}
	err := gatewayCollection.Find(bson.M{"number": bson.M{"$in": gatewayNumbers}}).All(&gateways)
	return gateways, err
}
