package mediaConvert

import (
	"encoding/json"
	"fmt"
	"log"
	"mediaConvert-go/internal/configs"
	//"strconv"
)

func BuildMediaConvertJob(
	videoInput, s3Destination, queueArn, roleArn,
	s3BucketDest, s3BucketSource, s3Prefix, index string,
	langs []string,
	baseVideoOutputs []interface{},
) ([]byte, error) {
	captionSelectors := make(map[string]interface{})
	var outputs []interface{}
	outputs = append(outputs, baseVideoOutputs...)

	selectorIdx := 1
	langToSelector := make(map[string]string)

	// 動態建立 CaptionSelectors（依據 S3 語言資料夾）
	for _, lang := range langs {
		langConf, exists := configs.LangConf.Languages[lang]
		if !exists {
			continue
		}

		sourceFile := fmt.Sprintf(
			"s3://%s/%s/%s/%s_%s.vtt",
			s3BucketSource,
			s3Prefix,
			langConf.S3FolderName,
			lang,
			index,
		)

		selectorName := fmt.Sprintf("Captions Selector %d", selectorIdx)
		captionSelectors[selectorName] = map[string]interface{}{
			"SourceSettings": map[string]interface{}{
				"SourceType": "WEBVTT",
				"FileSourceSettings": map[string]interface{}{
					"SourceFile": sourceFile,
				},
			},
		}
		langToSelector[lang] = selectorName
		selectorIdx++
	}

	// 產生 CaptionDescriptions 並塞進 Outputs
	for _, lang := range langs {
		langConf, exists := configs.LangConf.Languages[lang]
		if !exists {
			continue
		}
		selectorName := langToSelector[lang]
		if selectorName == "" {
			continue
		}

		captionDesc := map[string]interface{}{
			"CaptionSelectorName": selectorName,
			"DestinationSettings": map[string]interface{}{
				"DestinationType": "WEBVTT",
				"WebvttDestinationSettings": map[string]interface{}{
					"StylePassthrough": "ENABLED",
					"Accessibility":    "ENABLED",
				},
			},
			"LanguageDescription": langConf.Description,
		}

		if langConf.IsoCode != "" {
			captionDesc["LanguageCode"] = langConf.IsoCode
		} else {
			captionDesc["CustomLanguageCode"] = langConf.Extra
		}

		// 這裡將 _index 和語言結合，並添加一個格式化的序號
		// nameModifier := fmt.Sprintf("%s_%s", index, lang)
		nameModifier := fmt.Sprintf("_%s", lang)

		output := map[string]interface{}{
			"ContainerSettings": map[string]interface{}{
				"Container":    "M3U8",
				"M3u8Settings": map[string]interface{}{},
			},
			"OutputSettings": map[string]interface{}{
				"HlsSettings": map[string]interface{}{},
			},
			"NameModifier":        nameModifier, // 使用新的 NameModifier 格式
			"CaptionDescriptions": []interface{}{captionDesc},
		}
		outputs = append(outputs, output)
	}

	// 取得 HlsGroupSettings
	hlsGroupSettings := configs.MediaConf.Settings.OutputGroups[0].OutputGroupSettings.HlsGroupSettings

	// 完整的 MediaConvert Job 配置
	job := map[string]interface{}{
		"Queue": queueArn,
		"Role":  roleArn,
		"Settings": map[string]interface{}{
			"Inputs": []interface{}{
				map[string]interface{}{
					"FileInput":        videoInput,
					"CaptionSelectors": captionSelectors,
					"AudioSelectors": map[string]interface{}{
						"Audio Selector 1": map[string]interface{}{
							"DefaultSelection": "DEFAULT",
						},
					}, // 在這裡加入 AudioSelectors
				},
			},
			"OutputGroups": []interface{}{
				map[string]interface{}{
					"Name":    "Apple HLS",
					"Outputs": outputs,
					"OutputGroupSettings": map[string]interface{}{
						"Type": "HLS_GROUP_SETTINGS",
						"HlsGroupSettings": map[string]interface{}{
							"SegmentLength":    hlsGroupSettings.SegmentLength,
							"MinSegmentLength": hlsGroupSettings.MinSegmentLength,
							"Destination":      s3Destination,
							"SegmentControl":   hlsGroupSettings.SegmentControl,
						},
					},
				},
			},
		},
		"BillingTagsSource":    configs.MediaConf.BillingTagsSource,
		"AccelerationSettings": configs.MediaConf.AccelerationSettings,
		"StatusUpdateInterval": configs.MediaConf.StatusUpdateInterval,
		"Priority":             configs.MediaConf.Priority,
	}

	if *configs.Debug {
		log.Printf("MediaConvert Job JSON:\n%s\n", job)
	}

	return json.MarshalIndent(job, "", "  ")
}
