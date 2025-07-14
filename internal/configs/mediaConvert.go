package configs

type MediaConvert struct {
	Region string `yaml:"Region"`
}

type MediaConvertConf struct {
	Queue                string            `mapstructure:"Queue" json:"Queue"`
	UserMetadata         UserMetadata      `mapstructure:"userMetadata" json:"userMetadata"`
	Role                 string            `mapstructure:"Role" json:"Role"`
	Settings             Settings          `mapstructure:"Settings" json:"settings"`
	BillingTagsSource    string            `mapstructure:"BillingTagsSource"`
	AccelerationSettings map[string]string `mapstructure:"AccelerationSettings"`
	StatusUpdateInterval string            `mapstructure:"StatusUpdateInterval"`
	Priority             int               `mapstructure:"Priority"`
}

type UserMetadata struct{}

type Settings struct {
	TimecodeConfig TimecodeConfig `mapstructure:"TimecodeConfig" json:"timecodeConfig"`
	OutputGroups   []OutputGroup  `mapstructure:"OutputGroups" json:"outputGroups"`
	FollowSource   int            `mapstructure:"FollowSource" json:"FollowSource"`
	Inputs         []Input        `mapstructure:"Inputs" json:"Inputs"`
}

type TimecodeConfig struct {
	Source string `mapstructure:"Source" json:"source"`
}
