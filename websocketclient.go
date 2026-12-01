package main

import (
	"log"
	"sync"

	ucapi "github.com/enbility/eebus-go/usecases/api"
	shipapi "github.com/enbility/ship-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/gorilla/websocket"
)

type WebsocketClient struct {
	websocket *websocket.Conn
	mutex     sync.Mutex
	mutex2    sync.Mutex
}

func (websocketClient *WebsocketClient) setConn(ws *websocket.Conn) {
	websocketClient.mutex.Lock()
	defer websocketClient.mutex.Unlock()

	websocketClient.websocket = ws
}

// sendMessage is best effort: updates are dropped while no frontend is connected and write errors are logged
func (websocketClient *WebsocketClient) sendMessage(msg interface{}) {
	websocketClient.mutex.Lock()
	defer websocketClient.mutex.Unlock()

	if websocketClient.websocket == nil {
		return
	}

	if err := websocketClient.websocket.WriteJSON(msg); err != nil {
		if !isClose(err) {
			log.Println("websocket write error:", err)
		}
		websocketClient.websocket = nil
	}
}

func isClose(err error) bool {
	return websocket.IsCloseError(err,
		websocket.CloseNormalClosure,
		websocket.CloseGoingAway,
		websocket.CloseNoStatusReceived,
	)
}

func (websocketClient *WebsocketClient) sendNotification(ski string, messageType int, uc string) {
	answer := Message{
		SKI:     ski,
		Type:    messageType,
		UseCase: uc}

	websocketClient.sendMessage(answer)
}

func (websocketClient *WebsocketClient) sendText(messageType int, text string) {
	answer := Message{
		Type: messageType,
		Text: text}

	websocketClient.sendMessage(answer)
}

func (websocketClient *WebsocketClient) sendValue(ski string, messageType int, useCase string, value float64) {
	answer := Message{
		SKI:     ski,
		Type:    messageType,
		Value:   value,
		UseCase: useCase}

	websocketClient.sendMessage(answer)
}

func (websocketClient *WebsocketClient) sendValueArr(ski string, messageType int, useCase string, perPhase map[model.ElectricalConnectionPhaseNameType]float64) {
	var values []float64
	for _, phase := range []model.ElectricalConnectionPhaseNameType{model.ElectricalConnectionPhaseNameTypeA, model.ElectricalConnectionPhaseNameTypeB, model.ElectricalConnectionPhaseNameTypeC} {
		if v, ok := perPhase[phase]; ok {
			values = append(values, v)
		}
	}

	answer := Message{
		SKI:     ski,
		Type:    messageType,
		Values:  values,
		UseCase: useCase}

	websocketClient.sendMessage(answer)
}

func (websocketClient *WebsocketClient) sendLimit(ski string, messageType int, useCase string, limit ucapi.LoadLimit) {
	answer := Message{
		SKI:     ski,
		Type:    messageType,
		Limit:   limit,
		UseCase: useCase}

	websocketClient.sendMessage(answer)
}

func (websocketClient *WebsocketClient) sendServiceList(messageType int, services []shipapi.RemoteMdnsService) {
	answer := Message{
		Type:        messageType,
		ServiceList: services}

	websocketClient.sendMessage(answer)
}

func (websocketClient *WebsocketClient) sendEntityInfo(messageType int, remoteInfos map[string]RemoteInfo) {
	websocketClient.mutex2.Lock()
	defer websocketClient.mutex2.Unlock()

	entityInfos := []EntityInfo{}

	for _, remoteInfo := range remoteInfos {
		device := remoteInfo.Device
		if device != nil {
			for _, entity := range device.Entities() {
				features := []string{}

				for _, f := range entity.Features() {
					features = append(features, f.String()+", "+string(f.Role()))
				}

				info := EntityInfo{
					Address:  entity.Address().String(),
					Name:     string(entity.EntityType()),
					SKI:      device.Ski(),
					Type:     string(*device.DeviceType()),
					Features: features}

				entityInfos = append(entityInfos, info)
			}
		}
	}

	answer := Message{
		Type:        messageType,
		EntityInfos: entityInfos}

	websocketClient.sendMessage(answer)
}

func (websocketClient *WebsocketClient) sendUseCaseInfo(messageType int, useCaseInfos map[string][]UseCaseInfo) {
	websocketClient.mutex2.Lock()
	defer websocketClient.mutex2.Unlock()

	answer := Message{
		Type:         messageType,
		UseCaseInfos: useCaseInfos}

	websocketClient.sendMessage(answer)
}
