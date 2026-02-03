package env

var settingCfg *Config

type Config struct {

	//ENV
	Env   string
	Url   string
	BizId string

	//Server Run
	ServerConfig ServerConfig

	//MariaDB
	Db Database

	//Redis
	Cache Cache

	//jwt
	JwtKey string

	OneId  OneId
	Onebox Onebox

	// Mail Smtp
	Mail Mail
}

type ServerConfig struct {
	Host string
	Port string
}

type Database struct {
	DbHost     string
	DbPort     string
	DbUsername string
	DbPass     string
	DbName     string
}

type Cache struct {
	CacheHost     string
	CachePort     string
	CacheStore    int
	CachePassword string
}

type OneId struct {
	Url          string
	ClientId     string
	ClientSecret string
	Username     string
	Password     string
}
type Onebox struct {
	Key string
	Url string
}

type Mail struct {
	Host      string
	Port      string
	HostEmail string
	FormEmail string
	PassEmail string
}

func NewCfg() *Config {
	return &Config{}
}

func GetCfg() *Config {
	if settingCfg == nil {
		settingCfg = NewCfg()
	}
	return settingCfg
}

func (cfg *Config) Load(env *EnvConfig) error {

	cfg.Env = env.GetString("env", "dev")
	cfg.Url = env.GetString("url", "url")
	cfg.JwtKey = env.GetString("jwt.key", "")
	cfg.BizId = env.GetString("biz_id", "")

	cfg.ServerConfig.Host = env.GetString("app.url", "127.0.0.1")
	cfg.ServerConfig.Port = env.GetString("app.port", "7001")

	cfg.Db.DbHost = env.GetString("db.host", "127.0.0.1")
	cfg.Db.DbPort = env.GetString("db.port", "5432")
	cfg.Db.DbUsername = env.GetString("db.username", "127.0.0.1")
	cfg.Db.DbPass = env.GetString("db.password", "127.0.0.1")
	cfg.Db.DbName = env.GetString("db.database", "127.0.0.1")

	//Redis
	cfg.Cache.CacheHost = env.GetString("cache.host", "")
	cfg.Cache.CachePort = env.GetString("cache.port", "")
	cfg.Cache.CacheStore = env.GetInt("cache.db", 0)
	cfg.Cache.CachePassword = env.GetString("cache.password", "")

	//OneId
	cfg.OneId.ClientId = env.GetString("one_id.client_id", "")
	cfg.OneId.ClientSecret = env.GetString("one_id.client_secret", "")
	cfg.OneId.Url = env.GetString("one_id.url", "")
	cfg.OneId.Username = env.GetString("one_id.username", "")
	cfg.OneId.Password = env.GetString("one_id.password", "")

	//onebox
	cfg.Onebox.Key = env.GetString("onebox.key", "")
	cfg.Onebox.Url = env.GetString("onebox.url", "")

	// mail
	cfg.Mail.Host = env.GetString("mail.host", "")
	cfg.Mail.Port = env.GetString("mail.port", "")
	cfg.Mail.HostEmail = env.GetString("mail.host_email", "")
	cfg.Mail.FormEmail = env.GetString("mail.form_email", "")
	cfg.Mail.PassEmail = env.GetString("mail.pass_email", "")

	return nil
}
