package s3

import (
	"context"
	//"fmt"
	"log"
	"mediaConvert-go/internal/awsSDK"
	"mediaConvert-go/internal/configs"
	"mediaConvert-go/internal/lib"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	s3svc "github.com/aws/aws-sdk-go-v2/service/s3"
)

func SourceS3List(s3BucketSource, bucketPrefix, mediaPrefix string) []string {
	cfg := awsSDK.AwsConnect()
	s3Client := s3svc.NewFromConfig(cfg)

	bucketName := s3BucketSource
	prefix := lib.BuildS3Prefix(bucketPrefix, mediaPrefix)

	//fmt.Printf("\nQuerying bucket: %s with prefix: %s\n", bucketName, prefix)

	listObjectsOutput, err := s3Client.ListObjectsV2(context.TODO(), &s3svc.ListObjectsV2Input{
		Bucket: &bucketName,
		Prefix: &prefix,
	})
	if err != nil {
		log.Fatal(err)
	}

	var keys []string
	for _, item := range listObjectsOutput.Contents {
		keys = append(keys, *item.Key)
	}

	return keys
}

func CheckS3LanguageDirs(s3BucketSource, prefix string) []string {
	cfg := awsSDK.AwsConnect()
	s3Client := s3svc.NewFromConfig(cfg)

	resp, err := s3Client.ListObjectsV2(context.TODO(), &s3svc.ListObjectsV2Input{
		Bucket:    &s3BucketSource,
		Prefix:    &prefix,
		Delimiter: aws.String("/"),
	})
	if err != nil {
		log.Fatal(err)
	}

	// 取得 S3 內實際存在的資料夾
	folders := make(map[string]bool)
	for _, cp := range resp.CommonPrefixes {
		folderName := *cp.Prefix
		folderName = folderName[len(prefix):]
		folderName = strings.TrimSuffix(folderName, "/")
		folders[folderName] = true
	}

	var foundLangs []string

	for langKey, langConfig := range configs.LangConf.Languages {
		//  **只處理 S3 內真正存在的語言資料夾**
		if folders[langKey] || folders[langConfig.S3FolderName] {
			if *configs.Debug {
				log.Printf(" YAML 語言 key: [%s]  資料夾存在\n", langKey)
			}
			foundLangs = append(foundLangs, langKey)
		}
	}
	// **回傳 S3 內存在的語言清單**
	return foundLangs
}
