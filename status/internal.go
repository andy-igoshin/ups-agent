package status

import (
	"fmt"
	"strings"
	"time"

	"git.vsu.ru/ai/ups-agent/card"
)

func getBatteryCapacity(st map[string]any) (l string) {
	oid := card.UpsSmartBatteryCapacity
	if isThreePhase(st) {
		oid = card.UpsThreePhaseBatteryCapacityPercentage
	}
	if v, ok := st[oid]; ok {
		l = fmt.Sprintf("%d%%", v)
	}
	return
}

func getBatteryLastReplaceDate(st map[string]any) (l string) {
	if v, ok := st[card.UpsBaseBatteryLastReplaceDate]; ok {
		if s, ok := v.(string); ok {
			l = s
		}
	}
	return
}

func getBatteryLevel(bl int) string {
	return fmt.Sprintf("%d%%", bl)
}

func getBatteryReplaceIndicator(st map[string]any) (s string) {
	if v, ok := st[card.UpsSmartBatteryReplaceIndicator]; ok {
		switch v {
		case 1:
			s = "Замена не требуется (1)"
		case 2:
			s = "Замена требуется (2)"
		}
	}
	return
}

func getBatteryStatus(st map[string]any) (s string) {
	if v, ok := st[card.UpsBaseBatteryStatus]; ok {
		switch v {
		case 1:
			s = "Неизвестно (1)"
		case 2:
			s = "АКБ в норме (2)"
		case 3:
			s = "Низкий заряд АКБ (3)"
		}
	}
	return
}

func getBatteryTemperature(st map[string]any) (l string) {
	oid := card.UpsSmartBatteryTemperature
	if isThreePhase(st) {
		oid = card.UpsThreePhaseBatteryTemperature
	}
	if v, ok := st[oid]; ok {
		if val, ok := v.(int); ok {
			l = fmt.Sprintf("%.1f ℃ ", float64(val)/10)
		}
	}
	return
}

func getBatteryVoltage(st map[string]any) (l string) {
	oid := card.UpsSmartBatteryVoltage
	if isThreePhase(st) {
		oid = card.UpsThreePhaseBatteryVoltage
	}
	if v, ok := st[oid]; ok {
		if val, ok := v.(int); ok {
			l = fmt.Sprintf("%.1f В", float64(val)/10)
		}
	}
	return
}

func getDiagnosticsResults(st map[string]any) (s string) {
	if v, ok := st[card.UpsSmartTestDiagnosticsResults]; ok {
		switch v {
		case 1:
			s = "Ок (1)"
		case 2:
			s = "Ошибка (2)"
		case 3:
			s = "Недействительный результат (3)"
		case 4:
			s = "Тест выполняется (4)"
		}
	}
	return
}

func getDiagnosticSchedule(st map[string]any) (s string) {
	if v, ok := st[card.UpsSmartTestDiagnosticSchedule]; ok {
		switch v {
		case 1:
			s = "Неизвестно (1)"
		case 2:
			s = "Раз в 2 недели (2)"
		case 3:
			s = "Еженедельно (3)"
		case 4:
			s = "Никогда (4)"
		}
	}
	return
}

func getEnvHumidity(st map[string]any) (s string) {
	if v, ok := st[card.UpsEnvHumidity]; ok {
		if val, ok := v.(int); ok && val > 0 {
			h := val
			ho := 0
			hu := 0
			if v, ok := st[card.UpsEnvOverHumidity]; ok {
				if valOver, ok := v.(int); ok {
					ho = valOver
				}
			}
			if v, ok := st[card.UpsEnvUnderHumidity]; ok {
				if valUnder, ok := v.(int); ok {
					hu = valUnder
				}
			}
			s = fmt.Sprintf("%d%% (%d/%d%%)", h, hu, ho)
		}
	}
	return
}

func getEnvTemperature(st map[string]any) (s string) {
	if v, ok := st[card.UpsEnvTemperature]; ok {
		if val, ok := v.(int); ok && val > 0 {
			t := float64(val) / 10
			to := 0.0
			tu := 0.0
			if v, ok := st[card.UpsEnvOverTemperature]; ok {
				if valOver, ok := v.(int); ok {
					to = float64(valOver) / 10
				}
			}
			if v, ok := st[card.UpsEnvUnderTemperature]; ok {
				if valUnder, ok := v.(int); ok {
					tu = float64(valUnder) / 10
				}
			}
			s = fmt.Sprintf("%.1f ℃  (%.1f/%.1f ℃ )", t, tu, to)
		}
	}
	return
}

func getFw(st map[string]any) (f string) {
	if v, ok := st[card.UpsSmartIdentFirmwareRevision]; ok {
		if s, ok := v.(string); ok {
			f = strings.TrimSpace(s)
		}
	}
	return
}

func getFwCard(st map[string]any) (f string) {
	if v, ok := st[card.UpsSmartIdentAgentFirmwareRevision]; ok {
		if s, ok := v.(string); ok {
			f = strings.TrimSpace(s)
		}
	}
	return
}

func getLastDiagnosticsDate(st map[string]any) (l string) {
	if v, ok := st[card.UpsSmartTestLastDiagnosticsDate]; ok {
		if s, ok := v.(string); ok {
			l = s
		}
	}
	return
}

func getInputPhase(st map[string]any) (s string) {
	if v, ok := st[card.UpsBaseInputPhase]; ok {
		if val, ok := v.(int); ok && val == 3 {
			s = fmt.Sprintf("%d", val)
		}
	}
	return
}

func getLineFailCause(st map[string]any) (s string) {
	if v, ok := st[card.UpsSmartInputLineFailCause]; ok {
		switch v {
		case 1:
			s = "Причина отсутствует (1)"
		case 2:
			s = "Высокое напряжение (2)"
		case 3:
			s = "Низкое напряжение (3)"
		case 4:
			s = "Отключение питания (4)"
		case 5:
			s = "Кратковременное снижение напряжения (5)"
		case 6:
			s = "Длительное снижение напряжения (6)"
		case 7:
			s = "Кратковременный малый импульс (7)"
		case 8:
			s = "Кратковременный большой импульс (8)"
		}
	}
	return
}

func getLineFreq(st map[string]any) string {
	f := 0.0
	oid := card.UpsSmartInputFrequency
	if v, ok := st[card.UpsBaseInputPhase]; ok {
		if val, ok := v.(int); ok && val == 3 {
			oid = card.UpsThreePhaseInputFrequency
		}
	}
	if v, ok := st[oid]; ok {
		if val, ok := v.(int); ok {
			f = float64(val) / 10
		}
	}
	return fmt.Sprintf("%.1f Гц", f)
}

func getLineVoltageThreePhase(st map[string]any) (l []string) {
	if v, ok := st[card.UpsBaseInputPhase]; ok {
		if val, ok := v.(int); ok && val == 3 {
			vmin := 0.0
			vmax := 0.0
			if v, ok := st[card.UpsSmartInputMaxLineVoltage]; ok {
				if val, ok := v.(int); ok {
					vmax = float64(val) / 10
				}
			}
			if v, ok := st[card.UpsSmartInputMinLineVoltage]; ok {
				if val, ok := v.(int); ok {
					vmin = float64(val) / 10
				}
			}
			for i, oid := range []struct {
				phase string
				oid   string
			}{
				{"R", card.UpsThreePhaseInputVoltageR},
				{"S", card.UpsThreePhaseInputVoltageS},
				{"T", card.UpsThreePhaseInputVoltageT},
			} {
				if v, ok := st[oid.oid]; ok {
					if val, ok := v.(int); ok {
						if i == 0 {
							l = append(l, fmt.Sprintf("%s: %.1f В (%.1f/%.1f В)", oid.phase, float64(val)/10, vmin, vmax))
						} else {
							l = append(l, fmt.Sprintf("%s: %.1f В", oid.phase, float64(val)/10))
						}
					}
				}
			}
		}
	}
	return
}

func getLineVoltage(st map[string]any) string {
	vcur := 0.0
	vmin := 0.0
	vmax := 0.0
	if v, ok := st[card.UpsSmartInputLineVoltage]; ok {
		if val, ok := v.(int); ok {
			vcur = float64(val) / 10
		}
	}
	if v, ok := st[card.UpsSmartInputMaxLineVoltage]; ok {
		if val, ok := v.(int); ok {
			vmax = float64(val) / 10
		}
	}
	if v, ok := st[card.UpsSmartInputMinLineVoltage]; ok {
		if val, ok := v.(int); ok {
			vmin = float64(val) / 10
		}
	}
	return fmt.Sprintf("%.1f В (%.1f/%.1f В)", vcur, vmin, vmax)
}

func getLowBatteryRunTime(st map[string]any) (t string) {
	if v, ok := st[card.UpsSmartConfigLowBatteryRunTime]; ok {
		if val, ok := v.(int); ok {
			d := time.Duration(val) * time.Second
			t = d.String()
		}
	}
	return
}

func getMinReturnCapacity(st map[string]any) (l string) {
	if v, ok := st[card.UpsSmartConfigMinReturnCapacity]; ok {
		l = fmt.Sprintf("%d%%", v)
	}
	return
}

func getOutputCurrent(st map[string]any) (a float64) {
	if v, ok := st[card.UpsOutputCurrent]; ok {
		if val, ok := v.(int); ok {
			a = float64(val) / 10
		}
	}
	return
}

func getOutputFrequency(st map[string]any) (l string) {
	oid := card.UpsSmartOutputFrequency
	if isThreePhase(st) {
		oid = card.UpsThreePhaseOutputFrequency
	}
	if v, ok := st[oid]; ok {
		if val, ok := v.(int); ok {
			l = fmt.Sprintf("%.1f Гц", float64(val)/10)
		}
	}
	return
}

func getOutputLoad(st map[string]any) (l string) {
	if v, ok := st[card.UpsSmartOutputLoad]; ok {
		amp := getOutputCurrent(st)
		l = fmt.Sprintf("%d%% (%.1f А, %.1f ВА)", v, amp, getOutputVoltageVolt(st)*amp)
	}
	return
}

func getOutputStatus(st map[string]any) (s string) {
	if v, ok := st[card.UpsBaseOutputStatus]; ok {
		switch v {
		case 1:
			s = "Неизвестно (1)"
		case 2:
			s = "Онлайн (2)"
		case 3:
			s = "Работа от АКБ (3)"
		case 4:
			s = "Повышение напряжения (4)"
		case 5:
			s = "Спящий режим (5)"
		case 6:
			s = "Байпас (6)"
		case 7:
			s = "Перезагрузка (7)"
		case 8:
			s = "Ожидание (8)"
		case 9:
			s = "Понижение напряжения (9)"
		}
	}
	return
}

func getOutputVoltage(st map[string]any) string {
	return fmt.Sprintf("%.1f В", getOutputVoltageVolt(st))
}

// isThreePhase сообщает, что ИБП работает в трёхфазном режиме.
func isThreePhase(st map[string]any) bool {
	if v, ok := st[card.UpsBaseInputPhase]; ok {
		if val, ok := v.(int); ok && val == 3 {
			return true
		}
	}
	return false
}

// getOutputVoltageThreePhase возвращает выходное напряжение по фазам R/S/T.
func getOutputVoltageThreePhase(st map[string]any) (l []string) {
	if !isThreePhase(st) {
		return
	}
	for _, oid := range []struct {
		phase string
		oid   string
	}{
		{"R", card.UpsThreePhaseOutputVoltageR},
		{"S", card.UpsThreePhaseOutputVoltageS},
		{"T", card.UpsThreePhaseOutputVoltageT},
	} {
		if v, ok := st[oid.oid]; ok {
			if val, ok := v.(int); ok {
				l = append(l, fmt.Sprintf("%s: %.1f В", oid.phase, float64(val)/10))
			}
		}
	}
	return
}

// getOutputLoadThreePhase возвращает выходную загрузку по фазам R/S/T.
func getOutputLoadThreePhase(st map[string]any) (l []string) {
	if !isThreePhase(st) {
		return
	}
	for _, oid := range []struct {
		phase string
		oid   string
	}{
		{"R", card.UpsThreePhaseOutputLoadPercentageR},
		{"S", card.UpsThreePhaseOutputLoadPercentageS},
		{"T", card.UpsThreePhaseOutputLoadPercentageT},
	} {
		if v, ok := st[oid.oid]; ok {
			if val, ok := v.(int); ok {
				l = append(l, fmt.Sprintf("%s: %.1f%%", oid.phase, float64(val)/10))
			}
		}
	}
	return
}

func getOutputVoltageVolt(st map[string]any) (vo float64) {
	if v, ok := st[card.UpsSmartOutputVoltage]; ok {
		if val, ok := v.(int); ok {
			vo = float64(val) / 10
		}
	}
	return
}

func getReturnDelay(st map[string]any) (t string) {
	if v, ok := st[card.UpsSmartConfigReturnDelay]; ok {
		if val, ok := v.(int); ok {
			d := time.Duration(val) * time.Second
			t = d.String()
		}
	}
	return
}

func getRunTimeRemaining(st map[string]any) (t string) {
	oid := card.UpsSmartBatteryRunTimeRemaining
	unit := time.Second
	if isThreePhase(st) {
		oid = card.UpsThreePhaseBatteryTimeRemain
		unit = time.Minute
	}
	if v, ok := st[oid]; ok {
		if val, ok := v.(int); ok {
			d := time.Duration(val) * unit
			t = d.String()
		}
	}
	return
}

func getSensitivity(st map[string]any) (s string) {
	if v, ok := st[card.UpsSmartConfigSensitivity]; ok {
		switch v {
		case 1:
			s = "Авто (1)"
		case 2:
			s = "Низкая (2)"
		case 3:
			s = "Средняя (3)"
		case 4:
			s = "Высокая (4)"
		}
	}
	return
}

func getShutoffDelay(st map[string]any) (t string) {
	if v, ok := st[card.UpsSmartConfigShutoffDelay]; ok {
		if val, ok := v.(int); ok {
			d := time.Duration(val) * time.Second
			t = d.String()
		}
	}
	return
}

func getTransferVoltage(st map[string]any) (tv string) {
	var l float64
	var h float64
	if v, ok := st[card.UpsSmartConfigLowTransferVolt]; ok {
		if val, ok := v.(int); ok {
			l = float64(val) / 10
		}
	}
	if v, ok := st[card.UpsSmartConfigHighTransferVolt]; ok {
		if val, ok := v.(int); ok {
			h = float64(val) / 10
		}
	}

	if l != 0.0 || h != 0.0 {
		tv = fmt.Sprintf("%.1f/%.1f В", l, h)
	}

	return
}

func getUpsModel(st map[string]any, model string) (m string) {
	if len(model) > 0 {
		m = model
	} else if v, ok := st[card.UpsBaseIdentModel]; ok {
		if s, ok := v.(string); ok {
			m = strings.TrimSpace(s)
		}
	}
	return
}

func getUpsName(st map[string]any, upsname string) (n string) {
	if len(upsname) > 0 {
		n = upsname
	} else if v, ok := st[card.UpsBaseIdentUpsName]; ok {
		if s, ok := v.(string); ok {
			n = strings.TrimSpace(s)
		}
		if len(n) == 0 {
			if v, ok := st[card.SysDescr]; ok {
				if s, ok := v.(string); ok {
					n = strings.TrimSpace(s)
				}
			}
		}
	}
	return
}
