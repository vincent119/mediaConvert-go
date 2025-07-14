package configs

type EnvConfig struct {
	S3BucketSource      string `yaml:"S3BucketSource"`
	S3BucketDestination string `yaml:"S3BucketDestination"`
}

type AwsConfig struct {
	Uat  EnvConfig `yaml:"uat"`
	Prod EnvConfig `yaml:"prod"`
}
