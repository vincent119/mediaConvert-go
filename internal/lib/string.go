package lib

import "strings"

func BuildS3Prefix(bucketPrefix, mediaPrefix string) string {

	bucketPrefix = strings.TrimSuffix(bucketPrefix, "/")
	mediaPrefix = strings.Trim(mediaPrefix, "/")
	return bucketPrefix + "/" + mediaPrefix + "/"
}
