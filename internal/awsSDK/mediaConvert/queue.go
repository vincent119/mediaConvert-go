package mediaConvert

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"mediaConvert-go/internal/awsSDK"
	"mediaConvert-go/internal/configs"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediaconvert"
	"github.com/aws/aws-sdk-go-v2/service/mediaconvert/types"
)

var (
	mediaConvertClient *mediaconvert.Client
	initOnce           sync.Once
	initErr            error
)

// 初始化 MediaConvert Client（只跑一次）
func InitMediaConvertClient() error {
	initOnce.Do(func() {
		cfg := awsSDK.AwsConnectWithRegion(configs.MediaConvertRegion)
		tmpClient := mediaconvert.NewFromConfig(cfg)

		// 只跑一次 DescribeEndpoints
		endpointRes, err := tmpClient.DescribeEndpoints(context.TODO(), &mediaconvert.DescribeEndpointsInput{})
		if err != nil {
			initErr = fmt.Errorf("獲取 MediaConvert 端點失敗: %w", err)
			return
		}

		// 抓到 endpoint 後設進 config
		cfg.BaseEndpoint = aws.String(*endpointRes.Endpoints[0].Url)
		mediaConvertClient = mediaconvert.NewFromConfig(cfg)
	})

	return initErr
}

// 統一取得 MediaConvert Client
func GetMediaConvertClient() *mediaconvert.Client {
	return mediaConvertClient
}

// 創建 MediaConvert 佇列
func CreateQueue(queueName, queueDescription string) (*types.Queue, error) {
	client := GetMediaConvertClient()

	input := &mediaconvert.CreateQueueInput{
		Name:        aws.String(queueName),
		Description: aws.String(queueDescription),
	}

	result, err := client.CreateQueue(context.TODO(), input)
	if err != nil {
		return nil, fmt.Errorf("創建 MediaConvert 佇列失敗: %w", err)
	}

	log.Printf("成功創建佇列: %s (%s)\n", queueName, *result.Queue.Arn)
	return result.Queue, nil
}

// 查詢 MediaConvert 佇列資訊
func GetQueueInfo(queueName string) (*types.Queue, error) {
	client := GetMediaConvertClient()

	result, err := client.GetQueue(context.TODO(), &mediaconvert.GetQueueInput{
		Name: aws.String(queueName),
	})
	if err != nil {
		return nil, fmt.Errorf("取得佇列資訊失敗: %w", err)
	}

	return result.Queue, nil
}

// 提交 MediaConvert Job
func SubmitJob(jobJSON []byte) (string, error) {
	client := GetMediaConvertClient()

	var jobInput mediaconvert.CreateJobInput
	if err := json.Unmarshal(jobJSON, &jobInput); err != nil {
		return "", fmt.Errorf("解析 Job JSON 失敗: %w", err)
	}

	result, err := client.CreateJob(context.TODO(), &jobInput)
	if err != nil {
		return "", fmt.Errorf("創建 MediaConvert Job 失敗: %w", err)
	}

	log.Printf("成功提交 MediaConvert Job，Job ID: %s\n", *result.Job.Id)
	return *result.Job.Id, nil
}
