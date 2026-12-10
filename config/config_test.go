package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: Config{
				Snmp: struct {
					Addr          string
					Community     string        `default:"public"`
					PollTime      time.Duration `default:"60s"`
					TrapCommunity string        `default:"public"`
					TrapListener  string
				}{
					Addr:     "192.168.1.1",
					PollTime: 60 * time.Second,
				},
				PowerCtl: struct {
					Poweroff     bool          `default:"true"`
					PoweroffCmd  string        `default:"/sbin/poweroff"`
					BatteryLevel int           `default:"10"`
					Minutes      time.Duration `default:"10m"`
					Timeout      time.Duration `default:"0s"`
					UpsPoweroff  bool
				}{
					BatteryLevel: 10,
					Minutes:      10 * time.Minute,
					Timeout:      0,
				},
			},
			wantErr: false,
		},
		{
			name: "empty snmp addr",
			config: Config{
				Snmp: struct {
					Addr          string
					Community     string        `default:"public"`
					PollTime      time.Duration `default:"60s"`
					TrapCommunity string        `default:"public"`
					TrapListener  string
				}{
					Addr:     "",
					PollTime: 60 * time.Second,
				},
			},
			wantErr: true,
		},
		{
			name: "invalid snmp addr",
			config: Config{
				Snmp: struct {
					Addr          string
					Community     string        `default:"public"`
					PollTime      time.Duration `default:"60s"`
					TrapCommunity string        `default:"public"`
					TrapListener  string
				}{
					Addr:     "invalid-ip",
					PollTime: 60 * time.Second,
				},
			},
			wantErr: true,
		},
		{
			name: "negative poll time",
			config: Config{
				Snmp: struct {
					Addr          string
					Community     string        `default:"public"`
					PollTime      time.Duration `default:"60s"`
					TrapCommunity string        `default:"public"`
					TrapListener  string
				}{
					Addr:     "192.168.1.1",
					PollTime: -1 * time.Second,
				},
			},
			wantErr: true,
		},
		{
			name: "invalid battery level low",
			config: Config{
				Snmp: struct {
					Addr          string
					Community     string        `default:"public"`
					PollTime      time.Duration `default:"60s"`
					TrapCommunity string        `default:"public"`
					TrapListener  string
				}{
					Addr:     "192.168.1.1",
					PollTime: 60 * time.Second,
				},
				PowerCtl: struct {
					Poweroff     bool          `default:"true"`
					PoweroffCmd  string        `default:"/sbin/poweroff"`
					BatteryLevel int           `default:"10"`
					Minutes      time.Duration `default:"10m"`
					Timeout      time.Duration `default:"0s"`
					UpsPoweroff  bool
				}{
					BatteryLevel: -1,
				},
			},
			wantErr: true,
		},
		{
			name: "invalid battery level high",
			config: Config{
				Snmp: struct {
					Addr          string
					Community     string        `default:"public"`
					PollTime      time.Duration `default:"60s"`
					TrapCommunity string        `default:"public"`
					TrapListener  string
				}{
					Addr:     "192.168.1.1",
					PollTime: 60 * time.Second,
				},
				PowerCtl: struct {
					Poweroff     bool          `default:"true"`
					PoweroffCmd  string        `default:"/sbin/poweroff"`
					BatteryLevel int           `default:"10"`
					Minutes      time.Duration `default:"10m"`
					Timeout      time.Duration `default:"0s"`
					UpsPoweroff  bool
				}{
					BatteryLevel: 101,
				},
			},
			wantErr: true,
		},
		{
			name: "negative minutes",
			config: Config{
				Snmp: struct {
					Addr          string
					Community     string        `default:"public"`
					PollTime      time.Duration `default:"60s"`
					TrapCommunity string        `default:"public"`
					TrapListener  string
				}{
					Addr:     "192.168.1.1",
					PollTime: 60 * time.Second,
				},
				PowerCtl: struct {
					Poweroff     bool          `default:"true"`
					PoweroffCmd  string        `default:"/sbin/poweroff"`
					BatteryLevel int           `default:"10"`
					Minutes      time.Duration `default:"10m"`
					Timeout      time.Duration `default:"0s"`
					UpsPoweroff  bool
				}{
					BatteryLevel: 10,
					Minutes:      -1 * time.Minute,
				},
			},
			wantErr: true,
		},
		{
			name: "negative timeout",
			config: Config{
				Snmp: struct {
					Addr          string
					Community     string        `default:"public"`
					PollTime      time.Duration `default:"60s"`
					TrapCommunity string        `default:"public"`
					TrapListener  string
				}{
					Addr:     "192.168.1.1",
					PollTime: 60 * time.Second,
				},
				PowerCtl: struct {
					Poweroff     bool          `default:"true"`
					PoweroffCmd  string        `default:"/sbin/poweroff"`
					BatteryLevel int           `default:"10"`
					Minutes      time.Duration `default:"10m"`
					Timeout      time.Duration `default:"0s"`
					UpsPoweroff  bool
				}{
					BatteryLevel: 10,
					Minutes:      10 * time.Minute,
					Timeout:      -1 * time.Second,
				},
			},
			wantErr: true,
		},
		{
			name: "invalid trap listener",
			config: Config{
				Snmp: struct {
					Addr          string
					Community     string        `default:"public"`
					PollTime      time.Duration `default:"60s"`
					TrapCommunity string        `default:"public"`
					TrapListener  string
				}{
					Addr:         "192.168.1.1",
					PollTime:     60 * time.Second,
					TrapListener: "invalid-listener-no-port",
				},
			},
			wantErr: true,
		},
		{
			name: "valid trap listener",
			config: Config{
				Snmp: struct {
					Addr          string
					Community     string        `default:"public"`
					PollTime      time.Duration `default:"60s"`
					TrapCommunity string        `default:"public"`
					TrapListener  string
				}{
					Addr:         "192.168.1.1",
					PollTime:     60 * time.Second,
					TrapListener: "0.0.0.0:162",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate(&tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCliCardConfigType(t *testing.T) {
	tests := []struct {
		input   string
		want    int
		wantErr bool
	}{
		{"get", CliCardConfigGet, false},
		{"set", CliCardConfigSet, false},
		{"default", CliCardConfigDefault, false},
		{"unknown", CliUnknown, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := cliCardConfigType(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("cliCardConfigType(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("cliCardConfigType(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestConfigMethods(t *testing.T) {
	c := &Config{cliType: CliCardConfigGet}
	if !c.IsCardConfig() {
		t.Error("IsCardConfig() should be true for CliCardConfigGet")
	}
	if c.CardOp() != CliCardConfigGet {
		t.Errorf("CardOp() = %v, want %v", c.CardOp(), CliCardConfigGet)
	}
	if c.IsStatus() {
		t.Error("IsStatus() should be false for CliCardConfigGet")
	}

	c2 := &Config{cliType: CliStatus}
	if c2.IsCardConfig() {
		t.Error("IsCardConfig() should be false for CliStatus")
	}
	if c2.CardOp() != CliUnknown {
		t.Errorf("CardOp() = %v, want %v", c2.CardOp(), CliUnknown)
	}
	if !c2.IsStatus() {
		t.Error("IsStatus() should be true for CliStatus")
	}
}

func TestPoweroffCmd(t *testing.T) {
	// Создаём временный исполняемый файл с абсолютным путём,
	// чтобы проверить валидный сценарий без зависимости от /sbin/poweroff.
	dir := t.TempDir()
	script := filepath.Join(dir, "poweroff")
	if err := os.WriteFile(script, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("cannot create temp script: %v", err)
	}

	tests := []struct {
		name    string
		config  Config
		want    string
		wantErr bool
	}{
		{
			name: "poweroff disabled",
			config: Config{
				PowerCtl: struct {
					Poweroff     bool          `default:"true"`
					PoweroffCmd  string        `default:"/sbin/poweroff"`
					BatteryLevel int           `default:"10"`
					Minutes      time.Duration `default:"10m"`
					Timeout      time.Duration `default:"0s"`
					UpsPoweroff  bool
				}{
					Poweroff:    false,
					PoweroffCmd: "/sbin/poweroff",
				},
			},
			want:    "",
			wantErr: false,
		},
		{
			name: "empty command",
			config: Config{
				PowerCtl: struct {
					Poweroff     bool          `default:"true"`
					PoweroffCmd  string        `default:"/sbin/poweroff"`
					BatteryLevel int           `default:"10"`
					Minutes      time.Duration `default:"10m"`
					Timeout      time.Duration `default:"0s"`
					UpsPoweroff  bool
				}{
					Poweroff:    true,
					PoweroffCmd: "   ",
				},
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "relative path",
			config: Config{
				PowerCtl: struct {
					Poweroff     bool          `default:"true"`
					PoweroffCmd  string        `default:"/sbin/poweroff"`
					BatteryLevel int           `default:"10"`
					Minutes      time.Duration `default:"10m"`
					Timeout      time.Duration `default:"0s"`
					UpsPoweroff  bool
				}{
					Poweroff:    true,
					PoweroffCmd: "poweroff",
				},
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "file not exists",
			config: Config{
				PowerCtl: struct {
					Poweroff     bool          `default:"true"`
					PoweroffCmd  string        `default:"/sbin/poweroff"`
					BatteryLevel int           `default:"10"`
					Minutes      time.Duration `default:"10m"`
					Timeout      time.Duration `default:"0s"`
					UpsPoweroff  bool
				}{
					Poweroff:    true,
					PoweroffCmd: filepath.Join(dir, "does-not-exist"),
				},
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "valid absolute path with args",
			config: Config{
				PowerCtl: struct {
					Poweroff     bool          `default:"true"`
					PoweroffCmd  string        `default:"/sbin/poweroff"`
					BatteryLevel int           `default:"10"`
					Minutes      time.Duration `default:"10m"`
					Timeout      time.Duration `default:"0s"`
					UpsPoweroff  bool
				}{
					Poweroff:    true,
					PoweroffCmd: script + " --force --no-wall",
				},
			},
			want:    script + " --force --no-wall",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := poweroffCmd(&tt.config)
			if (err != nil) != tt.wantErr {
				t.Fatalf("poweroffCmd() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("poweroffCmd() = %q, want %q", got, tt.want)
			}
		})
	}
}
