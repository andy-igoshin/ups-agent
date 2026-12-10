package monitor

import (
	"fmt"
	"time"

	"git.vsu.ru/ai/ups-agent/card"
	"git.vsu.ru/ai/ups-agent/config"
	"git.vsu.ru/ai/ups-agent/log"
	"git.vsu.ru/ai/ups-agent/poweroff"
)

func Run(conf *config.Config, logger *log.Logger, trapc chan string) {

	if conf.Snmp.TrapListener != "" {
		go card.TrapReceiver(conf.Snmp.TrapListener, conf.Snmp.Addr, conf.Snmp.TrapCommunity, logger, trapc)
	}

	p := poweroff.New(conf, logger, card.Poweroff)

	mon, err := card.NewMonitor(conf.Snmp.Addr, conf.Snmp.Community)
	if err != nil {
		logger.Fatal("Monitor init failed: %s", err)
	}
	defer mon.Close()

	ticker := time.NewTicker(conf.Snmp.PollTime)
	defer ticker.Stop()

	// Первый опрос выполняется сразу при старте, не дожидаясь PollTime.
	poll(mon, conf, p, logger)

	for {
		select {
		case trap := <-trapc:
			if card.TrapClaimPoweroff(trap) {
				p.Poweroff(fmt.Sprintf("Initiated system shutdown process, trap(%s)", trap))
			}
			// Трап сознательно инициирует внеочередной опрос,
			// чтобы обновить счётчики ИБП перед решением о выключении.
			ticker.Reset(conf.Snmp.PollTime)
		case <-ticker.C:
			// next polling
		}

		poll(mon, conf, p, logger)
	}
}

// poll выполняет опрос ИБП и принимает решение о выключении системы.
func poll(mon *card.Monitor, conf *config.Config, p *poweroff.PowerOff, logger *log.Logger) {

	md, err := mon.Poll()
	if err != nil {
		logger.Error("%s", err)
		return
	}

	switch md.UpsBaseOutputStatus {
	case card.UpsBaseOutputStatusOnline:
		logger.Debug("UPS output run Online, BatteryCapacity(%d%%)", md.UpsSmartBatteryCapacity)
		return

	case card.UpsBaseOutputStatusOnBattery:
		logger.Alert("UPS run on battery power, BatteryCapacity(%d%%), TimeOnBattery(%s), RunTimeRemaining(%s)",
			md.UpsSmartBatteryCapacity,
			md.UpsBaseBatteryTimeOnBattery,
			md.UpsSmartBatteryRunTimeRemaining)

	case card.UpsBaseOutputStatusBypass:
		logger.Alert("UPS run in Bypass mode")
		return

	case card.UpsBaseOutputStatusSleep:
		logger.Alert("UPS enter Sleep mode")
		return

	default:
		// Нестандартный или неизвестный статус выхода. Не блокируем
		// проверку порогов: решение о работе от батареи принимается
		// в onBattery() по вторичному признаку TimeOnBattery.
		logger.Warn("UPS output status is %d", md.UpsBaseOutputStatus)
	}

	if onBattery(md) {
		if need, reason := checkPoweroff(md, conf); need {
			p.Poweroff(reason)
		}
	}
}

// onBattery сообщает, что ИБП работает от батареи. Основной признак —
// статус выхода OnBattery. Для карт, которые отдают unknown(1) или
// нестандартный код, используется вторичный признак: счётчик времени
// на батарее больше нуля (обнуляется при возврате в Online).
func onBattery(md *card.MonitorData) bool {
	return md.UpsBaseOutputStatus == card.UpsBaseOutputStatusOnBattery ||
		md.UpsBaseBatteryTimeOnBattery > 0
}

// checkPoweroff проверяет условия отключения системы по данным опроса ИБП
// и настройкам PowerCtl. Возвращает need=true и информационную причину,
// если выключение требуется.
func checkPoweroff(md *card.MonitorData, conf *config.Config) (need bool, reason string) {

	if md.UpsBaseBatteryStatus == card.UpsBaseBatteryStatusLow {
		return true, fmt.Sprintf("Initiated system shutdown process, low battery level, BatteryCapacity(%d%%)",
			md.UpsSmartBatteryCapacity)
	}

	if md.UpsSmartBatteryCapacity <= conf.PowerCtl.BatteryLevel {
		return true, fmt.Sprintf("Initiated system shutdown process, BatteryCapacity(%d%%) <= BatteryLevel(%d%%)",
			md.UpsSmartBatteryCapacity, conf.PowerCtl.BatteryLevel)
	}

	if md.UpsSmartBatteryRunTimeRemaining <= conf.PowerCtl.Minutes {
		return true, fmt.Sprintf("Initiated system shutdown process, RunTimeRemaining(%s) <= Minutes(%s)",
			md.UpsSmartBatteryRunTimeRemaining, conf.PowerCtl.Minutes)
	}

	if conf.PowerCtl.Timeout > 0 && md.UpsBaseBatteryTimeOnBattery >= conf.PowerCtl.Timeout {
		return true, fmt.Sprintf("Initiated system shutdown process, TimeOnBattery(%s) >= Timeout(%s)",
			md.UpsBaseBatteryTimeOnBattery, conf.PowerCtl.Timeout)
	}

	return false, ""
}
