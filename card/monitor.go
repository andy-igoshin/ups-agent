package card

import (
	"fmt"
	"time"

	g "github.com/gosnmp/gosnmp"
)

type MonitorData struct {
	UpsBaseBatteryStatus            int
	UpsBaseBatteryTimeOnBattery     time.Duration
	UpsSmartBatteryCapacity         int
	UpsSmartBatteryRunTimeRemaining time.Duration
	UpsSmartInputLineFailCause      int
	UpsBaseOutputStatus             int
	UpsBaseInputPhase               int
}

var monitorOids = []string{
	UpsBaseBatteryStatus,
	UpsBaseBatteryTimeOnBattery,
	UpsSmartBatteryCapacity,
	UpsSmartBatteryRunTimeRemaining,
	UpsSmartInputLineFailCause,
	UpsBaseOutputStatus,
	UpsBaseInputPhase,
	UpsThreePhaseBatteryCapacityPercentage,
	UpsThreePhaseBatteryTimeRemain,
}

// threePhaseMonitorOids — OID, которые могут отсутствовать на однофазном ИБП.
var threePhaseMonitorOids = map[string]bool{
	UpsThreePhaseBatteryCapacityPercentage: true,
	UpsThreePhaseBatteryTimeRemain:         true,
}

type Monitor struct {
	snmp      *g.GoSNMP
	addr      string
	community string
}

func NewMonitor(addr, community string) (*Monitor, error) {
	m := &Monitor{
		addr:      addr,
		community: community,
	}

	if err := m.connect(); err != nil {
		return nil, err
	}

	return m, nil
}

// connect закрывает существующий сокет (если он есть) и создаёт новое
// соединение с ИБП. Используется как при старте, так и для переподключения
// после сетевой ошибки (переподнятие интерфейса, «липкий» ECONNREFUSED
// на connected UDP-сокете и т.п.).
func (m *Monitor) connect() error {
	m.Close()

	m.snmp = newSnmpClient(m.addr, m.community)
	if err := m.snmp.Connect(); err != nil {
		return fmt.Errorf("snmp connect(): %s", err)
	}

	return nil
}

func (m *Monitor) Close() {
	if m.snmp != nil && m.snmp.Conn != nil {
		m.snmp.Conn.Close()
	}
}

func (m *Monitor) Poll() (*MonitorData, error) {
	res, err := m.snmp.Get(monitorOids)
	if err != nil {
		// Сокет мог «сломаться» (ECONNREFUSED, ENETUNREACH после
		// переподнятия интерфейса и т.п.). Пересоздаём соединение и
		// пробуем ещё раз, прежде чем вернуть ошибку вызывающему коду.
		if cerr := m.connect(); cerr != nil {
			return nil, fmt.Errorf("snmp get(): %s; reconnect(): %s", err, cerr)
		}
		res, err = m.snmp.Get(monitorOids)
		if err != nil {
			return nil, fmt.Errorf("snmp get(): %s", err)
		}
	}

	vals := make(map[string]int, len(res.Variables))

	for _, v := range res.Variables {
		// Явная проверка типа PDU надёжнее, чем проверка v.Value == nil:
		// для NoSuchObject/NoSuchInstance/EndOfMibView поле Value равно nil.
		if v.Type == g.NoSuchObject || v.Type == g.NoSuchInstance || v.Type == g.EndOfMibView || v.Value == nil {
			// Трёхфазные OID могут отсутствовать на однофазном ИБП.
			if threePhaseMonitorOids[v.Name] {
				continue
			}
			return nil, fmt.Errorf("OID %s is nil", v.Name)
		}

		z := g.ToBigInt(v.Value)
		if z == nil {
			return nil, fmt.Errorf("OID %s: cannot convert %T to int", v.Name, v.Value)
		}
		vals[v.Name] = int(z.Int64())
	}

	md := MonitorData{}
	md.UpsBaseBatteryStatus = vals[UpsBaseBatteryStatus]
	md.UpsBaseBatteryTimeOnBattery = time.Duration(vals[UpsBaseBatteryTimeOnBattery]) * time.Second
	md.UpsSmartInputLineFailCause = vals[UpsSmartInputLineFailCause]
	md.UpsBaseOutputStatus = vals[UpsBaseOutputStatus]
	md.UpsBaseInputPhase = vals[UpsBaseInputPhase]

	if md.UpsBaseInputPhase == 3 {
		md.UpsSmartBatteryCapacity = vals[UpsThreePhaseBatteryCapacityPercentage]
		md.UpsSmartBatteryRunTimeRemaining = time.Duration(vals[UpsThreePhaseBatteryTimeRemain]) * time.Minute
	} else {
		md.UpsSmartBatteryCapacity = vals[UpsSmartBatteryCapacity]
		md.UpsSmartBatteryRunTimeRemaining = time.Duration(vals[UpsSmartBatteryRunTimeRemaining]) * time.Second
	}

	return &md, nil
}
