package config

type Config struct {
	Server ServerConfig `yaml:"server"`
	App    AppConfig    `yaml:"app"`
}

// ---------------- server ----------------

type ServerConfig struct {
	Name string `yaml:"name"`
	Port int    `yaml:"port"`
}

// ---------------- app ----------------

type AppConfig struct {
	Mode   string       `yaml:"mode"`
	Cert   CertConfig   `yaml:"cert"`
	Log    LogConfig    `yaml:"log"`
	Notice NoticeConfig `yaml:"notice"`
}

// ---------------- app.cert ----------------

type CertConfig struct {
	Folder string     `yaml:"folder"`
	Hook   HookConfig `yaml:"hook"`
}

type HookConfig struct {
	Command HookCommandConfig `yaml:"command"`
	Scripts HookScriptsConfig `yaml:"scripts"`
}

type HookCommandConfig struct {
	Pre  []string `yaml:"pre"`
	Post []string `yaml:"post"`
}

type HookScriptsConfig struct {
	Pre  []string `yaml:"pre"`
	Post []string `yaml:"post"`
}

// ---------------- app.log ----------------

type LogConfig struct {
	Enable bool   `yaml:"enable"`
	Folder string `yaml:"folder"`
}

// ---------------- app.notice ----------------

type NoticeConfig struct {
	Enable bool     `yaml:"enable"`
	Type   []string `yaml:"type"`
	Email  string   `yaml:"email"`
	Phone  string   `yaml:"phone"`
}
