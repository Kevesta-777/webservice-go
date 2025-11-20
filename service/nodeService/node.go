package nodeService

import (
	"webservice/db"
	"webservice/model"
	"webservice/util/timeHelper"

	mgo "gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
)

var basePipe []bson.M

func nodeCollection() (*mgo.Collection, *mgo.Session) {
	mgoDB, session := db.MongoDB()
	return mgoDB.C("node"), session
}

func realtimeNodeCollection() (*mgo.Collection, *mgo.Session) {
	mgoDB, session := db.MongoDB()
	return mgoDB.C("realtime_node"), session
}

func commandNodeCollection() (*mgo.Collection, *mgo.Session) {
	mgoDB, session := db.MongoDB()
	return mgoDB.C("command_node"), session
}

// InitService inits service
func InitService() {
	basePipe = []bson.M{}
}

// CreateNode creates a node
func CreateNode(node *model.Node) (*model.Node, error) {
	nodeCollection, session := nodeCollection()
	defer session.Close()

	node.ID = bson.NewObjectId()
	node.CreatedAt = timeHelper.GetCurrentTime()
	node.UpdatedAt = timeHelper.GetCurrentTime()

	// Insert Data
	err := nodeCollection.Insert(node)
	return node, err
}

// ReadNode reads a node
func ReadNode(objid bson.ObjectId) (*model.Node, error) {
	nodeCollection, session := nodeCollection()
	defer session.Close()

	node := &model.Node{}
	// Read Data
	err := nodeCollection.FindId(objid).One(&node)
	return node, err
}

// UpdateNode reads a node
func UpdateNode(objid bson.ObjectId, node *model.Node) (*model.Node, error) {
	nodeCollection, session := nodeCollection()
	defer session.Close()

	// Create change info
	change := mgo.Change{
		Update: bson.M{"$set": bson.M{
			"flowmeter":          node.FlowMeter,
			"orp":                node.ORP,
			"oxygon":             node.Oxygon,
			"light":              node.Light,
			"pH":                 node.PH,
			"conductivity":       node.Conductivity,
			"temperatureWater":   node.TemperatureWater,
			"switchWaterPump":    node.SwitchWaterPump,
			"switchElectroValve": node.SwitchElectroValve,
			"switchOxygenPump":   node.SwitchOxygenPump,
			"switchLight":        node.SwitchLight,
			"updatedAt":          timeHelper.GetCurrentTime(),
		}},
		ReturnNew: true,
	}
	_, err := nodeCollection.FindId(objid).Apply(change, node)
	return node, err
}

// DeleteNode deletes node with object id
func DeleteNode(objid bson.ObjectId) error {
	nodeCollection, session := nodeCollection()
	defer session.Close()

	err := nodeCollection.RemoveId(objid)
	return err
}

// ReadNodes return nodes after retreive with params
func ReadNodes(query string, offset int, count int, field string, sort int) ([]*model.Node, int, error) {
	nodeCollection, session := nodeCollection()
	defer session.Close()

	nodes := []*model.Node{}
	totalCount := 0
	pipe := []bson.M{}
	if query != "" {
		// Search node by query
		param := bson.M{"$or": []interface{}{
			bson.M{"email": bson.RegEx{Pattern: query, Options: ""}},
			bson.M{"firstname": bson.RegEx{Pattern: query, Options: ""}},
			bson.M{"lastname": bson.RegEx{Pattern: query, Options: ""}},
		}}
		pipe = append(pipe, bson.M{"$match": param})
	}
	// get total count of collection with initial query
	totalCount = db.GetCountOfCollection(nodeCollection, &pipe)

	// add sort feature
	if field != "" && sort != 0 {
		pipe = append(pipe, bson.M{"$sort": bson.M{field: sort}})
	}
	// add page feature
	if offset == 0 && count == 0 {
	} else {
		pipe = append(pipe, bson.M{"$skip": offset})
		pipe = append(pipe, bson.M{"$limit": count})
	}
	pipe = append(pipe, basePipe...)

	err := nodeCollection.Pipe(pipe).All(&nodes)

	return nodes, totalCount, err
}

// CreateRealtimeNode creates node in realtime collection
func CreateRealtimeNode(node *model.Node) error {
	realtimeNodeCollection, session := realtimeNodeCollection()
	defer session.Close()

	_, err := realtimeNodeCollection.Upsert(bson.M{
		"gatewayNumber": node.GatewayNumber,
		"address":       node.Address,
	}, bson.M{"$set": bson.M{
		"flowmeter":          node.FlowMeter,
		"orp":                node.ORP,
		"oxygon":             node.Oxygon,
		"light":              node.Light,
		"pH":                 node.PH,
		"conductivity":       node.Conductivity,
		"temperatureWater":   node.TemperatureWater,
		"switchWaterPump":    node.SwitchWaterPump,
		"switchElectroValve": node.SwitchElectroValve,
		"switchOxygenPump":   node.SwitchOxygenPump,
		"switchLight":        node.SwitchLight,
		"updatedAt":          timeHelper.GetCurrentTime(),
	}})

	return err
}

// ReadRealtimeNode returns realtime node
func ReadRealtimeNode(gateway string, address int8) (*model.Node, error) {
	realtimeNodeCollection, session := realtimeNodeCollection()
	defer session.Close()

	node := &model.Node{}
	err := realtimeNodeCollection.Find(bson.M{"gatewayNumber": gateway, "address": address}).One(&node)
	return node, err
}

// CreateCommandNode creates node in command collection
func CreateCommandNode(node *model.Node) error {
	commandNodeCollection, session := commandNodeCollection()
	defer session.Close()

	_, err := commandNodeCollection.Upsert(bson.M{
		"gatewayNumber": node.GatewayNumber,
		"address":       node.Address,
	}, bson.M{"$set": bson.M{
		"flowmeter":          node.FlowMeter,
		"orp":                node.ORP,
		"oxygon":             node.Oxygon,
		"light":              node.Light,
		"pH":                 node.PH,
		"conductivity":       node.Conductivity,
		"temperatureWater":   node.TemperatureWater,
		"switchWaterPump":    node.SwitchWaterPump,
		"switchElectroValve": node.SwitchElectroValve,
		"switchOxygenPump":   node.SwitchOxygenPump,
		"switchLight":        node.SwitchLight,
		"updatedAt":          timeHelper.GetCurrentTime(),
	}})

	return err
}

// ReadCommandNode returns command node
func ReadCommandNode(gateway string, address int8) (*model.Node, error) {
	commandNodeCollection, session := commandNodeCollection()
	defer session.Close()

	node := &model.Node{}
	err := commandNodeCollection.Find(bson.M{"gatewayNumber": gateway, "address": address}).One(&node)
	return node, err
}

// DeleteCommandNode delete command node
func DeleteCommandNode(gateway string, address int8) error {
	commandNodeCollection, session := commandNodeCollection()
	defer session.Close()

	return commandNodeCollection.Remove(bson.M{"gatewayNumber": gateway, "address": address})
}
