package card

const (
	SysDescr                               = ".1.3.6.1.2.1.1.1.0"
	UpsOutputCurrent                       = ".1.3.6.1.2.1.33.1.4.4.1.3.1" // 0.1 RMS Amp
	UpsBaseIdentModel                      = ".1.3.6.1.4.1.935.1.1.1.1.1.1.0"
	UpsBaseIdentUpsName                    = ".1.3.6.1.4.1.935.1.1.1.1.1.2.0"
	UpsSmartIdentFirmwareRevision          = ".1.3.6.1.4.1.935.1.1.1.1.2.1.0"
	UpsSmartIdentAgentFirmwareRevision     = ".1.3.6.1.4.1.935.1.1.1.1.2.4.0"
	UpsBaseBatteryStatus                   = ".1.3.6.1.4.1.935.1.1.1.2.1.1.0"
	UpsBaseBatteryTimeOnBattery            = ".1.3.6.1.4.1.935.1.1.1.2.1.2.0"
	UpsBaseBatteryLastReplaceDate          = ".1.3.6.1.4.1.935.1.1.1.2.1.3.0"
	UpsSmartBatteryCapacity                = ".1.3.6.1.4.1.935.1.1.1.2.2.1.0"
	UpsSmartBatteryVoltage                 = ".1.3.6.1.4.1.935.1.1.1.2.2.2.0"
	UpsSmartBatteryTemperature             = ".1.3.6.1.4.1.935.1.1.1.2.2.3.0"
	UpsSmartBatteryRunTimeRemaining        = ".1.3.6.1.4.1.935.1.1.1.2.2.4.0"
	UpsSmartBatteryReplaceIndicator        = ".1.3.6.1.4.1.935.1.1.1.2.2.5.0"
	UpsSmartBatteryFullChargeVoltage       = ".1.3.6.1.4.1.935.1.1.1.2.2.6.0"
	UpsSmartBatteryCurrent                 = ".1.3.6.1.4.1.935.1.1.1.2.2.7.0"
	UpsBaseInputPhase                      = ".1.3.6.1.4.1.935.1.1.1.3.1.1.0"
	UpsSmartInputLineVoltage               = ".1.3.6.1.4.1.935.1.1.1.3.2.1.0"
	UpsSmartInputMaxLineVoltage            = ".1.3.6.1.4.1.935.1.1.1.3.2.2.0"
	UpsSmartInputMinLineVoltage            = ".1.3.6.1.4.1.935.1.1.1.3.2.3.0"
	UpsSmartInputFrequency                 = ".1.3.6.1.4.1.935.1.1.1.3.2.4.0"
	UpsSmartInputLineFailCause             = ".1.3.6.1.4.1.935.1.1.1.3.2.5.0"
	UpsThreePhaseBatteryVoltage            = ".1.3.6.1.4.1.935.1.1.1.8.1.1.0"
	UpsThreePhaseBatteryCapacityPercentage = ".1.3.6.1.4.1.935.1.1.1.8.1.2.0"
	UpsThreePhaseBatteryTimeRemain         = ".1.3.6.1.4.1.935.1.1.1.8.1.3.0"
	UpsThreePhaseBatteryTemperature        = ".1.3.6.1.4.1.935.1.1.1.8.1.5.0"
	UpsThreePhaseInputFrequency            = ".1.3.6.1.4.1.935.1.1.1.8.2.1.0"
	UpsThreePhaseInputVoltageR             = ".1.3.6.1.4.1.935.1.1.1.8.2.2.0"
	UpsThreePhaseInputVoltageS             = ".1.3.6.1.4.1.935.1.1.1.8.2.3.0"
	UpsThreePhaseInputVoltageT             = ".1.3.6.1.4.1.935.1.1.1.8.2.4.0"
	UpsThreePhaseOutputFrequency           = ".1.3.6.1.4.1.935.1.1.1.8.3.1.0"
	UpsThreePhaseOutputVoltageR            = ".1.3.6.1.4.1.935.1.1.1.8.3.2.0"
	UpsThreePhaseOutputVoltageS            = ".1.3.6.1.4.1.935.1.1.1.8.3.3.0"
	UpsThreePhaseOutputVoltageT            = ".1.3.6.1.4.1.935.1.1.1.8.3.4.0"
	UpsThreePhaseOutputLoadPercentageR     = ".1.3.6.1.4.1.935.1.1.1.8.3.5.0"
	UpsThreePhaseOutputLoadPercentageS     = ".1.3.6.1.4.1.935.1.1.1.8.3.6.0"
	UpsThreePhaseOutputLoadPercentageT     = ".1.3.6.1.4.1.935.1.1.1.8.3.7.0"
	UpsBaseOutputStatus                    = ".1.3.6.1.4.1.935.1.1.1.4.1.1.0"
	UpsSmartOutputVoltage                  = ".1.3.6.1.4.1.935.1.1.1.4.2.1.0"
	UpsSmartOutputFrequency                = ".1.3.6.1.4.1.935.1.1.1.4.2.2.0"
	UpsSmartOutputLoad                     = ".1.3.6.1.4.1.935.1.1.1.4.2.3.0"
	UpsSmartConfigRatedOutputVoltage       = ".1.3.6.1.4.1.935.1.1.1.5.2.1.0"
	UpsSmartConfigHighTransferVolt         = ".1.3.6.1.4.1.935.1.1.1.5.2.2.0"
	UpsSmartConfigLowTransferVolt          = ".1.3.6.1.4.1.935.1.1.1.5.2.3.0"
	UpsSmartConfigAlarm                    = ".1.3.6.1.4.1.935.1.1.1.5.2.4.0"
	UpsSmartConfigAlarmTimer               = ".1.3.6.1.4.1.935.1.1.1.5.2.5.0"
	UpsSmartConfigMinReturnCapacity        = ".1.3.6.1.4.1.935.1.1.1.5.2.6.0"
	UpsSmartConfigSensitivity              = ".1.3.6.1.4.1.935.1.1.1.5.2.7.0"
	UpsSmartConfigLowBatteryRunTime        = ".1.3.6.1.4.1.935.1.1.1.5.2.8.0"
	UpsSmartConfigReturnDelay              = ".1.3.6.1.4.1.935.1.1.1.5.2.9.0"
	UpsSmartConfigShutoffDelay             = ".1.3.6.1.4.1.935.1.1.1.5.2.10.0"
	UpsSmartConfigUpsSleepTime             = ".1.3.6.1.4.1.935.1.1.1.5.2.11.0"
	UpsSmartConfigSetEEPROMDefaults        = ".1.3.6.1.4.1.935.1.1.1.5.2.12.0"
	UpsSmartControlUpsOff                  = ".1.3.6.1.4.1.935.1.1.1.6.2.1.0"
	UpsSmartTestDiagnosticSchedule         = ".1.3.6.1.4.1.935.1.1.1.7.2.1.0"
	UpsSmartTestDiagnosticsResults         = ".1.3.6.1.4.1.935.1.1.1.7.2.3.0"
	UpsSmartTestLastDiagnosticsDate        = ".1.3.6.1.4.1.935.1.1.1.7.2.4.0"
	UpsEnvTemperature                      = ".1.3.6.1.4.1.935.1.1.1.9.1.1.0"
	UpsEnvHumidity                         = ".1.3.6.1.4.1.935.1.1.1.9.1.2.0"
	UpsEnvWater                            = ".1.3.6.1.4.1.935.1.1.1.9.1.3.0"
	UpsEnvSmoke                            = ".1.3.6.1.4.1.935.1.1.1.9.1.4.0"
	UpsEnvOverTemperature                  = ".1.3.6.1.4.1.935.1.1.1.9.2.1.0"
	UpsEnvUnderTemperature                 = ".1.3.6.1.4.1.935.1.1.1.9.2.2.0"
	UpsEnvOverHumidity                     = ".1.3.6.1.4.1.935.1.1.1.9.2.3.0"
	UpsEnvUnderHumidity                    = ".1.3.6.1.4.1.935.1.1.1.9.2.4.0"
)

const (
	UpsBaseBatteryStatusUnknown = iota + 1 // Неизвестно (1)
	UpsBaseBatteryStatusOk                 // АКБ в норме (2)
	UpsBaseBatteryStatusLow                // Низкий заряд АКБ (3)
)

const (
	UpsBaseOutputStatusUnknown     = iota + 1 // Неизвестно (1)
	UpsBaseOutputStatusOnline                 // Онлайн (2)
	UpsBaseOutputStatusOnBattery              // Работа от АКБ (3)
	UpsBaseOutputStatusVoltageRise            // Повышение напряжения (4)
	UpsBaseOutputStatusSleep                  // Спящий режим (5)
	UpsBaseOutputStatusBypass                 // Байпас (6)
	UpsBaseOutputStatusReboot                 // Перезагрузка (7)
	UpsBaseOutputStatusWait                   // Ожидание (8)
	UpsBaseOutputStatusVoltageDrop            // Понижение напряжения (9)
)
