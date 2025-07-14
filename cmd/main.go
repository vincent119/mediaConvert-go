package main

import (
	"fmt"
	"log"
	S3svc "mediaConvert-go/internal/awsSDK/S3"
	mediaConvert "mediaConvert-go/internal/awsSDK/mediaConvert"
	"mediaConvert-go/internal/configs"
	"mediaConvert-go/internal/lib"
	"strings"
)

func main() {
	// 初始化配置
	configs.Init()

	// 初始化 MediaConvert Client（只做一次）
	err := mediaConvert.InitMediaConvertClient()
	if err != nil {
		log.Fatalf("MediaConvert 初始化失敗: %v", err)
	}
	defer log.Println("MediaConvert Job 全部執行完畢")

	prefix := *configs.S3Prefix
	mediaPrefix := *configs.MediaPrefix

	// 取得 S3 影片檔列表並排序
	keys := S3svc.SourceS3List(configs.EnvSelected.S3BucketSource, prefix, mediaPrefix)
	sourceList := lib.NaturalSortAndReturn(keys)
	theaterMaxItem := len(sourceList)

	if *configs.Debug {
		log.Printf("總影片數量：%d\n", theaterMaxItem)
	}

	// 取得並過濾有效語言資料夾
	s3Langs := S3svc.CheckS3LanguageDirs(configs.EnvSelected.S3BucketSource, *configs.S3Prefix+"/")
	validLangs := filterValidLanguages(s3Langs)

	if len(validLangs) == 0 {
		log.Fatal("檢測到的語言資料夾為空，請確認 S3 目錄是否正確。")
	}

	if *configs.Debug {
		log.Printf("確認 S3 存在且在 YAML 定義的語系資料夾：%v\n", validLangs)
	}

	baseVideoOutputs := ensureBaseVideoOutputs()

	if configs.EnvSelected.S3BucketSource == "" {
		log.Fatal("S3BucketSource 為空，請確認 base.yaml AwsConfig 設定")
	}

	// 確保 MediaConvert 佇列存在
	queueArn := ensureQueueExists("MyMediaConvertQueue")

	// 迴圈處理影片
	for i := 1; i <= theaterMaxItem; i++ {
		s3Dest := getS3Dest(i)
		videoInput := getVideoInput(i)

		// 建立 MediaConvert Job JSON
		jsonData, err := mediaConvert.BuildMediaConvertJob(
			videoInput,
			s3Dest,
			queueArn,
			configs.MediaConf.Role,
			configs.EnvSelected.S3BucketDestination,
			configs.EnvSelected.S3BucketSource,
			*configs.S3Prefix,
			fmt.Sprintf("%d", i),
			validLangs,
			baseVideoOutputs,
		)
		if err != nil {
			log.Fatalf("產生 MediaConvert Job JSON 失敗: %v", err)
		}

		// 提交 MediaConvert Job
		jobID, err := mediaConvert.SubmitJob(jsonData)
		if err != nil {
			log.Fatalf("提交 MediaConvert Job 失敗: %v", err)
		}

		log.Printf("成功提交 MediaConvert Job，Job ID: %s\n", jobID)

		// Debug 印出 MediaConvert Job JSON
		if *configs.Debug {
			log.Println("\n產生 MediaConvert Job JSON：")
			fmt.Println(string(jsonData))
		}
	}
}

// 過濾有效語言資料夾
func filterValidLanguages(s3Langs []string) []string {
	var validLangs []string
	for _, lang := range s3Langs {
		if _, exists := configs.LangConf.Languages[lang]; exists {
			validLangs = append(validLangs, lang)
		}
	}
	return validLangs
}

// 確保 baseVideoOutputs 存在
func ensureBaseVideoOutputs() []interface{} {
	var baseVideoOutputs []interface{}
	if len(configs.MediaConf.Settings.OutputGroups) > 0 &&
		len(configs.MediaConf.Settings.OutputGroups[0].Outputs) > 0 {
		for _, output := range configs.MediaConf.Settings.OutputGroups[0].Outputs {
			baseVideoOutputs = append(baseVideoOutputs, output)
		}
	} else {
		log.Fatal("OutputGroups 或 Outputs 為空，請確認 config.yaml 設定")
	}
	return baseVideoOutputs
}

// 確保 MediaConvert 佇列存在，沒有就創建
func ensureQueueExists(queueName string) string {
	queueInfo, err := mediaConvert.GetQueueInfo(queueName)
	if err != nil {
		log.Printf("未找到佇列 %s，將嘗試創建...\n", queueName)
		queueInfo, err = mediaConvert.CreateQueue(queueName, "自動創建的 MediaConvert 佇列")
		if err != nil {
			log.Fatal("佇列創建失敗:", err)
		}
	}
	queueArn := *queueInfo.Arn
	log.Printf("使用 MediaConvert 佇列: %s (ARN: %s)", queueName, queueArn)
	return queueArn
}

// 組裝 S3 輸出路徑
func getS3Dest(i int) string {
	s3Dest := fmt.Sprintf("s3://%s/hls/%s/%d", configs.EnvSelected.S3BucketDestination, *configs.TheaterId, i)
	if !strings.HasSuffix(s3Dest, "/") {
		s3Dest += "/"
	}
	return s3Dest
}

// 組裝 S3 影片來源路徑
func getVideoInput(i int) string {
	return fmt.Sprintf("s3://%s/%s/%s/%d.mp4",
		configs.EnvSelected.S3BucketSource,
		*configs.S3Prefix,
		*configs.MediaPrefix,
		i,
	)
}
