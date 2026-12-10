package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jinzhu/configor"
)

// Данные заполняются при сборке через -ldflags
var (
	Version   = "dev"
	Commit    = "none"
	BuildTime = "unknown"
)

const (
	CliUnknown = iota
	CliCardConfigGet
	CliCardConfigSet
	CliCardConfigDefault
	CliStatus
	CliVersion
)

type Config struct {
	Hostname string
	UpsName  string
	Model    string

	Logger struct {
		LogDir   string `default:"logs"`
		FileName string `default:"ups-agent.log"`
		Level    string `default:"info"`
	}

	PowerCtl struct {
		Poweroff     bool          `default:"true"`
		PoweroffCmd  string        `default:"/sbin/poweroff"`
		BatteryLevel int           `default:"10"`
		Minutes      time.Duration `default:"10m"`
		Timeout      time.Duration `default:"0s"`
		UpsPoweroff  bool
	}

	Snmp struct {
		Addr          string
		Community     string        `default:"public"`
		PollTime      time.Duration `default:"60s"`
		TrapCommunity string        `default:"public"`
		TrapListener  string
	}

	CardConfig struct {
		RatedOutputVoltage int           `default:"-1"`
		HighTransferVolt   int           `default:"-1"`
		LowTransferVolt    int           `default:"-1"`
		Alarm              int           `default:"-1"`
		AlarmTimer         time.Duration `default:"-1s"`
		MinReturnCapacity  int           `default:"-1"`
		Sensitivity        int           `default:"-1"`
		LowBatteryRunTime  time.Duration `default:"-1s"`
		ReturnDelay        time.Duration `default:"-1s"`
		ShutoffDelay       time.Duration `default:"-1s"`
		UpsSleepTime       time.Duration `default:"-1m"`
	}

	cliDump bool
	cliTest bool
	cliType int
}

func GetVersion() string {
	return fmt.Sprintf("ups-agent\n  version:  %s\n  commit:   %s\n  built:    %s",
		Version, Commit, BuildTime)
}

func New() (*Config, error) {

	config := new(Config)

	var cardconfig string
	var configfile string
	var configdump bool
	var configtest bool
	var dir string
	var status bool
	var version bool

	if execPath, err := os.Executable(); err == nil {
		dir = filepath.Dir(execPath)
	}

	flag.StringVar(&cardconfig, "cardconfig", "", "Perform `get|set|default` UPS configuration")
	flag.StringVar(&configfile, "config", filepath.Join(dir, "ups-agent.yml"), "Set configuration file `path`")
	flag.BoolVar(&configdump, "configdump", false, "Perform configuration file dump")
	flag.BoolVar(&configtest, "configtest", false, "Perform configuration file test")
	flag.BoolVar(&status, "status", false, "Print UPS status")
	flag.BoolVar(&version, "version", false, "Print version and exit")
	flag.Parse()

	if err := configor.Load(config, configfile); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}

	if err := validate(config); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}

	if len(config.Hostname) == 0 {
		hostname, err := os.Hostname()
		if err != nil {
			return nil, fmt.Errorf("config: %w", err)
		}
		config.Hostname = hostname
	}

	if cmd, err := poweroffCmd(config); err != nil {
		return nil, err
	} else {
		config.PowerCtl.PoweroffCmd = cmd
	}

	if status {
		config.cliType = CliStatus
	}

	if version {
		config.cliType = CliVersion
	}

	if len(cardconfig) > 0 {
		t, err := cliCardConfigType(cardconfig)
		if err != nil {
			return nil, err
		}
		config.cliType = t
	}

	config.cliDump = configdump
	config.cliTest = configtest

	return config, nil
}

func (c *Config) CardOp() (op int) {
	switch c.cliType {
	case CliCardConfigGet, CliCardConfigSet, CliCardConfigDefault:
		op = c.cliType
	}
	return
}

func (c *Config) IsCardConfig() (t bool) {
	switch c.cliType {
	case CliCardConfigGet, CliCardConfigSet, CliCardConfigDefault:
		t = true
	}
	return
}

func (c *Config) IsDump() bool {
	return c.cliDump
}

func (c *Config) IsStatus() (t bool) {
	if c.cliType == CliStatus {
		t = true
	}
	return
}

func (c *Config) IsTest() bool {
	return c.cliTest
}

func (c *Config) IsVersion() (t bool) {
	if c.cliType == CliVersion {
		t = true
	}
	return
}
