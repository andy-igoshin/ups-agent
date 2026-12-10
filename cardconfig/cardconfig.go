package cardconfig

import (
	"fmt"
	"time"

	"git.vsu.ru/ai/ups-agent/card"
	"git.vsu.ru/ai/ups-agent/config"
)

func Run(conf *config.Config) error {

	switch conf.CardOp() {
	case config.CliCardConfigGet:
		return printConfig(conf)

	case config.CliCardConfigSet:
		return writeConfig(conf)

	case config.CliCardConfigDefault:
		return setDefaultConfig(conf)
	}
	return nil
}

func printConfig(conf *config.Config) error {

	st, err := card.GetConfig(conf.Snmp.Addr, conf.Snmp.Community)
	if err != nil {
		return fmt.Errorf("cardconfig: %w", err)
	}

	form := "%-19s: %s\n"

	fmt.Printf(form, "RatedOutputVoltage", getRatedOutputVoltage(st))
	fmt.Printf(form, "HighTransferVolt", getHighTransferVolt(st))
	fmt.Printf(form, "LowTransferVolt", getLowTransferVolt(st))
	fmt.Printf(form, "Alarm", getAlarm(st))
	fmt.Printf(form, "AlarmTimer", getAlarmTimer(st))
	fmt.Printf(form, "MinReturnCapacity", getMinReturnCapacity(st))
	fmt.Printf(form, "Sensitivity", getSensitivity(st))
	fmt.Printf(form, "LowBatteryRunTime", getLowBatteryRunTime(st))
	fmt.Printf(form, "ReturnDelay", getReturnDelay(st))
	fmt.Printf(form, "ShutoffDelay", getShutoffDelay(st))
	fmt.Printf(form, "UpsSleepTime", getUpsSleepTime(st))

	return nil
}

// setDefaultConfig вручную устанавливает параметры по умолчанию,
// которые поддерживают запись на карте (OID UpsSmartConfigSetEEPROMDefaults не работает).
func setDefaultConfig(conf *config.Config) error {

	data := make(map[string]int, 8)

	data[card.UpsSmartConfigRatedOutputVoltage] = 2300 // 230 В
	data[card.UpsSmartConfigAlarm] = 3                 // Никогда (3)
	data[card.UpsSmartConfigMinReturnCapacity] = 0     // 0%
	data[card.UpsSmartConfigSensitivity] = 1           // Авто (1)
	data[card.UpsSmartConfigLowBatteryRunTime] = 120   // секунд
	data[card.UpsSmartConfigReturnDelay] = 60          // секунд
	data[card.UpsSmartConfigShutoffDelay] = 120        // секунд
	data[card.UpsSmartConfigUpsSleepTime] = 2          // минут

	err := card.SetOids(conf.Snmp.Addr, conf.Snmp.Community, data)
	if err != nil {
		return fmt.Errorf("cardconfig: %w", err)
	}
	return nil
}

// buildConfigData формирует и валидирует карту OID -> значение для операции set.
// Параметры со значением по умолчанию (-1) пропускаются. При пустом результате
// возвращается пустая карта без ошибки.
func buildConfigData(c *config.Config) (map[string]int, error) {

	data := make(map[string]int, 11)

	// UpsSmartConfigRatedOutputVoltage
	switch c.CardConfig.RatedOutputVoltage {
	case 220, 225, 230, 240:
		data[card.UpsSmartConfigRatedOutputVoltage] = c.CardConfig.RatedOutputVoltage * 10
	case -1:
	default:
		return nil, fmt.Errorf("cardconfig: invalid RatedOutputVoltage: %d", c.CardConfig.RatedOutputVoltage)
	}

	// UpsSmartConfigHighTransferVolt
	switch c.CardConfig.HighTransferVolt {
	case 253, 264, 271, 280:
		data[card.UpsSmartConfigHighTransferVolt] = c.CardConfig.HighTransferVolt * 10
	case -1:
	default:
		return nil, fmt.Errorf("cardconfig: invalid HighTransferVolt: %d", c.CardConfig.HighTransferVolt)
	}

	// UpsSmartConfigLowTransferVolt
	switch c.CardConfig.LowTransferVolt {
	case 188, 196, 204, 208:
		data[card.UpsSmartConfigLowTransferVolt] = c.CardConfig.LowTransferVolt * 10
	case -1:
	default:
		return nil, fmt.Errorf("cardconfig: invalid LowTransferVolt: %d", c.CardConfig.LowTransferVolt)
	}

	// UpsSmartConfigAlarm
	switch c.CardConfig.Alarm {
	case 1, 2, 3:
		data[card.UpsSmartConfigAlarm] = c.CardConfig.Alarm
	case -1:
	default:
		return nil, fmt.Errorf("cardconfig: invalid Alarm: %d", c.CardConfig.Alarm)
	}

	// UpsSmartConfigAlarmTimer
	alarmTimer, err := toSeconds(c.CardConfig.AlarmTimer)
	if err != nil {
		return nil, err
	}
	switch alarmTimer {
	case 0, 30:
		data[card.UpsSmartConfigAlarmTimer] = alarmTimer
	case -1:
	default:
		return nil, fmt.Errorf("cardconfig: invalid AlarmTimer: %s", c.CardConfig.AlarmTimer)
	}

	// UpsSmartConfigMinReturnCapacity
	switch c.CardConfig.MinReturnCapacity {
	case 0, 10, 25, 90:
		data[card.UpsSmartConfigMinReturnCapacity] = c.CardConfig.MinReturnCapacity
	case -1:
	default:
		return nil, fmt.Errorf("cardconfig: invalid MinReturnCapacity: %d", c.CardConfig.MinReturnCapacity)
	}

	// UpsSmartConfigSensitivity
	switch c.CardConfig.Sensitivity {
	case 1, 2, 3, 4:
		data[card.UpsSmartConfigSensitivity] = c.CardConfig.Sensitivity
	case -1:
	default:
		return nil, fmt.Errorf("cardconfig: invalid Sensitivity: %d", c.CardConfig.Sensitivity)
	}

	// UpsSmartConfigLowBatteryRunTime
	lowBatteryRunTime, err := toSeconds(c.CardConfig.LowBatteryRunTime)
	if err != nil {
		return nil, err
	}
	switch lowBatteryRunTime {
	case 120, 300, 420, 600:
		data[card.UpsSmartConfigLowBatteryRunTime] = lowBatteryRunTime
	case -1:
	default:
		return nil, fmt.Errorf("cardconfig: invalid LowBatteryRunTime: %s", c.CardConfig.LowBatteryRunTime)
	}

	// UpsSmartConfigReturnDelay
	returnDelay, err := toSeconds(c.CardConfig.ReturnDelay)
	if err != nil {
		return nil, err
	}
	switch returnDelay {
	case 0, 60, 180, 300:
		data[card.UpsSmartConfigReturnDelay] = returnDelay
	case -1:
	default:
		return nil, fmt.Errorf("cardconfig: invalid ReturnDelay: %s", c.CardConfig.ReturnDelay)
	}

	// UpsSmartConfigShutoffDelay
	shutoffDelay, err := toSeconds(c.CardConfig.ShutoffDelay)
	if err != nil {
		return nil, err
	}
	switch shutoffDelay {
	case 12, 18, 24, 30, 36, 42, 48, 54, 60, 120, 180, 240, 300, 360, 420, 480, 540, 600:
		data[card.UpsSmartConfigShutoffDelay] = shutoffDelay
	case -1:
	default:
		return nil, fmt.Errorf("cardconfig: invalid ShutoffDelay: %s", c.CardConfig.ShutoffDelay)
	}

	// UpsSmartConfigUpsSleepTime
	upsSleepTime, err := toMinutes(c.CardConfig.UpsSleepTime)
	if err != nil {
		return nil, err
	}
	switch {
	case upsSleepTime == -1:
	case upsSleepTime >= 0 && upsSleepTime <= 9999:
		data[card.UpsSmartConfigUpsSleepTime] = upsSleepTime
	default:
		return nil, fmt.Errorf("cardconfig: invalid UpsSleepTime: %s (must be 0..9999 minutes)", c.CardConfig.UpsSleepTime)
	}

	return data, nil
}

// toSeconds преобразует time.Duration в целое число секунд, проверяя кратность.
func toSeconds(d time.Duration) (int, error) {
	if d%time.Second != 0 {
		return 0, fmt.Errorf("cardconfig: %s is not a whole number of seconds", d)
	}
	return int(d / time.Second), nil
}

// toMinutes преобразует time.Duration в целое число минут, проверяя кратность.
func toMinutes(d time.Duration) (int, error) {
	if d%time.Minute != 0 {
		return 0, fmt.Errorf("cardconfig: %s is not a whole number of minutes", d)
	}
	return int(d / time.Minute), nil
}

func writeConfig(conf *config.Config) error {

	data, err := buildConfigData(conf)
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return fmt.Errorf("cardconfig: nothing to set: all cardconfig parameters are unset")
	}

	if err := card.SetOids(conf.Snmp.Addr, conf.Snmp.Community, data); err != nil {
		return fmt.Errorf("cardconfig: %w", err)
	}
	return nil
}
