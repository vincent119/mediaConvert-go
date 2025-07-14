package awsSDK

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"log"
	"os"
)

func AwsConnect() aws.Config {
	AWS_PROFILE := os.Getenv("AWS_PROFILE")
	cfg, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithSharedConfigProfile(AWS_PROFILE),
	)
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}

func AwsConnectWithRegion(region string) aws.Config {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(region),
	)
	if err != nil {
		panic("無法加載 AWS 設定: " + err.Error())
	}
	return cfg
}
