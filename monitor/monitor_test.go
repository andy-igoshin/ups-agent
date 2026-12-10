package monitor

import (
	"strings"
	"testing"
	"time"

	"git.vsu.ru/ai/ups-agent/card"
	"git.vsu.ru/ai/ups-agent/config"
)

func TestOnBattery_OnBatteryStatus(t *testing.T) {
	md := &card.MonitorData{
		UpsBaseOutputStatus:         card.UpsBaseOutputStatusOnBattery,
		UpsBaseBatteryTimeOnBattery: 0,
	}
	if !onBattery(md) {
		t.Fatal("onBattery() = false, want true for OnBattery status")
	}
}

func TestOnBattery_UnknownStatusWithTimeOnBattery(t *testing.T) {
	md := &card.MonitorData{
		UpsBaseOutputStatus:         card.UpsBaseOutputStatusUnknown,
		UpsBaseBatteryTimeOnBattery: 5 * time.Minute,
	}
	if !onBattery(md) {
		t.Fatal("onBattery() = false, want true for Unknown status with TimeOnBattery > 0")
	}
}

func TestOnBattery_NonStandardStatusWithTimeOnBattery(t *testing.T) {
	md := &card.MonitorData{
		UpsBaseOutputStatus:         42, // нестандартный код
		UpsBaseBatteryTimeOnBattery: 1 * time.Second,
	}
	if !onBattery(md) {
		t.Fatal("onBattery() = false, want true for non-standard status with TimeOnBattery > 0")
	}
}

func TestOnBattery_OnlineStatusNoTimeOnBattery(t *testing.T) {
	md := &card.MonitorData{
		UpsBaseOutputStatus:         card.UpsBaseOutputStatusOnline,
		UpsBaseBatteryTimeOnBattery: 0,
	}
	if onBattery(md) {
		t.Fatal("onBattery() = true, want false for Online status with TimeOnBattery == 0")
	}
}

func TestOnBattery_UnknownStatusNoTimeOnBattery(t *testing.T) {
	md := &card.MonitorData{
		UpsBaseOutputStatus:         card.UpsBaseOutputStatusUnknown,
		UpsBaseBatteryTimeOnBattery: 0,
	}
	if onBattery(md) {
		t.Fatal("onBattery() = true, want false for Unknown status with TimeOnBattery == 0")
	}
}

func TestCheckPoweroff_NoShutdown(t *testing.T) {
	conf := &config.Config{}
	conf.PowerCtl.BatteryLevel = 10
	conf.PowerCtl.Minutes = 10 * time.Minute
	conf.PowerCtl.Timeout = 0

	md := &card.MonitorData{
		UpsBaseBatteryStatus:            card.UpsBaseBatteryStatusOk,
		UpsBaseBatteryTimeOnBattery:     0,
		UpsSmartBatteryCapacity:         50,
		UpsSmartBatteryRunTimeRemaining: 30 * time.Minute,
	}

	need, reason := checkPoweroff(md, conf)
	if need {
		t.Fatalf("checkPoweroff() need = true, want false (reason: %q)", reason)
	}
	if reason != "" {
		t.Fatalf("checkPoweroff() reason = %q, want empty", reason)
	}
}

func TestCheckPoweroff_LowBatteryStatus(t *testing.T) {
	conf := &config.Config{}
	conf.PowerCtl.BatteryLevel = 10
	conf.PowerCtl.Minutes = 10 * time.Minute
	conf.PowerCtl.Timeout = 0

	md := &card.MonitorData{
		UpsBaseBatteryStatus:            card.UpsBaseBatteryStatusLow,
		UpsSmartBatteryCapacity:         50,
		UpsSmartBatteryRunTimeRemaining: 30 * time.Minute,
	}

	need, reason := checkPoweroff(md, conf)
	if !need {
		t.Fatal("checkPoweroff() need = false, want true")
	}
	if reason == "" {
		t.Fatal("checkPoweroff() reason is empty, want non-empty")
	}
}

func TestCheckPoweroff_BatteryCapacity(t *testing.T) {
	conf := &config.Config{}
	conf.PowerCtl.BatteryLevel = 10
	conf.PowerCtl.Minutes = 10 * time.Minute
	conf.PowerCtl.Timeout = 0

	md := &card.MonitorData{
		UpsBaseBatteryStatus:            card.UpsBaseBatteryStatusOk,
		UpsSmartBatteryCapacity:         10,
		UpsSmartBatteryRunTimeRemaining: 30 * time.Minute,
	}

	need, reason := checkPoweroff(md, conf)
	if !need {
		t.Fatal("checkPoweroff() need = false, want true")
	}
	if reason == "" {
		t.Fatal("checkPoweroff() reason is empty, want non-empty")
	}
}

func TestCheckPoweroff_RunTimeRemaining(t *testing.T) {
	conf := &config.Config{}
	conf.PowerCtl.BatteryLevel = 10
	conf.PowerCtl.Minutes = 10 * time.Minute
	conf.PowerCtl.Timeout = 0

	md := &card.MonitorData{
		UpsBaseBatteryStatus:            card.UpsBaseBatteryStatusOk,
		UpsSmartBatteryCapacity:         50,
		UpsSmartBatteryRunTimeRemaining: 5 * time.Minute,
	}

	need, reason := checkPoweroff(md, conf)
	if !need {
		t.Fatal("checkPoweroff() need = false, want true")
	}
	if reason == "" {
		t.Fatal("checkPoweroff() reason is empty, want non-empty")
	}
}

func TestCheckPoweroff_Timeout(t *testing.T) {
	conf := &config.Config{}
	conf.PowerCtl.BatteryLevel = 10
	conf.PowerCtl.Minutes = 10 * time.Minute
	conf.PowerCtl.Timeout = 5 * time.Minute

	md := &card.MonitorData{
		UpsBaseBatteryStatus:            card.UpsBaseBatteryStatusOk,
		UpsBaseBatteryTimeOnBattery:     6 * time.Minute,
		UpsSmartBatteryCapacity:         50,
		UpsSmartBatteryRunTimeRemaining: 30 * time.Minute,
	}

	need, reason := checkPoweroff(md, conf)
	if !need {
		t.Fatal("checkPoweroff() need = false, want true")
	}
	if reason == "" {
		t.Fatal("checkPoweroff() reason is empty, want non-empty")
	}
}

func TestCheckPoweroff_TimeoutDisabled(t *testing.T) {
	conf := &config.Config{}
	conf.PowerCtl.BatteryLevel = 10
	conf.PowerCtl.Minutes = 10 * time.Minute
	conf.PowerCtl.Timeout = 0

	md := &card.MonitorData{
		UpsBaseBatteryStatus:            card.UpsBaseBatteryStatusOk,
		UpsBaseBatteryTimeOnBattery:     6 * time.Minute,
		UpsSmartBatteryCapacity:         50,
		UpsSmartBatteryRunTimeRemaining: 30 * time.Minute,
	}

	need, reason := checkPoweroff(md, conf)
	if need {
		t.Fatalf("checkPoweroff() need = true, want false (reason: %q)", reason)
	}
}

func TestCheckPoweroff_TimeoutWithUnknownStatus(t *testing.T) {
	conf := &config.Config{}
	conf.PowerCtl.BatteryLevel = 10
	conf.PowerCtl.Minutes = 10 * time.Minute
	conf.PowerCtl.Timeout = 5 * time.Minute

	// ИБП на батарее, но карта отдаёт unknown(1) по статусу выхода.
	// Вторичный признак TimeOnBattery > 0 должен позволить сработать
	// жёсткому порогу Timeout.
	md := &card.MonitorData{
		UpsBaseOutputStatus:             card.UpsBaseOutputStatusUnknown,
		UpsBaseBatteryStatus:            card.UpsBaseBatteryStatusOk,
		UpsBaseBatteryTimeOnBattery:     6 * time.Minute,
		UpsSmartBatteryCapacity:         50,
		UpsSmartBatteryRunTimeRemaining: 30 * time.Minute,
	}

	if !onBattery(md) {
		t.Fatal("onBattery() = false, want true for Unknown status with TimeOnBattery > 0")
	}

	need, reason := checkPoweroff(md, conf)
	if !need {
		t.Fatal("checkPoweroff() need = false, want true (Timeout must trigger)")
	}
	if reason == "" {
		t.Fatal("checkPoweroff() reason is empty, want non-empty")
	}
}

func TestCheckPoweroff_FirstReasonWins(t *testing.T) {
	conf := &config.Config{}
	conf.PowerCtl.BatteryLevel = 10
	conf.PowerCtl.Minutes = 10 * time.Minute
	conf.PowerCtl.Timeout = 0

	// Срабатывают сразу несколько условий: низкий заряд АКБ и низкая ёмкость.
	md := &card.MonitorData{
		UpsBaseBatteryStatus:            card.UpsBaseBatteryStatusLow,
		UpsSmartBatteryCapacity:         5,
		UpsSmartBatteryRunTimeRemaining: 1 * time.Minute,
	}

	need, reason := checkPoweroff(md, conf)
	if !need {
		t.Fatal("checkPoweroff() need = false, want true")
	}
	want := "low battery level"
	if !strings.Contains(reason, want) {
		t.Fatalf("checkPoweroff() reason = %q, want to contain %q", reason, want)
	}
}
