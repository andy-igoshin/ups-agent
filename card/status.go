package card

import (
	"fmt"
	"maps"
)

var statusCommonOids = []string{
	SysDescr,
	UpsBaseIdentModel,
	UpsBaseIdentUpsName,
	UpsSmartIdentFirmwareRevision,
	UpsSmartIdentAgentFirmwareRevision,
	UpsBaseBatteryStatus,
	UpsBaseBatteryLastReplaceDate,
	UpsSmartBatteryReplaceIndicator,
	UpsBaseInputPhase,
	UpsSmartInputMaxLineVoltage,
	UpsSmartInputMinLineVoltage,
	UpsSmartInputLineFailCause,
	UpsBaseOutputStatus,
	UpsSmartConfigHighTransferVolt,
	UpsSmartConfigLowTransferVolt,
	UpsSmartConfigMinReturnCapacity,
	UpsSmartConfigSensitivity,
	UpsSmartConfigLowBatteryRunTime,
	UpsSmartConfigReturnDelay,
	UpsSmartConfigShutoffDelay,
	UpsSmartTestDiagnosticSchedule,
	UpsSmartTestDiagnosticsResults,
	UpsSmartTestLastDiagnosticsDate,
	UpsEnvTemperature,
	UpsEnvHumidity,
	UpsEnvOverTemperature,
	UpsEnvUnderTemperature,
	UpsEnvOverHumidity,
	UpsEnvUnderHumidity,
}

var statusSinglePhaseOids = []string{
	UpsOutputCurrent,
	UpsSmartBatteryCapacity,
	UpsSmartBatteryVoltage,
	UpsSmartBatteryTemperature,
	UpsSmartBatteryRunTimeRemaining,
	UpsSmartInputLineVoltage,
	UpsSmartInputFrequency,
	UpsSmartOutputVoltage,
	UpsSmartOutputFrequency,
	UpsSmartOutputLoad,
}

var statusThreePhaseOids = []string{
	UpsThreePhaseBatteryVoltage,
	UpsThreePhaseBatteryCapacityPercentage,
	UpsThreePhaseBatteryTimeRemain,
	UpsThreePhaseBatteryTemperature,
	UpsThreePhaseInputFrequency,
	UpsThreePhaseInputVoltageR,
	UpsThreePhaseInputVoltageS,
	UpsThreePhaseInputVoltageT,
	UpsThreePhaseOutputFrequency,
	UpsThreePhaseOutputVoltageR,
	UpsThreePhaseOutputVoltageS,
	UpsThreePhaseOutputVoltageT,
	UpsThreePhaseOutputLoadPercentageR,
	UpsThreePhaseOutputLoadPercentageS,
	UpsThreePhaseOutputLoadPercentageT,
}

func Status(addr, community string) (map[string]any, error) {
	snmp := newSnmpClient(addr, community)

	err := snmp.Connect()
	if err != nil {
		return nil, fmt.Errorf("snmp connect(): %s", err)
	}
	defer snmp.Conn.Close()

	st, err := fetchOids(snmp, statusCommonOids)
	if err != nil {
		return nil, err
	}

	phaseOids := statusSinglePhaseOids
	if v, ok := st[UpsBaseInputPhase]; ok {
		if val, ok := v.(int); ok && val == 3 {
			phaseOids = statusThreePhaseOids
		}
	}

	phaseSt, err := fetchOids(snmp, phaseOids)
	if err != nil {
		return nil, err
	}

	maps.Copy(st, phaseSt)

	return st, nil
}
