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
	snmp *g.GoSNMP
}

func NewMonitor(addr, community string) (*Monitor, error) {
	m := &Monitor{
		snmp: newSnmpClient(addr, community),
	}

	err := m.snmp.Connect()
	if err != nil {
		return nil, fmt.Errorf("snmp connect(): %s", err)
	}

	return m, nil
}

func (m *Monitor) Close() {
	if m.snmp != nil && m.snmp.Conn != nil {
		m.snmp.Conn.Close()
	}
}

func (m *Monitor) Poll() (*MonitorData, error) {
	res, err := m.snmp.Get(monitorOids)
	if err != nil {
		return nil, fmt.Errorf("snmp get(): %s", err)
	}

	vals := make(map[string]int, len(res.Variables))

	for _, v := range res.Variables {
		if v.Value == nil {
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
