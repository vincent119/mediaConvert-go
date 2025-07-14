package configs

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

type Config struct {
	MediaConvertConf MediaConvertConf `yaml:"MediaConvertConf"`
}

var awsConf struct {
	AwsConfig AwsConfig `yaml:"AwsConfig"`
}

type LangConfig struct {
	Languages map[string]LanguageDetail `yaml:"Languages"`
}

type LanguageDetail struct {
	Selector     string `yaml:"selector"`
	IsoCode      string `yaml:"isoCode"`
	Extra        string `yaml:"extra"`
	Description  string `yaml:"description"`
	FilePattern  string `yaml:"filePattern"`
	S3FolderName string `yaml:"s3FolderName"`
}

var (
	MediaConf   MediaConvertConf
	LangConf    LangConfig
	EnvSelected EnvConfig
)

var (
	AwsMediaConvert    MediaConvert
	MediaConvertRegion string
)

var (
	env         = pflag.StringP("env", "e", "uat", "ENV uat / prod")
	S3Prefix    = pflag.StringP("S3-prefix", "p", "", "S3 Prefix (ex: 2025-03-06_001/)")
	MediaPrefix = pflag.StringP("media-prefix", "m", "", "Media Prefix (ex: 中文视频-無字幕版)")
	TheaterId   = pflag.StringP("theater-id", "i", "", "theater ID (ex: 10000)")
	Debug       = pflag.BoolP("debug", "d", false, "是否啟用 debug 模式")
)

func Init() {
	// 解析 CLI 參數
	pflag.Parse()

	// 顯示已解析的參數
	logParams()

	// 讀取 base.yaml 配置並解析
	yamlFile, err := os.ReadFile("config/base.yaml")
	handleError(err, "讀取 base.yaml 失敗")

	// 解析語言和 AWS 配置
	parseYAMLFile(yamlFile)

	// 讀取並解析 MediaConvert 配置
	parseMediaConvertConfig()

	// 環境切換
	setupEnvironment()

	// 驗證配置
	validateConfig()

	// 日誌調試模式
	if *Debug {
		log.Printf("🔍 Debug MediaConf: %+v\n", MediaConf)
	}
}

// logParams 輸出命令行參數
func logParams() {
	fmt.Println("版本:", "1.0.1")
	fmt.Println("環境參數 -e:", *env)
	fmt.Println("S3 Prefix -p:", *S3Prefix)
	fmt.Println("Media Prefix -m:", *MediaPrefix)
	fmt.Println("Theater ID -i:", *TheaterId)
}

// parseYAMLFile 解析 YAML 文件
func parseYAMLFile(yamlFile []byte) {
	if err := yaml.Unmarshal(yamlFile, &LangConf); err != nil {
		log.Fatalf("解析 base.yaml 語言設定失敗: %v", err)
	}
	if err := yaml.Unmarshal(yamlFile, &awsConf); err != nil {
		log.Fatalf("解析 base.yaml AWS 設定失敗: %v", err)
	}
	if err := yaml.Unmarshal(yamlFile, &AwsMediaConvert); err != nil {
		log.Fatalf("解析 base.yaml MediaConvert 設定失敗: %v", err)
	}
}

// parseMediaConvertConfig 用 viper 讀取 MediaConvert 配置
func parseMediaConvertConfig() {
	v := viper.New()
	v.SetConfigFile("config/hls_config.yaml")
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("讀取 config.yaml 失敗: %v", err)
	}
	if err := v.UnmarshalKey("MediaConvertConf", &MediaConf); err != nil {
		log.Fatalf("解析 MediaConvertConf 設定失敗: %v", err)
	}
}

// setupEnvironment 根據命令行選項設定環境
func setupEnvironment() {
	switch strings.ToLower(*env) {
	case "uat":
		EnvSelected = awsConf.AwsConfig.Uat
	case "prod":
		EnvSelected = awsConf.AwsConfig.Prod
	default:
		log.Fatalf("未知環境，請使用 -e uat 或 -e prod")
	}
}

// validateConfig 檢查必要的配置
func validateConfig() {
	if EnvSelected.S3BucketSource == "" {
		log.Fatal("S3BucketSource 為空，請確認 base.yaml AwsConfig 設定")
	}
	if len(MediaConf.Settings.OutputGroups) == 0 {
		log.Fatal("MediaConvertConf.OutputGroups 為空，請確認 config.yaml 設定")
	}
	CheckParam(*S3Prefix, "S3 Prefix 參數為空，請使用 -p 或 --S3-prefix 指定 S3 prefix")
	CheckParam(*MediaPrefix, "media prefix 參數為空，請使用 -m 或 --media-prefix 指定劇目來源")
	CheckParam(*TheaterId, "Theater Id 參數為空，請使用 -i 或 --theater-id 指定劇目ID")
}

// CheckParam 驗證參數
func CheckParam(param string, msg string) {
	if strings.TrimSpace(param) == "" {
		log.Fatal(msg)
	}
}

// handleError 處理錯誤並顯示適當的訊息
func handleError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %v", msg, err)
	}
}
