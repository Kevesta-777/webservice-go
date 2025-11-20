package v1

import (
	"errors"
	"fmt"
	"strconv"

	"webservice/api/response"
	"webservice/model"
	"webservice/service/authService/permission"
	"webservice/service/gatewayService"
	"webservice/service/nodeService"

	"github.com/labstack/echo"
	"gopkg.in/mgo.v2/bson"
)

// InitNodes inits node CRUD apis
// @Title Nodes
// @Description Nodes's router group.
func InitNodes(parentRoute *echo.Group) {
	parentRoute.POST("/node", createNode)
	parentRoute.POST("/command", runCommandNode)

	route := parentRoute.Group("/nodes")
	//route.Use(middleware.JWT([]byte(config.AuthTokenKey)))

	route.POST("", permission.AuthRequired(createNode))
	route.GET("/:id", permission.AuthRequired(readNode))
	route.PUT("/:id", permission.AuthRequired(updateNode))
	route.DELETE("/:id", permission.AuthRequired(deleteNode))

	route.GET("", permission.AuthRequired(readNodes))
	// for app api
	route.GET("/realtime/:gateway/:address", permission.AuthRequired(readRealtimeNode))
	route.GET("/command/:gateway/:address", permission.AuthRequired(readCommandNode))
	route.POST("/command", permission.AuthRequired(createCommandNode))

	nodeService.InitService()
}

// @Title createNode
// @Description Create a node.
// @Accept  json
// @Produce	json
// @Param   Authorization	header 	string  true	"Bearer {token}"
// @Param   email       	form   	string  true	"Node Email."
// @Param   password		form   	string 	true	"Node Password."
// @Success 200 {object} model.PublicNode 		"Returns created node"
// @Failure 400 {object} response.BasicResponse "err.node.bind"
// @Failure 400 {object} response.BasicResponse "err.node.create"
// @Resource /nodes
// @Router /nodes [post]
func createNode(c echo.Context) error {
	fmt.Println("1")
	node := &model.Node{}
	if err := c.Bind(node); err != nil {
		return response.KnownErrJSON(c, "err.node.bind", err)
	}
	fmt.Println("2")
	// create node
	node, err := nodeService.CreateNode(node)
	if err != nil {
		return response.KnownErrJSON(c, "err.node.create", err)
	}
	fmt.Println("3")
	// create realtime node
	if err := nodeService.CreateRealtimeNode(node); err != nil {
		return response.KnownErrJSON(c, "err.node.realtime.create", err)
	}
	fmt.Println("4")
	// upsert gateway
	if err := gatewayService.UpdateGatewayStatus(node.GatewayNumber, node.Address); err != nil {
		return response.KnownErrJSON(c, "err.gateway.update", err)
	}
	fmt.Println("5")
	// return command node
	node, err = nodeService.ReadCommandNode(node.GatewayNumber, node.Address)
	if err != nil {
		return response.KnownErrJSON(c, "err.command.read", err)
	}

	fmt.Println("6")
	return response.SuccessInterface(c, node)
}

// @Title readNode
// @Description Read a node.
// @Accept  json
// @Produce	json
// @Param   Authorization	header 	string	true	"Bearer {token}"
// @Param   id				path   	string  true	"Node ID."
// @Success 200 {object} model.PublicNode 		"Returns read node"
// @Failure 400 {object} response.BasicResponse "err.node.bind"
// @Failure 400 {object} response.BasicResponse "err.node.read"
// @Resource /nodes
// @Router /nodes/{id} [get]
func readNode(c echo.Context) error {
	if !bson.IsObjectIdHex(c.Param("id")) {
		return response.KnownErrJSON(c, "err.node.bind", errors.New("Retreived object id is invalid"))
	}
	objid := bson.ObjectIdHex(c.Param("id"))
	node, err := nodeService.ReadNode(objid)
	if err != nil {
		return response.KnownErrJSON(c, "err.node.read", err)
	}

	return response.SuccessInterface(c, node)
}

// @Title updateNode
// @Description Update a node.
// @Accept  json
// @Produce	json
// @Param   Authorization	header 	string  true	"Bearer {token}"
// @Param   id				path   	string  true	"Node ID."
// @Param   avatar      	form   	string  true	"Node Avatar"
// @Param   firstname		form   	string  true	"Node Firstname"
// @Param   lastname		form   	string  true	"Node Lastname"
// @Param   email	    	form   	string  true	"Node Email"
// @Param   birth      		form   	Time   	true	"Node Birth"
// @Success 200 {object} model.PublicNode 		"Returns read node"
// @Failure 400 {object} response.BasicResponse "err.node.bind"
// @Failure 400 {object} response.BasicResponse "err.node.read"
// @Resource /nodes
// @Router /nodes/{id} [put]
func updateNode(c echo.Context) error {
	if !bson.IsObjectIdHex(c.Param("id")) {
		return response.KnownErrJSON(c, "err.node.bind", errors.New("Retreived object id is invalid"))
	}

	node := &model.Node{}
	if err := c.Bind(node); err != nil {
		return response.KnownErrJSON(c, "err.node.bind", err)
	}

	objid := bson.ObjectIdHex(c.Param("id"))
	node, err := nodeService.UpdateNode(objid, node)
	if err != nil {
		return response.KnownErrJSON(c, "err.node.read", err)
	}

	return response.SuccessInterface(c, node)
}

// @Title deleteNode
// @Description Delete a node.
// @Accept  json
// @Produce	json
// @Param   Authorization	header 	string	true	"Bearer {token}"
// @Param   id				path   	string  true	"Node ID."
// @Success 200 {object} response.BasicResponse "Node is deleted correctly."
// @Failure 400 {object} response.BasicResponse "err.node.bind"
// @Failure 400 {object} response.BasicResponse "err.node.delete"
// @Resource /nodes
// @Router /nodes/{id} [delete]
func deleteNode(c echo.Context) error {
	if !bson.IsObjectIdHex(c.Param("id")) {
		return response.KnownErrJSON(c, "err.node.bind", errors.New("Retreived object id is invalid"))
	}

	// delete node with object id
	objid := bson.ObjectIdHex(c.Param("id"))
	err := nodeService.DeleteNode(objid)
	if err != nil {
		return response.KnownErrJSON(c, "err.node.delete", err)
	}

	return response.SuccessJSON(c, "Node is deleted correctly.")
}

// @Title readNodes
// @Description Read nodes with parameters.
// @Accept  json
// @Produce	json
// @Param   Authorization	header 	string 	true	"Bearer {token}"
// @Param   query			form   	string  false	"Will search string."
// @Param   offset			form    int		false	"Offset for pagination."
// @Param   count 			form    int		false	"Count that will show per page."
// @Param   field			form    string  false	"Sort field."
// @Param   sort			form    int		false	"Sort direction. 0:default, 1:Ascending, -1:Descending"
// @Success 200 {object} NodesForm 				"Returned list nodes."
// @Failure 400 {object} response.BasicResponse "err.node.read"
// @Resource /nodes
// @Router /nodes [get]
func readNodes(c echo.Context) error {
	query := c.FormValue("query")
	offset, _ := strconv.Atoi(c.FormValue("offset"))
	count, _ := strconv.Atoi(c.FormValue("count"))
	field := c.FormValue("field")
	sort, _ := strconv.Atoi(c.FormValue("sort"))

	// read nodes with params
	nodes, total, err := nodeService.ReadNodes(query, offset, count, field, sort)
	if err != nil {
		return response.KnownErrJSON(c, "err.node.read", err)
	}

	return response.SuccessInterface(c, &model.ListForm{total, nodes})
}

// readCommandNode returns
func readCommandNode(c echo.Context) error {
	gateway := c.Param("gateway")
	address, _ := strconv.Atoi(c.Param("address"))

	command, err := nodeService.ReadCommandNode(gateway, int8(address))
	if err != nil {
		return response.KnownErrJSON(c, "err.node.", err)
	}

	return response.SuccessInterface(c, command)
}

// readRealtimeNodes returns realtime datas after request from app
func readRealtimeNode(c echo.Context) error {
	gateway := c.Param("gateway")
	address, _ := strconv.Atoi(c.Param("address"))

	node, err := nodeService.ReadRealtimeNode(gateway, int8(address))
	if err != nil {
		return response.KnownErrJSON(c, "err.node.realtime.read", err)
	}

	return response.SuccessInterface(c, node)
}

// createCommandNodes updates command value of node
func createCommandNode(c echo.Context) error {
	node := &model.Node{}
	if err := c.Bind(node); err != nil {
		return response.KnownErrJSON(c, "err.node.bind", err)
	}

	if err := nodeService.CreateCommandNode(node); err != nil {
		return response.KnownErrJSON(c, "err.node.command.create", err)
	}
	// create realtime node
	if err := nodeService.CreateRealtimeNode(node); err != nil {
		return response.KnownErrJSON(c, "err.node.realtime.create", err)
	}

	return response.SuccessInterface(c, "Command node is created correctly")
}

// runCommandNode will run after finish command on node side
func runCommandNode(c echo.Context) error {
	node := &model.Node{}
	if err := c.Bind(node); err != nil {
		return response.KnownErrJSON(c, "err.node.bind", err)
	}

	// if err := nodeService.DeleteCommandNode(node.GatewayNumber, node.Address); err != nil {
	// return response.KnownErrJSON(c, "err.node.command.delete", err)
	// }

	return response.SuccessInterface(c, "Command node is deleted correctly")
}
