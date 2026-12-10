package cardconfig

import (
	"testing"
	"time"

	"git.vsu.ru/ai/ups-agent/card"
	"git.vsu.ru/ai/ups-agent/config"
)

func TestGetAlarm(t *testing.T) {
	tests := []struct {
		val  int
		want string
	}{
		{1, "По времени (1)"},
		{2, "При низком заряде АКБ (2)"},
		{3, "Никогда (3)"},
		{4, ""},
	}

	for _, tt := range tests {
		st := map[string]any{card.UpsSmartConfigAlarm: tt.val}
		if got := getAlarm(st); got != tt.want {
			t.Errorf("getAlarm(%d) = %q, want %q", tt.val, got, tt.want)
		}
	}
}

func TestGetAlarmTimer(t *testing.T) {
	st := map[string]any{card.UpsSmartConfigAlarmTimer: 30}
	if got := getAlarmTimer(st); got != "30s" {
		t.Errorf("getAlarmTimer() = %q, want %q", got, "30s")
	}

	if got := getAlarmTimer(map[string]any{}); got != "" {
		t.Errorf("getAlarmTimer() empty = %q, want empty", got)
	}
}

func TestGetHighTransferVolt(t *testing.T) {
	st := map[string]any{card.UpsSmartConfigHighTransferVolt: 2640}
	if got := getHighTransferVolt(st); got != "264.0 В" {
		t.Errorf("getHighTransferVolt() = %q, want %q", got, "264.0 В")
	}
}

func TestGetLowTransferVolt(t *testing.T) {
	st := map[string]any{card.UpsSmartConfigLowTransferVolt: 1880}
	if got := getLowTransferVolt(st); got != "188.0 В" {
		t.Errorf("getLowTransferVolt() = %q, want %q", got, "188.0 В")
	}
}

func TestGetLowBatteryRunTime(t *testing.T) {
	st := map[string]any{card.UpsSmartConfigLowBatteryRunTime: 120}
	if got := getLowBatteryRunTime(st); got != "2m0s" {
		t.Errorf("getLowBatteryRunTime() = %q, want %q", got, "2m0s")
	}
}

func TestGetMinReturnCapacity(t *testing.T) {
	st := map[string]any{card.UpsSmartConfigMinReturnCapacity: 25}
	if got := getMinReturnCapacity(st); got != "25%" {
		t.Errorf("getMinReturnCapacity() = %q, want %q", got, "25%")
	}
}

func TestGetRatedOutputVoltage(t *testing.T) {
	st := map[string]any{card.UpsSmartConfigRatedOutputVoltage: 2300}
	if got := getRatedOutputVoltage(st); got != "230.0 В" {
		t.Errorf("getRatedOutputVoltage() = %q, want %q", got, "230.0 В")
	}
}

func TestGetReturnDelay(t *testing.T) {
	st := map[string]any{card.UpsSmartConfigReturnDelay: 60}
	if got := getReturnDelay(st); got != "1m0s" {
		t.Errorf("getReturnDelay() = %q, want %q", got, "1m0s")
	}
}

func TestGetSensitivity(t *testing.T) {
	tests := []struct {
		val  int
		want string
	}{
		{1, "Авто (1)"},
		{2, "Низкая (2)"},
		{3, "Средняя (3)"},
		{4, "Высокая (4)"},
		{5, ""},
	}

	for _, tt := range tests {
		st := map[string]any{card.UpsSmartConfigSensitivity: tt.val}
		if got := getSensitivity(st); got != tt.want {
			t.Errorf("getSensitivity(%d) = %q, want %q", tt.val, got, tt.want)
		}
	}
}

func TestGetShutoffDelay(t *testing.T) {
	st := map[string]any{card.UpsSmartConfigShutoffDelay: 180}
	if got := getShutoffDelay(st); got != "3m0s" {
		t.Errorf("getShutoffDelay() = %q, want %q", got, "3m0s")
	}
}

func TestGetUpsSleepTime(t *testing.T) {
	st := map[string]any{card.UpsSmartConfigUpsSleepTime: 2}
	if got := getUpsSleepTime(st); got != "2m0s" {
		t.Errorf("getUpsSleepTime() = %q, want %q", got, "2m0s")
	}
}

// defaultCardConfig возвращает конфигурацию, в которой все параметры cardconfig
// имеют значения по умолчанию (-1), то есть не заданы.
func defaultCardConfig() *config.Config {
	c := &config.Config{}
	c.CardConfig.RatedOutputVoltage = -1
	c.CardConfig.HighTransferVolt = -1
	c.CardConfig.LowTransferVolt = -1
	c.CardConfig.Alarm = -1
	c.CardConfig.AlarmTimer = -1 * time.Second
	c.CardConfig.MinReturnCapacity = -1
	c.CardConfig.Sensitivity = -1
	c.CardConfig.LowBatteryRunTime = -1 * time.Second
	c.CardConfig.ReturnDelay = -1 * time.Second
	c.CardConfig.ShutoffDelay = -1 * time.Second
	c.CardConfig.UpsSleepTime = -1 * time.Minute
	return c
}

func TestBuildConfigDataEmpty(t *testing.T) {
	data, err := buildConfigData(defaultCardConfig())
	if err != nil {
		t.Fatalf("buildConfigData() unexpected error: %v", err)
	}
	if len(data) != 0 {
		t.Fatalf("buildConfigData() = %v, want empty map", data)
	}
}

func TestBuildConfigDataFull(t *testing.T) {
	c := defaultCardConfig()
	c.CardConfig.RatedOutputVoltage = 230
	c.CardConfig.HighTransferVolt = 264
	c.CardConfig.LowTransferVolt = 196
	c.CardConfig.Alarm = 2
	c.CardConfig.AlarmTimer = 30 * time.Second
	c.CardConfig.MinReturnCapacity = 25
	c.CardConfig.Sensitivity = 3
	c.CardConfig.LowBatteryRunTime = 300 * time.Second
	c.CardConfig.ReturnDelay = 60 * time.Second
	c.CardConfig.ShutoffDelay = 120 * time.Second
	c.CardConfig.UpsSleepTime = 2 * time.Minute

	data, err := buildConfigData(c)
	if err != nil {
		t.Fatalf("buildConfigData() unexpected error: %v", err)
	}

	want := map[string]int{
		card.UpsSmartConfigRatedOutputVoltage: 2300,
		card.UpsSmartConfigHighTransferVolt:   2640,
		card.UpsSmartConfigLowTransferVolt:    1960,
		card.UpsSmartConfigAlarm:              2,
		card.UpsSmartConfigAlarmTimer:         30,
		card.UpsSmartConfigMinReturnCapacity:  25,
		card.UpsSmartConfigSensitivity:        3,
		card.UpsSmartConfigLowBatteryRunTime:  300,
		card.UpsSmartConfigReturnDelay:        60,
		card.UpsSmartConfigShutoffDelay:       120,
		card.UpsSmartConfigUpsSleepTime:       2,
	}

	if len(data) != len(want) {
		t.Fatalf("buildConfigData() len = %d, want %d", len(data), len(want))
	}
	for k, v := range want {
		if data[k] != v {
			t.Errorf("buildConfigData()[%s] = %d, want %d", k, data[k], v)
		}
	}
}

func TestBuildConfigDataUpsSleepTimeRange(t *testing.T) {
	tests := []struct {
		name    string
		value   time.Duration
		wantErr bool
	}{
		{"zero", 0, false},
		{"max", 9999 * time.Minute, false},
		{"too high", 10000 * time.Minute, true},
		{"negative", -5 * time.Minute, true},
		{"fractional", 1500 * time.Millisecond, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := defaultCardConfig()
			c.CardConfig.UpsSleepTime = tt.value

			_, err := buildConfigData(c)
			if tt.wantErr && err == nil {
				t.Fatalf("buildConfigData() expected error for %s", tt.value)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("buildConfigData() unexpected error for %s: %v", tt.value, err)
			}
		})
	}
}

func TestBuildConfigDataFractionalSeconds(t *testing.T) {
	c := defaultCardConfig()
	c.CardConfig.AlarmTimer = 500 * time.Millisecond

	_, err := buildConfigData(c)
	if err == nil {
		t.Fatal("buildConfigData() expected error for fractional AlarmTimer")
	}
}

func TestBuildConfigDataInvalidValue(t *testing.T) {
	c := defaultCardConfig()
	c.CardConfig.RatedOutputVoltage = 999

	_, err := buildConfigData(c)
	if err == nil {
		t.Fatal("buildConfigData() expected error for invalid RatedOutputVoltage")
	}
}
